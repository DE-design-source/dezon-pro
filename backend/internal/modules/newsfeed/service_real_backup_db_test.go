package newsfeed

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/modules/chat"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestRealBackupFriendsGroupsDB chỉ chạy trên bản sao dữ liệu thật (TEST_DATABASE_URL trỏ DB test clone).
// Dùng tài khoản thật có sẵn; chỉ cấp tạm quyền Newsfeed/Chat trong DB test clone và dọn lại sau khi xong.
func TestRealBackupFriendsGroupsDB(t *testing.T) {
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(strings.ToLower(raw), "test") {
		t.Fatal("TEST_DATABASE_URL phải trỏ database thử")
	}
	if dbu := os.Getenv("DATABASE_URL"); dbu != "" && dbu == raw {
		t.Fatal("TEST_DATABASE_URL trùng DATABASE_URL")
	}
	db := database.New(database.Config{URL: raw})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	ctxBG := context.Background()
	// Chọn công ty có >=2 nhân viên active, không có access_grants, chưa có chat_users, chưa có quyền chat.
	type cand struct{ id, co, role, perms string }
	var co string
	if err := pool.QueryRow(ctxBG, `select u.company_id::text from users u
		where u.is_active and u.role='staff' and u.company_id is not null
		and coalesce(u.permissions,'') not like '%chat%'
		and not exists (select 1 from access_grants g where g.user_id=u.id)
		and not exists (select 1 from chat_users cu where cu.qs_user_id=u.id)
		group by u.company_id having count(*) >= 2 order by count(*) desc limit 1`).Scan(&co); err != nil {
		t.Skip("TEST_DATABASE_URL không có cặp tài khoản thật phù hợp")
	}
	rows, err := pool.Query(ctxBG, `select u.id::text, u.role, coalesce(u.permissions,'') from users u
		where u.is_active and u.role='staff' and u.company_id=$1::uuid
		and coalesce(u.permissions,'') not like '%chat%'
		and not exists (select 1 from access_grants g where g.user_id=u.id)
		and not exists (select 1 from chat_users cu where cu.qs_user_id=u.id)
		order by u.id limit 2`, co)
	if err != nil {
		t.Fatal(err)
	}
	var usersCand []cand
	for rows.Next() {
		var c cand
		if err := rows.Scan(&c.id, &c.role, &c.perms); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		c.co = co
		usersCand = append(usersCand, c)
	}
	rows.Close()
	if len(usersCand) < 2 {
		t.Skip("TEST_DATABASE_URL không đủ 2 tài khoản thật cùng công ty")
	}
	aCand, bCand := usersCand[0], usersCand[1]
	// Admin cùng công ty không thuộc nhóm (cho D7); ưu tiên admin không có access_grants.
	var adminID, adminRole string
	err = pool.QueryRow(ctxBG, `select u.id::text, u.role from users u where u.is_active and u.role='admin' and u.company_id=$1::uuid
		and not exists (select 1 from access_grants g where g.user_id=u.id) order by u.id limit 1`, co).Scan(&adminID, &adminRole)
	if err != nil {
		adminID = ""
	}
	// Tài khoản công ty khác cho kiểm cross-tenant.
	var otherID, otherCo string
	_ = pool.QueryRow(ctxBG, `select id::text, company_id::text from users where is_active and company_id is not null and company_id <> $1::uuid order by id limit 1`, co).Scan(&otherID, &otherCo)

	tag := "zz-real-" + time.Now().Format("20060102150405")
	var createdGroups []float64
	var createdPosts []float64
	// Lưu trần quyền công ty + quyền người dùng gốc để trả lại sau test; DB clone sẽ bị xoá sau lượt kiểm tra.
	var ceilingID int64
	var ceilingGrants string
	if err := pool.QueryRow(ctxBG, `select id, grants::text from access_grants where company_id=$1::uuid and user_id is null limit 1`, co).Scan(&ceilingID, &ceilingGrants); err != nil {
		ceilingID = 0
	}
	if ceilingID > 0 {
		if _, err := pool.Exec(ctxBG, `update access_grants set grants = grants || $2::jsonb where id=$1`,
			ceilingID, `{"newsfeed":{"tintuc":["view","create","edit","delete"],"nhiemvu":["view","create","edit","delete"]},"chat":{"main":["view","create","delete"]}}`); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		c := context.Background()
		if ceilingID > 0 {
			_, _ = pool.Exec(c, `update access_grants set grants = $2::jsonb where id = $1`, ceilingID, ceilingGrants)
		}
		for _, cnd := range []cand{aCand, bCand} {
			_, _ = pool.Exec(c, `update users set permissions = $2 where id = $1::uuid`, cnd.id, cnd.perms)
		}
		_, _ = pool.Exec(c, `delete from social_posts where company_id=$1::uuid`, co)
		_, _ = pool.Exec(c, `delete from social_groups where company_id=$1::uuid`, co)
		_, _ = pool.Exec(c, `delete from social_idempotency where company_id=$1::uuid`, co)
		_, _ = pool.Exec(c, `delete from social_outbox where company_id=$1::uuid`, co)
		_, _ = pool.Exec(c, `delete from notifications where company_id=$1::uuid and kind like 'nf_%'`, co)
		for _, cnd := range []cand{aCand, bCand} {
			var cu int64
			if err := pool.QueryRow(c, `select id from chat_users where qs_user_id=$1::uuid`, cnd.id).Scan(&cu); err == nil {
				_, _ = pool.Exec(c, `delete from chat_conversations where created_by=$1`, cu)
				_, _ = pool.Exec(c, `delete from chat_users where id=$1`, cu)
			}
		}
	})
	// Cấp tạm quyền Newsfeed trong DB clone (không phải quyền gốc); Chat vẫn chưa cấp cho A.
	for _, cnd := range []cand{aCand, bCand} {
		p := strings.Trim(strings.TrimSpace(cnd.perms)+",newsfeed", ",")
		if _, err := pool.Exec(ctxBG, `update users set permissions=$2 where id=$1::uuid`, cnd.id, p); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{AuthSecret: "bi-mat-test", ChatJWTSecret: "chat-test-secret", NewsfeedTenants: []string{co}, ChatRelationProvision: true}
	usersSvc := users.New(users.Deps{DB: db, Cfg: cfg})
	accessSvc := access.New(access.Deps{DB: db})
	chatSvc := chat.New(chat.Deps{DB: db, Cfg: cfg, Users: usersSvc, Access: accessSvc})
	nf := New(Deps{DB: db, Cfg: cfg, Access: accessSvc, Users: usersSvc, Directory: usersSvc,
		Friends: chatSvc.RelationPort(), ChatGroups: chatSvc.RelationPort(), Media: NewLocalMediaStore(t.TempDir())})
	mkActor := func(id, role string) (*actor.Actor, context.Context) {
		return &actor.Actor{UID: id, R: role, CT: co}, tenant.With(context.Background(), tenant.Ctx{UID: id, Role: role, CongTyID: co})
	}
	actA, ctxA := mkActor(aCand.id, aCand.role)
	actB, ctxB := mkActor(bCand.id, bCand.role)
	var in chat.DezonInput
	in.Device.Platform = "web"

	// 1) Đọc bạn bè/trạng thái với tài khoản thật chưa chat identity: không ghi chat_users, trả none/rỗng.
	st, err := nf.FriendStatus(ctxA, actA, bCand.id)
	if err != nil || st.Val("status") != "none" {
		t.Fatalf("status A-B trước khi kết bạn phải none: status=%v err=%v", st.Val("status"), err)
	}
	if fl, err := nf.Friends(ctxA, actA); err != nil || len(friendNames(fl, "friends")) != 0 {
		t.Fatalf("Friends A trước kết bạn phải rỗng: err=%v", err)
	}
	var cuRows int
	if err := pool.QueryRow(ctxBG, `select count(*) from chat_users where qs_user_id = any($1::uuid[])`, []string{aCand.id, bCand.id}).Scan(&cuRows); err != nil || cuRows != 0 {
		t.Fatalf("đọc không được tạo chat_users: %d", cuRows)
	}
	// Chat API bị cấm với A (chưa quyền Chat), không sinh chat_user/device/token.
	if _, err := chatSvc.DezonLogin(ctxA, actA, in); statusOf(err) != 403 || codeOf(err) != "CHAT_NO_PERM" {
		t.Fatalf("A chưa quyền Chat phải bị cấm")
	}

	// 2) Gửi / hủy / từ chối / chấp nhận trên quan hệ thật.
	if res, err := nf.SendFriendRequest(ctxA, actA, bCand.id); err != nil || res.Val("status") != "outgoing" {
		t.Fatalf("A gửi lời mời B: %v", err)
	}
	if res, err := nf.CancelFriendRequest(ctxA, actA, bCand.id); err != nil || res.Val("status") != "none" {
		t.Fatalf("A hủy lời mời: %v", err)
	}
	if res, err := nf.SendFriendRequest(ctxA, actA, bCand.id); err != nil || res.Val("status") != "outgoing" {
		t.Fatalf("A gửi lại lời mời: %v", err)
	}
	if res, err := nf.RejectFriendRequest(ctxB, actB, aCand.id); err != nil || res.Val("status") != "none" {
		t.Fatalf("B từ chối lời mời: %v", err)
	}
	if res, err := nf.SendFriendRequest(ctxA, actA, bCand.id); err != nil || res.Val("status") != "outgoing" {
		t.Fatalf("A gửi lời mời lần 3: %v", err)
	}
	if res, err := nf.AcceptFriendRequest(ctxB, actB, aCand.id); err != nil || res.Val("status") != "friends" {
		t.Fatalf("B chấp nhận: %v", err)
	}
	if fl, err := nf.Friends(ctxA, actA); err != nil || len(friendNames(fl, "friends")) != 1 {
		t.Fatalf("A phải có 1 bạn B")
	}
	var chatIDs []int64
	if err := pool.QueryRow(ctxBG, `select array_agg(id) from chat_users where qs_user_id = any($1::uuid[])`, []string{aCand.id, bCand.id}).Scan(&chatIDs); err != nil || len(chatIDs) != 2 {
		t.Fatalf("phải có 2 identity chat tạm")
	}
	var devRows, tokenRows int
	_ = pool.QueryRow(ctxBG, `select count(*) from chat_devices where user_id = any($1::bigint[])`, chatIDs).Scan(&devRows)
	_ = pool.QueryRow(ctxBG, `select count(*) from chat_refresh_tokens where device_id in (select id from chat_devices where user_id = any($1::bigint[]))`, chatIDs).Scan(&tokenRows)
	if devRows != 0 || tokenRows != 0 {
		t.Fatalf("kết bạn Newsfeed không được tạo thiết bị/token: %d/%d", devRows, tokenRows)
	}
	// A vẫn bị cấm Chat, identity vẫn chờ onboarding.
	if _, err := chatSvc.DezonLogin(ctxA, actA, in); statusOf(err) != 403 || codeOf(err) != "CHAT_NO_PERM" {
		t.Fatalf("A vẫn phải bị cấm Chat")
	}
	var pendingA bool
	_ = pool.QueryRow(ctxBG, `select onboarding_pending from chat_users where qs_user_id=$1::uuid`, aCand.id).Scan(&pendingA)
	if !pendingA {
		t.Fatal("A phải còn chờ onboarding khi chưa có quyền Chat")
	}

	// 3) Unfriend trước login + cấp quyền Chat tạm trong DB clone -> login onboarding không hồi sinh B.
	if _, err := nf.Unfriend(ctxA, actA, bCand.id); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctxBG, `update users set permissions=$2 where id=$1::uuid`, aCand.id, strings.Trim(aCand.perms+",newsfeed,chat", ",")); err != nil {
		t.Fatal(err)
	}
	rA, err := chatSvc.DezonLogin(ctxA, actA, in)
	if err != nil {
		t.Fatalf("A login Chat sau khi cấp quyền tạm trong DB clone: %v", err)
	}
	var pendingAfter bool
	var devA int
	_ = pool.QueryRow(ctxBG, `select onboarding_pending from chat_users where qs_user_id=$1::uuid`, aCand.id).Scan(&pendingAfter)
	_ = pool.QueryRow(ctxBG, `select count(*) from chat_devices where user_id=$1`, rA.User.ID).Scan(&devA)
	if pendingAfter || devA != 1 {
		t.Fatalf("onboarding A phải xong và có 1 thiết bị: pending=%v dev=%d", pendingAfter, devA)
	}
	st, err = nf.FriendStatus(ctxA, actA, bCand.id)
	if err != nil || st.Val("status") != "none" {
		t.Fatalf("onboarding không được hồi sinh B sau unfriend trước login: %v %v", st, err)
	}
	if _, err := chatSvc.Me(ctxBG, rA.User.ID); err != nil {
		t.Fatalf("Chat Me sau login: %v", err)
	}
	// 4) Unfriend sau onboarding không tái kết bạn qua login lại.
	if _, err := nf.SendFriendRequest(ctxA, actA, bCand.id); err != nil {
		t.Fatal(err)
	}
	if _, err := nf.AcceptFriendRequest(ctxB, actB, aCand.id); err != nil {
		t.Fatal(err)
	}
	if _, err := chatSvc.DezonLogin(ctxA, actA, in); err != nil {
		t.Fatal(err)
	}
	st, _ = nf.FriendStatus(ctxA, actA, bCand.id)
	if st.Val("status") != "friends" {
		t.Fatal("login lại không được phá accepted")
	}
	if _, err := nf.Unfriend(ctxA, actA, bCand.id); err != nil {
		t.Fatal(err)
	}
	if _, err := chatSvc.DezonLogin(ctxA, actA, in); err != nil {
		t.Fatal(err)
	}
	st, _ = nf.FriendStatus(ctxA, actA, bCand.id)
	if st.Val("status") != "none" {
		t.Fatalf("không được tái kết bạn sau unfriend: %v", st.Val("status"))
	}
	// 5) Block giữ qua login; unblock không tự kết bạn lại.
	if _, err := nf.BlockUser(ctxA, actA, bCand.id); err != nil {
		t.Fatal(err)
	}
	st, err = nf.FriendStatus(ctxB, actB, aCand.id)
	if err != nil || st.Val("status") != "blocked-by-other" {
		t.Fatalf("B phải thấy bị chặn: %v %v", st, err)
	}
	if _, err := nf.SendFriendRequest(ctxB, actB, aCand.id); statusOf(err) != 403 {
		t.Fatal("bị chặn không được gửi lời mời")
	}
	if _, err := chatSvc.DezonLogin(ctxA, actA, in); err != nil {
		t.Fatal(err)
	}
	st, _ = nf.FriendStatus(ctxA, actA, bCand.id)
	if st.Val("status") != "blocked-by-self" {
		t.Fatal("block phải giữ sau login")
	}
	if _, err := nf.UnblockUser(ctxA, actA, bCand.id); err != nil {
		t.Fatal(err)
	}
	if _, err := chatSvc.DezonLogin(ctxA, actA, in); err != nil {
		t.Fatal(err)
	}
	st, _ = nf.FriendStatus(ctxA, actA, bCand.id)
	if st.Val("status") != "none" {
		t.Fatal("unblock trước login không được tự kết bạn lại")
	}
	// 6) Concurrent gửi lời mời hai chiều -> final accepted, không lỗi, không nhân đôi.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	start := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_, errs[0] = nf.SendFriendRequest(ctxA, actA, bCand.id)
	}()
	go func() {
		defer wg.Done()
		<-start
		_, errs[1] = nf.SendFriendRequest(ctxB, actB, aCand.id)
	}()
	close(start)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("concurrent friend request lỗi: %v / %v", errs[0], errs[1])
	}
	st, _ = nf.FriendStatus(ctxA, actA, bCand.id)
	if st.Val("status") != "friends" {
		t.Fatalf("concurrent hai chiều phải thành friends: %v", st.Val("status"))
	}
	var relRows int
	_ = pool.QueryRow(ctxBG, `select count(*) from chat_friendships where user_id=any($1::bigint[]) and friend_id=any($1::bigint[]) and status='accepted'`, chatIDs).Scan(&relRows)
	if relRows > 2 {
		t.Fatalf("không được nhân đôi quan hệ: %d", relRows)
	}
	// 7) Cross tenant: không được gửi/trạng thái tới tài khoản công ty khác.
	if otherID != "" {
		if _, err := nf.FriendStatus(ctxA, actA, otherID); statusOf(err) != 404 {
			t.Fatal("cross-tenant status phải 404")
		}
		if _, err := nf.SendFriendRequest(ctxA, actA, otherID); statusOf(err) != 404 {
			t.Fatal("cross-tenant gửi lời mời phải 404")
		}
	}

	// 8) Group open + approval, ACL sau rời nhóm, admin ngoài nhóm không xem.
	gOpen, err := nf.CreateGroup(ctxA, actA, groupCreateBody(tag+" open", "open"))
	if err != nil {
		t.Fatalf("tạo nhóm open: %v", err)
	}
	gidOpen := jsval.ToNumber(groupOf(t, gOpen).Val("id"))
	createdGroups = append(createdGroups, gidOpen)
	if _, err := nf.JoinGroup(ctxB, actB, gidOpen); err != nil {
		t.Fatalf("B join open: %v", err)
	}
	p1, err := nf.CreatePost(ctxA, actA, omap.Of("kind", "post", "body", tag+" bài nhóm open",
		"audience", omap.Of("type", "group", "id", jsval.Str(gidOpen)), "mediaIds", []any{}, "clientRequestId", tag+"-p-open"))
	if err != nil {
		t.Fatalf("A đăng bài nhóm open: %v", err)
	}
	pid1 := jsval.ToNumber(postOf(t, p1).Val("id"))
	createdPosts = append(createdPosts, pid1)
	if _, err := nf.GetPost(ctxB, actB, pid1); err != nil {
		t.Fatalf("B thành viên phải xem được bài nhóm open: %v", err)
	}
	if adminID != "" {
		actD, ctxD := mkActor(adminID, adminRole)
		if _, err := nf.GetPost(ctxD, actD, pid1); statusOf(err) != 404 {
			t.Fatal("admin ngoài nhóm không được xem bài nhóm")
		}
	}
	if _, err := nf.LeaveGroup(ctxB, actB, gidOpen); err != nil {
		t.Fatalf("B rời nhóm open: %v", err)
	}
	if _, err := nf.GetPost(ctxB, actB, pid1); statusOf(err) != 404 {
		t.Fatal("B rời nhóm không được xem bài cũ")
	}
	if _, err := nf.ListComments(ctxB, actB, pid1, "", ""); statusOf(err) != 404 {
		t.Fatal("B rời nhóm không được xem comment bài cũ")
	}
	if _, err := nf.GetPost(ctxA, actA, pid1); err != nil {
		t.Fatal("thành viên còn lại vẫn xem được bài cũ")
	}

	gApp, err := nf.CreateGroup(ctxA, actA, groupCreateBody(tag+" approval", "approval"))
	if err != nil {
		t.Fatalf("tạo nhóm approval: %v", err)
	}
	gidApp := jsval.ToNumber(groupOf(t, gApp).Val("id"))
	createdGroups = append(createdGroups, gidApp)
	if _, err := nf.JoinGroup(ctxB, actB, gidApp); err != nil {
		t.Fatalf("B xin vào nhóm approval: %v", err)
	}
	p2, err := nf.CreatePost(ctxA, actA, omap.Of("kind", "post", "body", tag+" bài nhóm approval",
		"audience", omap.Of("type", "group", "id", jsval.Str(gidApp)), "mediaIds", []any{}, "clientRequestId", tag+"-p-app"))
	if err != nil {
		t.Fatal(err)
	}
	pid2 := jsval.ToNumber(postOf(t, p2).Val("id"))
	createdPosts = append(createdPosts, pid2)
	if _, err := nf.GetPost(ctxB, actB, pid2); statusOf(err) != 404 {
		t.Fatal("pending chưa được xem bài nhóm approval")
	}
	reqs, err := nf.ListJoinRequests(ctxA, actA, gidApp, "pending")
	if err != nil || len(reqs.Val("requests").([]any)) != 1 {
		t.Fatalf("owner phải thấy 1 yêu cầu chờ duyệt: %v", err)
	}
	reqID := jsval.ToNumber(reqs.Val("requests").([]any)[0].(*omap.Map).Val("id"))
	if _, err := nf.ResolveJoinRequest(ctxA, actA, gidApp, reqID, "approved"); err != nil {
		t.Fatalf("duyệt yêu cầu: %v", err)
	}
	if _, err := nf.GetPost(ctxB, actB, pid2); err != nil {
		t.Fatal("B sau duyệt phải xem được bài nhóm approval")
	}
	if _, err := nf.LeaveGroup(ctxB, actB, gidApp); err != nil {
		t.Fatal(err)
	}
	if _, err := nf.GetPost(ctxB, actB, pid2); statusOf(err) != 404 {
		t.Fatal("B rời nhóm approval không được xem bài cũ")
	}
	if _, err := nf.GetPost(ctxA, actA, pid2); err != nil {
		t.Fatal("A còn là thành viên vẫn xem được")
	}
	_ = createdGroups
	_ = createdPosts
}
