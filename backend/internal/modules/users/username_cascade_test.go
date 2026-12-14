package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Đổi tên đăng nhập kéo theo dữ liệu các module (chỉ bản Go, 2026-12-11).

type renamerSpy struct {
	name  string
	calls *[]string
	err   error
}

func (r renamerSpy) RenameUsername(_ context.Context, ct any, oldName, newName string) error {
	*r.calls = append(*r.calls, fmt.Sprintf("%s:%s:%s>%s", r.name, jsval.ToString(ct), oldName, newName))
	return r.err
}

func TestCascadeUsername(t *testing.T) {
	var calls []string
	boom := errors.New("boom")
	s := &Service{repo: &sfxRepo{}}
	s.AddUsernameRenamer(renamerSpy{"a", &calls, nil})
	s.AddUsernameRenamer(nil) // bỏ qua
	s.AddUsernameRenamer(renamerSpy{"b", &calls, boom})
	s.AddUsernameRenamer(renamerSpy{"c", &calls, nil})
	if err := s.CascadeUsername(context.Background(), "c1", "x.decox", "y.decox"); !errors.Is(err, boom) {
		t.Errorf("lỗi %v, muốn boom", err)
	}
	if want := []string{"a:c1:x.decox>y.decox", "b:c1:x.decox>y.decox"}; fmt.Sprint(calls) != fmt.Sprint(want) {
		t.Errorf("gọi %v, muốn %v (dừng ở lỗi đầu tiên)", calls, want)
	}
	for _, c := range []struct {
		ct       any
		old, new string
	}{{nil, "x", "y"}, {"", "x", "y"}, {"c1", "x", "x"}, {"c1", "", "y"}, {"c1", "x", ""}} {
		calls = nil
		if err := s.CascadeUsername(context.Background(), c.ct, c.old, c.new); err != nil || len(calls) != 0 {
			t.Errorf("%v %q>%q: lỗi %v, gọi %v; muốn không làm gì", c.ct, c.old, c.new, err, calls)
		}
	}

	rec := &forgetRec{}
	s.SetSessionInvalidator(rec)
	s.ForgetUserSession("u9")
	if fmt.Sprint(rec.uids) != "[u9]" {
		t.Errorf("ForgetUserSession: %v", rec.uids)
	}
}

func TestAdminUpdateUserCascade(t *testing.T) {
	actx, adm, sctx, sup := sfxActors()
	cases := []struct {
		n      string
		ctx    context.Context
		fields *omap.Map
		want   []string // lời gọi renamer (một renamer tên "m")
	}{
		{"admin đổi tên", actx, omap.Of("username", "dung2"), []string{"m:c1:dung.decox>dung2.decox"}},
		// chuyển công ty: đổi tên trong dữ liệu của công ty CŨ (c1), nơi dữ liệu tài khoản đã tạo vẫn ở lại
		{"super chuyển công ty", sctx, omap.Of("congTyId", "c2"), []string{"m:c1:dung.decox>dung.decox2"}},
		{"chỉ sửa họ tên", actx, omap.Of("hoTen", "D"), nil},
		{"gửi lại đúng tên", actx, omap.Of("username", "dung.decox", "hoTen", "D"), nil},
		{"chuyển sang công ty không có mã: giữ tên", sctx, omap.Of("congTyId", "c3"), nil},
	}
	for _, c := range cases {
		s, r := sfxSvc()
		var calls []string
		s.AddUsernameRenamer(renamerSpy{"m", &calls, nil})
		a := adm
		if c.ctx == sctx {
			a = sup
		}
		if _, err := s.AdminUpdateUser(c.ctx, a, "n1", c.fields); err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		if fmt.Sprint(calls) != fmt.Sprint(c.want) {
			t.Errorf("%s: gọi %v, muốn %v", c.n, calls, c.want)
		}
		if len(r.patches) != 1 {
			t.Errorf("%s: ghi users %d lần, muốn 1", c.n, len(r.patches))
		}
	}

	// renamer lỗi -> trả đúng lỗi đó, không ghi users, không xoá đệm phiên, không ghi nhật ký
	s, r := sfxSvc()
	rec := &forgetRec{}
	s.SetSessionInvalidator(rec)
	var calls []string
	boom := errors.New("boom")
	s.AddUsernameRenamer(renamerSpy{"m", &calls, boom})
	if _, err := s.AdminUpdateUser(actx, adm, "n1", omap.Of("username", "dung2", "hoTen", "D")); !errors.Is(err, boom) {
		t.Errorf("renamer lỗi: %v, muốn boom", err)
	}
	if len(r.patches) != 0 || len(rec.uids) != 0 || len(r.audits) != 0 {
		t.Errorf("renamer lỗi mà vẫn ghi: users %d, quên phiên %d, nhật ký %d", len(r.patches), len(rec.uids), len(r.audits))
	}
}

// logRename: listener đổi tên hiển thị, ghi "L:công ty|username|tên cũ|tên mới|số lần đã ghi users" vào cùng nhật ký với
// renamer để kiểm thứ tự (renamer -> ghi users -> listener).
type logRename struct {
	log *[]string
	r   *sfxRepo
	err error
}

func (l *logRename) UserRenamed(_ context.Context, ct any, username, oldName, newName string) error {
	n := 0
	if l.r != nil {
		n = len(l.r.patches)
	}
	*l.log = append(*l.log, fmt.Sprintf("L:%s|%s|%s|%s|%d", jsval.ToString(ct), username, oldName, newName, n))
	return l.err
}

// Tài khoản chưa có họ tên: tên hiển thị = tên đăng nhập -> đổi tên đăng nhập (admin sửa) thì báo listener đổi tên hiển thị
// trong CÙNG transaction, sau renamer và sau khi ghi users, username = tên mới; lỗi -> huỷ. Đổi cùng họ tên khác rỗng -> chỉ
// luồng đổi họ tên sẵn có (notifyRename) báo, một lần.
func TestAdminUpdateUserShownName(t *testing.T) {
	actx, adm, sctx, sup := sfxActors()
	cases := []struct {
		n      string
		ctx    context.Context
		hoTen  any // họ tên đang lưu của n1 (nil = không có cột)
		fields *omap.Map
		want   []string
	}{
		{"chưa có họ tên", actx, nil, omap.Of("username", "dung2"),
			[]string{"m:c1:dung.decox>dung2.decox", "L:c1|dung2.decox|dung.decox|dung2.decox|1"}},
		{"họ tên toàn khoảng trắng", actx, "  ", omap.Of("username", "dung2"),
			[]string{"m:c1:dung.decox>dung2.decox", "L:c1|dung2.decox|dung.decox|dung2.decox|1"}},
		{"gửi kèm họ tên rỗng", actx, "", omap.Of("username", "dung2", "hoTen", " "),
			[]string{"m:c1:dung.decox>dung2.decox", "L:c1|dung2.decox|dung.decox|dung2.decox|1"}},
		// chuyển công ty: tên hiển thị đổi ở công ty CŨ, như renamer
		{"super chuyển công ty", sctx, nil, omap.Of("congTyId", "c2"),
			[]string{"m:c1:dung.decox>dung.decox2", "L:c1|dung.decox2|dung.decox|dung.decox2|1"}},
		{"đã có họ tên: tên hiển thị không đổi", actx, "Dũng", omap.Of("username", "dung2"),
			[]string{"m:c1:dung.decox>dung2.decox"}},
		// đặt họ tên cùng lúc: chỉ notifyRename (sau khi lưu) báo một lần, username = tên MỚI, tên cũ = tên đăng nhập CŨ (tên
		// hiển thị trước khi sửa), tên mới = họ tên
		{"đổi cả họ tên", actx, nil, omap.Of("username", "dung2", "hoTen", "Dũng"),
			[]string{"m:c1:dung.decox>dung2.decox", "L:c1|dung2.decox|dung.decox|Dũng|1"}},
		{"đã có họ tên, đổi cả hai", actx, "Dũng", omap.Of("username", "dung2", "hoTen", "Dũng B"),
			[]string{"m:c1:dung.decox>dung2.decox", "L:c1|dung2.decox|Dũng|Dũng B|1"}},
		{"không đổi tên đăng nhập", actx, nil, omap.Of("phongBan", "KD"), nil},
	}
	for _, c := range cases {
		s, r := sfxSvc()
		if c.hoTen != nil {
			r.users["n1"].Set("ho_ten", c.hoTen)
		}
		var log []string
		s.AddUsernameRenamer(renamerSpy{"m", &log, nil})
		s.SetRenameListener(&logRename{log: &log, r: r})
		a := adm
		if c.ctx == sctx {
			a = sup
		}
		if _, err := s.AdminUpdateUser(c.ctx, a, "n1", c.fields); err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		ok := len(log) == len(c.want)
		for i := 0; ok && i < len(log); i++ {
			if w, tail := strings.CutPrefix(c.want[i], "~"); tail {
				ok = strings.HasPrefix(log[i], "L:") && strings.HasSuffix(log[i], w)
			} else {
				ok = log[i] == w
			}
		}
		if !ok {
			t.Errorf("%s: gọi %v, muốn %v", c.n, log, c.want)
		}
	}

	// listener lỗi -> trả đúng lỗi (transaction huỷ), không xoá đệm phiên, không ghi nhật ký
	s, r := sfxSvc()
	rec := &forgetRec{}
	s.SetSessionInvalidator(rec)
	var log []string
	boom := errors.New("boom")
	s.SetRenameListener(&logRename{log: &log, r: r, err: boom})
	if _, err := s.AdminUpdateUser(actx, adm, "n1", omap.Of("username", "dung2")); !errors.Is(err, boom) {
		t.Errorf("listener lỗi: %v, muốn boom", err)
	}
	if len(rec.uids) != 0 || len(r.audits) != 0 {
		t.Errorf("listener lỗi mà vẫn quên phiên %d, ghi nhật ký %d", len(rec.uids), len(r.audits))
	}
}

// errUsersRepo: UsersByUsername lỗi.
type errUsersRepo struct {
	Repository
	err error
}

func (r errUsersRepo) UsersByUsername(context.Context, string) ([]*omap.Map, error) {
	return nil, r.err
}

// CascadeUsername (companies đổi mã công ty): tự đọc họ tên của tài khoản trong đúng công ty (theo tên mới - dòng users đã đổi
// trước, không có thì tên cũ); chưa có họ tên -> báo listener sau renamer; lỗi đọc / lỗi listener -> trả lỗi.
func TestCascadeUsernameShownName(t *testing.T) {
	cases := []struct {
		n     string
		user  *omap.Map // dòng users duy nhất trong kho giả
		lerr  error
		want  []string
		wantE bool
	}{
		{"dòng đã mang tên mới", omap.Of("id", "u1", "username", "an.y", "cong_ty_id", "c1"), nil,
			[]string{"m:c1:an.x>an.y", "L:c1|an.y|an.x|an.y|0"}, false},
		{"dòng còn tên cũ", omap.Of("id", "u1", "username", "an.x", "ho_ten", " ", "cong_ty_id", "c1"), nil,
			[]string{"m:c1:an.x>an.y", "L:c1|an.y|an.x|an.y|0"}, false},
		{"có họ tên", omap.Of("id", "u1", "username", "an.y", "ho_ten", "An", "cong_ty_id", "c1"), nil,
			[]string{"m:c1:an.x>an.y"}, false},
		{"tài khoản ở công ty khác", omap.Of("id", "u1", "username", "an.y", "cong_ty_id", "c2"), nil,
			[]string{"m:c1:an.x>an.y"}, false},
		{"listener lỗi", omap.Of("id", "u1", "username", "an.y", "cong_ty_id", "c1"), errors.New("boom"),
			[]string{"m:c1:an.x>an.y", "L:c1|an.y|an.x|an.y|0"}, true},
	}
	for _, c := range cases {
		var log []string
		s := &Service{repo: &sfxRepo{users: map[string]*omap.Map{"u1": c.user}}}
		s.AddUsernameRenamer(renamerSpy{"m", &log, nil})
		s.SetRenameListener(&logRename{log: &log, err: c.lerr})
		err := s.CascadeUsername(context.Background(), "c1", "an.x", "an.y")
		if (err != nil) != c.wantE || (c.wantE && !errors.Is(err, c.lerr)) {
			t.Errorf("%s: lỗi %v", c.n, err)
		}
		if fmt.Sprint(log) != fmt.Sprint(c.want) {
			t.Errorf("%s: gọi %v, muốn %v", c.n, log, c.want)
		}
	}

	// đọc users lỗi -> trả lỗi, không báo listener
	var log []string
	boom := errors.New("đọc lỗi")
	s := &Service{repo: errUsersRepo{err: boom}}
	s.SetRenameListener(&logRename{log: &log})
	if err := s.CascadeUsername(context.Background(), "c1", "an.x", "an.y"); !errors.Is(err, boom) || len(log) != 0 {
		t.Errorf("đọc lỗi: %v, gọi %v", err, log)
	}
	// tên như nhau / công ty rỗng -> không đọc, không báo
	for _, ct := range []any{nil, ""} {
		if err := s.CascadeUsername(context.Background(), ct, "an.x", "an.y"); err != nil || len(log) != 0 {
			t.Errorf("công ty %v: lỗi %v, gọi %v", ct, err, log)
		}
	}
	if err := s.CascadeUsername(context.Background(), "c1", "an.x", "an.x"); err != nil || len(log) != 0 {
		t.Errorf("tên như nhau: lỗi %v, gọi %v", err, log)
	}
}

// Tên đăng nhập duy nhất toàn hệ thống, luật ẩn giá tra người tạo -> tên hiện tại ở MỌI công ty: renamer chạy cho TỪNG công
// ty (công ty của tài khoản trước, bỏ id rỗng / trùng; mọi renamer của một công ty rồi mới sang công ty sau); tên hiển thị
// chỉ đổi trong công ty của tài khoản; đọc danh sách công ty lỗi -> trả lỗi, không gọi renamer; không có renamer -> không đọc.
func TestCascadeUsernameAllCompanies(t *testing.T) {
	var log []string
	r := &sfxRepo{users: map[string]*omap.Map{"u1": omap.Of("id", "u1", "username", "an.y", "cong_ty_id", "c1")},
		cts: []any{"c2", "c1", "", nil, "c3", "c2"}}
	s := &Service{repo: r}
	s.AddUsernameRenamer(renamerSpy{"a", &log, nil})
	s.AddUsernameRenamer(renamerSpy{"b", &log, nil})
	s.SetRenameListener(&logRename{log: &log})
	if err := s.CascadeUsername(context.Background(), "c1", "an.x", "an.y"); err != nil {
		t.Fatal(err)
	}
	want := []string{"a:c1:an.x>an.y", "b:c1:an.x>an.y", "a:c2:an.x>an.y", "b:c2:an.x>an.y", "a:c3:an.x>an.y", "b:c3:an.x>an.y",
		"L:c1|an.y|an.x|an.y|0"}
	if fmt.Sprint(log) != fmt.Sprint(want) {
		t.Errorf("gọi %v, muốn %v", log, want)
	}

	log = nil
	boom := errors.New("đọc công ty lỗi")
	r.ctsErr = boom
	if err := s.CascadeUsername(context.Background(), "c1", "an.x", "an.y"); !errors.Is(err, boom) || len(log) != 0 {
		t.Errorf("đọc công ty lỗi: %v, gọi %v", err, log)
	}
	if err := (&Service{repo: r}).cascadeRenamers(context.Background(), "c1", "an.x", "an.y"); err != nil {
		t.Errorf("không có renamer mà vẫn đọc công ty: %v", err)
	}
}

// AdminUpdateUser: đổi tên đăng nhập -> renamer chạy ở mọi công ty (công ty cũ của tài khoản trước), kể cả super chuyển
// công ty và tài khoản super chưa thuộc công ty nào (dữ liệu super tạo có thể ở công ty bất kỳ).
func TestAdminUpdateUserCascadeAllCompanies(t *testing.T) {
	actx, adm, sctx, sup := sfxActors()
	cases := []struct {
		n      string
		ctx    context.Context
		a      bool // true = super sửa
		id     string
		fields *omap.Map
		want   []string
	}{
		{"admin đổi tên", actx, false, "n1", omap.Of("username", "dung2"),
			[]string{"m:c1:dung.decox>dung2.decox", "m:c2:dung.decox>dung2.decox", "m:c3:dung.decox>dung2.decox"}},
		{"super chuyển công ty", sctx, true, "n1", omap.Of("congTyId", "c2"),
			[]string{"m:c1:dung.decox>dung.decox2", "m:c2:dung.decox>dung.decox2", "m:c3:dung.decox>dung.decox2"}},
		{"super không công ty đổi tên", sctx, true, "s0", omap.Of("username", "sbb"),
			[]string{"m:c2:sa0>sbb", "m:c1:sa0>sbb", "m:c3:sa0>sbb"}},
	}
	for _, c := range cases {
		s, r := sfxSvc()
		r.cts = []any{"c2", "c1", "c3"}
		r.users["s0"] = omap.Of("id", "s0", "username", "sa0", "role", "super")
		var calls []string
		s.AddUsernameRenamer(renamerSpy{"m", &calls, nil})
		a := adm
		if c.a {
			a = sup
		}
		if _, err := s.AdminUpdateUser(c.ctx, a, c.id, c.fields); err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		if fmt.Sprint(calls) != fmt.Sprint(c.want) {
			t.Errorf("%s: gọi %v, muốn %v", c.n, calls, c.want)
		}
	}
}

// UsernameFree (companies hỏi trước khi đổi đuôi tên): tên của tài khoản bất kỳ -> 409 câu trùng sẵn có; tên của tài khoản
// đã xoá còn là người tạo -> 409 câu sẵn có; lỗi đọc -> trả lỗi; tên trống -> nil.
func TestUsernameFree(t *testing.T) {
	r := newSfxRepo()
	s := &Service{repo: r, access: creatorChecker{fakeGranter: &fakeGranter{}, used: map[string]bool{"cu.decox": true}}}
	ctx := context.Background()
	if err := s.UsernameFree(ctx, "lan.decox2"); errStr(err) != msgUsernameDup("lan.decox2") {
		t.Errorf("trùng tài khoản công ty khác: %v", err)
	} else if st, _ := apperr.Status(err); st != 409 {
		t.Errorf("trùng tài khoản: mã %d, muốn 409", st)
	}
	err := s.UsernameFree(ctx, "cu.decox")
	if st, _ := apperr.Status(err); st != 409 || errStr(err) != `Tên đăng nhập "cu.decox`+msgCreatorName {
		t.Errorf("còn là người tạo: %d %v", st, err)
	}
	if err := s.UsernameFree(ctx, "moi.decox"); err != nil {
		t.Errorf("tên trống: %v", err)
	}
	boom := errors.New("đọc lỗi")
	if err := (&Service{repo: errUsersRepo{err: boom}}).UsernameFree(ctx, "moi.decox"); !errors.Is(err, boom) {
		t.Errorf("đọc lỗi: %v", err)
	}
	cc := creatorChecker{fakeGranter: &fakeGranter{}, err: boom}
	if err := (&Service{repo: r, access: cc}).UsernameFree(ctx, "moi.decox"); !errors.Is(err, boom) {
		t.Errorf("đọc người tạo lỗi: %v", err)
	}
}
