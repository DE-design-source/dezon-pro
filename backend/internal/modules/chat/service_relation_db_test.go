package chat

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/contracts"
)

func TestRelationEnsureReadOnlyAndOnboardingDB(t *testing.T) {
	d := newDezonEnv(t)
	ctx := context.Background()
	co := d.company()
	a := d.qsUser(co, "staff", "boc", "Nhân viên A")
	b := d.qsUser(co, "staff", "boc", "Nhân viên B")
	aid, bid := a.UID.(string), b.UID.(string)
	port := d.s.RelationPort()

	// Đọc trạng thái/danh sách khi chưa có chat identity: không ghi chat_users, trả none/rỗng.
	st, err := port.FriendStatus(ctx, aid, co, bid)
	if err != nil || st != "none" {
		t.Fatalf("status đọc: %q %v", st, err)
	}
	self, err := port.FriendStatus(ctx, aid, co, aid)
	if err != nil || self != "self" {
		t.Fatalf("status self: %q %v", self, err)
	}
	if fl, err := port.Friends(ctx, aid, co); err != nil || len(fl) != 0 {
		t.Fatalf("Friends đọc: %v %v", fl, err)
	}
	if in, out, err := port.FriendRequests(ctx, aid, co); err != nil || len(in) != 0 || len(out) != 0 {
		t.Fatalf("FriendRequests đọc: %v %v %v", in, out, err)
	}
	if bl, err := port.Blocks(ctx, aid, co); err != nil || len(bl) != 0 {
		t.Fatalf("Blocks đọc: %v %v", bl, err)
	}
	var n int
	if err := d.pool.QueryRow(ctx, `select count(*) from chat_users where qs_user_id = any($1::uuid[])`, []string{aid, bid}).Scan(&n); err != nil || n != 0 {
		t.Fatalf("đọc không được tạo identity: %d %v", n, err)
	}

	// OTP account trùng email không bị ghép; ensure tạo identity mới chờ onboarding, không thiết bị/token/bạn bè.
	otpEmail := d.randEmail()
	var otpID int64
	if err := d.pool.QueryRow(ctx, `insert into chat_users(email, display_name) values ($1, 'OTP Test') returning id`, otpEmail).Scan(&otpID); err != nil {
		t.Fatal(err)
	}
	d.track(otpID)
	if _, err := d.pool.Exec(ctx, `update users set email = $2 where id = $1::uuid`, aid, otpEmail); err != nil {
		t.Fatal(err)
	}
	if _, err := port.SendFriendRequest(ctx, aid, co, bid); err != nil {
		t.Fatalf("gửi lời mời chưa identity: %v", err)
	}
	var cuID int64
	var pending bool
	var email *string
	if err := d.pool.QueryRow(ctx, `select id, onboarding_pending, email from chat_users where qs_user_id = $1::uuid`, aid).Scan(&cuID, &pending, &email); err != nil {
		t.Fatal(err)
	}
	d.track(cuID)
	if !pending || email != nil || cuID == otpID {
		t.Fatalf("identity A phải pending, không email, khác OTP: pending=%v email=%v id=%d otp=%d", pending, email, cuID, otpID)
	}
	var bID int64
	if err := d.pool.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, bid).Scan(&bID); err != nil {
		t.Fatal(err)
	}
	d.track(bID)
	if n := d.count(t, `chat_devices where user_id = any($1::bigint[])`, []int64{cuID, bID}); n != 0 {
		t.Fatalf("ensure tạo thiết bị: %d", n)
	}
	if n := d.count(t, `chat_refresh_tokens where device_id in (select id from chat_devices where user_id = any($1::bigint[]))`, []int64{cuID, bID}); n != 0 {
		t.Fatalf("ensure tạo refresh token: %d", n)
	}
	if got := d.status(cuID, bID); got != "pending" {
		t.Fatalf("phải có pending A->B, đang %q", got)
	}
	// A chưa quyền Chat: login bị cấm, vẫn pending, không thiết bị.
	var in DezonInput
	in.Device.Platform = "web"
	if _, err := d.login(a); err == nil || err.Error() != "Tài khoản chưa được cấp quyền Chat. Nhờ quản trị viên cấp quyền." {
		t.Fatalf("login chưa quyền chat: %v", err)
	}
	if n := d.count(t, `chat_devices where user_id = $1`, cuID); n != 0 {
		t.Fatalf("login bị chặn vẫn tạo thiết bị: %d", n)
	}
	if n := d.count(t, `chat_users where id = $1 and onboarding_pending`, cuID); n != 1 {
		t.Fatalf("login bị chặn phải giữ pending: %d", n)
	}
	// Cấp quyền Chat trong DB thử: login lần đầu hoàn tất onboarding, giữ pending A->B (không tự chấp nhận), tạo 1 thiết bị.
	if _, err := d.pool.Exec(ctx, `update users set permissions = 'chat' where id = $1::uuid`, aid); err != nil {
		t.Fatal(err)
	}
	r, err := d.login(a)
	if err != nil {
		t.Fatalf("login sau cấp quyền: %v", err)
	}
	if r.User.ID != cuID || r.DeviceID <= 0 {
		t.Fatalf("login A sai: %+v", r)
	}
	if n := d.count(t, `chat_users where id = $1 and onboarding_pending`, cuID); n != 0 {
		t.Fatalf("onboarding chưa hoàn tất: %d", n)
	}
	if got := d.status(cuID, bID); got != "pending" {
		t.Fatalf("onboarding phải giữ pending A->B, đang %q", got)
	}
	if got := d.status(bID, cuID); got != "" {
		t.Fatalf("onboarding không được tự tạo chiều B->A: %q", got)
	}
	// A unfriend/reject không áp dụng vì còn pending; mở rộng: A accept B -> accepted; unfriend trước lần login sau không tái kết bạn.
	if err := port.AcceptFriendRequest(ctx, bid, co, aid); err != nil {
		t.Fatal(err)
	}
	if err := port.Unfriend(ctx, aid, co, bid); err != nil {
		t.Fatal(err)
	}
	if got := d.status(cuID, bID); got != "" {
		t.Fatalf("sau unfriend phải không còn row: %q", got)
	}
	if _, err := d.login(a); err != nil {
		t.Fatal(err)
	}
	if got := d.status(cuID, bID); got != "" || d.status(bID, cuID) != "" {
		t.Fatalf("login lại không được tái kết bạn sau unfriend: %q/%q", d.status(cuID, bID), d.status(bID, cuID))
	}
	// Identity lịch sử (onboarding_pending false) không tự kết bạn lại khi login.
	c := d.qsUser(co, "staff", "chat", "Lịch sử C")
	cid := c.UID.(string)
	var legID int64
	if err := d.pool.QueryRow(ctx, `insert into chat_users(qs_user_id, qs_company_id, display_name, onboarding_pending)
		values ($1::uuid, $2::uuid, 'Lịch sử C', false) returning id`, cid, co).Scan(&legID); err != nil {
		t.Fatal(err)
	}
	d.track(legID)
	if _, err := d.login(c); err != nil {
		t.Fatal(err)
	}
	if got := d.status(legID, cuID); got != "" || d.status(legID, bID) != "" {
		t.Fatalf("identity lịch sử không được auto-friend: %q/%q", d.status(legID, cuID), d.status(legID, bID))
	}
}

func (d *dezonEnv) count(t *testing.T, tableWhere string, args ...any) int {
	t.Helper()
	var n int
	if err := d.pool.QueryRow(context.Background(), `select count(*) from `+tableWhere, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRelationOnboardingSuppressionBlockPendingUnfriendDB(t *testing.T) {
	d := newDezonEnv(t)
	ctx := context.Background()
	co := d.company()
	existing := d.qsUser(co, "staff", "chat", "Đồng nghiệp cũ")
	old := d.mustLogin(existing)
	port := d.s.RelationPort()

	// 1) Cancel trước login -> không auto-friend lại người đã hủy.
	a := d.qsUser(co, "staff", "chat", "A hủy")
	aid := a.UID.(string)
	if _, err := port.SendFriendRequest(ctx, aid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	if err := port.CancelFriendRequest(ctx, aid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	ra, err := d.login(a)
	if err != nil {
		t.Fatal(err)
	}
	d.track(ra.User.ID)
	if got := d.status(ra.User.ID, old.User.ID); got != "" || d.status(old.User.ID, ra.User.ID) != "" {
		t.Fatalf("cancel trước login bị hồi sinh: %q/%q", d.status(ra.User.ID, old.User.ID), d.status(old.User.ID, ra.User.ID))
	}
	// 2) Pending giữ nguyên khi login (không tự accepted), và block được giữ.
	b := d.qsUser(co, "staff", "chat", "B pending")
	bid := b.UID.(string)
	if _, err := port.SendFriendRequest(ctx, existing.UID.(string), co, bid); err != nil {
		t.Fatal(err)
	}
	rb, err := d.login(b)
	if err != nil {
		t.Fatal(err)
	}
	d.track(rb.User.ID)
	if got := d.status(old.User.ID, rb.User.ID); got != "pending" {
		t.Fatalf("pending phải giữ khi onboarding: %q", got)
	}
	if got := d.status(rb.User.ID, old.User.ID); got != "" {
		t.Fatalf("không được tự accepted chiều ngược: %q", got)
	}
	// 3) Block rồi unblock trước login -> vẫn không auto-friend.
	c := d.qsUser(co, "staff", "chat", "C block")
	cid := c.UID.(string)
	if err := port.Block(ctx, cid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	if err := port.Unblock(ctx, cid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	rc, err := d.login(c)
	if err != nil {
		t.Fatal(err)
	}
	d.track(rc.User.ID)
	if got := d.status(rc.User.ID, old.User.ID); got != "" || d.status(old.User.ID, rc.User.ID) != "" {
		t.Fatalf("block/unblock trước login bị hồi sinh: %q/%q", d.status(rc.User.ID, old.User.ID), d.status(old.User.ID, rc.User.ID))
	}
	// 4) Block trước login được giữ nguyên.
	e := d.qsUser(co, "staff", "chat", "E block giữ")
	eid := e.UID.(string)
	if err := port.Block(ctx, eid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	re, err := d.login(e)
	if err != nil {
		t.Fatal(err)
	}
	d.track(re.User.ID)
	if got := d.status(re.User.ID, old.User.ID); got != "blocked" {
		t.Fatalf("block phải giữ khi onboarding: %q", got)
	}
	// 5) Accepted rồi unfriend trước login -> không tái kết bạn; đồng thời auto-friend người khác chưa suppression.
	f := d.qsUser(co, "staff", "chat", "F unfriend")
	fid := f.UID.(string)
	other := d.qsUser(co, "staff", "chat", "G đồng nghiệp")
	ro := d.mustLogin(other)
	d.track(ro.User.ID)
	if _, err := port.SendFriendRequest(ctx, fid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	if err := port.AcceptFriendRequest(ctx, existing.UID.(string), co, fid); err != nil {
		t.Fatal(err)
	}
	if err := port.Unfriend(ctx, fid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	rf, err := d.login(f)
	if err != nil {
		t.Fatal(err)
	}
	d.track(rf.User.ID)
	if got := d.status(rf.User.ID, old.User.ID); got != "" {
		t.Fatalf("unfriend trước login bị hồi sinh: %q", got)
	}
	if got := d.status(rf.User.ID, ro.User.ID); got != "accepted" {
		t.Fatalf("onboarding vẫn auto-friend người chưa suppression: %q", got)
	}
	// 6) Reject lời mời trước login -> không auto-friend lại người gửi.
	h := d.qsUser(co, "staff", "chat", "H reject")
	hid := h.UID.(string)
	if _, err := port.SendFriendRequest(ctx, existing.UID.(string), co, hid); err != nil {
		t.Fatal(err)
	}
	if err := port.RejectFriendRequest(ctx, hid, co, existing.UID.(string)); err != nil {
		t.Fatal(err)
	}
	rh, err := d.login(h)
	if err != nil {
		t.Fatal(err)
	}
	d.track(rh.User.ID)
	if got := d.status(rh.User.ID, old.User.ID); got != "" || d.status(old.User.ID, rh.User.ID) != "" {
		t.Fatalf("reject trước login bị hồi sinh: %q/%q", d.status(rh.User.ID, old.User.ID), d.status(old.User.ID, rh.User.ID))
	}
}

func TestRelationConcurrencyRollbackCompanyMoveDB(t *testing.T) {
	d := newDezonEnv(t)
	ctx := context.Background()
	co := d.company()
	co2 := d.company()
	base := d.qsUser(co, "staff", "chat", "Base")
	baseR := d.mustLogin(base)
	d.track(baseR.User.ID)

	// Concurrent ensure + login cùng một tài khoản: 1 chat_user, pending hoàn tất, 1 thiết bị.
	u := d.qsUser(co, "staff", "chat", "Concurrent")
	uid := u.UID.(string)
	var wg sync.WaitGroup
	ids := make([]int64, 4)
	errs := make([]error, 4)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ids[i], errs[i] = d.s.ensureRelationIdentity(ctx, uid, co, false)
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		r, err := d.login(u)
		if err == nil {
			d.track(r.User.ID)
			ids[2] = r.User.ID
		}
		errs[2] = err
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		ids[3], errs[3] = d.s.ensureRelationIdentity(ctx, uid, co, false)
	}()
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent %d: %v", i, err)
		}
	}
	if n := d.count(t, `chat_users where qs_user_id = $1::uuid`, uid); n != 1 {
		t.Fatalf("phải 1 chat_user: %d", n)
	}
	var cuID int64
	var pending bool
	if err := d.pool.QueryRow(ctx, `select id, onboarding_pending from chat_users where qs_user_id = $1::uuid`, uid).Scan(&cuID, &pending); err != nil {
		t.Fatal(err)
	}
	d.track(cuID)
	for i := 0; i < 4; i++ {
		if ids[i] != 0 && ids[i] != cuID {
			t.Fatalf("id khác nhau %d != %d", ids[i], cuID)
		}
	}
	if pending {
		t.Fatal("concurrent ensure/login phải hoàn tất onboarding")
	}
	if n := d.count(t, `chat_devices where user_id = $1`, cuID); n != 1 {
		t.Fatalf("phải 1 thiết bị: %d", n)
	}
	if got := d.status(baseR.User.ID, cuID); got != "accepted" {
		t.Fatalf("onboarding concurrent phải auto-friend base: %q", got)
	}

	// Rollback: trigger lỗi chat_devices -> transaction login rollback, pending còn, không device/bạn mới; retry sạch.
	rbUser := d.qsUser(co, "staff", "chat", "Rollback")
	rbUID := rbUser.UID.(string)
	rbID, err := d.s.ensureRelationIdentity(ctx, rbUID, co, false)
	if err != nil {
		t.Fatal(err)
	}
	d.track(rbID)
	suffix := strings.ReplaceAll(newUUID(), "-", "")[:12]
	fn := "zz_chat_fail_" + suffix
	if _, err := d.pool.Exec(ctx, `create function `+fn+`() returns trigger language plpgsql as $$
		begin raise exception 'forced test failure'; end $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.pool.Exec(ctx, `create trigger zz_chat_fail_dev before insert on chat_devices for each row execute function `+fn+`()`); err != nil {
		_, _ = d.pool.Exec(ctx, `drop function `+fn+`()`)
		t.Fatal(err)
	}
	dropFail := func() {
		_, _ = d.pool.Exec(ctx, `drop trigger if exists zz_chat_fail_dev on chat_devices`)
		_, _ = d.pool.Exec(ctx, `drop function if exists `+fn+`()`)
	}
	defer dropFail()
	if _, err := d.login(rbUser); err == nil {
		t.Fatal("login phải lỗi khi trigger chặn chat_devices")
	}
	if n := d.count(t, `chat_users where id = $1 and onboarding_pending`, rbID); n != 1 {
		t.Fatalf("rollback phải giữ pending: %d", n)
	}
	if n := d.count(t, `chat_devices where user_id = $1`, rbID); n != 0 {
		t.Fatalf("rollback không được còn thiết bị: %d", n)
	}
	if got := d.status(rbID, baseR.User.ID); got != "" {
		t.Fatalf("rollback không được giữ bạn bè vừa tạo: %q", got)
	}
	dropFail()
	rbr, err := d.login(rbUser)
	if err != nil {
		t.Fatalf("retry login sau rollback: %v", err)
	}
	d.track(rbr.User.ID)
	if n := d.count(t, `chat_users where id = $1 and onboarding_pending`, rbID); n != 0 {
		t.Fatalf("retry phải hoàn tất onboarding: %d", n)
	}
	if got := d.status(rbID, baseR.User.ID); got != "accepted" {
		t.Fatalf("retry phải auto-friend base: %q", got)
	}

	// Đổi công ty khi pending: chuyển sang co2, login hoàn tất onboarding theo co2 và gỡ bạn cũ co1.
	mover := d.qsUser(co, "staff", "chat", "Mover")
	moverUID := mover.UID.(string)
	mID, err := d.s.ensureRelationIdentity(ctx, moverUID, co, false)
	if err != nil {
		t.Fatal(err)
	}
	d.track(mID)
	if _, err := d.pool.Exec(ctx, `update users set company_id = $2::uuid where id = $1::uuid`, moverUID, co2); err != nil {
		t.Fatal(err)
	}
	otherCo2 := d.qsUser(co2, "staff", "chat", "Đồng nghiệp C2")
	ro2 := d.mustLogin(otherCo2)
	d.track(ro2.User.ID)
	// Tạo sẵn accepted với công ty cũ để kiểm move gỡ.
	if _, err := d.pool.Exec(ctx, `insert into chat_friendships(user_id, friend_id, status) values ($1, $2, 'accepted'), ($2, $1, 'accepted') on conflict do nothing`, mID, baseR.User.ID); err != nil {
		t.Fatal(err)
	}
	mr, err := d.login(mover)
	if err != nil {
		t.Fatalf("login mover: %v", err)
	}
	d.track(mr.User.ID)
	if got := d.status(mID, baseR.User.ID); got != "" {
		t.Fatalf("move phải gỡ accepted công ty cũ: %q", got)
	}
	if got := d.status(mID, ro2.User.ID); got != "accepted" {
		t.Fatalf("move phải auto-friend đồng nghiệp công ty mới: %q", got)
	}
	if n := d.count(t, `chat_users where id = $1 and onboarding_pending`, mID); n != 0 {
		t.Fatalf("move phải hoàn tất onboarding: %d", n)
	}
}

func TestRelationProvisionDisabledDB(t *testing.T) {
	d := newDezonEnv(t)
	ctx := context.Background()
	co := d.company()
	a := d.qsUser(co, "staff", "chat", "Tắt provision A")
	b := d.qsUser(co, "staff", "chat", "Tắt provision B")
	aid, bid := a.UID.(string), b.UID.(string)
	// Flag trống / sai / tắt phải fail closed: Load false, service không tạo identity.
	for _, val := range []string{"", "0", "false", "off", "yes", "invalid"} {
		t.Setenv("CHAT_RELATION_PROVISION", val)
		cfg := config.Load()
		if cfg.ChatRelationProvision {
			t.Fatalf("CHAT_RELATION_PROVISION=%q phải tắt", val)
		}
		off := New(Deps{DB: d.s.db, Cfg: cfg, Users: d.s.users, Access: d.s.access})
		port := off.RelationPort()
		if st, err := port.FriendStatus(ctx, aid, co, bid); err != nil || st != "none" {
			t.Fatalf("đọc khi tắt provision (%q): %q %v", val, st, err)
		}
		if _, err := port.SendFriendRequest(ctx, aid, co, bid); !errors.Is(err, contracts.ErrFriendUnavailable) {
			t.Fatalf("ghi khi tắt provision (%q) phải unavailable: %v", val, err)
		}
		if err := port.Block(ctx, aid, co, bid); !errors.Is(err, contracts.ErrFriendUnavailable) {
			t.Fatalf("block khi tắt provision (%q) phải unavailable: %v", val, err)
		}
		if n := d.count(t, `chat_users where qs_user_id = any($1::uuid[])`, []string{aid, bid}); n != 0 {
			t.Fatalf("tắt provision (%q) không được tạo identity: %d", val, n)
		}
	}
}
