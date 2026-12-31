package newsfeed

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/chat"
	"qspro-backend/internal/modules/hr"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type chatAccess map[string]bool

func (c chatAccess) Can(_ context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	if a == nil || module != "chat" {
		return false, nil
	}
	return c[jsval.Str(a.UID)], nil
}
func (c chatAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }

type phase5Env struct {
	*dbEnv
	nf       *Service
	chatSvc  *chat.Service
	usersSvc *users.Service
	hrSvc    *hr.Service
	chatIDs  []int64
}

func newPhase5Env(t *testing.T) *phase5Env {
	t.Helper()
	e := setupDB(t)
	cfg := &config.Config{AuthSecret: "bi-mat-test", ChatJWTSecret: "chat-test-secret", NewsfeedTenants: []string{e.coA, e.coB}, ChatRelationProvision: true}
	usersSvc := users.New(users.Deps{DB: e.db, Cfg: cfg})
	hrSvc := hr.New(hr.Deps{DB: e.db, Cfg: cfg})
	chatSvc := chat.New(chat.Deps{DB: e.db, Cfg: cfg, Users: usersSvc, Access: chatAccess{}})
	acc := fakeAccess{
		e.a1: {"view", "create", "edit", "delete"},
		e.a2: {"view", "create", "edit", "delete"},
		e.b1: {"view", "create", "edit", "delete"},
	}
	port := chatSvc.RelationPort()
	nf := New(Deps{DB: e.db, Cfg: cfg, Access: acc, Users: usersSvc, Directory: usersSvc, HRDirectory: hrSvc,
		Friends: port, ChatGroups: port, Media: NewLocalMediaStore(t.TempDir())})
	p := &phase5Env{dbEnv: e, nf: nf, chatSvc: chatSvc, usersSvc: usersSvc, hrSvc: hrSvc}
	t.Cleanup(func() {
		ctx := context.Background()
		ids := `(select cu.id from chat_users cu join users u on u.id = cu.qs_user_id where u.username like $1 || '%')`
		for _, q := range []string{
			`delete from chat_friendships where user_id in ` + ids + ` or friend_id in ` + ids,
			`delete from chat_refresh_tokens where device_id in (select id from chat_devices where user_id in ` + ids + `)`,
			`delete from chat_devices where user_id in ` + ids,
			`delete from chat_conversation_members where user_id in ` + ids,
			`delete from chat_conversations where created_by in ` + ids,
			`delete from chat_users where qs_user_id in (select id from users where username like $1 || '%')`,
			`delete from chat_users where email like $1 || '%'`,
		} {
			if _, err := p.pool.Exec(ctx, q, e.tag); err != nil {
				t.Logf("dọn chat thử: %v", err)
			}
		}
	})
	return p
}

func (p *phase5Env) mkChatUser(t *testing.T, uid, name string) int64 {
	t.Helper()
	var id int64
	if err := p.pool.QueryRow(context.Background(), `insert into chat_users(qs_user_id, qs_company_id, display_name)
		values ($1::uuid, (select company_id from users where id=$1::uuid), $2) returning id`, uid, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	p.chatIDs = append(p.chatIDs, id)
	return id
}

func (p *phase5Env) chatCount(t *testing.T, table, where string, args ...any) int {
	t.Helper()
	var n int
	if err := p.pool.QueryRow(context.Background(), `select count(*) from `+table+` where `+where, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func friendNames(res *omap.Map, key string) []string {
	out := []string{}
	if arr, ok := res.Val(key).([]any); ok {
		for _, x := range arr {
			out = append(out, jsval.Str(x.(*omap.Map).Val("name")))
		}
	}
	return out
}

func TestFriendPortNoChatIdentityAndBlockDB(t *testing.T) {
	p := newPhase5Env(t)
	e := p.dbEnv
	ctx := context.Background()
	// A1/A2 có danh tính chat sẵn (tạo trực tiếp, không thiết bị/token); không có quyền Chat.
	ca1 := p.mkChatUser(t, e.a1, "ZZ A1")
	ca2 := p.mkChatUser(t, e.a2, "ZZ A2")
	if n := p.chatCount(t, "chat_devices", "user_id = any($1::bigint[])", []int64{ca1, ca2}); n != 0 {
		t.Fatalf("fixture không được có thiết bị: %d", n)
	}
	// A1 gửi lời mời A2 qua Newsfeed (không cần quyền Chat)
	res, err := p.nf.SendFriendRequest(e.ctxA1, e.actA1, e.a2)
	if err != nil || res.Val("status") != "outgoing" {
		t.Fatalf("gửi lời mời no-chat: %v %v", res, err)
	}
	req, err := p.nf.FriendRequests(e.ctxA2, e.actA2)
	if err != nil || len(friendNames(req, "incoming")) != 1 || friendNames(req, "incoming")[0] != "ZZ a1" {
		t.Fatalf("A2 lời mời tới: %v %v", req, err)
	}
	if _, err := p.nf.AcceptFriendRequest(e.ctxA2, e.actA2, e.a1); err != nil {
		t.Fatal(err)
	}
	fl, err := p.nf.Friends(e.ctxA1, e.actA1)
	if err != nil || len(friendNames(fl, "friends")) != 1 || friendNames(fl, "friends")[0] != "ZZ a2" {
		t.Fatalf("A1 bạn bè: %v %v", fl, err)
	}
	// Không tạo token/thiết bị/phiên chat nào từ thao tác bạn bè
	if n := p.chatCount(t, "chat_devices", "user_id = any($1::bigint[])", []int64{ca1, ca2}); n != 0 {
		t.Errorf("bạn bè Newsfeed không được tạo thiết bị chat: %d", n)
	}
	if n := p.chatCount(t, "chat_refresh_tokens", "device_id in (select id from chat_devices where user_id = any($1::bigint[]))", []int64{ca1, ca2}); n != 0 {
		t.Errorf("bạn bè Newsfeed không được tạo refresh token chat: %d", n)
	}
	// Chat DezonLogin vẫn từ chối vì không có quyền Chat
	var in chat.DezonInput
	in.Device.Platform = "web"
	if _, err := p.chatSvc.DezonLogin(e.ctxA1, e.actA1, in); statusOf(err) != 403 || codeOf(err) != "CHAT_NO_PERM" {
		t.Errorf("DezonLogin không quyền Chat phải CHAT_NO_PERM: %v %s", err, codeOf(err))
	}
	if n := p.chatCount(t, "chat_devices", "user_id = any($1::bigint[])", []int64{ca1, ca2}); n != 0 {
		t.Errorf("DezonLogin bị từ chối không được tạo thiết bị: %d", n)
	}
	// Block: A1 chặn A2; A2 thấy blocked-by-other, không gửi lời mời được; A1 thấy blocked-by-self
	if _, err := p.nf.BlockUser(e.ctxA1, e.actA1, e.a2); err != nil {
		t.Fatal(err)
	}
	st, err := p.nf.FriendStatus(e.ctxA2, e.actA2, e.a1)
	if err != nil || st.Val("status") != "blocked-by-other" {
		t.Errorf("A2 status: %v %v", st, err)
	}
	st, err = p.nf.FriendStatus(e.ctxA1, e.actA1, e.a2)
	if err != nil || st.Val("status") != "blocked-by-self" {
		t.Errorf("A1 status: %v %v", st, err)
	}
	if _, err := p.nf.SendFriendRequest(e.ctxA2, e.actA2, e.a1); statusOf(err) != 403 || !strings.Contains(err.Error(), "Không thể gửi lời mời") {
		t.Errorf("bị chặn gửi lời mời phải 403 chung: %v", err)
	}
	if _, err := p.nf.UnblockUser(e.ctxA1, e.actA1, e.a2); err != nil {
		t.Fatal(err)
	}
	// A3 chưa có danh tính Chat: đọc bạn bè/trạng thái không ghi DB, trả rỗng/none; kể cả khi có OTP account trùng email.
	var a3 string
	if err := e.pool.QueryRow(ctx, `insert into users(username, full_name, password_hash, role, is_active, company_id, email)
		values ($1, 'ZZ A3', 'x', 'staff', true, $2::uuid, $3) returning id::text`, e.tag+"-a3", e.coA, e.tag+"a3@zz.vn").Scan(&a3); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `insert into chat_users(display_name, email) values ('ZZ OTP', $1)`, e.tag+"a3@zz.vn"); err != nil {
		t.Fatal(err)
	}
	actA3 := &actor.Actor{UID: a3, U: e.tag + "-a3", R: "staff", CT: e.coA}
	ctxA3 := tenant.With(context.Background(), tenant.Ctx{UID: a3, Role: "staff", CongTyID: e.coA})
	nf3 := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA, e.coB}},
		Access: fakeAccess{a3: {"view"}}, Users: p.usersSvc, Directory: p.usersSvc, HRDirectory: p.hrSvc,
		Friends: p.chatSvc.RelationPort(), ChatGroups: p.chatSvc.RelationPort(), Media: NewLocalMediaStore(t.TempDir())})
	st, err = p.nf.FriendStatus(e.ctxA1, e.actA1, a3)
	if err != nil || st.Val("status") != "none" {
		t.Errorf("A3 chưa identity: status đọc phải none: %v %v", st, err)
	}
	flA3, err := nf3.Friends(ctxA3, actA3)
	if err != nil || len(friendNames(flA3, "friends")) != 0 {
		t.Errorf("A3 Friends đọc phải rỗng: %v %v", flA3, err)
	}
	rqA3, err := nf3.FriendRequests(ctxA3, actA3)
	if err != nil || len(friendNames(rqA3, "incoming")) != 0 || len(friendNames(rqA3, "outgoing")) != 0 {
		t.Errorf("A3 FriendRequests đọc phải rỗng: %v %v", rqA3, err)
	}
	blA3, err := nf3.Blocks(ctxA3, actA3)
	if err != nil || len(friendNames(blA3, "blocks")) != 0 {
		t.Errorf("A3 Blocks đọc phải rỗng: %v %v", blA3, err)
	}
	if n := p.chatCount(t, "chat_users", "qs_user_id = $1::uuid", a3); n != 0 {
		t.Errorf("đọc bạn bè/trạng thái không được tạo danh tính chat cho A3: %d", n)
	}
	// Thao tác ghi đầu tiên (gửi lời mời) mới ensure identity Chat chờ onboarding; không đụng OTP account trùng email.
	res, err = p.nf.SendFriendRequest(e.ctxA1, e.actA1, a3)
	if err != nil || res.Val("status") != "outgoing" {
		t.Fatalf("A1 mời A3 chưa identity: %v %v", res, err)
	}
	if n := p.chatCount(t, "chat_users", "qs_user_id = $1::uuid", a3); n != 1 {
		t.Errorf("A3 phải có đúng 1 danh tính chat: %d", n)
	}
	if n := p.chatCount(t, "chat_users", "qs_user_id = $1::uuid and onboarding_pending", a3); n != 1 {
		t.Errorf("A3 identity phải chờ onboarding: %d", n)
	}
	if n := p.chatCount(t, "chat_users", "email = $1 and qs_user_id is null", e.tag+"a3@zz.vn"); n != 1 {
		t.Errorf("không được ghép OTP account trùng email: %d", n)
	}
	if n := p.chatCount(t, "chat_devices", "user_id = (select id from chat_users where qs_user_id = $1::uuid)", a3); n != 0 {
		t.Errorf("ensure không được tạo thiết bị chat: %d", n)
	}
	rqA3, err = nf3.FriendRequests(ctxA3, actA3)
	if err != nil || len(friendNames(rqA3, "incoming")) != 1 || friendNames(rqA3, "incoming")[0] != "ZZ a1" {
		t.Errorf("A3 phải thấy lời mời tới từ A1: %v %v", rqA3, err)
	}
	// A3 chưa được cấp quyền Chat: DezonLogin bị chặn, identity vẫn chờ onboarding, không sinh thiết bị/token
	if _, err := p.chatSvc.DezonLogin(ctxA3, actA3, in); statusOf(err) != 403 || codeOf(err) != "CHAT_NO_PERM" {
		t.Errorf("DezonLogin A3 chưa quyền Chat phải CHAT_NO_PERM: %v %s", err, codeOf(err))
	}
	if n := p.chatCount(t, "chat_users", "qs_user_id = $1::uuid and onboarding_pending", a3); n != 1 {
		t.Errorf("A3 login bị chặn không được hoàn tất onboarding: %d", n)
	}
	// A4 có quyền Chat đăng nhập lần đầu: auto-friend đồng nghiệp đã có chat_user, giữ block cũ
	var a4 string
	if err := e.pool.QueryRow(ctx, `insert into users(username, full_name, password_hash, role, is_active, company_id)
		values ($1, 'ZZ A4', 'x', 'staff', true, $2::uuid) returning id::text`, e.tag+"-a4", e.coA).Scan(&a4); err != nil {
		t.Fatal(err)
	}
	// chặn lại A1-A2 trước khi A4 đăng nhập để kiểm tra block được giữ
	if _, err := p.nf.BlockUser(e.ctxA1, e.actA1, e.a2); err != nil {
		t.Fatal(err)
	}
	actA4 := &actor.Actor{UID: a4, U: e.tag + "-a4", R: "staff", CT: e.coA}
	ctxA4 := tenant.With(context.Background(), tenant.Ctx{UID: a4, Role: "staff", CongTyID: e.coA})
	chatWithA4 := chat.New(chat.Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", ChatJWTSecret: "chat-test-secret", ChatRelationProvision: true}, Users: p.usersSvc, Access: chatAccess{a4: true}})
	if _, err := chatWithA4.DezonLogin(ctxA4, actA4, in); err != nil {
		t.Fatalf("A4 đăng nhập Chat lần đầu: %v", err)
	}
	if n := p.chatCount(t, "chat_users", "qs_user_id = $1::uuid", a4); n != 1 {
		t.Fatalf("A4 phải có đúng 1 tài khoản chat: %d", n)
	}
	// A4 tự kết bạn với A1/A2 (accepted); A1-A2 vẫn blocked, không bị auto-friend ghi đè
	nf4 := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA, e.coB}},
		Access: fakeAccess{e.a1: {"view", "create", "edit", "delete"}, e.a2: {"view", "create", "edit", "delete"},
			a4: {"view"}}, Users: p.usersSvc, Directory: p.usersSvc, HRDirectory: p.hrSvc,
		Friends: p.chatSvc.RelationPort(), ChatGroups: p.chatSvc.RelationPort(), Media: NewLocalMediaStore(t.TempDir())})
	flA4, err := nf4.Friends(ctxA4, actA4)
	if err != nil || len(friendNames(flA4, "friends")) != 2 {
		t.Errorf("A4 auto-friend 2 đồng nghiệp đã onboarding (A1, A2), bỏ qua A3 chờ onboarding: %v %v", flA4, err)
	}
	// Cấp quyền Chat tạm ở service test: A3 đăng nhập lần đầu hoàn tất onboarding, giữ pending A1->A3,
	// giữ accepted A4-A3, tự kết bạn A2, không tạo lại quan hệ đã có.
	chatWithA3 := chat.New(chat.Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", ChatJWTSecret: "chat-test-secret", ChatRelationProvision: true}, Users: p.usersSvc, Access: chatAccess{a3: true}})
	rA3, err := chatWithA3.DezonLogin(ctxA3, actA3, in)
	if err != nil {
		t.Fatalf("A3 đăng nhập Chat lần đầu sau khi cấp quyền: %v", err)
	}
	if n := p.chatCount(t, "chat_users", "qs_user_id = $1::uuid and onboarding_pending", a3); n != 0 {
		t.Errorf("A3 sau login phải hoàn tất onboarding: %d", n)
	}
	if n := p.chatCount(t, "chat_devices", "user_id = $1", rA3.User.ID); n != 1 {
		t.Errorf("A3 login phải có đúng 1 thiết bị: %d", n)
	}
	st, err = p.nf.FriendStatus(e.ctxA1, e.actA1, a3)
	if err != nil || st.Val("status") != "outgoing" {
		t.Errorf("onboarding A3 phải giữ pending A1->A3, không tự chấp nhận: %v %v", st, err)
	}
	st, err = p.nf.FriendStatus(e.ctxA2, e.actA2, a3)
	if err != nil || st.Val("status") != "friends" {
		t.Errorf("onboarding A3 phải auto-friend A2: %v %v", st, err)
	}
	st, err = nf4.FriendStatus(ctxA4, actA4, a3)
	if err != nil || st.Val("status") != "friends" {
		t.Errorf("onboarding A3 giữ accepted A4-A3: %v %v", st, err)
	}
	st, err = p.nf.FriendStatus(e.ctxA1, e.actA1, e.a2)
	if err != nil || st.Val("status") != "blocked-by-self" {
		t.Errorf("block cũ A1-A2 phải được giữ sau auto-friend: %v %v", st, err)
	}
	if _, err := p.nf.UnblockUser(e.ctxA1, e.actA1, e.a2); err != nil {
		t.Fatal(err)
	}
	// chuyển công ty: A2 sang công ty B -> A1 không còn thấy A2 qua bạn bè/status
	if _, err := e.pool.Exec(ctx, `update users set company_id = $1::uuid where id = $2::uuid`, e.coB, e.a2); err != nil {
		t.Fatal(err)
	}
	flAfter, err := p.nf.Friends(e.ctxA1, e.actA1)
	if err != nil || len(friendNames(flAfter, "friends")) != 1 {
		t.Errorf("sau chuyển công ty A1 chỉ còn A4: %v %v", flAfter, err)
	}
	if _, err := p.nf.FriendStatus(e.ctxA1, e.actA1, e.a2); statusOf(err) != 404 {
		t.Errorf("bạn cũ đã chuyển công ty phải 404: %v", err)
	}
}

func TestProfileDirectoryHRAllowlistDB(t *testing.T) {
	p := newPhase5Env(t)
	e := p.dbEnv
	ctx := context.Background()
	// users.department text + HR employee/unit allowlist
	if _, err := e.pool.Exec(ctx, `update users set department = 'Phòng QS' where id = $1::uuid`, e.a1); err != nil {
		t.Fatal(err)
	}
	var empID int64
	if err := e.pool.QueryRow(ctx, `insert into hr_org_units(company_id, unit_key, label, unit_name, unit_kind)
		values ($1::uuid, $2, 'Phòng QS', 'Phòng Quản lý khối lượng', 'dept') returning id`, e.coA, strings.ReplaceAll(e.tag, "-", "")+"qs").Scan(&empID); err != nil {
		t.Fatal(err)
	}
	_ = empID
	if _, err := e.pool.Exec(ctx, `insert into hr_employees(company_id, employee_code, full_name, dept_key, job_title, employment_status, join_date, user_id, salary_vnd)
		values ($1::uuid, $2, 'ZZ A1', $3, 'Kỹ sư QS', 'active', '2026-01-01', $4::uuid, 99999999)`,
		e.coA, e.tag+"nv1", strings.ReplaceAll(e.tag, "-", "")+"qs", e.a1); err != nil {
		t.Fatal(err)
	}
	prof, err := p.nf.Profile(e.ctxA2, e.actA2, e.a1)
	if err != nil {
		t.Fatal(err)
	}
	pr := prof.Val("profile").(*omap.Map)
	if pr.Val("name") != "ZZ a1" || pr.Val("department") != "Phòng QS" || pr.Val("jobTitle") != "Kỹ sư QS" ||
		pr.Val("orgUnit") != "Phòng Quản lý khối lượng" {
		t.Errorf("profile allowlist: %v", pr)
	}
	for _, forbidden := range []string{"email", "phone", "salary", "perms", "password", "role"} {
		if pr.Has(forbidden) {
			t.Errorf("profile lộ trường không được phép %s: %v", forbidden, pr)
		}
	}
	// người không có hồ sơ HR -> ẩn trường
	profA2, err := p.nf.Profile(e.ctxA1, e.actA1, e.a2)
	if err != nil || profA2.Val("profile").(*omap.Map).Val("jobTitle") != "" || profA2.Val("profile").(*omap.Map).Val("orgUnit") != "" {
		t.Errorf("A2 thiếu HR phải để trống: %v %v", profA2, err)
	}
	// khác công ty / đã khoá -> 404
	if _, err := p.nf.Profile(e.ctxA1, e.actA1, e.b1); statusOf(err) != 404 {
		t.Errorf("profile công ty khác phải 404: %v", err)
	}
	if _, err := e.pool.Exec(ctx, `update users set is_active = false where id = $1::uuid`, e.a2); err != nil {
		t.Fatal(err)
	}
	if _, err := p.nf.Profile(e.ctxA1, e.actA1, e.a2); statusOf(err) != 404 {
		t.Errorf("profile tài khoản khoá phải 404: %v", err)
	}
	// directory chỉ người đang hoạt động cùng công ty, allowlist tối thiểu
	dir, err := p.nf.Directory(e.ctxA1, e.actA1, "")
	if err != nil {
		t.Fatal(err)
	}
	people := dir.Val("people").([]any)
	if len(people) != 1 || people[0].(*omap.Map).Val("id") != e.a1 {
		t.Errorf("directory A1 phải chỉ còn A1 active: %v", dir)
	}
	for _, forbidden := range []string{"email", "phone", "perms", "role"} {
		if people[0].(*omap.Map).Has(forbidden) {
			t.Errorf("directory lộ %s", forbidden)
		}
	}
}

func TestGroupChatLinkPermissionNoSyncDB(t *testing.T) {
	p := newPhase5Env(t)
	e := p.dbEnv
	ctx := context.Background()
	// A1 có chat identity + quyền chat + là owner nhóm Chat; A2 không có chat identity
	p.mkChatUser(t, e.a1, "ZZ A1")
	var convID int64
	if err := e.pool.QueryRow(ctx, `insert into chat_conversations(conversation_type, name, created_by)
		values ('group', 'ZZ Chat group', $1) returning id`, p.chatIDs[0]).Scan(&convID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `insert into chat_conversation_members(conversation_id, user_id, member_role)
		values ($1, $2, 'owner')`, convID, p.chatIDs[0]); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = p.pool.Exec(context.Background(), `delete from chat_conversations where id = $1`, convID)
	})
	// Newsfeed group A1 owner
	g, err := p.nf.CreateGroup(e.ctxA1, e.actA1, groupCreateBody(e.tag+" nhóm link", "open"))
	if err != nil {
		t.Fatal(err)
	}
	gid := jsval.ToNumber(groupOf(t, g).Val("id"))
	// A2 là admin nhóm Newsfeed nhưng không có danh tính/quyền Chat -> link bị từ chối 503
	if _, err := e.pool.Exec(ctx, `insert into social_group_members(group_id, user_id, role, status) values ($1, $2::uuid, 'admin', 'active')`, gid, e.a2); err != nil {
		t.Fatal(err)
	}
	if _, err := p.nf.SetGroupChatLink(e.ctxA2, e.actA2, gid, float64(convID), false); statusOf(err) != 403 {
		t.Errorf("A2 chưa quyền Chat link phải 403: %v %s", err, codeOf(err))
	}
	// A1 có quyền chat? chatSvc trong phase5Env dùng Access rỗng nên A1 chưa có quyền chat -> 403
	if _, err := p.nf.SetGroupChatLink(e.ctxA1, e.actA1, gid, float64(convID), false); statusOf(err) != 403 {
		t.Errorf("A1 chưa quyền chat link phải 403: %v", err)
	}
	// bật quyền chat cho A1 ở Chat port mới -> link thành công
	chatAllowed := chat.New(chat.Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", ChatJWTSecret: "chat-test-secret"},
		Users: p.usersSvc, Access: chatAccess{e.a1: true}})
	port := chatAllowed.RelationPort()
	nf2 := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA, e.coB}},
		Access: fakeAccess{e.a1: {"view", "create", "edit", "delete"}, e.a2: {"view", "create", "edit", "delete"}},
		Users:  p.usersSvc, Directory: p.usersSvc, HRDirectory: p.hrSvc, Friends: port, ChatGroups: port, Media: NewLocalMediaStore(t.TempDir())})
	options, err := nf2.GroupChatOptions(e.ctxA1, e.actA1, gid)
	if err != nil || len(options.Val("groups").([]any)) != 1 {
		t.Fatalf("chỉ liệt kê nhóm Chat được quản trị: %v %v", options, err)
	}
	before := p.chatCount(t, "chat_conversation_members", "conversation_id = $1", convID)
	linked, err := nf2.SetGroupChatLink(e.ctxA1, e.actA1, gid, float64(convID), false)
	if err != nil || jsval.Str(groupOf(t, linked).Val("chatConversationId")) != jsval.Str(float64(convID)) {
		t.Fatalf("link nhóm Chat: %v %v", linked, err)
	}
	options, err = nf2.GroupChatOptions(e.ctxA1, e.actA1, gid)
	if err != nil || jsval.Str(options.Val("linkedId")) != jsval.Str(float64(convID)) {
		t.Fatalf("phải nhận liên kết khi có quyền Chat: %v %v", options, err)
	}
	if after := p.chatCount(t, "chat_conversation_members", "conversation_id = $1", convID); after != before {
		t.Errorf("link không được đổi thành viên Chat: %d -> %d", before, after)
	}
	// A2 (admin Newsfeed, không phải chat admin) vẫn bị từ chối kể cả khi A2 có chat identity+quyền
	// gắn chat identity cho A2, chatAccess A2 true nhưng member role 'member'
	var ca2 int64
	if err := e.pool.QueryRow(ctx, `insert into chat_users(qs_user_id, qs_company_id, display_name)
		values ($1::uuid, (select company_id from users where id=$1::uuid), 'ZZ A2') returning id`, e.a2).Scan(&ca2); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = p.pool.Exec(context.Background(), `delete from chat_users where id = $1`, ca2) })
	if _, err := e.pool.Exec(ctx, `insert into chat_conversation_members(conversation_id, user_id, member_role) values ($1, $2, 'member')`, convID, ca2); err != nil {
		t.Fatal(err)
	}
	chatA2 := chat.New(chat.Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", ChatJWTSecret: "chat-test-secret"},
		Users: p.usersSvc, Access: chatAccess{e.a2: true}})
	nfA2 := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA}},
		Access: fakeAccess{e.a2: {"view", "create", "edit", "delete"}}, Users: p.usersSvc, Directory: p.usersSvc, HRDirectory: p.hrSvc,
		Friends: chatA2.RelationPort(), ChatGroups: chatA2.RelationPort(), Media: NewLocalMediaStore(t.TempDir())})
	a2Options, err := nfA2.GroupChatOptions(e.ctxA2, e.actA2, gid)
	if err != nil || len(a2Options.Val("groups").([]any)) != 0 || a2Options.Val("linkedId") != nil {
		t.Fatalf("không lộ nhóm Chat cho thành viên thường: %v %v", a2Options, err)
	}
	visibleGroup, err := nfA2.GetGroup(e.ctxA2, e.actA2, gid)
	if err != nil || groupOf(t, visibleGroup).Val("chatConversationId") != nil {
		t.Fatalf("không lộ mã nhóm Chat trong thông tin nhóm Newsfeed: %v %v", visibleGroup, err)
	}
	var otherConv int64
	if err := e.pool.QueryRow(ctx, `insert into chat_conversations(conversation_type, name, created_by)
		values ('group', 'ZZ nhóm khác', $1) returning id`, ca2).Scan(&otherConv); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `insert into chat_conversation_members(conversation_id, user_id, member_role)
		values ($1, $2, 'owner')`, otherConv, ca2); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = p.pool.Exec(context.Background(), `delete from chat_conversations where id = $1`, otherConv)
	})
	if _, err := nfA2.SetGroupChatLink(e.ctxA2, e.actA2, gid, float64(otherConv), false); statusOf(err) != 403 {
		t.Errorf("không được thay liên kết cũ nếu không quản trị nhóm Chat cũ: %v", err)
	}
	if _, err := nfA2.SetGroupChatLink(e.ctxA2, e.actA2, gid, float64(convID), false); statusOf(err) != 403 {
		t.Errorf("thành viên thường nhóm Chat link phải 403: %v", err)
	}
	// A1 bỏ link -> null, thành viên Chat không đổi
	unlinked, err := nf2.SetGroupChatLink(e.ctxA1, e.actA1, gid, 0, true)
	if err != nil || groupOf(t, unlinked).Val("chatConversationId") != nil {
		t.Errorf("unlink: %v %v", unlinked, err)
	}
	if after := p.chatCount(t, "chat_conversation_members", "conversation_id = $1", convID); after != before+1 {
		// chỉ tăng 1 do test thêm A2 member; link/unlink không đổi
		t.Errorf("unlink không được đổi thành viên Chat: %d -> %d", before, after)
	}
}
