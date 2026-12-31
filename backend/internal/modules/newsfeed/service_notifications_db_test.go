package newsfeed

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/notifications"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type phase6Env struct {
	*dbEnv
	nf       *Service
	notifSvc *notifications.Service
}

func newPhase6Env(t *testing.T) *phase6Env {
	t.Helper()
	e := setupDB(t)
	cfg := &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA, e.coB}}
	usersSvc := users.New(users.Deps{DB: e.db, Cfg: cfg})
	notifSvc := notifications.New(notifications.Deps{DB: e.db, Cfg: cfg, Users: usersSvc, Auditor: usersSvc})
	acc := fakeAccess{
		e.a1: {"view", "create", "edit", "delete"},
		e.a2: {"view", "create", "edit", "delete"},
		e.b1: {"view", "create", "edit", "delete"},
	}
	nf := New(Deps{DB: e.db, Cfg: cfg, Access: acc, Users: usersSvc, Directory: usersSvc, HRDirectory: nil,
		Notifier: notifSvc, Media: NewLocalMediaStore(t.TempDir())})
	notifSvc.SetGate(nf)
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `delete from notifications where company_id in ($1::uuid, $2::uuid)`, e.coA, e.coB)
		_, _ = e.pool.Exec(context.Background(), `delete from social_outbox where company_id in ($1::uuid, $2::uuid)`, e.coA, e.coB)
	})
	return &phase6Env{dbEnv: e, nf: nf, notifSvc: notifSvc}
}

func notifKinds(t *testing.T, s *notifications.Service, ctx context.Context, a *actor.Actor) []string {
	t.Helper()
	rows, err := s.NotifList(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, x := range rows {
		out = append(out, jsval.Str(x.(*omap.Map).Val("kind")))
	}
	return out
}

func TestNewsfeedNotificationsOutboxACLAndDedupeDB(t *testing.T) {
	p := newPhase6Env(t)
	e := p.dbEnv
	bg := context.Background()
	postRes, err := p.nf.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" post notif"))
	if err != nil {
		t.Fatal(err)
	}
	postID := jsval.ToNumber(postOf(t, postRes).Val("id"))
	// A2 bình luận bài A1 -> outbox cùng transaction -> notification cho A1, nội dung tối thiểu không lộ body
	commentBody := e.tag + " NỘI DUNG RIÊNG TƯ"
	cres, err := p.nf.CreateComment(e.ctxA2, e.actA2, postID, commentCreateBody(commentBody, nil))
	if err != nil {
		t.Fatal(err)
	}
	commentID := jsval.ToNumber(cres.Val("comment").(*omap.Map).Val("id"))
	var title, body, ref, kind string
	var n int
	if err := e.pool.QueryRow(bg, `select count(*) from notifications where user_id=$1::uuid and kind='nf_comment'`, e.a1).Scan(&n); err != nil || n != 1 {
		t.Fatalf("phải có đúng 1 thông báo bình luận cho A1: %d %v", n, err)
	}
	if err := e.pool.QueryRow(bg, `select kind,title,body,coalesce(ref_id,'') from notifications where user_id=$1::uuid and kind='nf_comment'`, e.a1).Scan(&kind, &title, &body, &ref); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, commentBody) || strings.Contains(body, e.tag) || ref != commentRef(postID, commentID) || title == "" {
		t.Errorf("thông báo phải tối thiểu/opaque: %q %q %q", title, body, ref)
	}
	// outbox đã xử lý done
	if err := e.pool.QueryRow(bg, `select count(*) from social_outbox where company_id=$1::uuid and event_type='notification.create' and status='done'`, e.coA).Scan(&n); err != nil || n < 1 {
		t.Errorf("outbox phải done: %d %v", n, err)
	}
	if kinds := notifKinds(t, p.notifSvc, e.ctxA1, e.actA1); len(kinds) != 1 || kinds[0] != "nf_comment" {
		t.Errorf("chuông A1 phải thấy nf_comment: %v", kinds)
	}
	// retry idempotent cùng clientRequestId -> không nhân đôi thông báo/outbox
	if _, err := p.nf.CreateComment(e.ctxA2, e.actA2, postID, commentCreateBody(commentBody, nil)); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(bg, `select count(*) from notifications where user_id=$1::uuid and kind='nf_comment'`, e.a1).Scan(&n); err != nil || n != 1 {
		t.Errorf("retry không được nhân đôi thông báo: %d", n)
	}
	// reaction A2 lên bài A1 -> 1 thông báo; đổi reaction không nhân đôi (dedupe)
	if _, err := p.nf.SetPostReaction(e.ctxA2, e.actA2, postID, "like"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.nf.SetPostReaction(e.ctxA2, e.actA2, postID, "love"); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(bg, `select count(*) from notifications where user_id=$1::uuid and kind='nf_reaction'`, e.a1).Scan(&n); err != nil || n != 1 {
		t.Errorf("reaction đổi không nhân đôi thông báo: %d", n)
	}
	// khác công ty: A1 xem với tenant B -> thông báo nf_* của A bị ẩn; thông báo module khác vẫn giữ
	p.notifSvc.Notify(e.ctxA1, e.a1, "zz_other", "Thông báo khác", "Nội dung khác", "x")
	kindsB := notifKinds(t, p.notifSvc, e.ctxB1, e.actA1)
	for _, k := range kindsB {
		if strings.HasPrefix(k, "nf_") {
			t.Errorf("tenant B không được thấy thông báo Newsfeed của A: %v", kindsB)
		}
	}
	if len(kindsB) != 1 || kindsB[0] != "zz_other" {
		t.Errorf("thông báo module khác phải giữ nguyên: %v", kindsB)
	}
	// nhóm approval: A2 xin vào -> owner A1 nhận nf_group_join_request; duyệt -> A2 nhận approved; A2 rời -> mất
	gres, err := p.nf.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" nhóm duyệt notif", "approval"))
	if err != nil {
		t.Fatal(err)
	}
	gid := jsval.ToNumber(groupOf(t, gres).Val("id"))
	if _, err := p.nf.JoinGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	kindsA1 := notifKinds(t, p.notifSvc, e.ctxA1, e.actA1)
	found := false
	for _, k := range kindsA1 {
		if k == "nf_group_join_request" {
			found = true
		}
	}
	if !found {
		t.Errorf("owner A1 phải nhận nf_group_join_request: %v", kindsA1)
	}
	reqs, err := p.nf.ListJoinRequests(e.ctxA1, e.actA1, gid, "pending")
	if err != nil {
		t.Fatal(err)
	}
	reqID := jsval.ToNumber(reqs.Val("requests").([]any)[0].(*omap.Map).Val("id"))
	if _, err := p.nf.ResolveJoinRequest(e.ctxA1, e.actA1, gid, reqID, "approved"); err != nil {
		t.Fatal(err)
	}
	kindsA2 := notifKinds(t, p.notifSvc, e.ctxA2, e.actA2)
	found = false
	for _, k := range kindsA2 {
		if k == "nf_group_request_approved" {
			found = true
		}
	}
	if !found {
		t.Errorf("A2 phải nhận nf_group_request_approved: %v", kindsA2)
	}
	// A2 rời nhóm -> thông báo nhóm bị ẩn khỏi list/count
	if _, err := p.nf.LeaveGroup(e.ctxA2, e.actA2, gid); err != nil {
		t.Fatal(err)
	}
	if kinds := notifKinds(t, p.notifSvc, e.ctxA2, e.actA2); len(kinds) != 0 {
		t.Errorf("rời nhóm phải ẩn thông báo nhóm: %v", kinds)
	}
	cnt, err := p.notifSvc.NotifCount(e.ctxA2, e.actA2)
	if err != nil || cnt.Val("unread") != 0.0 {
		t.Errorf("unread sau rời nhóm phải 0: %v %v", cnt, err)
	}
	// bài nhóm: comment tạo thông báo cho A1; A1 rời nhóm (sau khi A2 là owner) -> ẩn
	g2, err := p.nf.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" nhóm mở notif", "open"))
	if err != nil {
		t.Fatal(err)
	}
	gid2 := jsval.ToNumber(groupOf(t, g2).Val("id"))
	if _, err := p.nf.JoinGroup(e.ctxA2, e.actA2, gid2); err != nil {
		t.Fatal(err)
	}
	gpost, err := p.nf.CreatePost(e.ctxA1, e.actA1, omap.Of("body", e.tag+" bài nhóm notif", "audience", omap.Of("type", "group", "id", jsval.Str(gid2)),
		"clientRequestId", e.tag+"-gp-notif"))
	if err != nil {
		t.Fatal(err)
	}
	gpID := jsval.ToNumber(postOf(t, gpost).Val("id"))
	if _, err := p.nf.CreateComment(e.ctxA2, e.actA2, gpID, commentCreateBody(e.tag+" comment nhóm", nil)); err != nil {
		t.Fatal(err)
	}
	beforeCount, err := p.notifSvc.NotifCount(e.ctxA1, e.actA1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.nf.UpdateMemberRole(e.ctxA1, e.actA1, gid2, e.a2, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.nf.LeaveGroup(e.ctxA1, e.actA1, gid2); err != nil {
		t.Fatal(err)
	}
	afterCount, err := p.notifSvc.NotifCount(e.ctxA1, e.actA1)
	if err != nil {
		t.Fatal(err)
	}
	if afterCount.Val("unread").(float64) >= beforeCount.Val("unread").(float64) {
		t.Errorf("rời nhóm phải giảm ít nhất 1 thông báo bài nhóm: trước %v sau %v", beforeCount, afterCount)
	}
	// admin/super ngoài nhóm (A1 đã rời gid2) không thấy thông báo gắn nhóm đó
	probe := omap.Of("kind", "nf_group_join_request", "ref_id", groupRef(gid2), "cong_ty_id", e.coA)
	if ok, err := p.nf.NotificationVisible(e.ctxA1, e.actA1, probe); err != nil || ok {
		t.Errorf("admin ngoài nhóm phải ẩn thông báo nhóm: ok=%v err=%v", ok, err)
	}
	// super/admin ngoài nhóm: tạo thông báo nhóm cho A2? A2 đang owner nên thấy; thử actor B1 không cùng công ty -> ẩn
	if _, err := e.pool.Exec(bg, `insert into notifications (user_id, company_id, kind, title, body, ref_id, is_read)
		values ($1::uuid, $2::uuid, 'nf_group_join_request', 'x', 'y', $3, false)`, e.a2, e.coA, groupRef(gid2)); err != nil {
		t.Fatal(err)
	}
	// A2 hiện là owner active -> thấy; nhưng A2 ở công ty B không được thấy
	// (dùng ctxB1 với actor A2? B1 là user công ty B, notification của A2 không thuộc B1 nên không thấy)
	kindsB1 := notifKinds(t, p.notifSvc, e.ctxB1, e.actB1)
	if len(kindsB1) != 0 {
		t.Errorf("B1 không được thấy thông báo A: %v", kindsB1)
	}
	// dedupe insert CreateOnce: cùng user+dedupe key chỉ 1 dòng; lỗi thật (user_id sai) trả lỗi
	dup := omap.Of("user_id", e.a1, "kind", "nf_test", "title", "T", "body", "B", "ref_id", "p:1", "is_read", false, "khoa_chong_trung", e.tag+"-dup")
	if err := p.notifSvc.CreateOnce(e.ctxA1, dup); err != nil {
		t.Fatal(err)
	}
	if err := p.notifSvc.CreateOnce(e.ctxA1, dup); err != nil {
		t.Errorf("dedupe trùng phải coi như thành công: %v", err)
	}
	if err := e.pool.QueryRow(bg, `select count(*) from notifications where user_id=$1::uuid and dedupe_key=$2`, e.a1, e.tag+"-dup").Scan(&n); err != nil || n != 1 {
		t.Errorf("dedupe phải 1 dòng: %d %v", n, err)
	}
	bad := omap.Of("user_id", "not-a-uuid", "kind", "nf_test", "title", "T", "body", "B", "is_read", false, "khoa_chong_trung", e.tag+"-bad")
	if err := p.notifSvc.CreateOnce(e.ctxA1, bad); err == nil {
		t.Error("CreateOnce lỗi DB thật phải trả lỗi, không nuốt")
	}
	// outbox lỗi thật được giữ lại pending + attempts, không mất event
	payload := `{"userId":"not-a-uuid","kind":"nf_test","title":"T","body":"B","refId":"p:1","dedupeKey":"zz-bad"}`
	if _, err := e.pool.Exec(bg, `insert into social_outbox (company_id, event_type, dedupe_key, payload, status, attempts, available_at)
		values ($1::uuid, 'notification.create', $2, $3::jsonb, 'pending', 0, now() - interval '1 second')`, e.coA, e.tag+"-bad-outbox", payload); err != nil {
		t.Fatal(err)
	}
	if _, err := p.nf.ProcessOutbox(e.ctxA1, false); err != nil {
		t.Fatal(err)
	}
	var status, lastErr string
	var attempts int
	if err := e.pool.QueryRow(bg, `select status, attempts, last_error from social_outbox where company_id=$1::uuid and dedupe_key=$2`,
		e.coA, e.tag+"-bad-outbox").Scan(&status, &attempts, &lastErr); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || attempts != 1 || lastErr == "" {
		t.Errorf("outbox lỗi phải giữ pending + attempts + last_error: %s %d %q", status, attempts, lastErr)
	}
}
