package chat

import (
	"context"
	"errors"
	"testing"

	apperr "qspro-backend/internal/shared/errors"
)

// Đồng nghiệp (service_colleagues.go): chỉ người đang hoạt động cùng công ty, trừ mình; chưa vào Chat -> not_joined;
// công ty khác và tài khoản OTP không thấy.
func TestColleaguesDB(t *testing.T) {
	d := newDezonEnv(t)
	ctx := context.Background()
	co, other := d.company(), d.company()
	a := d.mustLogin(d.qsUser(co, "staff", "chat", "An"))
	b := d.mustLogin(d.qsUser(co, "staff", "chat", "Bình"))
	d.qsUser(co, "staff", "chat", "Cường") // chưa vào Chat
	off := d.qsUser(co, "staff", "chat", "Đã nghỉ")
	if _, err := d.pool.Exec(ctx, `update users set is_active = false where id = $1::uuid`, off.UID); err != nil {
		t.Fatal(err)
	}
	if _, err := d.pool.Exec(ctx, `update users set department = 'Kinh doanh' where id = (select qs_user_id from chat_users where id = $1)`, b.User.ID); err != nil {
		t.Fatal(err)
	}
	x := d.mustLogin(d.qsUser(other, "staff", "chat", "Xuân"))
	otp := d.user("OTP")
	gq := d.qsUser(other, "staff", "chat", "Đã xoá")
	gone := d.mustLogin(gq)
	if _, err := d.pool.Exec(ctx, `delete from users where id = $1::uuid`, gq.UID); err != nil {
		t.Fatal(err)
	}
	for _, f := range []int64{x.User.ID, otp.id, gone.User.ID} {
		if _, err := d.pool.Exec(ctx, `insert into chat_friendships (user_id, friend_id, status) values ($1, $2, 'accepted'), ($2, $1, 'accepted')
			on conflict do nothing`, a.User.ID, f); err != nil {
			t.Fatal(err)
		}
	}

	cs, nj, fs, err := d.s.Colleagues(ctx, a.User.ID)
	if err != nil || len(cs) != 1 || cs[0].ID != b.User.ID || cs[0].Department != "Kinh doanh" || cs[0].Relation != "friend" {
		t.Fatalf("đồng nghiệp của An: %+v %v", cs, err)
	}
	if len(nj) != 1 || nj[0].Name != "Cường" {
		t.Fatalf("chưa vào Chat: %+v", nj)
	}
	// bạn bè khác: chỉ người còn tài khoản Dezon Pro (không OTP, không tài khoản đã xoá, không trùng đồng nghiệp)
	if len(fs) != 1 || fs[0].ID != x.User.ID {
		t.Fatalf("bạn bè khác của An: %+v", fs)
	}
	cs, nj, fs, err = d.s.Colleagues(ctx, x.User.ID)
	if err != nil || len(cs) != 0 || len(nj) != 0 || len(fs) != 1 || fs[0].ID != a.User.ID {
		t.Fatalf("công ty khác không thấy đồng nghiệp của An, chỉ thấy bạn An: %+v %+v %+v %v", cs, nj, fs, err)
	}
	cs, nj, _, err = d.s.Colleagues(ctx, otp.id)
	if err != nil || len(cs) != 0 || len(nj) != 0 {
		t.Fatalf("tài khoản OTP không có đồng nghiệp: %+v %+v %v", cs, nj, err)
	}
}

// Nhắn đồng nghiệp chưa vào Chat (DirectColleague): tạo sẵn đúng một tài khoản chat cho họ (tên Dezon Pro, kết bạn với tôi),
// mở hội thoại 1-1; gọi lại ra cùng hội thoại; họ đăng nhập sau đó dùng lại đúng tài khoản đó. Công ty khác, đã nghỉ,
// tài khoản OTP gọi -> 404; chưa có quyền Chat -> 403; mã sai -> 400.
func TestDirectColleagueDB(t *testing.T) {
	d := newDezonEnv(t)
	ctx := context.Background()
	co, other := d.company(), d.company()
	me := d.mustLogin(d.qsUser(co, "staff", "chat", "An"))
	cq := d.qsUser(co, "staff", "chat", "Cường") // chưa vào Chat
	cqID := cq.UID.(string)
	chatUsers := func(qsID string) (n int64, id int64, name string) {
		t.Helper()
		if err := d.pool.QueryRow(ctx, `select count(*), coalesce(min(id), 0), coalesce(min(display_name), '') from chat_users
			where qs_user_id = $1::uuid`, qsID).Scan(&n, &id, &name); err != nil {
			t.Fatal(err)
		}
		return
	}
	if n, _, _ := chatUsers(cqID); n != 0 {
		t.Fatalf("Cường chưa vào Chat mà đã có %d tài khoản chat", n)
	}

	cv, err := d.s.DirectColleague(ctx, me.User.ID, cqID)
	n, cid, name := chatUsers(cqID)
	if cid != 0 {
		d.track(cid)
	}
	if err != nil {
		t.Fatalf("nhắn Cường: %v", err)
	}
	if n != 1 || name != "Cường" {
		t.Fatalf("tài khoản chat tạo sẵn cho Cường: %d dòng, tên %q", n, name)
	}
	if cv.Type != "direct" || len(cv.Members) != 2 || cv.Peer == nil || cv.Peer.ID != cid {
		t.Fatalf("hội thoại 1-1 với Cường: %+v", cv)
	}
	got := map[int64]bool{}
	for _, m := range cv.Members {
		got[m.UserID] = true
	}
	if !got[me.User.ID] || !got[cid] {
		t.Fatalf("thành viên phải là An và Cường: %+v", cv.Members)
	}
	if d.status(me.User.ID, cid) != "accepted" || d.status(cid, me.User.ID) != "accepted" {
		t.Fatalf("Cường phải là bạn của An hai chiều: %q / %q", d.status(me.User.ID, cid), d.status(cid, me.User.ID))
	}

	cv2, err := d.s.DirectColleague(ctx, me.User.ID, " "+cqID+" ")
	if err != nil || cv2.ID != cv.ID {
		t.Fatalf("gọi lại phải ra cùng hội thoại %d: %+v %v", cv.ID, cv2, err)
	}
	if n, _, _ := chatUsers(cqID); n != 1 {
		t.Fatalf("gọi lại không được tạo thêm tài khoản chat: %d dòng", n)
	}

	// Cường đăng nhập Chat sau đó: dùng lại tài khoản đã tạo sẵn
	if r := d.mustLogin(cq); r.User.ID != cid {
		t.Fatalf("Cường đăng nhập phải ra tài khoản chat %d, ra %d", cid, r.User.ID)
	}
	if n, _, _ := chatUsers(cqID); n != 1 {
		t.Fatalf("đăng nhập không được tạo thêm tài khoản chat: %d dòng", n)
	}

	wantErr := func(what string, err error, status int, msg string) {
		t.Helper()
		var ae *apperr.AppError
		if !errors.As(err, &ae) || ae.Status != status || (msg != "" && ae.Msg != msg) {
			t.Fatalf("%s: lỗi %v, muốn %d %q", what, err, status, msg)
		}
	}
	const notMate = "Không tìm thấy đồng nghiệp này trong công ty"
	x := d.qsUser(other, "staff", "chat", "Xuân")
	_, err = d.s.DirectColleague(ctx, me.User.ID, x.UID.(string))
	wantErr("công ty khác", err, 404, notMate)

	off := d.qsUser(co, "staff", "chat", "Đã nghỉ")
	if _, err := d.pool.Exec(ctx, `update users set is_active = false where id = $1::uuid`, off.UID); err != nil {
		t.Fatal(err)
	}
	_, err = d.s.DirectColleague(ctx, me.User.ID, off.UID.(string))
	wantErr("đã nghỉ", err, 404, notMate)

	noChat := d.qsUser(co, "staff", "boc", "Dũng")
	_, err = d.s.DirectColleague(ctx, me.User.ID, noChat.UID.(string))
	wantErr("chưa có quyền Chat", err, 403, "Người này chưa được cấp quyền Chat nên chưa nhắn được. Nhờ quản trị viên cấp quyền Chat cho họ.")

	_, err = d.s.DirectColleague(ctx, me.User.ID, "khong-phai-uuid")
	wantErr("mã sai", err, 400, "")

	otp := d.user("OTP")
	_, err = d.s.DirectColleague(ctx, otp.id, cqID)
	wantErr("tài khoản OTP gọi", err, 404, notMate)

	// người gọi vừa bị khoá ở Dezon Pro (token chat còn hạn): không nhắn / tạo tài khoản chat cho đồng nghiệp được
	lq := d.qsUser(co, "staff", "chat", "Lan")
	lan := d.mustLogin(lq)
	eq := d.qsUser(co, "staff", "chat", "Em") // chưa vào Chat
	if _, err := d.pool.Exec(ctx, `update users set is_active = false where id = $1::uuid`, lq.UID); err != nil {
		t.Fatal(err)
	}
	_, err = d.s.DirectColleague(ctx, lan.User.ID, eq.UID.(string))
	wantErr("người gọi đã bị khoá", err, 404, notMate)

	for _, q := range []string{x.UID.(string), off.UID.(string), noChat.UID.(string), eq.UID.(string)} {
		if n, _, _ := chatUsers(q); n != 0 {
			t.Fatalf("lỗi thì không được tạo tài khoản chat (%s): %d dòng", q, n)
		}
	}
}
