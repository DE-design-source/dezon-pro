package newsfeed

import (
	"context"
	"errors"
	"image/color"
	"net/url"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Hồi quy: chủ sở hữu/tác giả rời nhóm không còn xem media đã gắn parent và không dùng được các action tác giả.
func TestLeaveGroupOwnerMediaAndAuthorActionsDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	g, err := svc.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" regression group", "open"))
	if err != nil {
		t.Fatal(err)
	}
	gid := jsval.ToNumber(groupOf(t, g).Val("id"))
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	img := mustUpload(t, svc, e.ctxA1, e.actA1, "image", testPNG(t, color.RGBA{R: 4, G: 5, B: 6, A: 255}), "owner.png")
	mid := jsval.ToNumber(img.Val("id"))
	gpost, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("kind", "post", "body", e.tag+" SECRET GROUP BODY",
		"audience", omap.Of("type", "group", "id", jsval.Str(gid)), "mediaIds", []any{img.Val("id")},
		"clientRequestId", e.tag+"-reg-gp"))
	if err != nil {
		t.Fatal(err)
	}
	pid := jsval.ToNumber(postOf(t, gpost).Val("id"))
	qpost, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("kind", "question", "body", e.tag+" SECRET QUESTION BODY",
		"audience", omap.Of("type", "group", "id", jsval.Str(gid)), "mediaIds", []any{},
		"clientRequestId", e.tag+"-reg-qp"))
	if err != nil {
		t.Fatal(err)
	}
	qid := jsval.ToNumber(postOf(t, qpost).Val("id"))
	access, err := svc.IssueMediaAccess(e.ctxA1, e.actA1, mid)
	if err != nil {
		t.Fatal(err)
	}
	mt := strings.SplitN(jsval.Str(access.Val("url")), "mt=", 2)
	if len(mt) != 2 {
		t.Fatalf("url media: %v", access)
	}
	tok, _ := url.QueryUnescape(mt[1])
	if _, err := svc.UpdateMemberRole(e.ctxA1, e.actA1, gid, e.a2, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LeaveGroup(e.ctxA1, e.actA1, gid); err != nil {
		t.Fatal(err)
	}
	// F1: owner/uploader không còn xem media đã gắn bài group; token trước khi rời cũng bị kiểm ACL lại.
	if _, err := svc.GetMedia(e.ctxA1, e.actA1, mid); statusOf(err) != 404 {
		t.Errorf("chủ rời nhóm GetMedia phải 404: %v", err)
	}
	if _, err := svc.IssueMediaAccess(e.ctxA1, e.actA1, mid); statusOf(err) != 404 {
		t.Errorf("chủ rời nhóm IssueMediaAccess phải 404: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(e.ctxA1, e.actA1, mid, false); statusOf(err) != 404 {
		if f != nil {
			f.Close()
		}
		t.Errorf("chủ rời nhóm OpenMedia phải 404: %v", err)
	}
	tokActor, tokCtx, err := svc.ActorFromMediaToken(context.Background(), tok, mid)
	if err != nil {
		t.Fatalf("token còn phiên hợp lệ phải giải mã được: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(tokCtx, tokActor, mid, false); statusOf(err) != 404 {
		if f != nil {
			f.Close()
		}
		t.Errorf("token trước khi rời nhóm phải bị ACL từ chối 404: %v", err)
	}
	// F2: action tác giả sau khi rời nhóm bị 404, không trả nội dung và không đổi trạng thái.
	if res, err := svc.SetPostFlag(e.ctxA1, e.actA1, pid, "ghim", true); statusOf(err) != 404 {
		t.Errorf("SetPostFlag sau khi rời nhóm phải 404: %v, res=%v", err, res)
	}
	if res, err := svc.SetPostAnswer(e.ctxA1, e.actA1, qid, 0); statusOf(err) != 404 {
		t.Errorf("SetPostAnswer sau khi rời nhóm phải 404: %v, res=%v", err, res)
	}
	if _, err := svc.DeletePost(e.ctxA1, e.actA1, pid); statusOf(err) != 404 {
		t.Errorf("DeletePost sau khi rời nhóm phải 404: %v", err)
	}
	// Thành viên còn lại vẫn xem được bài/media; bài chưa bị xoá.
	if _, err := svc.GetPost(e.ctxA2, e.actA2, pid); err != nil {
		t.Errorf("thành viên hiện tại phải xem được bài: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(e.ctxA2, e.actA2, mid, false); err != nil {
		t.Errorf("thành viên hiện tại phải mở được media: %v", err)
	} else if f != nil {
		f.Close()
	}
}

// Hồi quy F4: token media phải gắn với phiên còn hiệu lực; thiếu phiên/không còn phiên bị từ chối 401.
func TestMediaTokenRequiresLiveSessionDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	media := mustUpload(t, svc, e.ctxA1, e.actA1, "image", testPNG(t, color.RGBA{R: 7, G: 8, B: 9, A: 255}), "session.png")
	mid := jsval.ToNumber(media.Val("id"))
	if _, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("kind", "post", "body", e.tag+" session post",
		"audience", omap.Of("type", "company"), "mediaIds", []any{media.Val("id")},
		"clientRequestId", e.tag+"-session-post")); err != nil {
		t.Fatal(err)
	}
	access, err := svc.IssueMediaAccess(e.ctxA2, e.actA2, mid)
	if err != nil {
		t.Fatal(err)
	}
	mt := strings.SplitN(jsval.Str(access.Val("url")), "mt=", 2)
	if len(mt) != 2 {
		t.Fatalf("url media: %v", access)
	}
	tok, _ := url.QueryUnescape(mt[1])
	// Phiên hợp lệ: token dùng được.
	a, ctx2, err := svc.ActorFromMediaToken(context.Background(), tok, mid)
	if err != nil {
		t.Fatalf("phiên hợp lệ phải giải mã token: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(ctx2, a, mid, false); err != nil {
		t.Errorf("phiên hợp lệ phải mở media: %v", err)
	} else if f != nil {
		f.Close()
	}
	// Thu hồi/đăng xuất phiên: token cũ bị từ chối ngay (401), không chờ TTL.
	svc.sessions = testMediaSessions{}
	if _, _, err := svc.ActorFromMediaToken(context.Background(), tok, mid); statusOf(err) != 401 {
		t.Errorf("token sau khi mất phiên phải 401: %v", err)
	}
	// Thiếu checker (wire lỗi) fail closed.
	svc.sessions = nil
	if _, _, err := svc.ActorFromMediaToken(context.Background(), tok, mid); statusOf(err) != 401 {
		t.Errorf("thiếu session checker phải fail closed 401: %v", err)
	}
}

type spyCommentRepo struct {
	Repository
	countCalls int
	listCalls  int
}

func (r *spyCommentRepo) CommentCounts(ctx context.Context, postIDs []float64) (map[string]int, error) {
	r.countCalls++
	return r.Repository.CommentCounts(ctx, postIDs)
}

func (r *spyCommentRepo) ListComments(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error) {
	r.listCalls++
	return r.Repository.ListComments(ctx, filter, order, limit)
}

// Hồi quy F5: đếm comment trong feed bằng aggregate theo lô, không kéo toàn bộ comment; contract commentCount/total giữ nguyên.
func TestFeedCommentCountsAggregateDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	p1, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" count p1"))
	if err != nil {
		t.Fatal(err)
	}
	p1id := jsval.ToNumber(postOf(t, p1).Val("id"))
	p2, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" count p2"))
	if err != nil {
		t.Fatal(err)
	}
	p2id := jsval.ToNumber(postOf(t, p2).Val("id"))
	var firstCommentID float64
	for i := 0; i < 3; i++ {
		c, err := svc.CreateComment(e.ctxA2, e.actA2, p1id, commentCreateBody(e.tag+" c1-"+string(rune('a'+i)), nil))
		if err != nil {
			t.Fatal(err)
		}
		firstCommentID = jsval.ToNumber(c.Val("comment").(*omap.Map).Val("id"))
	}
	if _, err := svc.DeleteComment(e.ctxA2, e.actA2, firstCommentID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateComment(e.ctxA2, e.actA2, p2id, commentCreateBody(e.tag+" c2-a", nil)); err != nil {
		t.Fatal(err)
	}
	spy := &spyCommentRepo{Repository: svc.repo}
	svc.repo = spy
	feed, err := svc.ListPosts(e.ctxA1, e.actA1, "", "10")
	if err != nil {
		t.Fatal(err)
	}
	if spy.countCalls != 1 || spy.listCalls != 0 {
		t.Errorf("feed phải gọi CommentCounts 1 lần và không gọi ListComments: count=%d list=%d", spy.countCalls, spy.listCalls)
	}
	counts := map[string]float64{}
	for _, x := range feed.Val("posts").([]any) {
		pm := x.(*omap.Map)
		counts[jsval.Str(pm.Val("id"))] = jsval.ToNumber(pm.Val("commentCount"))
	}
	if counts[jsval.Str(p1id)] != 2 || counts[jsval.Str(p2id)] != 1 {
		t.Errorf("commentCount theo bài sai: %v (p1=%v p2=%v)", counts, p1id, p2id)
	}
	// API ListComments vẫn trả total active đúng.
	lc, err := svc.ListComments(e.ctxA1, e.actA1, p1id, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if jsval.ToNumber(lc.Val("total")) != 2 {
		t.Errorf("ListComments total phải 2: %v", lc.Val("total"))
	}
	// Tenant fail-closed ở repository: thiếu ngữ cảnh công ty phải lỗi; công ty khác không đếm được comment công ty A.
	svc.repo = spy.Repository
	if _, err := svc.repo.CommentCounts(context.Background(), []float64{p1id}); err == nil {
		t.Error("CommentCounts thiếu tenant phải fail closed")
	}
	other, err := svc.repo.CommentCounts(e.ctxB1, []float64{p1id})
	if err != nil || other[jsval.Str(p1id)] != 0 {
		t.Errorf("CommentCounts công ty khác không được đếm comment công ty A: %v %v", other, err)
	}
	// Transaction visibility: row chèn chưa commit trong cùng DB.Tx phải được đếm; rollback thì không còn.
	rollback := errors.New("rollback comment count")
	err = e.db.Tx(e.ctxA1, func(txctx context.Context) error {
		now := svc.nowISO()
		row := omap.Of("bai_viet_id", p2id, "nguoi_tao_id", e.a1, "ten_nguoi_tao", "ZZ A1",
			"noi_dung", "tx comment", "trang_thai", "active", "phien_ban", float64(1), "ngay_tao", now, "cap_nhat", now)
		if _, err := svc.repo.InsertComment(txctx, row); err != nil {
			return err
		}
		inTx, err := svc.repo.CommentCounts(txctx, []float64{p2id})
		if err != nil {
			return err
		}
		if inTx[jsval.Str(p2id)] != 2 {
			t.Errorf("CommentCounts trong tx phải thấy comment chưa commit: %v", inTx)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("tx phải rollback đúng lỗi: %v", err)
	}
	after, err := svc.repo.CommentCounts(e.ctxA1, []float64{p2id})
	if err != nil || after[jsval.Str(p2id)] != 1 {
		t.Errorf("sau rollback CommentCounts phải trở lại 1: %v %v", after, err)
	}
}

// Hồi quy F6: thông báo từ chối chỉ hiện với đúng người đã gửi yêu cầu bị từ chối.
func TestRejectedJoinNotificationOnlyRequesterDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	g, err := svc.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" reject notif", "approval"))
	if err != nil {
		t.Fatal(err)
	}
	gid := jsval.ToNumber(groupOf(t, g).Val("id"))
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	reqs, err := svc.ListJoinRequests(e.ctxA1, e.actA1, gid, "pending")
	if err != nil {
		t.Fatal(err)
	}
	reqID := jsval.ToNumber(reqs.Val("requests").([]any)[0].(*omap.Map).Val("id"))
	if _, err := svc.ResolveJoinRequest(e.ctxA1, e.actA1, gid, reqID, "rejected"); err != nil {
		t.Fatal(err)
	}
	probe := omap.Of("kind", "nf_group_request_rejected", "ref_id", groupRef(gid), "cong_ty_id", e.coA)
	if ok, err := svc.NotificationVisible(e.ctxA2, e.actA2, probe); err != nil || !ok {
		t.Errorf("người gửi bị từ chối phải thấy thông báo: ok=%v err=%v", ok, err)
	}
	if ok, err := svc.NotificationVisible(e.ctxA1, e.actA1, probe); err != nil || ok {
		t.Errorf("người khác (owner không có yêu cầu bị từ chối) không được thấy: ok=%v err=%v", ok, err)
	}
}
