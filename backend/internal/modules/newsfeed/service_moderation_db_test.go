package newsfeed

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestHideReportPinHighlightsSearchDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	ctx := context.Background()
	res, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" bài ẩn báo cáo"))
	if err != nil {
		t.Fatal(err)
	}
	postID := jsval.ToNumber(postOf(t, res).Val("id"))
	// ghim + tiêu điểm -> highlights thấy với A2
	if _, err := svc.SetPostFlag(e.ctxA1, e.actA1, postID, "ghim", true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetPostFlag(e.ctxA1, e.actA1, postID, "tieu_diem", true); err != nil {
		t.Fatal(err)
	}
	hl, err := svc.Highlights(e.ctxA2, e.actA2)
	if err != nil || len(hl.Val("posts").([]any)) != 1 {
		t.Fatalf("highlights A2: %v %v", hl, err)
	}
	// A2 ẩn bài -> list/highlights/search của A2 không thấy; A1 vẫn thấy; detail vẫn xem được
	if _, err := svc.SetPostHide(e.ctxA2, e.actA2, postID, true); err != nil {
		t.Fatal(err)
	}
	lb, err := svc.ListPosts(e.ctxA2, e.actA2, "", "")
	if err != nil || len(lb.Val("posts").([]any)) != 0 {
		t.Errorf("A2 ẩn bài phải không thấy trong list: %v %v", lb, err)
	}
	hl2, err := svc.Highlights(e.ctxA2, e.actA2)
	if err != nil || len(hl2.Val("posts").([]any)) != 0 {
		t.Errorf("A2 ẩn bài phải không thấy trong highlights: %v %v", hl2, err)
	}
	sr, err := svc.SearchPosts(e.ctxA2, e.actA2, e.tag, "", "")
	if err != nil || len(sr.Val("posts").([]any)) != 0 {
		t.Errorf("A2 ẩn bài phải không thấy trong search: %v %v", sr, err)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, postID); err != nil {
		t.Errorf("chi tiết bài ẩn cá nhân vẫn xem được: %v", err)
	}
	la, err := svc.ListPosts(e.ctxA1, e.actA1, "", "")
	if err != nil || len(la.Val("posts").([]any)) != 1 {
		t.Errorf("A1 vẫn thấy bài của mình: %v %v", la, err)
	}
	if _, err := svc.SetPostHide(e.ctxA2, e.actA2, postID, false); err != nil {
		t.Fatal(err)
	}
	lb2, err := svc.ListPosts(e.ctxA2, e.actA2, "", "")
	if err != nil || len(lb2.Val("posts").([]any)) != 1 {
		t.Errorf("bỏ ẩn phải thấy lại: %v %v", lb2, err)
	}
	// báo cáo trùng cùng người + bài -> 1 dòng report, không tự ẩn/xoá
	rep1, err := svc.ReportPost(e.ctxA2, e.actA2, postID, omap.Of("reason", "Nội dung không phù hợp"))
	if err != nil || rep1.Val("report").(*omap.Map).Val("status") != "open" {
		t.Fatalf("báo cáo 1: %v %v", rep1, err)
	}
	rep2, err := svc.ReportPost(e.ctxA2, e.actA2, postID, omap.Of("reason", "Nội dung không phù hợp"))
	if err != nil {
		t.Fatal(err)
	}
	if rep1.Val("report").(*omap.Map).Val("id") != rep2.Val("report").(*omap.Map).Val("id") {
		t.Errorf("báo cáo mở trùng phải trả cùng id: %v / %v", rep1, rep2)
	}
	var n int
	if err := e.pool.QueryRow(ctx, `select count(*) from social_reports where post_id=$1 and reporter_id=$2::uuid and status='open'`, int64(postID), e.a2).Scan(&n); err != nil || n != 1 {
		t.Errorf("phải 1 báo cáo mở: %d %v", n, err)
	}
	// báo cáo không tự xoá/ẩn bài
	if _, err := svc.GetPost(e.ctxA1, e.actA1, postID); err != nil {
		t.Errorf("báo cáo không được ẩn/xoá bài: %v", err)
	}
	// báo cáo bình luận
	cres, err := svc.CreateComment(e.ctxA1, e.actA1, postID, commentCreateBody(e.tag+" comment report", nil))
	if err != nil {
		t.Fatal(err)
	}
	cid := jsval.ToNumber(cres.Val("comment").(*omap.Map).Val("id"))
	cr, err := svc.ReportComment(e.ctxA2, e.actA2, cid, omap.Of("reason", "Spam"))
	if err != nil || cr.Val("report") == nil {
		t.Errorf("báo cáo bình luận: %v %v", cr, err)
	}
}
