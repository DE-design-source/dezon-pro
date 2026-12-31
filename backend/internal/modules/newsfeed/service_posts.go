package newsfeed

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	errIdemDup       = errors.New("newsfeed: idempotency duplicate")
	errNotFound      = apperr.NotFound("Không tìm thấy bài viết")
	errGroupNotFound = apperr.NotFound("Không tìm thấy nhóm")
)

type mediaPlan struct {
	mediaID float64
	role    string
	pos     int
}

type FeedQuery struct {
	Cursor  string
	Limit   string
	Scope   string
	GroupID string
	Q       string
}

func (s *Service) visiblePost(ctx context.Context, row *omap.Map, actorID string) (bool, error) {
	if row == nil {
		return false, nil
	}
	status := jsval.Str(row.Val("trang_thai"))
	if status == "deleted" || status == "hidden" {
		return false, nil
	}
	if status == "draft" {
		return actorID != "" && jsval.Str(row.Val("nguoi_tao_id")) == actorID, nil
	}
	if status != "published" {
		return false, nil
	}
	switch jsval.Str(row.Val("loai_pham_vi")) {
	case "company":
		return true, nil
	case "group":
		ok, err := s.repo.ActiveGroupForMember(ctx, jsval.ToNumber(row.Val("pham_vi_id")), actorID)
		return ok, err
	default:
		return false, nil
	}
}

func (s *Service) postBaseOut(row *omap.Map, actorID string, saved bool, media []any) *omap.Map {
	authorID := jsval.Str(row.Val("nguoi_tao_id"))
	status := jsval.Str(row.Val("trang_thai"))
	can := actorID != "" && authorID == actorID && status != "deleted"
	var aud any
	if typ := jsval.Str(row.Val("loai_pham_vi")); typ != "" {
		m := omap.Of("type", typ)
		if ref := row.Val("pham_vi_id"); !jsval.IsNullish(ref) && jsval.Str(ref) != "" {
			m.Set("id", jsval.Str(ref))
		}
		aud = m
	}
	if media == nil {
		media = []any{}
	}
	return omap.Of(
		"id", jsval.Str(row.Val("id")),
		"kind", jsval.Str(row.Val("loai")),
		"title", jsval.Str(row.Val("tieu_de")),
		"body", jsval.Str(row.Val("noi_dung")),
		"background", jsval.Str(row.Val("nen")),
		"location", jsval.Str(row.Val("dia_diem")),
		"feeling", jsval.Str(row.Val("cam_xuc")),
		"audience", aud,
		"status", status,
		"version", jsval.ToNumber(row.Val("phien_ban")),
		"author", omap.Of("id", nullableID(row.Val("nguoi_tao_id")), "name", jsval.Str(row.Val("ten_nguoi_tao"))),
		"media", media,
		"pinned", row.Val("ghim") == true,
		"featured", row.Val("tieu_diem") == true,
		"answerId", nullableID(row.Val("binh_luan_tra_loi_id")),
		"saved", saved,
		"edited", !jsval.IsNullish(row.Val("sua_luc")),
		"createdAt", normalizeISO(row.Val("ngay_tao")),
		"updatedAt", normalizeISO(row.Val("cap_nhat")),
		"canEdit", can,
		"canDelete", can,
	)
}

func (s *Service) postsOut(ctx context.Context, rows []*omap.Map, actorID string) ([]*omap.Map, error) {
	if len(rows) == 0 {
		return []*omap.Map{}, nil
	}
	ids := make([]float64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, jsval.ToNumber(r.Val("id")))
	}
	mediaByPost, err := s.mediaForPosts(ctx, ids)
	if err != nil {
		return nil, err
	}
	savedIDs, err := s.repo.SavedPostIDs(ctx, actorID)
	if err != nil {
		return nil, err
	}
	saved := map[string]bool{}
	for _, id := range savedIDs {
		saved[id] = true
	}
	reactRows, err := s.repo.PostReactions(ctx, ids)
	if err != nil {
		return nil, err
	}
	reactByPost := map[string][]*omap.Map{}
	for _, r := range reactRows {
		k := jsval.Str(r.Val("bai_viet_id"))
		reactByPost[k] = append(reactByPost[k], r)
	}
	commentCount, err := s.repo.CommentCounts(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*omap.Map, 0, len(rows))
	for _, r := range rows {
		id := jsval.Str(r.Val("id"))
		m := s.postBaseOut(r, actorID, saved[id], mediaByPost[id])
		sum := summarizeReactions(reactByPost[id], "bai_viet_id", id, actorID)
		m.Set("reactions", sum).Set("likes", sum.Val("total")).Set("reaction", sum.Val("mine")).Set("commentCount", float64(commentCount[id]))
		out = append(out, m)
	}
	return out, nil
}

func (s *Service) postResult(ctx context.Context, row *omap.Map, actorID string) (*omap.Map, error) {
	outs, err := s.postsOut(ctx, []*omap.Map{row}, actorID)
	if err != nil {
		return nil, err
	}
	return omap.Of("post", outs[0]), nil
}

func (s *Service) validateGroupAudience(ctx context.Context, aud audienceInput, uid string) error {
	if aud.typ != "group" {
		return nil
	}
	id := jsval.ToNumber(aud.ref)
	ok, err := s.repo.ActiveGroupForMember(ctx, id, uid)
	if err != nil {
		return err
	}
	if !ok {
		return errGroupNotFound
	}
	return nil
}

func (s *Service) validateMediaPlan(ctx context.Context, uid, kind string, mediaIDs []float64, afterID float64) ([]mediaPlan, error) {
	if len(mediaIDs) == 0 && afterID <= 0 {
		return nil, nil
	}
	if kind == "comparison" {
		if len(mediaIDs) != 1 || afterID <= 0 {
			return nil, apperr.BadRequest("Bài ảnh trước–sau cần đúng 1 ảnh trước và 1 ảnh sau")
		}
	} else if afterID > 0 {
		return nil, apperr.BadRequest("Chỉ bài ảnh trước–sau mới có ảnh sau")
	}
	all := append([]float64{}, mediaIDs...)
	if afterID > 0 {
		all = append(all, afterID)
	}
	rows, err := s.repo.MediaByIDs(ctx, all)
	if err != nil {
		return nil, err
	}
	byID := map[string]*omap.Map{}
	for _, r := range rows {
		byID[jsval.Str(r.Val("id"))] = r
	}
	check := func(id float64, needImage bool) (*omap.Map, error) {
		r := byID[strconv.FormatInt(int64(id), 10)]
		if r == nil || jsval.Str(r.Val("trang_thai")) != "ready" || !jsval.IsNullish(r.Val("xoa_luc")) {
			return nil, apperr.NotFound("Không tìm thấy tệp đính kèm")
		}
		if jsval.Str(r.Val("chu_so_huu_id")) != uid {
			return nil, apperr.NotFound("Không tìm thấy tệp đính kèm")
		}
		mk := mediaKind(jsval.Str(r.Val("loai_mime")))
		if needImage && mk != "image" {
			return nil, apperr.BadRequest("Ảnh trước–sau phải là tệp ảnh")
		}
		if kind == "video" && len(mediaIDs) > 0 && mk != "video" {
			return nil, apperr.BadRequest("Bài video cần tệp video")
		}
		return r, nil
	}
	plan := make([]mediaPlan, 0, len(all))
	if kind == "comparison" {
		if _, err := check(mediaIDs[0], true); err != nil {
			return nil, err
		}
		if _, err := check(afterID, true); err != nil {
			return nil, err
		}
		plan = append(plan, mediaPlan{mediaID: mediaIDs[0], role: "before", pos: 0},
			mediaPlan{mediaID: afterID, role: "after", pos: 1})
		return plan, nil
	}
	for i, id := range mediaIDs {
		if _, err := check(id, false); err != nil {
			return nil, err
		}
		plan = append(plan, mediaPlan{mediaID: id, role: "attachment", pos: i})
	}
	return plan, nil
}

func (s *Service) attachMedia(ctx context.Context, postID any, plan []mediaPlan, now string) error {
	if len(plan) == 0 {
		return nil
	}
	rows := make([]*omap.Map, 0, len(plan))
	for _, p := range plan {
		rows = append(rows, omap.Of("bai_viet_id", postID, "media_id", p.mediaID, "vi_tri", float64(p.pos), "vai_tro", p.role, "ngay_tao", now))
	}
	return s.repo.AttachPostMedia(ctx, rows)
}

func (s *Service) currentMedia(ctx context.Context, postID float64) ([]float64, float64, error) {
	links, err := s.repo.PostMedia(ctx, []float64{postID})
	if err != nil {
		return nil, 0, err
	}
	ids := []float64{}
	var after float64
	for _, l := range links {
		id := jsval.ToNumber(l.Val("media_id"))
		if jsval.Str(l.Val("vai_tro")) == "after" {
			after = id
		} else {
			ids = append(ids, id)
		}
	}
	return ids, after, nil
}

// CreatePost: tạo bài audience company/group hoặc nháp; ID/tác giả/công ty lấy từ server; clientRequestId idempotent.
func (s *Service) CreatePost(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	in, err := parsePostCreate(body)
	if err != nil {
		return nil, err
	}
	if in.audience.typ == "group" {
		if err := s.validateGroupAudience(ctx, in.audience, uid); err != nil {
			return nil, err
		}
	}
	plan, err := s.validateMediaPlan(ctx, uid, in.kind, in.mediaIDs, in.afterMediaID)
	if err != nil {
		return nil, err
	}
	name, err := s.authorName(ctx, a)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	row := omap.Of(
		"nguoi_tao_id", uid,
		"ten_nguoi_tao", name,
		"loai", in.kind,
		"tieu_de", in.title,
		"noi_dung", in.body,
		"nen", in.background,
		"dia_diem", in.location,
		"cam_xuc", in.feeling,
		"loai_pham_vi", nullableString(in.audience.typ),
		"pham_vi_id", in.audience.ref,
		"trang_thai", in.status,
		"ghim", false,
		"tieu_diem", false,
		"phien_ban", float64(1),
		"ngay_tao", now,
		"cap_nhat", now,
	)
	if in.status == "published" {
		row.Set("dang_luc", now)
	}
	var postID any
	err = s.tx(ctx, func(ctx context.Context) error {
		idem, err := s.repo.InsertIdempotency(ctx, omap.Of(
			"tai_khoan_id", uid, "thao_tac", opPostCreate, "ma_yeu_cau", in.requestID, "ma_bam", in.hash, "ngay_tao", now,
		))
		if err != nil {
			if database.CodeOf(err) == "23505" {
				return errIdemDup
			}
			return err
		}
		created, err := s.repo.InsertPost(ctx, row)
		if err != nil {
			return err
		}
		postID = created.Val("id")
		if err := s.attachMedia(ctx, postID, plan, now); err != nil {
			return err
		}
		return s.repo.SetIdempotencyResult(ctx, idem.Val("id"), postID)
	})
	if errors.Is(err, errIdemDup) {
		existing, err := s.repo.GetIdempotency(ctx, uid, opPostCreate, in.requestID)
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
		post, err := s.repo.GetPost(ctx, jsval.ToNumber(rid), false)
		if err != nil {
			return nil, err
		}
		if post == nil {
			return nil, apperr.E(409, "Không tìm thấy kết quả của yêu cầu trước", CodeIdem)
		}
		return s.postResult(ctx, post, uid)
	}
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, jsval.ToNumber(postID), false)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return nil, errNotFound
	}
	return s.postResult(ctx, post, uid)
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *Service) visibilityFilter(ctx context.Context, uid string) (string, error) {
	groups, err := s.repo.ActiveGroupIDs(ctx, uid)
	if err != nil {
		return "", err
	}
	if len(groups) == 0 {
		return "loai_pham_vi=eq.company", nil
	}
	return "or=(loai_pham_vi.eq.company,and(loai_pham_vi.eq.group,pham_vi_id.in." + inList(groups) + "))", nil
}

func cleanSearch(q string) (string, error) {
	q = strings.TrimSpace(q)
	if utf16Len(q) > maxSearchLen {
		return "", apperr.BadRequest("Từ khoá tìm kiếm tối đa 100 ký tự")
	}
	var b strings.Builder
	for _, r := range q {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`,()"\\`, r) {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String()), nil
}

// ListPostsQuery: bảng tin có scope (company/group/saved/following/drafts), tìm kiếm, cursor opaque.
func (s *Service) ListPostsQuery(ctx context.Context, a *actor.Actor, q FeedQuery) (*omap.Map, error) {
	tenantID, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	scope := strings.TrimSpace(q.Scope)
	if scope == "" {
		scope = "company"
	}
	limit := defaultLimit
	if q.Limit != "" {
		n, err := strconv.Atoi(q.Limit)
		if err != nil || n < 1 {
			return nil, apperr.BadRequest("limit không hợp lệ")
		}
		if n > maxLimit {
			n = maxLimit
		}
		limit = n
	}
	var filter, filterKey string
	empty := func() *omap.Map { return omap.Of("posts", []any{}, "nextCursor", nil) }
	switch scope {
	case "company":
		vis, err := s.visibilityFilter(ctx, uid)
		if err != nil {
			return nil, err
		}
		filter = "trang_thai=eq.published&xoa_luc=is.null&" + vis
		filterKey = "company"
	case "group":
		gid, err := parseIDNumber(q.GroupID)
		if err != nil || gid <= 0 {
			return nil, apperr.BadRequest("Thiếu hoặc sai groupId")
		}
		ok, err := s.repo.ActiveGroupForMember(ctx, gid, uid)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errGroupNotFound
		}
		filter = "trang_thai=eq.published&xoa_luc=is.null&loai_pham_vi=eq.group&pham_vi_id=eq." + jsval.EncodeURIComponent(strconv.FormatInt(int64(gid), 10))
		filterKey = "group:" + strconv.FormatInt(int64(gid), 10)
	case "saved":
		ids, err := s.repo.SavedPostIDs(ctx, uid)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return empty(), nil
		}
		vis, err := s.visibilityFilter(ctx, uid)
		if err != nil {
			return nil, err
		}
		filter = "trang_thai=eq.published&xoa_luc=is.null&" + vis + "&id=in." + inList(ids)
		filterKey = "saved"
	case "following":
		ids, err := s.repo.FollowingIDs(ctx, uid)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return empty(), nil
		}
		vis, err := s.visibilityFilter(ctx, uid)
		if err != nil {
			return nil, err
		}
		filter = "trang_thai=eq.published&xoa_luc=is.null&" + vis + "&nguoi_tao_id=in." + inList(ids)
		filterKey = "following"
	case "drafts":
		filter = "trang_thai=eq.draft&xoa_luc=is.null&nguoi_tao_id=eq." + jsval.EncodeURIComponent(uid)
		filterKey = "drafts"
	default:
		return nil, apperr.BadRequest("Phạm vi bảng tin không hợp lệ")
	}
	if scope != "drafts" {
		hidden, err := s.repo.HiddenPostIDs(ctx, uid)
		if err != nil {
			return nil, err
		}
		if len(hidden) > 0 {
			filter += "&id=not.in." + inList(hidden)
		}
	}
	if q.Q != "" {
		term, err := cleanSearch(q.Q)
		if err != nil {
			return nil, err
		}
		if term != "" {
			enc := jsval.EncodeURIComponent(term)
			filter += "&or=(tieu_de.ilike.*" + enc + "*,noi_dung.ilike.*" + enc + "*)"
			filterKey += "|q=" + term
		}
	}
	if q.Cursor != "" {
		c, err := decodeCursor(s.cursorSecret(), q.Cursor)
		if err != nil {
			return nil, err
		}
		if c.Tenant != tenantID || c.Filter != filterKey {
			return nil, apperr.BadRequest("Cursor không hợp lệ")
		}
		enc := jsval.EncodeURIComponent(c.CreatedAt)
		filter += "&or=(ngay_tao.lt." + enc + ",and(ngay_tao.eq." + enc + ",id.lt." + strconv.FormatInt(c.ID, 10) + "))"
	}
	rows, err := s.repo.ListPosts(ctx, filter, "ngay_tao.desc,id.desc", limit+1)
	if err != nil {
		return nil, err
	}
	var next any
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		next = encodeCursor(s.cursorSecret(), feedCursor{
			Tenant: tenantID, Filter: filterKey,
			CreatedAt: jsval.Str(last.Val("ngay_tao")), ID: int64(jsval.ToNumber(last.Val("id"))),
		})
	}
	posts, err := s.postsOut(ctx, rows, uid)
	if err != nil {
		return nil, err
	}
	list := make([]any, len(posts))
	for i, p := range posts {
		list[i] = p
	}
	return omap.Of("posts", list, "nextCursor", next), nil
}

// ListPosts: giữ chữ ký cũ cho bảng tin toàn công ty (scope company).
func (s *Service) ListPosts(ctx context.Context, a *actor.Actor, cursor, limitRaw string) (*omap.Map, error) {
	return s.ListPostsQuery(ctx, a, FeedQuery{Cursor: cursor, Limit: limitRaw, Scope: "company"})
}

// SearchPosts: tìm trong bài company + nhóm đang tham gia, vẫn lọc ACL trước khi trả.
func (s *Service) SearchPosts(ctx context.Context, a *actor.Actor, q, cursor, limitRaw string) (*omap.Map, error) {
	if strings.TrimSpace(q) == "" {
		return nil, apperr.BadRequest("Thiếu từ khoá tìm kiếm")
	}
	return s.ListPostsQuery(ctx, a, FeedQuery{Cursor: cursor, Limit: limitRaw, Scope: "company", Q: q})
}

// Highlights: bài ghim / tiêu điểm trong phạm vi người xem được; luôn kiểm ACL hiện tại.
func (s *Service) Highlights(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	vis, err := s.visibilityFilter(ctx, uid)
	if err != nil {
		return nil, err
	}
	filter := "trang_thai=eq.published&xoa_luc=is.null&" + vis + "&or=(ghim.eq.true,tieu_diem.eq.true)"
	if hidden, err := s.repo.HiddenPostIDs(ctx, uid); err != nil {
		return nil, err
	} else if len(hidden) > 0 {
		filter += "&id=not.in." + inList(hidden)
	}
	rows, err := s.repo.ListPosts(ctx, filter, "ghim.desc,tieu_diem.desc,ngay_tao.desc,id.desc", 20)
	if err != nil {
		return nil, err
	}
	posts, err := s.postsOut(ctx, rows, uid)
	if err != nil {
		return nil, err
	}
	list := make([]any, len(posts))
	for i, p := range posts {
		list[i] = p
	}
	return omap.Of("posts", list), nil
}

// GetPost: chi tiết 1 bài được xem; không thấy/không được xem -> 404.
func (s *Service) GetPost(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	row, err := s.repo.GetPost(ctx, id, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, row, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	return s.postResult(ctx, row, uid)
}

// UpdatePost: chỉ tác giả; bắt buộc version khớp; bài đã đăng không đổi audience; nháp có thể đăng.
func (s *Service) UpdatePost(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "edit")
	if err != nil {
		return nil, err
	}
	p, err := parsePostPatch(body)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outRow *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetPost(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil || jsval.Str(cur.Val("trang_thai")) == "deleted" {
			return errNotFound
		}
		curStatus := jsval.Str(cur.Val("trang_thai"))
		if jsval.Str(cur.Val("nguoi_tao_id")) != uid {
			if curStatus == "draft" {
				return errNotFound
			}
			return apperr.Forbidden("Chỉ người tạo được sửa bài viết")
		}
		curV := int(jsval.ToNumber(cur.Val("phien_ban")))
		if p.version != curV {
			return apperr.E(409, "Bài viết vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		kind := jsval.Str(cur.Val("loai"))
		if p.kind != nil {
			kind = *p.kind
		}
		title := jsval.Str(cur.Val("tieu_de"))
		if p.title != nil {
			title = *p.title
		}
		text := jsval.Str(cur.Val("noi_dung"))
		if p.body != nil {
			text = *p.body
		}
		bg := jsval.Str(cur.Val("nen"))
		if p.background != nil {
			bg = *p.background
		}
		loc := jsval.Str(cur.Val("dia_diem"))
		if p.location != nil {
			loc = *p.location
		}
		feel := jsval.Str(cur.Val("cam_xuc"))
		if p.feeling != nil {
			feel = *p.feeling
		}
		status := curStatus
		if p.status != nil {
			if curStatus == "published" && *p.status == "draft" {
				return apperr.BadRequest("Không thể chuyển bài đã đăng về nháp")
			}
			status = *p.status
		}
		aud := audienceInput{typ: jsval.Str(cur.Val("loai_pham_vi"))}
		if cur.Val("pham_vi_id") != nil {
			aud.ref = cur.Val("pham_vi_id")
		}
		audChanged := false
		if p.audience != nil {
			if curStatus == "published" {
				return apperr.BadRequest("Chưa hỗ trợ đổi phạm vi người xem của bài đã đăng")
			}
			aud = *p.audience
			audChanged = true
		}
		if aud.typ == "group" {
			if err := s.validateGroupAudience(ctx, aud, uid); err != nil {
				return err
			}
		}
		mediaIDs := p.mediaIDs
		afterID := p.afterMediaID
		mediaChanged := p.hasMedia || p.hasAfter
		if mediaChanged {
			if !p.hasMedia || !p.hasAfter {
				curIDs, curAfter, err := s.currentMedia(ctx, id)
				if err != nil {
					return err
				}
				if !p.hasMedia {
					mediaIDs = curIDs
				}
				if !p.hasAfter {
					afterID = curAfter
				}
			}
		}
		// Kiểm tra trạng thái sau khi gộp (kể cả nền màu, ảnh trước-sau, body rỗng).
		check := &postCreate{kind: kind, title: title, body: text, background: bg, location: loc, feeling: feel,
			status: status, audience: aud, mediaIDs: mediaIDs, afterMediaID: afterID}
		if mediaChanged {
			// mediaIDs/afterID ở đây là danh sách sau khi gộp; checkPostCross chỉ cần số lượng.
		} else {
			curIDs, curAfter, err := s.currentMedia(ctx, id)
			if err != nil {
				return err
			}
			check.mediaIDs, check.afterMediaID = curIDs, curAfter
		}
		if err := checkPostCross(check); err != nil {
			return err
		}
		if status == "published" && aud.typ == "" {
			return apperr.BadRequest("Thiếu phạm vi người xem")
		}
		var plan []mediaPlan
		if mediaChanged {
			plan, err = s.validateMediaPlan(ctx, uid, kind, mediaIDs, afterID)
			if err != nil {
				return err
			}
		}
		patch := omap.New()
		if p.kind != nil {
			patch.Set("loai", kind)
		}
		if p.title != nil {
			patch.Set("tieu_de", title)
		}
		if p.body != nil {
			patch.Set("noi_dung", text)
		}
		if p.background != nil {
			patch.Set("nen", bg)
		}
		if p.location != nil {
			patch.Set("dia_diem", loc)
		}
		if p.feeling != nil {
			patch.Set("cam_xuc", feel)
		}
		if p.status != nil {
			patch.Set("trang_thai", status)
			if status == "published" && curStatus == "draft" {
				patch.Set("dang_luc", now)
			}
		}
		if audChanged {
			patch.Set("loai_pham_vi", nullableString(aud.typ))
			patch.Set("pham_vi_id", aud.ref)
		}
		if curStatus == "published" {
			patch.Set("sua_luc", now)
		}
		patch.Set("phien_ban", float64(curV+1)).Set("cap_nhat", now)
		updated, err := s.repo.UpdatePost(ctx, id, curV, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Bài viết vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		if mediaChanged {
			if err := s.repo.RemovePostMedia(ctx, id); err != nil {
				return err
			}
			if err := s.attachMedia(ctx, updated.Val("id"), plan, now); err != nil {
				return err
			}
		}
		outRow = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.postResult(ctx, outRow, uid)
}

// DeletePost: xoá mềm theo D8, giữ dữ liệu; chỉ tác giả; xoá lặp idempotent -> {ok: true}.
func (s *Service) DeletePost(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "delete")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetPost(ctx, id, true)
		if err != nil {
			return err
		}
		if cur == nil {
			return errNotFound
		}
		status := jsval.Str(cur.Val("trang_thai"))
		if status != "deleted" {
			ok, err := s.visiblePost(ctx, cur, uid)
			if err != nil {
				return err
			}
			if !ok {
				return errNotFound
			}
		}
		if jsval.Str(cur.Val("nguoi_tao_id")) != uid {
			if status == "deleted" || status == "draft" {
				return errNotFound
			}
			return apperr.Forbidden("Chỉ người tạo được xoá bài viết")
		}
		if status == "deleted" {
			return nil
		}
		curV := int(jsval.ToNumber(cur.Val("phien_ban")))
		patch := omap.Of("trang_thai", "deleted", "xoa_luc", now, "nguoi_xoa", uid, "phien_ban", float64(curV+1), "cap_nhat", now)
		updated, err := s.repo.UpdatePost(ctx, id, curV, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Bài viết vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("ok", true), nil
}
