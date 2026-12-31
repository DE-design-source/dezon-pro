package newsfeed

import (
	"context"
	"strconv"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	postCols = "id,cong_ty_id,nguoi_tao_id,ten_nguoi_tao,loai,tieu_de,noi_dung,nen,dia_diem,cam_xuc,loai_pham_vi,pham_vi_id," +
		"trang_thai,ghim,tieu_diem,binh_luan_tra_loi_id,phien_ban,dang_luc,sua_luc,ngay_tao,cap_nhat,xoa_luc,nguoi_xoa"
	idemCols  = "id,cong_ty_id,tai_khoan_id,thao_tac,ma_yeu_cau,ma_bam,ket_qua_id,ngay_tao,het_han"
	mediaCols = "id,cong_ty_id,chu_so_huu_id,khoa_luu_tru,loai_mime,kich_thuoc_byte,rong,cao,thoi_luong_ms,ma_bam_sha256," +
		"ten_tep,trang_thai,ngay_tao,cap_nhat,san_sang_luc,xoa_luc"
	commentCols = "id,cong_ty_id,bai_viet_id,binh_luan_cha_id,nguoi_tao_id,ten_nguoi_tao,noi_dung,trang_thai,phien_ban," +
		"ngay_tao,cap_nhat,xoa_luc,nguoi_xoa"
)

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func firstRow(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func inList(vals []string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`
	}
	return jsval.EncodeURIComponent("(" + strings.Join(parts, ",") + ")")
}

func numList(vals []float64) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.FormatInt(int64(v), 10)
	}
	return "(" + strings.Join(parts, ",") + ")"
}

func (r *pgRepo) GetPost(ctx context.Context, id float64, lock bool) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, tblPost, database.SelectOpt{Select: postCols, Filter: database.Eq("id", id),
		Limit: 1, Lock: lock}))
}

func (r *pgRepo) ListPosts(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error) {
	if order == "" {
		order = "ngay_tao.desc,id.desc"
	}
	return r.db.Select(ctx, tblPost, database.SelectOpt{Select: postCols, Filter: filter, Order: order, Limit: limit})
}

func (r *pgRepo) InsertPost(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblPost, row))
}

func (r *pgRepo) UpdatePost(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error) {
	filter := database.Eq("id", id) + "&" + database.Eq("phien_ban", float64(version))
	return firstRow(r.db.Update(ctx, tblPost, filter, patch))
}

func (r *pgRepo) GetIdempotency(ctx context.Context, actorID, operation, requestID string) (*omap.Map, error) {
	filter := database.Eq("tai_khoan_id", actorID) + "&" + database.Eq("thao_tac", operation) + "&" + database.Eq("ma_yeu_cau", requestID)
	return firstRow(r.db.Select(ctx, tblIdempot, database.SelectOpt{Select: idemCols, Filter: filter, Limit: 1}))
}

func (r *pgRepo) InsertIdempotency(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblIdempot, row))
}

func (r *pgRepo) SetIdempotencyResult(ctx context.Context, id, resultID any) error {
	_, err := r.db.Update(ctx, tblIdempot, database.Eq("id", jsval.Str(id)), omap.Of("ket_qua_id", resultID))
	return err
}

func (r *pgRepo) ActiveGroupForMember(ctx context.Context, groupID float64, userID string) (bool, error) {
	if groupID <= 0 || userID == "" {
		return false, nil
	}
	groups, err := r.db.Select(ctx, tblGroup, database.SelectOpt{Select: "id", Limit: 1,
		Filter: database.Eq("id", groupID) + "&trang_thai=eq.active&xoa_luc=is.null"})
	if err != nil || len(groups) == 0 {
		return false, err
	}
	members, err := r.db.Select(ctx, tblMember, database.SelectOpt{Select: "id", Limit: 1,
		Filter: database.Eq("nhom_id", groupID) + "&" + database.Eq("tai_khoan_id", userID) + "&trang_thai=eq.active"})
	if err != nil {
		return false, err
	}
	return len(members) > 0, nil
}

func (r *pgRepo) ActiveGroupIDs(ctx context.Context, userID string) ([]string, error) {
	if userID == "" {
		return []string{}, nil
	}
	members, err := r.db.Select(ctx, tblMember, database.SelectOpt{Select: "nhom_id",
		Filter: database.Eq("tai_khoan_id", userID) + "&trang_thai=eq.active", Order: "id.asc"})
	if err != nil || len(members) == 0 {
		return []string{}, err
	}
	ids := make([]string, 0, len(members))
	seen := map[string]bool{}
	for _, m := range members {
		id := jsval.Str(m.Val("nhom_id"))
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	groups, err := r.db.Select(ctx, tblGroup, database.SelectOpt{Select: "id",
		Filter: "trang_thai=eq.active&xoa_luc=is.null&id=in." + inList(ids)})
	if err != nil {
		return nil, err
	}
	active := map[string]bool{}
	for _, g := range groups {
		active[jsval.Str(g.Val("id"))] = true
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if active[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *pgRepo) InsertMedia(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblMedia, row))
}

func (r *pgRepo) GetMedia(ctx context.Context, id float64) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, tblMedia, database.SelectOpt{Select: mediaCols, Filter: database.Eq("id", id), Limit: 1}))
}

func (r *pgRepo) MediaByIDs(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	if len(ids) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblMedia, database.SelectOpt{Select: mediaCols, Filter: "id=in." + numList(ids), Order: "id.asc"})
}

func (r *pgRepo) PostMedia(ctx context.Context, postIDs []float64) ([]*omap.Map, error) {
	if len(postIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblPostMedia, database.SelectOpt{Select: "bai_viet_id,media_id,vi_tri,vai_tro",
		Filter: "bai_viet_id=in." + numList(postIDs), Order: "bai_viet_id.asc,vi_tri.asc,id.asc"})
}

func (r *pgRepo) MediaPostIDs(ctx context.Context, mediaID float64) ([]float64, error) {
	rows, err := r.db.Select(ctx, tblPostMedia, database.SelectOpt{Select: "bai_viet_id", Filter: database.Eq("media_id", mediaID)})
	if err != nil {
		return nil, err
	}
	out := make([]float64, 0, len(rows))
	for _, row := range rows {
		if id := jsval.ToNumber(row.Val("bai_viet_id")); id > 0 {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *pgRepo) MediaCommentIDs(ctx context.Context, mediaID float64) ([]float64, error) {
	rows, err := r.db.Select(ctx, tblCommentMedia, database.SelectOpt{Select: "binh_luan_id", Filter: database.Eq("media_id", mediaID)})
	if err != nil {
		return nil, err
	}
	out := make([]float64, 0, len(rows))
	for _, row := range rows {
		if id := jsval.ToNumber(row.Val("binh_luan_id")); id > 0 {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *pgRepo) AttachPostMedia(ctx context.Context, rows []*omap.Map) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := r.db.Insert(ctx, tblPostMedia, rows)
	return err
}

func (r *pgRepo) RemovePostMedia(ctx context.Context, postID float64) error {
	_, err := r.db.Remove(ctx, tblPostMedia, database.Eq("bai_viet_id", postID))
	return err
}

func (r *pgRepo) InsertSave(ctx context.Context, postID float64, userID, now string) error {
	_, err := r.db.InsertOne(ctx, tblSave, omap.Of("bai_viet_id", postID, "tai_khoan_id", userID, "ngay_tao", now))
	if database.CodeOf(err) == "23505" {
		return nil
	}
	return err
}

func (r *pgRepo) RemoveSave(ctx context.Context, postID float64, userID string) error {
	_, err := r.db.Remove(ctx, tblSave, database.Eq("bai_viet_id", postID)+"&"+database.Eq("tai_khoan_id", userID))
	return err
}

func (r *pgRepo) SavedPostIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Select(ctx, tblSave, database.SelectOpt{Select: "bai_viet_id",
		Filter: database.Eq("tai_khoan_id", userID), Order: "id.asc"})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if id := jsval.Str(row.Val("bai_viet_id")); id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *pgRepo) InsertFollow(ctx context.Context, followerID, followingID, now string) error {
	_, err := r.db.InsertOne(ctx, tblFollow, omap.Of("nguoi_theo_doi_id", followerID, "nguoi_duoc_theo_doi_id", followingID, "ngay_tao", now))
	if database.CodeOf(err) == "23505" {
		return nil
	}
	return err
}

func (r *pgRepo) RemoveFollow(ctx context.Context, followerID, followingID string) error {
	_, err := r.db.Remove(ctx, tblFollow, database.Eq("nguoi_theo_doi_id", followerID)+"&"+database.Eq("nguoi_duoc_theo_doi_id", followingID))
	return err
}

func (r *pgRepo) FollowingIDs(ctx context.Context, followerID string) ([]string, error) {
	rows, err := r.db.Select(ctx, tblFollow, database.SelectOpt{Select: "nguoi_duoc_theo_doi_id",
		Filter: database.Eq("nguoi_theo_doi_id", followerID), Order: "id.asc"})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if id := jsval.Str(row.Val("nguoi_duoc_theo_doi_id")); id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *pgRepo) GetComment(ctx context.Context, id float64, lock bool) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, tblComment, database.SelectOpt{Select: commentCols, Filter: database.Eq("id", id), Limit: 1, Lock: lock}))
}

func (r *pgRepo) ListComments(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error) {
	if order == "" {
		order = "ngay_tao.asc,id.asc"
	}
	return r.db.Select(ctx, tblComment, database.SelectOpt{Select: commentCols, Filter: filter, Order: order, Limit: limit})
}

func (r *pgRepo) CommentCount(ctx context.Context, postID float64) (int, error) {
	counts, err := r.CommentCounts(ctx, []float64{postID})
	if err != nil {
		return 0, err
	}
	return counts[strconv.FormatInt(int64(postID), 10)], nil
}

// CommentCounts: đếm comment active theo nhiều bài bằng aggregate của tầng database (tenant fail-closed, dùng đúng tx context).
func (r *pgRepo) CommentCounts(ctx context.Context, postIDs []float64) (map[string]int, error) {
	if len(postIDs) == 0 {
		return map[string]int{}, nil
	}
	return r.db.CountBy(ctx, tblComment, "bai_viet_id", "bai_viet_id=in."+numList(postIDs)+"&trang_thai=eq.active")
}

func (r *pgRepo) InsertComment(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblComment, row))
}

func (r *pgRepo) UpdateComment(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error) {
	filter := database.Eq("id", id) + "&" + database.Eq("phien_ban", float64(version))
	return firstRow(r.db.Update(ctx, tblComment, filter, patch))
}

func (r *pgRepo) CommentMedia(ctx context.Context, commentIDs []float64) ([]*omap.Map, error) {
	if len(commentIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblCommentMedia, database.SelectOpt{Select: "binh_luan_id,media_id,vi_tri",
		Filter: "binh_luan_id=in." + numList(commentIDs), Order: "binh_luan_id.asc,vi_tri.asc,id.asc"})
}

func (r *pgRepo) AttachCommentMedia(ctx context.Context, rows []*omap.Map) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := r.db.Insert(ctx, tblCommentMedia, rows)
	return err
}

func (r *pgRepo) RemoveCommentMedia(ctx context.Context, commentID float64) error {
	_, err := r.db.Remove(ctx, tblCommentMedia, database.Eq("binh_luan_id", commentID))
	return err
}

func (r *pgRepo) PostReactions(ctx context.Context, postIDs []float64) ([]*omap.Map, error) {
	if len(postIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblReactPost, database.SelectOpt{Select: "bai_viet_id,tai_khoan_id,loai",
		Filter: "bai_viet_id=in." + numList(postIDs)})
}

func (r *pgRepo) CommentReactions(ctx context.Context, commentIDs []float64) ([]*omap.Map, error) {
	if len(commentIDs) == 0 {
		return []*omap.Map{}, nil
	}
	return r.db.Select(ctx, tblReactComment, database.SelectOpt{Select: "binh_luan_id,tai_khoan_id,loai",
		Filter: "binh_luan_id=in." + numList(commentIDs)})
}

func (r *pgRepo) SetPostReaction(ctx context.Context, postID float64, userID, kind, now string) error {
	_, err := r.db.InsertOne(ctx, tblReactPost, omap.Of("bai_viet_id", postID, "tai_khoan_id", userID, "loai", kind, "ngay_tao", now, "cap_nhat", now))
	if database.CodeOf(err) == "23505" {
		_, err = r.db.Update(ctx, tblReactPost, database.Eq("bai_viet_id", postID)+"&"+database.Eq("tai_khoan_id", userID),
			omap.Of("loai", kind, "cap_nhat", now))
	}
	return err
}

func (r *pgRepo) RemovePostReaction(ctx context.Context, postID float64, userID string) error {
	_, err := r.db.Remove(ctx, tblReactPost, database.Eq("bai_viet_id", postID)+"&"+database.Eq("tai_khoan_id", userID))
	return err
}

func (r *pgRepo) SetCommentReaction(ctx context.Context, commentID float64, userID, kind, now string) error {
	_, err := r.db.InsertOne(ctx, tblReactComment, omap.Of("binh_luan_id", commentID, "tai_khoan_id", userID, "loai", kind, "ngay_tao", now, "cap_nhat", now))
	if database.CodeOf(err) == "23505" {
		_, err = r.db.Update(ctx, tblReactComment, database.Eq("binh_luan_id", commentID)+"&"+database.Eq("tai_khoan_id", userID),
			omap.Of("loai", kind, "cap_nhat", now))
	}
	return err
}

func (r *pgRepo) RemoveCommentReaction(ctx context.Context, commentID float64, userID string) error {
	_, err := r.db.Remove(ctx, tblReactComment, database.Eq("binh_luan_id", commentID)+"&"+database.Eq("tai_khoan_id", userID))
	return err
}

const (
	groupCols   = "id,cong_ty_id,ten,mo_ta,che_do_vao,trang_thai,hoi_thoai_chat_id,nguoi_tao,ten_nguoi_tao,phien_ban,ngay_tao,cap_nhat,xoa_luc"
	memberCols  = "id,nhom_id,tai_khoan_id,vai_tro,trang_thai,phien_ban,tham_gia_luc,roi_luc,ngay_tao,cap_nhat"
	requestCols = "id,nhom_id,nguoi_xin_id,trang_thai,nguoi_duyet_id,duyet_luc,ngay_tao,cap_nhat"
)

func (r *pgRepo) GetGroup(ctx context.Context, id float64, lock bool) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, tblGroup, database.SelectOpt{Select: groupCols, Filter: database.Eq("id", id), Limit: 1, Lock: lock}))
}

func (r *pgRepo) ListGroups(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error) {
	if order == "" {
		order = "ngay_tao.asc,id.asc"
	}
	return r.db.Select(ctx, tblGroup, database.SelectOpt{Select: groupCols, Filter: filter, Order: order, Limit: limit})
}

func (r *pgRepo) InsertGroup(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblGroup, row))
}

func (r *pgRepo) UpdateGroup(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error) {
	filter := database.Eq("id", id) + "&" + database.Eq("phien_ban", float64(version))
	return firstRow(r.db.Update(ctx, tblGroup, filter, patch))
}

func (r *pgRepo) GetMembership(ctx context.Context, groupID float64, userID string, lock bool) (*omap.Map, error) {
	filter := database.Eq("nhom_id", groupID) + "&" + database.Eq("tai_khoan_id", userID)
	return firstRow(r.db.Select(ctx, tblMember, database.SelectOpt{Select: memberCols, Filter: filter, Limit: 1, Lock: lock}))
}

func (r *pgRepo) ListMemberships(ctx context.Context, groupID float64, order string) ([]*omap.Map, error) {
	if order == "" {
		order = "id.asc"
	}
	return r.db.Select(ctx, tblMember, database.SelectOpt{Select: memberCols, Filter: database.Eq("nhom_id", groupID), Order: order})
}

func (r *pgRepo) InsertMembership(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblMember, row))
}

func (r *pgRepo) UpdateMembership(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error) {
	filter := database.Eq("id", id) + "&" + database.Eq("phien_ban", float64(version))
	return firstRow(r.db.Update(ctx, tblMember, filter, patch))
}

func (r *pgRepo) GetJoinRequest(ctx context.Context, id float64, lock bool) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, tblJoinRequest, database.SelectOpt{Select: requestCols, Filter: database.Eq("id", id), Limit: 1, Lock: lock}))
}

func (r *pgRepo) FindPendingRequest(ctx context.Context, groupID float64, requesterID string, lock bool) (*omap.Map, error) {
	filter := database.Eq("nhom_id", groupID) + "&" + database.Eq("nguoi_xin_id", requesterID) + "&trang_thai=eq.pending"
	return firstRow(r.db.Select(ctx, tblJoinRequest, database.SelectOpt{Select: requestCols, Filter: filter, Limit: 1, Lock: lock}))
}

func (r *pgRepo) HasRejectedJoinRequest(ctx context.Context, groupID float64, requesterID string) (bool, error) {
	rows, err := r.db.Select(ctx, tblJoinRequest, database.SelectOpt{Select: "id",
		Filter: database.Eq("nhom_id", groupID) + "&" + database.Eq("nguoi_xin_id", requesterID) + "&trang_thai=eq.rejected",
		Limit:  1})
	return len(rows) > 0, err
}

func (r *pgRepo) ListJoinRequests(ctx context.Context, groupID float64, filter, order string, limit int) ([]*omap.Map, error) {
	if filter == "" {
		filter = database.Eq("nhom_id", groupID)
	} else {
		filter = database.Eq("nhom_id", groupID) + "&" + filter
	}
	if order == "" {
		order = "ngay_tao.asc,id.asc"
	}
	return r.db.Select(ctx, tblJoinRequest, database.SelectOpt{Select: requestCols, Filter: filter, Order: order, Limit: limit})
}

func (r *pgRepo) InsertJoinRequest(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, tblJoinRequest, row))
}

func (r *pgRepo) UpdateJoinRequest(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.Update(ctx, tblJoinRequest, database.Eq("id", id), patch))
}

func (r *pgRepo) MembershipsOfUser(ctx context.Context, userID string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblMember, database.SelectOpt{Select: memberCols, Filter: database.Eq("tai_khoan_id", userID), Order: "id.asc"})
}

func (r *pgRepo) PendingRequestsOfUser(ctx context.Context, userID string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblJoinRequest, database.SelectOpt{Select: requestCols,
		Filter: database.Eq("nguoi_xin_id", userID) + "&trang_thai=eq.pending", Order: "id.asc"})
}

const outboxCols = "id,cong_ty_id,loai_su_kien,khoa_chong_trung,du_lieu,trang_thai,so_lan,chay_luc,ngay_tao,xu_ly_luc,loi_cuoi"

func (r *pgRepo) InsertOutbox(ctx context.Context, row *omap.Map) error {
	_, err := r.db.InsertOne(ctx, "nf_outbox", row)
	if database.CodeOf(err) == "23505" {
		return nil
	}
	return err
}

func (r *pgRepo) PendingOutbox(ctx context.Context, limit int, now string, allTenants bool) ([]*omap.Map, error) {
	return r.db.Select(ctx, "nf_outbox", database.SelectOpt{Select: outboxCols,
		Filter: "trang_thai=eq.pending&chay_luc=lte." + jsval.EncodeURIComponent(now),
		Order:  "id.asc", Limit: limit, NoScope: allTenants}) // worker outbox quét mọi công ty khi allTenants; mỗi dòng mang company_id riêng
}

func (r *pgRepo) UpdateOutbox(ctx context.Context, id float64, patch *omap.Map, allTenants bool) error {
	_, err := r.db.Update(ctx, "nf_outbox", database.Eq("id", id), patch, database.Opt{NoScope: allTenants})
	return err
}

func (r *pgRepo) InsertHide(ctx context.Context, postID float64, userID, now string) error {
	_, err := r.db.InsertOne(ctx, "nf_an_bai", omap.Of("bai_viet_id", postID, "tai_khoan_id", userID, "ngay_tao", now))
	if database.CodeOf(err) == "23505" {
		return nil
	}
	return err
}

func (r *pgRepo) RemoveHide(ctx context.Context, postID float64, userID string) error {
	_, err := r.db.Remove(ctx, "nf_an_bai", database.Eq("bai_viet_id", postID)+"&"+database.Eq("tai_khoan_id", userID))
	return err
}

func (r *pgRepo) HiddenPostIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Select(ctx, "nf_an_bai", database.SelectOpt{Select: "bai_viet_id",
		Filter: database.Eq("tai_khoan_id", userID), Order: "id.asc"})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if id := jsval.Str(row.Val("bai_viet_id")); id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

const reportCols = "id,cong_ty_id,nguoi_bao_cao_id,bai_viet_id,binh_luan_id,ly_do,chi_tiet,trang_thai,nguoi_xu_ly_id,xu_ly_luc,ghi_chu_xu_ly,ngay_tao,cap_nhat"

func (r *pgRepo) FindOpenPostReport(ctx context.Context, postID float64, reporterID string) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, "nf_bao_cao", database.SelectOpt{Select: reportCols,
		Filter: database.Eq("bai_viet_id", postID) + "&" + database.Eq("nguoi_bao_cao_id", reporterID) + "&trang_thai=in.(open,reviewing)",
		Order:  "id.asc", Limit: 1}))
}

func (r *pgRepo) FindOpenCommentReport(ctx context.Context, commentID float64, reporterID string) (*omap.Map, error) {
	return firstRow(r.db.Select(ctx, "nf_bao_cao", database.SelectOpt{Select: reportCols,
		Filter: database.Eq("binh_luan_id", commentID) + "&" + database.Eq("nguoi_bao_cao_id", reporterID) + "&trang_thai=in.(open,reviewing)",
		Order:  "id.asc", Limit: 1}))
}

func (r *pgRepo) InsertReport(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return firstRow(r.db.InsertOne(ctx, "nf_bao_cao", row))
}
