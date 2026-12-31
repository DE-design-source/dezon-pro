package newsfeed

import (
	"context"
	"errors"
	"strconv"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	commentDefaultLimit = 100
	commentMaxLimit     = 200
)

func (s *Service) commentBaseOut(row *omap.Map, actorID string, media []any, sum *omap.Map) *omap.Map {
	id := jsval.Str(row.Val("id"))
	authorID := jsval.Str(row.Val("nguoi_tao_id"))
	deleted := jsval.Str(row.Val("trang_thai")) == "deleted"
	if deleted {
		media = []any{}
	}
	if media == nil {
		media = []any{}
	}
	can := actorID != "" && authorID == actorID && !deleted
	edited := !deleted && normalizeISO(row.Val("cap_nhat")) != normalizeISO(row.Val("ngay_tao"))
	return omap.Of(
		"id", id,
		"postId", jsval.Str(row.Val("bai_viet_id")),
		"parentId", nullableID(row.Val("binh_luan_cha_id")),
		"body", func() string {
			if deleted {
				return ""
			}
			return jsval.Str(row.Val("noi_dung"))
		}(),
		"deleted", deleted,
		"author", omap.Of("id", nullableID(row.Val("nguoi_tao_id")), "name", jsval.Str(row.Val("ten_nguoi_tao"))),
		"media", media,
		"version", jsval.ToNumber(row.Val("phien_ban")),
		"reactions", sum,
		"likes", sum.Val("total"),
		"reaction", sum.Val("mine"),
		"edited", edited,
		"createdAt", normalizeISO(row.Val("ngay_tao")),
		"updatedAt", normalizeISO(row.Val("cap_nhat")),
		"canEdit", can,
		"canDelete", can,
	)
}

func (s *Service) commentsOut(ctx context.Context, rows []*omap.Map, actorID string) ([]*omap.Map, error) {
	if len(rows) == 0 {
		return []*omap.Map{}, nil
	}
	ids := make([]float64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, jsval.ToNumber(r.Val("id")))
	}
	mediaByComment := map[string][]any{}
	links, err := s.repo.CommentMedia(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(links) > 0 {
		mids := make([]float64, 0, len(links))
		seen := map[float64]bool{}
		for _, l := range links {
			id := jsval.ToNumber(l.Val("media_id"))
			if id > 0 && !seen[id] {
				seen[id] = true
				mids = append(mids, id)
			}
		}
		mrows, err := s.repo.MediaByIDs(ctx, mids)
		if err != nil {
			return nil, err
		}
		byID := map[string]*omap.Map{}
		for _, m := range mrows {
			byID[jsval.Str(m.Val("id"))] = m
		}
		for _, l := range links {
			cid := jsval.Str(l.Val("binh_luan_id"))
			if mr := byID[jsval.Str(l.Val("media_id"))]; mr != nil {
				mediaByComment[cid] = append(mediaByComment[cid], mediaOut(mr, "", 0))
			}
		}
	}
	reactRows, err := s.repo.CommentReactions(ctx, ids)
	if err != nil {
		return nil, err
	}
	reactByComment := map[string][]*omap.Map{}
	for _, r := range reactRows {
		k := jsval.Str(r.Val("binh_luan_id"))
		reactByComment[k] = append(reactByComment[k], r)
	}
	out := make([]*omap.Map, 0, len(rows))
	for _, r := range rows {
		id := jsval.Str(r.Val("id"))
		sum := summarizeReactions(reactByComment[id], "binh_luan_id", id, actorID)
		out = append(out, s.commentBaseOut(r, actorID, mediaByComment[id], sum))
	}
	return out, nil
}

func (s *Service) commentResult(ctx context.Context, row *omap.Map, uid string) (*omap.Map, error) {
	outs, err := s.commentsOut(ctx, []*omap.Map{row}, uid)
	if err != nil {
		return nil, err
	}
	return omap.Of("comment", outs[0]), nil
}

func (s *Service) validateCommentMedia(ctx context.Context, uid string, ids []float64) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.repo.MediaByIDs(ctx, ids)
	if err != nil {
		return err
	}
	byID := map[string]*omap.Map{}
	for _, r := range rows {
		byID[jsval.Str(r.Val("id"))] = r
	}
	for _, id := range ids {
		r := byID[strconv.FormatInt(int64(id), 10)]
		if r == nil || jsval.Str(r.Val("trang_thai")) != "ready" || !jsval.IsNullish(r.Val("xoa_luc")) {
			return apperr.NotFound("Không tìm thấy tệp đính kèm")
		}
		if jsval.Str(r.Val("chu_so_huu_id")) != uid {
			return apperr.NotFound("Không tìm thấy tệp đính kèm")
		}
		if mediaKind(jsval.Str(r.Val("loai_mime"))) != "image" {
			return apperr.BadRequest("Bình luận chỉ đính kèm ảnh")
		}
	}
	return nil
}

func (s *Service) attachCommentMedia(ctx context.Context, commentID any, ids []float64, now string) error {
	if len(ids) == 0 {
		return nil
	}
	rows := make([]*omap.Map, 0, len(ids))
	for i, id := range ids {
		rows = append(rows, omap.Of("binh_luan_id", commentID, "media_id", id, "vi_tri", float64(i), "ngay_tao", now))
	}
	return s.repo.AttachCommentMedia(ctx, rows)
}

func (s *Service) commentDepth(ctx context.Context, parentID, postID float64) (int, error) {
	depth := 1
	curID := parentID
	for i := 0; i <= maxCommentDepth; i++ {
		c, err := s.repo.GetComment(ctx, curID, false)
		if err != nil {
			return 0, err
		}
		if c == nil || jsval.ToNumber(c.Val("bai_viet_id")) != postID {
			return 0, apperr.BadRequest("Bình luận cha không hợp lệ")
		}
		if jsval.Str(c.Val("trang_thai")) != "active" {
			return 0, apperr.BadRequest("Không thể trả lời bình luận đã xóa")
		}
		pid := jsval.ToNumber(c.Val("binh_luan_cha_id"))
		if pid <= 0 {
			if depth > maxCommentDepth {
				return 0, apperr.BadRequest("Phản hồi lồng tối đa " + strconv.Itoa(maxCommentDepth) + " cấp")
			}
			return depth, nil
		}
		depth++
		if depth > maxCommentDepth {
			return 0, apperr.BadRequest("Phản hồi lồng tối đa " + strconv.Itoa(maxCommentDepth) + " cấp")
		}
		curID = pid
	}
	return 0, apperr.BadRequest("Phản hồi lồng tối đa " + strconv.Itoa(maxCommentDepth) + " cấp")
}

// ListComments: bình luận của bài (kể cả tombstone) theo thứ tự tạo, cursor ràng tenant/post, kèm tổng số active.
func (s *Service) ListComments(ctx context.Context, a *actor.Actor, postID float64, cursor, limitRaw string) (*omap.Map, error) {
	tenantID, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, postID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	limit := commentDefaultLimit
	if limitRaw != "" {
		n, err := strconv.Atoi(limitRaw)
		if err != nil || n < 1 {
			return nil, apperr.BadRequest("limit không hợp lệ")
		}
		if n > commentMaxLimit {
			n = commentMaxLimit
		}
		limit = n
	}
	filterKey := "comments:" + strconv.FormatInt(int64(postID), 10)
	filter := "bai_viet_id=eq." + strconv.FormatInt(int64(postID), 10)
	if cursor != "" {
		c, err := decodeCursor(s.cursorSecret(), cursor)
		if err != nil {
			return nil, err
		}
		if c.Tenant != tenantID || c.Filter != filterKey {
			return nil, apperr.BadRequest("Cursor không hợp lệ")
		}
		enc := jsval.EncodeURIComponent(c.CreatedAt)
		filter += "&or=(ngay_tao.gt." + enc + ",and(ngay_tao.eq." + enc + ",id.gt." + strconv.FormatInt(c.ID, 10) + "))"
	}
	rows, err := s.repo.ListComments(ctx, filter, "ngay_tao.asc,id.asc", limit+1)
	if err != nil {
		return nil, err
	}
	var next any
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		next = encodeCursor(s.cursorSecret(), feedCursor{Tenant: tenantID, Filter: filterKey,
			CreatedAt: jsval.Str(last.Val("ngay_tao")), ID: int64(jsval.ToNumber(last.Val("id")))})
	}
	outs, err := s.commentsOut(ctx, rows, uid)
	if err != nil {
		return nil, err
	}
	list := make([]any, len(outs))
	for i, c := range outs {
		list[i] = c
	}
	total, err := s.repo.CommentCount(ctx, postID)
	if err != nil {
		return nil, err
	}
	return omap.Of("comments", list, "nextCursor", next, "total", float64(total)), nil
}

// CreateComment: tạo bình luận / phản hồi, validate parent cùng bài + độ sâu, idempotent theo clientRequestId.
func (s *Service) CreateComment(ctx context.Context, a *actor.Actor, postID float64, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, postID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	in, err := parseCommentCreate(body, postID)
	if err != nil {
		return nil, err
	}
	if in.parentID > 0 {
		d, err := s.commentDepth(ctx, in.parentID, postID)
		if err != nil {
			return nil, err
		}
		if d >= maxCommentDepth {
			return nil, apperr.BadRequest("Phản hồi lồng tối đa " + strconv.Itoa(maxCommentDepth) + " cấp")
		}
	}
	if err := s.validateCommentMedia(ctx, uid, in.mediaIDs); err != nil {
		return nil, err
	}
	name, err := s.authorName(ctx, a)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var parent any
	if in.parentID > 0 {
		parent = in.parentID
	}
	row := omap.Of(
		"bai_viet_id", postID,
		"binh_luan_cha_id", parent,
		"nguoi_tao_id", uid,
		"ten_nguoi_tao", name,
		"noi_dung", in.body,
		"trang_thai", "active",
		"phien_ban", float64(1),
		"ngay_tao", now,
		"cap_nhat", now,
	)
	var commentID any
	err = s.tx(ctx, func(ctx context.Context) error {
		idem, err := s.repo.InsertIdempotency(ctx, omap.Of(
			"tai_khoan_id", uid, "thao_tac", opCommentCreate, "ma_yeu_cau", in.requestID, "ma_bam", in.hash, "ngay_tao", now,
		))
		if err != nil {
			if database.CodeOf(err) == "23505" {
				return errIdemDup
			}
			return err
		}
		created, err := s.repo.InsertComment(ctx, row)
		if err != nil {
			return err
		}
		commentID = created.Val("id")
		if err := s.attachCommentMedia(ctx, commentID, in.mediaIDs, now); err != nil {
			return err
		}
		cid := jsval.ToNumber(commentID)
		postAuthor := jsval.Str(post.Val("nguoi_tao_id"))
		if postAuthor != "" && postAuthor != uid {
			key := "comment:" + strconv.FormatInt(int64(cid), 10) + ":" + postAuthor
			if err := s.enqueueNotificationTx(ctx, key, postAuthor, "nf_comment", "Có bình luận mới",
				"Một thành viên đã bình luận bài viết của bạn", commentRef(postID, cid), now); err != nil {
				return err
			}
		}
		if in.parentID > 0 {
			parent, err := s.repo.GetComment(ctx, in.parentID, false)
			if err != nil {
				return err
			}
			if parent != nil {
				pAuthor := jsval.Str(parent.Val("nguoi_tao_id"))
				if pAuthor != "" && pAuthor != uid && pAuthor != postAuthor {
					key := "reply:" + strconv.FormatInt(int64(cid), 10) + ":" + pAuthor
					if err := s.enqueueNotificationTx(ctx, key, pAuthor, "nf_comment", "Có phản hồi mới",
						"Một thành viên đã trả lời bình luận của bạn", commentRef(postID, cid), now); err != nil {
						return err
					}
				}
			}
		}
		return s.repo.SetIdempotencyResult(ctx, idem.Val("id"), commentID)
	})
	if errors.Is(err, errIdemDup) {
		existing, err := s.repo.GetIdempotency(ctx, uid, opCommentCreate, in.requestID)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, apperr.E(409, "Yêu cầu trùng đang được xử lý, thử lại", CodeIdem)
		}
		if jsval.Str(existing.Val("ma_bam")) != in.hash {
			return nil, apperr.E(409, "clientRequestId đã được dùng với nội dung khác", CodeIdem)
		}
		rid := existing.Val("ket_qua_id")
		if jsval.IsNullish(rid) {
			return nil, apperr.E(409, "Yêu cầu trùng đang được xử lý, thử lại", CodeIdem)
		}
		c, err := s.repo.GetComment(ctx, jsval.ToNumber(rid), false)
		if err != nil {
			return nil, err
		}
		if c == nil {
			return nil, apperr.E(409, "Không tìm thấy kết quả của yêu cầu trước", CodeIdem)
		}
		return s.commentResult(ctx, c, uid)
	}
	if err != nil {
		return nil, err
	}
	s.afterMutationNotify(ctx)
	c, err := s.repo.GetComment(ctx, jsval.ToNumber(commentID), false)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errCommentNotFound
	}
	return s.commentResult(ctx, c, uid)
}

// UpdateComment: tác giả sửa nội dung / ảnh, bắt buộc version khớp; lệch -> 409.
func (s *Service) UpdateComment(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "edit")
	if err != nil {
		return nil, err
	}
	p, err := parseCommentPatch(body)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outRow *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetComment(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil || jsval.Str(cur.Val("trang_thai")) != "active" {
			return errCommentNotFound
		}
		post, err := s.repo.GetPost(ctx, jsval.ToNumber(cur.Val("bai_viet_id")), false)
		if err != nil {
			return err
		}
		ok, err := s.visiblePost(ctx, post, uid)
		if err != nil {
			return err
		}
		if !ok {
			return errCommentNotFound
		}
		if jsval.Str(cur.Val("nguoi_tao_id")) != uid {
			return apperr.Forbidden("Chỉ người tạo được sửa bình luận")
		}
		curV := int(jsval.ToNumber(cur.Val("phien_ban")))
		if p.version != curV {
			return apperr.E(409, "Bình luận vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		text := jsval.Str(cur.Val("noi_dung"))
		if p.hasBody {
			text = p.body
		}
		mediaIDs := p.mediaIDs
		if !p.hasMedia {
			links, err := s.repo.CommentMedia(ctx, []float64{id})
			if err != nil {
				return err
			}
			for _, l := range links {
				mediaIDs = append(mediaIDs, jsval.ToNumber(l.Val("media_id")))
			}
		}
		if text == "" && len(mediaIDs) == 0 {
			return apperr.BadRequest("Nội dung bình luận không được để trống")
		}
		if p.hasMedia {
			if err := s.validateCommentMedia(ctx, uid, mediaIDs); err != nil {
				return err
			}
		}
		patch := omap.New()
		if p.hasBody {
			patch.Set("noi_dung", text)
		}
		patch.Set("phien_ban", float64(curV+1)).Set("cap_nhat", now)
		updated, err := s.repo.UpdateComment(ctx, id, curV, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Bình luận vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		if p.hasMedia {
			if err := s.repo.RemoveCommentMedia(ctx, id); err != nil {
				return err
			}
			if err := s.attachCommentMedia(ctx, updated.Val("id"), mediaIDs, now); err != nil {
				return err
			}
		}
		outRow = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.commentResult(ctx, outRow, uid)
}

// DeleteComment: xoá mềm D8, giữ cây phản hồi và tombstone, xoá nội dung + ảnh đính kèm; xoá lặp idempotent.
func (s *Service) DeleteComment(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "delete")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetComment(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil {
			return errCommentNotFound
		}
		postID := jsval.ToNumber(cur.Val("bai_viet_id"))
		post, err := s.repo.GetPost(ctx, postID, true)
		if err != nil {
			return err
		}
		ok, err := s.visiblePost(ctx, post, uid)
		if err != nil {
			return err
		}
		if !ok {
			return errCommentNotFound
		}
		if jsval.Str(cur.Val("nguoi_tao_id")) != uid {
			return apperr.Forbidden("Chỉ người tạo được xoá bình luận")
		}
		if jsval.Str(cur.Val("trang_thai")) == "deleted" {
			return nil
		}
		curV := int(jsval.ToNumber(cur.Val("phien_ban")))
		patch := omap.Of("trang_thai", "deleted", "noi_dung", "", "xoa_luc", now, "nguoi_xoa", uid, "phien_ban", float64(curV+1), "cap_nhat", now)
		updated, err := s.repo.UpdateComment(ctx, id, curV, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Bình luận vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		if err := s.repo.RemoveCommentMedia(ctx, id); err != nil {
			return err
		}
		if jsval.ToNumber(post.Val("binh_luan_tra_loi_id")) == id {
			postV := int(jsval.ToNumber(post.Val("phien_ban")))
			_, err := s.repo.UpdatePost(ctx, postID, postV, omap.Of("binh_luan_tra_loi_id", nil, "phien_ban", float64(postV+1), "cap_nhat", now))
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("ok", true), nil
}

// SetPostAnswer: tác giả bài hỏi đáp chọn / bỏ chọn 1 bình luận làm câu trả lời.
func (s *Service) SetPostAnswer(ctx context.Context, a *actor.Actor, postID, commentID float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "edit")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outRow *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		post, err := s.repo.GetPost(ctx, postID, true)
		if err != nil {
			return err
		}
		if post == nil || jsval.Str(post.Val("trang_thai")) == "deleted" {
			return errNotFound
		}
		status := jsval.Str(post.Val("trang_thai"))
		if jsval.Str(post.Val("nguoi_tao_id")) != uid {
			if status == "draft" {
				return errNotFound
			}
			return apperr.Forbidden("Chỉ người tạo bài được chọn câu trả lời")
		}
		if jsval.Str(post.Val("loai")) != "question" {
			return apperr.BadRequest("Chỉ bài hỏi đáp mới chọn câu trả lời")
		}
		ok, err := s.visiblePost(ctx, post, uid)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound
		}
		var answer any
		if commentID > 0 {
			c, err := s.repo.GetComment(ctx, commentID, false)
			if err != nil {
				return err
			}
			if c == nil || jsval.ToNumber(c.Val("bai_viet_id")) != postID {
				return apperr.BadRequest("Bình luận không thuộc bài viết")
			}
			if jsval.Str(c.Val("trang_thai")) != "active" {
				return apperr.BadRequest("Bình luận đã bị xóa")
			}
			answer = commentID
		}
		postV := int(jsval.ToNumber(post.Val("phien_ban")))
		updated, err := s.repo.UpdatePost(ctx, postID, postV,
			omap.Of("binh_luan_tra_loi_id", answer, "phien_ban", float64(postV+1), "cap_nhat", now))
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Bài viết vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		outRow = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.postResult(ctx, outRow, uid)
}
