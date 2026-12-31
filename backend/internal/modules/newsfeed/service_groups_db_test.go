package newsfeed

import (
	"context"
	"image/color"
	"sync"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func groupCreateBody(marker, policy string) *omap.Map {
	return omap.Of("name", marker, "description", "Mô tả "+marker, "joinPolicy", policy,
		"clientRequestId", marker+"-req")
}

func groupOf(t *testing.T, res *omap.Map) *omap.Map {
	t.Helper()
	g, ok := res.Val("group").(*omap.Map)
	if !ok || g == nil || jsval.Str(g.Val("id")) == "" {
		t.Fatalf("thiếu group: %v", res)
	}
	return g
}

func TestDraftGroupRevokedBeforePublishDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	g, err := svc.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" nhóm nháp", "open"))
	if err != nil {
		t.Fatal(err)
	}
	gid := jsval.ToNumber(groupOf(t, g).Val("id"))
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	d, err := svc.CreatePost(e.ctxA2, e.actA2, omap.Of("status", "draft", "body", "nháp nhóm",
		"audience", omap.Of("type", "group", "id", jsval.Str(gid)), "clientRequestId", e.tag+"-group-draft"))
	if err != nil {
		t.Fatal(err)
	}
	id := jsval.ToNumber(postOf(t, d).Val("id"))
	if _, err := svc.LeaveGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdatePost(e.ctxA2, e.actA2, id, omap.Of("version", 1.0, "status", "published")); statusOf(err) != 404 {
		t.Fatalf("không được đăng nháp nhóm khi đã rời nhóm: %v", err)
	}
}

func TestGroupsCreateJoinLeaveOwnerAndACLDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	marker := e.tag + " nhóm mở"
	// thiếu quyền create -> 403
	noCreate := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "x", NewsfeedTenants: []string{e.coA}},
		Access: fakeAccess{e.a2: {"view"}}, Users: testUserReader{e.a2: omap.Of("id", e.a2, "username", "a2", "ho_ten", "A2", "role", "staff", "active", true, "cong_ty_id", e.coA)}})
	if _, err := noCreate.CreateGroup(e.ctxA2, e.actA2, groupCreateBody(e.tag+" không quyền", "open")); statusOf(err) != 403 {
		t.Errorf("thiếu quyền tạo nhóm phải 403: %v", err)
	}
	// tạo đồng thời cùng clientRequestId -> 1 nhóm, cùng kết quả
	body := groupCreateBody(marker, "open")
	body.Set("ownerId", e.a2).Set("companyId", e.coB)
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]*omap.Map, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = svc.CreateGroup(e.ctxA1, e.actA1, body)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if errs[i] != nil {
			t.Fatalf("tạo nhóm song song %d: %v", i, errs[i])
		}
	}
	gid0 := jsval.Str(groupOf(t, results[0]).Val("id"))
	gid1 := jsval.Str(groupOf(t, results[1]).Val("id"))
	if gid0 != gid1 {
		t.Fatalf("cùng clientRequestId phải cùng nhóm: %s vs %s", gid0, gid1)
	}
	g := groupOf(t, results[0])
	if g.Val("role") != "owner" || g.Val("membership") != "active" || g.Val("canManage") != true {
		t.Errorf("người tạo phải là owner active: %v", g)
	}
	gid := jsval.ToNumber(g.Val("id"))
	var n int
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_groups where company_id=$1::uuid and name=$2`, e.coA, marker).Scan(&n); err != nil || n != 1 {
		t.Errorf("phải đúng 1 nhóm, có %d (%v)", n, err)
	}
	var co, owner string
	if err := e.pool.QueryRow(context.Background(), `select g.company_id::text, m.user_id::text from social_groups g join social_group_members m on m.group_id=g.id
		where g.id=$1 and m.role='owner' and m.status='active'`, gid).Scan(&co, &owner); err != nil || co != e.coA || owner != e.a1 {
		t.Errorf("nhóm/owner DB: %s %s %v", co, owner, err)
	}
	// cùng key khác payload -> 409
	diff := groupCreateBody(marker+" khác", "open")
	diff.Set("clientRequestId", marker+"-req")
	if _, err := svc.CreateGroup(e.ctxA1, e.actA1, diff); statusOf(err) != 409 || codeOf(err) != CodeIdem {
		t.Errorf("cùng key khác payload phải 409: %v %s", err, codeOf(err))
	}
	// rollback: actor uuid không tồn tại -> không để lại nhóm/idempotency
	badUID := "00000000-0000-4000-8000-00000000dead"
	badAct := &actor.Actor{UID: badUID, U: "bad", R: "staff", CT: e.coA}
	badCtx := tenant.With(context.Background(), tenant.Ctx{UID: badUID, Role: "staff", CongTyID: e.coA})
	badSvc := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "x", NewsfeedTenants: []string{e.coA}}, Access: fakeAccess{badUID: {"view", "create"}}})
	if _, err := badSvc.CreateGroup(badCtx, badAct, groupCreateBody(e.tag+" rollback", "open")); err == nil {
		t.Fatal("actor không tồn tại phải lỗi")
	}
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_groups where name=$1`, e.tag+" rollback").Scan(&n); err != nil || n != 0 {
		t.Errorf("rollback phải không còn nhóm: %d %v", n, err)
	}
	// A2 tham gia open -> active; lặp idempotent; rời -> left; bài nhóm ẩn; tham gia lại -> active
	j, err := svc.JoinGroup(e.ctxA2, e.actA2, gid)
	if err != nil || groupOf(t, j).Val("membership") != "active" || groupOf(t, j).Val("role") != "member" {
		t.Fatalf("join open: %v %v", j, err)
	}
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Errorf("join lặp phải idempotent: %v", err)
	}
	// tạo bài nhóm + comment + media
	img := mustUpload(t, svc, e.ctxA1, e.actA1, "image", testPNG(t, color.RGBA{R: 10, G: 20, B: 30, A: 255}), "g.png")
	gpost, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("body", e.tag+" bài nhóm", "audience", omap.Of("type", "group", "id", jsval.Str(gid)),
		"mediaIds", []any{jsval.Str(img.Val("id"))}, "clientRequestId", e.tag+"-gpost"))
	if err != nil {
		t.Fatal(err)
	}
	gpID := jsval.ToNumber(postOf(t, gpost).Val("id"))
	if _, err := svc.GetPost(e.ctxA2, e.actA2, gpID); err != nil {
		t.Errorf("thành viên xem bài nhóm: %v", err)
	}
	// A1 owner còn lại: owner cuối không thể rời; không thể tự hạ quyền
	if _, err := svc.LeaveGroup(e.ctxA1, e.actA1, gid); statusOf(err) != 409 || codeOf(err) != "LAST_OWNER" {
		t.Errorf("owner cuối rời nhóm phải 409 LAST_OWNER: %v %s", err, codeOf(err))
	}
	if _, err := svc.UpdateMemberRole(e.ctxA1, e.actA1, gid, e.a1, "admin"); statusOf(err) != 409 || codeOf(err) != "LAST_OWNER" {
		t.Errorf("owner cuối tự hạ quyền phải 409: %v %s", err, codeOf(err))
	}
	// A2 rời nhóm -> mất quyền xem bài/comment/media/search; DB vẫn giữ bài
	if _, err := svc.LeaveGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, gpID); statusOf(err) != 404 {
		t.Errorf("A2 rời nhóm xem bài cũ phải 404: %v", err)
	}
	if _, err := svc.GroupPosts(e.ctxA2, e.actA2, gid, "", ""); statusOf(err) != 404 {
		t.Errorf("A2 rời nhóm list bài nhóm phải 404: %v", err)
	}
	if sr, err := svc.SearchPosts(e.ctxA2, e.actA2, "bài nhóm", "", ""); err != nil || len(sr.Val("posts").([]any)) != 0 {
		t.Errorf("A2 rời nhóm search không thấy bài nhóm: %v %v", sr, err)
	}
	// super/admin trong công ty nhưng không phải thành viên vẫn 404 (D7)
	superAct := &actor.Actor{UID: e.a2, U: "root", R: "super", CT: e.coA}
	if _, err := svc.GetPost(e.ctxA2, superAct, gpID); statusOf(err) != 404 {
		t.Errorf("super ngoài nhóm xem bài nhóm phải 404: %v", err)
	}
	if _, err := svc.ListComments(e.ctxA2, superAct, gpID, "", ""); statusOf(err) != 404 {
		t.Errorf("super ngoài nhóm xem comment nhóm phải 404: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(e.ctxA2, superAct, jsval.ToNumber(img.Val("id")), false); statusOf(err) != 404 {
		t.Errorf("super ngoài nhóm mở media nhóm phải 404: %v", err)
	} else if f != nil {
		f.Close()
	}
	// B công ty khác không thấy metadata nhóm trong list (scope tenant)
	lb, err := svc.ListGroups(e.ctxB1, e.actB1, "")
	if err != nil || len(lb.Val("groups").([]any)) != 0 {
		t.Errorf("B list nhóm phải rỗng: %v %v", lb, err)
	}
	// tham gia lại open -> active; xem lại được
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, gpID); err != nil {
		t.Errorf("tham gia lại xem được bài nhóm: %v", err)
	}
	// owner thăng A2 admin; admin không được đổi vai trò; owner thăng owner rồi rời được; A2 owner cuối bị giữ
	if _, err := svc.UpdateMemberRole(e.ctxA1, e.actA1, gid, e.a2, "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateMemberRole(e.ctxA2, e.actA2, gid, e.a1, "member"); statusOf(err) != 403 {
		t.Errorf("admin đổi vai trò phải 403: %v", err)
	}
	if _, err := svc.UpdateMemberRole(e.ctxA1, e.actA1, gid, e.a2, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LeaveGroup(e.ctxA1, e.actA1, gid); err != nil {
		t.Errorf("owner còn owner khác được rời: %v", err)
	}
	if _, err := svc.LeaveGroup(e.ctxA2, e.actA2, gid); statusOf(err) != 409 {
		t.Errorf("owner cuối A2 rời phải 409: %v", err)
	}
	// xóa thành viên: owner không xóa owner; thêm A1 lại member rồi owner xóa được
	if _, err := svc.JoinGroup(e.ctxA1, e.actA1, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RemoveMember(e.ctxA2, e.actA2, gid, e.a2); statusOf(err) != 400 {
		t.Errorf("tự xóa qua member phải 400: %v", err)
	}
	if _, err := svc.RemoveMember(e.ctxA2, e.actA2, gid, e.a1); err != nil {
		t.Errorf("owner xóa member: %v", err)
	}
	// cập nhật metadata nhóm + version
	upd, err := svc.UpdateGroup(e.ctxA2, e.actA2, gid, omap.Of("version", 1.0, "name", marker+" mới", "joinPolicy", "approval"))
	if err != nil || groupOf(t, upd).Val("name") != marker+" mới" || groupOf(t, upd).Val("joinPolicy") != "approval" {
		t.Errorf("sửa nhóm: %v %v", upd, err)
	}
	if _, err := svc.UpdateGroup(e.ctxA2, e.actA2, gid, omap.Of("version", 1.0, "name", "stale")); statusOf(err) != 409 {
		t.Errorf("version nhóm cũ phải 409: %v", err)
	}
}

func TestGroupsApprovalRaceAndCancelDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	res, err := svc.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" nhóm duyệt", "approval"))
	if err != nil {
		t.Fatal(err)
	}
	gid := jsval.ToNumber(groupOf(t, res).Val("id"))
	// A2 xin vào -> pending; lặp idempotent; chưa xem bài được
	j, err := svc.JoinGroup(e.ctxA2, e.actA2, gid)
	if err != nil || groupOf(t, j).Val("membership") != "pending" {
		t.Fatalf("xin vào nhóm duyệt: %v %v", j, err)
	}
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Errorf("gửi yêu cầu lặp idempotent: %v", err)
	}
	// nhóm open không nhận POST requests
	openRes, err := svc.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" nhóm mở 2", "open"))
	if err != nil {
		t.Fatal(err)
	}
	openID := jsval.ToNumber(groupOf(t, openRes).Val("id"))
	if _, err := svc.CreateJoinRequest(e.ctxA2, e.actA2, openID); statusOf(err) != 400 {
		t.Errorf("gửi request vào nhóm open phải 400: %v", err)
	}
	// list requests: member thường/nonmember không xem được
	if _, err := svc.ListJoinRequests(e.ctxA2, e.actA2, gid, ""); statusOf(err) != 404 {
		t.Errorf("nonmember list request phải 404: %v", err)
	}
	reqs, err := svc.ListJoinRequests(e.ctxA1, e.actA1, gid, "pending")
	if err != nil || len(reqs.Val("requests").([]any)) != 1 {
		t.Fatalf("owner list request: %v %v", reqs, err)
	}
	reqID := jsval.ToNumber(reqs.Val("requests").([]any)[0].(*omap.Map).Val("id"))
	// approve -> active; comment/reaction/post được
	app, err := svc.ResolveJoinRequest(e.ctxA1, e.actA1, gid, reqID, "approved")
	if err != nil || app.Val("request").(*omap.Map).Val("status") != "approved" {
		t.Fatalf("duyệt: %v %v", app, err)
	}
	if _, err := svc.ResolveJoinRequest(e.ctxA1, e.actA1, gid, reqID, "rejected"); statusOf(err) != 409 {
		t.Errorf("duyệt lại phải 409: %v", err)
	}
	// race approve/cancel: A2 tạo yêu cầu mới sau khi rời nhóm? rời trước rồi xin lại
	if _, err := svc.LeaveGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	reqs, err = svc.ListJoinRequests(e.ctxA1, e.actA1, gid, "pending")
	if err != nil || len(reqs.Val("requests").([]any)) != 1 {
		t.Fatalf("request mới: %v %v", reqs, err)
	}
	reqID2 := jsval.ToNumber(reqs.Val("requests").([]any)[0].(*omap.Map).Val("id"))
	var wg sync.WaitGroup
	start := make(chan struct{})
	var approveErr, cancelErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_, approveErr = svc.ResolveJoinRequest(e.ctxA1, e.actA1, gid, reqID2, "approved")
	}()
	go func() { defer wg.Done(); <-start; _, cancelErr = svc.CancelJoinRequest(e.ctxA2, e.actA2, gid, reqID2) }()
	close(start)
	wg.Wait()
	if (approveErr == nil) == (cancelErr == nil) {
		t.Errorf("race approve/cancel phải đúng một bên thắng: approve=%v cancel=%v", approveErr, cancelErr)
	}
	if approveErr != nil && statusOf(approveErr) != 409 {
		t.Errorf("approve thua phải 409: %v", approveErr)
	}
	if cancelErr != nil && statusOf(cancelErr) != 409 {
		t.Errorf("cancel thua phải 409: %v", cancelErr)
	}
	// reject transition: tạo lại pending rồi reject
	if approveErr != nil {
		// cancel thắng -> không active; tạo lại pending
		if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
			t.Fatal(err)
		}
	} else {
		// approve thắng -> A2 active; rời rồi xin lại
		if _, err := svc.LeaveGroup(e.ctxA2, e.actA2, gid); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
			t.Fatal(err)
		}
	}
	reqs, err = svc.ListJoinRequests(e.ctxA1, e.actA1, gid, "pending")
	if err != nil || len(reqs.Val("requests").([]any)) != 1 {
		t.Fatalf("pending cho reject: %v %v", reqs, err)
	}
	reqID3 := jsval.ToNumber(reqs.Val("requests").([]any)[0].(*omap.Map).Val("id"))
	if _, err := svc.ResolveJoinRequest(e.ctxA1, e.actA1, gid, reqID3, "rejected"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, 999999); statusOf(err) != 404 {
		t.Errorf("reject xong không có quyền nội dung: %v", err)
	}
	// cancel own request: A2 xin lại rồi hủy bằng LeaveGroup/DELETE membership
	if _, err := svc.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LeaveGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Errorf("hủy yêu cầu pending: %v", err)
	}
	reqs, err = svc.ListJoinRequests(e.ctxA1, e.actA1, gid, "cancelled")
	if err != nil || len(reqs.Val("requests").([]any)) == 0 {
		t.Errorf("yêu cầu cancelled: %v %v", reqs, err)
	}
}
