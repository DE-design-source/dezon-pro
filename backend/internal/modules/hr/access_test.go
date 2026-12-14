package hr

import (
	"context"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Phân quyền HR (rule 28 + vai trò): tài khoản thử zz_hrp_* tạo trong qspro_gotest, xoá sau test.
func TestPhanQuyen(t *testing.T) {
	db, cts := testDB(t)
	sa, ctx, adm := svcAs(db, "admin", "", cts[0])
	cleanShifts(t, sa)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	mkUser := func(name string, ct any) string {
		var id string
		if err := pool.QueryRow(bg, `insert into users (username, full_name, password_hash, role, is_active, company_id, permissions)
			values ($1, $1, 'x', 'staff', true, $2, 'hr') returning id`, name, ct).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(bg, `delete from hr_security_settings where company_id = $1`, cts[0])
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_hrp\_%'`)
	})
	_, _ = pool.Exec(bg, `delete from users where username like 'zz\_hrp\_%'`)
	uM, uE, uX, uB := mkUser("zz_hrp_m", cts[0]), mkUser("zz_hrp_e", cts[0]), mkUser("zz_hrp_x", cts[0]), mkUser("zz_hrp_b", cts[1])
	as := func(uid string) (*Service, *actor.Actor) {
		s, _, a := svcAs(db, "user", "hr", cts[0])
		a.UID = uid
		return s, a
	}
	id := idFn(t)

	if _, err := sa.SaveOrg(ctx, adm, omap.Of("units", []any{omap.Of("key", "zzhrpa", "label", "PA", "type", "dept"), omap.Of("key", "zzhrpb", "label", "PB", "type", "dept")})); err != nil {
		t.Fatal(err)
	}
	m := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrPM", "name", "Trưởng PA", "dept", "zzhrpa", "salary", 30000000.0)))
	e1 := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrPE", "name", "NV PA", "dept", "zzhrpa", "managerId", m, "salary", 15000000.0)))
	e2 := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrPF", "name", "NV PB", "dept", "zzhrpb", "salary", 16000000.0)))
	for _, b := range []*omap.Map{omap.Of("empId", m, "userId", uM, "role", "manager"), omap.Of("empId", e1, "userId", uE, "role", "employee")} {
		if _, err := sa.SetUserRole(ctx, adm, b); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sa.SetUserRole(ctx, adm, omap.Of("empId", e2, "userId", uE)); status(err) != 400 {
		t.Errorf("1 tài khoản gắn 2 hồ sơ phải 400: %v", err)
	}
	if _, err := sa.SetUserRole(ctx, adm, omap.Of("empId", e2, "userId", uB)); status(err) != 400 {
		t.Errorf("gắn tài khoản công ty khác phải 400: %v", err)
	}
	// HRRoleRank (M14.7): hạng vai trò HR theo hồ sơ gắn tài khoản, trong công ty đang làm việc
	for uid, want := range map[string]int{uM: 2, uE: 1, uX: 0, uB: 0, "": 0} {
		if got, err := sa.HRRoleRank(ctx, uid); err != nil || got != want {
			t.Errorf("HRRoleRank(%s) = %d %v, muốn %d", uid, got, err, want)
		}
	}
	_, octx, _ := svcAs(db, "admin", "", cts[1])
	if got, err := sa.HRRoleRank(octx, uM); err != nil || got != 0 {
		t.Errorf("HRRoleRank công ty khác = %d %v", got, err)
	}
	codes := func(st any) map[string]*omap.Map {
		out := map[string]*omap.Map{}
		for _, x := range st.(*omap.Map).Val("employees").([]any) {
			out[jsval.Str(x.(*omap.Map).Val("code"))] = x.(*omap.Map)
		}
		return out
	}

	// tài khoản có tab hr nhưng chưa gắn hồ sơ
	sx, ax := as(uX)
	if _, err := sx.Load(ctx, ax); status(err) != 403 {
		t.Errorf("chưa gắn hồ sơ phải 403: %v", err)
	}

	// nhân viên: hồ sơ đầy đủ chỉ của mình (người khác chỉ thông tin công khai cho sơ đồ tổ chức), tự gửi đơn / chấm GPS cho mình,
	// không duyệt, không làm thay người khác
	se, ae := as(uE)
	st, err := se.Load(ctx, ae)
	if err != nil {
		t.Fatal(err)
	}
	if c := codes(st); c["ZZ_hrPE"] == nil || c["ZZ_hrPE"].Val("salary") != 15000000.0 || c["ZZ_hrPM"] == nil || c["ZZ_hrPM"].Has("salary") || c["ZZ_hrPM"].Has("phone") {
		t.Errorf("nhân viên thấy: %v", c)
	}
	if me := st.(*omap.Map).Val("me").(*omap.Map); me.Val("role") != "employee" || me.Val("employeeId") != e1 {
		t.Errorf("me: %v", me)
	}
	if _, err := se.CreateRequest(ctx, ae, omap.Of("empId", e2, "type", "late", "from", "2031-04-01")); status(err) != 403 {
		t.Errorf("nhân viên gửi đơn cho người khác phải 403: %v", err)
	}
	rq := id(se.CreateRequest(ctx, ae, omap.Of("empId", e1, "type", "late", "from", "2031-04-01")))
	if _, err := se.DecideRequest(ctx, ae, rq, omap.Of("approve", true)); status(err) != 403 {
		t.Errorf("nhân viên duyệt đơn phải 403: %v", err)
	}
	// tự chấm GPS: chỉ hôm nay, giờ theo máy chủ, không chấm vào 2 lần
	se.now = func() time.Time { return time.Date(2031, 4, 1, 1, 5, 0, 0, time.UTC) } // 08:05 giờ VN
	if _, err := se.SaveLogs(ctx, ae, omap.Of("logs", []any{omap.Of("empId", e1, "date", "2031-03-15", "in", "07:00", "source", "gps", "gps", "in", "dist", 0.0)})); status(err) != 400 {
		t.Errorf("tự chấm GPS ngày đã qua phải 400: %v", err)
	}
	if _, err := se.SaveLogs(ctx, ae, omap.Of("logs", []any{omap.Of("empId", e1, "in", "07:00", "source", "gps", "gps", "in", "dist", 20.0)})); err != nil {
		t.Errorf("nhân viên tự chấm GPS: %v", err)
	}
	if _, err := se.SaveLogs(ctx, ae, omap.Of("logs", []any{omap.Of("empId", e1, "in", "07:00", "source", "gps", "gps", "in", "dist", 20.0)})); status(err) != 400 {
		t.Errorf("chấm vào lần 2 phải 400: %v", err)
	}
	if ast, _ := se.AttState(ctx, ae, "2031-04-01", "2031-04-01"); len(ast.(*omap.Map).Val("logs").([]any)) != 1 || ast.(*omap.Map).Val("logs").([]any)[0].(*omap.Map).Val("in") != "08:05" {
		t.Errorf("giờ vào phải theo máy chủ 08:05: %v", ast)
	}
	// chấm ra GPS: gửi out (kèm in cũ như giao diện cũ vẫn được) -> giờ ra theo máy chủ, giờ vào giữ nguyên
	se.now = func() time.Time { return time.Date(2031, 4, 1, 10, 30, 0, 0, time.UTC) } // 17:30 giờ VN
	if _, err := se.SaveLogs(ctx, ae, omap.Of("logs", []any{omap.Of("empId", e1, "in", "08:05", "out", "17:29", "source", "gps", "gps", "in", "dist", 30.0)})); err != nil {
		t.Errorf("chấm ra GPS: %v", err)
	}
	if ast, _ := se.AttState(ctx, ae, "2031-04-01", "2031-04-01"); ast.(*omap.Map).Val("logs").([]any)[0].(*omap.Map).Val("in") != "08:05" || ast.(*omap.Map).Val("logs").([]any)[0].(*omap.Map).Val("out") != "17:30" {
		t.Errorf("chấm ra phải giữ giờ vào 08:05, giờ ra 17:30: %v", ast)
	}
	se.now = func() time.Time { return time.Date(2031, 4, 2, 1, 0, 0, 0, time.UTC) }
	if _, err := se.SaveLogs(ctx, ae, omap.Of("logs", []any{omap.Of("empId", e1, "out", "17:00", "source", "gps", "gps", "in", "dist", 30.0)})); status(err) != 400 {
		t.Errorf("chưa có giờ vào mà chấm ra phải 400: %v", err)
	}
	if _, err := se.SaveLogs(ctx, ae, omap.Of("logs", []any{omap.Of("empId", e1, "date", "2031-04-02", "in", "08:00", "source", "manual")})); status(err) != 403 {
		t.Errorf("nhân viên tự bổ sung giờ (manual) phải 403: %v", err)
	}
	if _, err := se.SaveOrg(ctx, ae, omap.Of("units", []any{omap.Of("key", "zzhrpa", "label", "x")})); status(err) != 403 {
		t.Errorf("nhân viên sửa cơ cấu phải 403: %v", err)
	}

	// trưởng phòng: hồ sơ đầy đủ của phòng mình (không lương), phòng khác chỉ thông tin công khai; duyệt đơn trong phòng, không tự duyệt đơn mình
	sm, am := as(uM)
	st, err = sm.Load(ctx, am)
	if err != nil {
		t.Fatal(err)
	}
	c := codes(st)
	if c["ZZ_hrPF"] == nil || c["ZZ_hrPF"].Has("salary") || !c["ZZ_hrPE"].Has("salary") || c["ZZ_hrPE"].Val("salary") != nil {
		t.Errorf("trưởng phòng thấy: %v", c)
	}
	if _, err := sm.DecideRequest(ctx, am, rq, omap.Of("approve", true)); err != nil {
		t.Errorf("trưởng phòng duyệt đơn trong phòng: %v", err)
	}
	own := id(sa.CreateRequest(ctx, adm, omap.Of("empId", m, "type", "late", "from", "2031-04-03")))
	if _, err := sm.DecideRequest(ctx, am, own, omap.Of("approve", true)); status(err) != 403 {
		t.Errorf("trưởng phòng tự duyệt đơn mình phải 403: %v", err)
	}
	if _, err := sm.PayrollState(ctx, am); status(err) != 403 {
		t.Errorf("trưởng phòng xem lương phải 403: %v", err)
	}
	if _, err := sm.SaveSecurity(ctx, am, omap.Of("maskSalary", false)); status(err) != 403 {
		t.Errorf("trưởng phòng sửa phân quyền phải 403: %v", err)
	}
	ast, err := sm.AttState(ctx, am, "2031-04-01", "2031-04-30")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ast.(*omap.Map).Val("requests").([]any) {
		if r.(*omap.Map).Val("empId") == e2 {
			t.Error("trưởng phòng thấy đơn của phòng khác")
		}
	}

	// System Admin bỏ quyền xem lương của nhân viên -> hồ sơ của mình cũng mất số lương
	perms := DefaultPerms()
	perms.Val("employee").(*omap.Map).Set("payroll", []any{})
	if _, err := sa.SaveSecurity(ctx, adm, omap.Of("perms", perms)); err != nil {
		t.Fatal(err)
	}
	st, _ = se.Load(ctx, ae)
	if codes(st)["ZZ_hrPE"].Val("salary") != nil {
		t.Error("nhân viên vẫn thấy lương khi đã bỏ quyền xem lương")
	}
	if _, err := se.PayrollState(ctx, ae); status(err) != 403 {
		t.Errorf("nhân viên không còn quyền lương phải 403: %v", err)
	}
	sec, err := sa.SecurityState(ctx, adm)
	if err != nil {
		t.Fatal(err)
	}
	if len(sec.(*omap.Map).Val("audit").([]any)) == 0 {
		t.Error("nhật ký HR trống")
	}
}

// Bảo vệ số tiền + tuyển dụng theo phòng + nhận việc nguyên khối.
func TestBaoVeLuongTuyenDung(t *testing.T) {
	db, cts := testDB(t)
	sa, ctx, adm := svcAs(db, "admin", "", cts[0])
	cleanShifts(t, sa)
	cleanTalent(t, sa)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	t.Cleanup(func() {
		_, _ = pool.Exec(bg, `delete from hr_security_settings where company_id = $1`, cts[0])
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_hrq\_%'`)
	})
	_, _ = pool.Exec(bg, `delete from users where username like 'zz\_hrq\_%'`)
	mk := func(name string) string {
		var uid string
		if err := pool.QueryRow(bg, `insert into users (username, full_name, password_hash, role, is_active, company_id, permissions)
			values ($1, $1, 'x', 'staff', true, $2, 'hr') returning id`, name, cts[0]).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		return uid
	}
	uH, uM := mk("zz_hrq_h"), mk("zz_hrq_m")
	as := func(uid string) (*Service, *actor.Actor) {
		s, _, a := svcAs(db, "user", "hr", cts[0])
		a.UID = uid
		return s, a
	}
	id := idFn(t)
	if _, err := sa.SaveOrg(ctx, adm, omap.Of("units", []any{omap.Of("key", "zzhrqa", "label", "QA", "type", "dept"), omap.Of("key", "zzhrqb", "label", "QB", "type", "dept")})); err != nil {
		t.Fatal(err)
	}
	h := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrQH", "name", "HR", "dept", "zzhrqa")))
	m := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrQM", "name", "TP QA", "dept", "zzhrqa")))
	e := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrQE", "name", "NV", "dept", "zzhrqa", "salary", 20000000.0,
		"insurance", omap.Of("base", 20000000.0, "since", "2026-01-01"), "contracts", []any{omap.Of("no", "HĐ1", "salary", 20000000.0)})))
	if _, err := sa.SaveOrg(ctx, adm, omap.Of("members", []any{omap.Of("unit", "zzhrqb", "id", e, "pct", 10.0, "allowance", 2000000.0)})); err != nil {
		t.Fatal(err)
	}
	for _, b := range []*omap.Map{omap.Of("empId", h, "userId", uH, "role", "hradmin"), omap.Of("empId", m, "userId", uM, "role", "manager")} {
		if _, err := sa.SetUserRole(ctx, adm, b); err != nil {
			t.Fatal(err)
		}
	}
	// HR Admin bị bỏ quyền xem lương: không thấy lương / BH / phụ cấp, lưu hồ sơ không xoá được các số đó
	perms := DefaultPerms()
	perms.Val("hradmin").(*omap.Map).Set("payroll", []any{})
	if _, err := sa.SaveSecurity(ctx, adm, omap.Of("perms", perms)); err != nil {
		t.Fatal(err)
	}
	sh, ah := as(uH)
	st, err := sh.Load(ctx, ah)
	if err != nil {
		t.Fatal(err)
	}
	var got *omap.Map
	for _, x := range st.(*omap.Map).Val("employees").([]any) {
		if x.(*omap.Map).Val("id") == e {
			got = x.(*omap.Map)
		}
	}
	if got.Val("salary") != nil || got.Val("insurance").(*omap.Map).Has("base") || got.Val("contracts").([]any)[0].(*omap.Map).Has("salary") {
		t.Errorf("vai trò không xem lương vẫn thấy số tiền: %v", got)
	}
	if mem := st.(*omap.Map).Val("members").(*omap.Map).Val("zzhrqb").([]any)[0].(*omap.Map); mem.Has("allowance") {
		t.Errorf("vai trò không xem lương vẫn thấy phụ cấp kiêm nhiệm: %v", mem)
	}
	// lưu lại đúng object nhận được (form gửi salary 0, insurance không có base, contracts không có lương)
	if _, err := sh.UpdateEmployee(ctx, ah, e, omap.Assign(omap.New(), got).Set("salary", 0.0).Set("phone", "0909")); err != nil {
		t.Fatal(err)
	}
	full, _ := sa.Load(ctx, adm)
	for _, x := range full.(*omap.Map).Val("employees").([]any) {
		if r := x.(*omap.Map); r.Val("id") == e {
			if r.Val("salary") != 20000000.0 || r.Val("insurance").(*omap.Map).Val("base") != 20000000.0 || r.Val("contracts").([]any)[0].(*omap.Map).Val("salary") != 20000000.0 || r.Val("phone") != "0909" {
				t.Errorf("số tiền bị ghi đè khi vai trò không xem lương lưu hồ sơ: %v", r)
			}
		}
	}

	// tuyển dụng theo phòng: trưởng phòng QA chỉ thấy / thao tác tin của QA
	jdA := id(sa.SaveJD(ctx, adm, omap.Of("title", "ZZ_tl A", "dept", "zzhrqa")))
	jdB := id(sa.SaveJD(ctx, adm, omap.Of("title", "ZZ_tl B", "dept", "zzhrqb")))
	jobA := id(sa.SaveJob(ctx, adm, omap.Of("jdId", jdA, "qty", 1.0)))
	jobB := id(sa.SaveJob(ctx, adm, omap.Of("jdId", jdB, "qty", 1.0)))
	cB := id(sa.CreateCandidate(ctx, adm, omap.Of("jobId", jobB, "name", "UV B", "email", "b@x.vn")))
	sm, am := as(uM)
	ts, err := sm.TalentState(ctx, am)
	if err != nil {
		t.Fatal(err)
	}
	// thư viện JD dùng chung cả công ty (như giao diện gốc); tin / ứng viên chỉ của phòng mình
	if !hasID(ts.(*omap.Map).Val("jds").([]any), jdB) {
		t.Errorf("trưởng phòng QA phải thấy JD của phòng QB")
	}
	for k, hidden := range map[string]float64{"jobs": jobB, "candidates": cB} {
		for _, x := range ts.(*omap.Map).Val(k).([]any) {
			if x.(*omap.Map).Val("id") == hidden {
				t.Errorf("trưởng phòng QA thấy %s của phòng QB", k)
			}
		}
	}
	if _, err := sm.CreateCandidate(ctx, am, omap.Of("jobId", jobB, "name", "x")); status(err) != 403 {
		t.Errorf("trưởng phòng thêm ứng viên vào tin phòng khác phải 403: %v", err)
	}
	if _, err := sm.UpdateCandidate(ctx, am, cB, omap.Of("stage", "rejected")); status(err) != 403 {
		t.Errorf("trưởng phòng sửa ứng viên phòng khác phải 403: %v", err)
	}
	cOwn := id(sa.CreateCandidate(ctx, adm, omap.Of("jobId", jobA, "name", "UV A")))
	if _, err := sm.UpdateCandidate(ctx, am, cOwn, omap.Of("stage", "screening")); err != nil {
		t.Errorf("trưởng phòng chuyển ứng viên của phòng mình: %v", err)
	}

	// nhận việc nguyên khối: tạo hồ sơ + đánh dấu ứng viên; ứng viên đã nhận việc -> lỗi và KHÔNG tạo hồ sơ
	cA := id(sa.CreateCandidate(ctx, adm, omap.Of("jobId", jobA, "name", "UV nhận việc")))
	nv := id(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrQN", "name", "UV nhận việc", "dept", "zzhrqa", "candidateId", cA)))
	if _, err := sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrQN2", "name", "Trùng", "dept", "zzhrqa", "candidateId", cA)); status(err) != 400 {
		t.Errorf("nhận việc lần 2 phải 400: %v", err)
	}
	ts, _ = sa.TalentState(ctx, adm)
	for _, x := range ts.(*omap.Map).Val("candidates").([]any) {
		if c := x.(*omap.Map); c.Val("id") == cA && (c.Val("stage") != "hired" || c.Val("empId") != nv) {
			t.Errorf("ứng viên sau nhận việc: %v", c)
		}
	}
	var n int
	_ = pool.QueryRow(bg, `select count(*) from hr_employees where employee_code = 'ZZ_hrQN2'`).Scan(&n)
	if n != 0 {
		t.Error("nhận việc lỗi vẫn tạo hồ sơ")
	}
	if _, err := sa.UpdateCandidate(ctx, adm, cB, omap.Of("stage", "hired", "hiredEmployeeId", nv)); status(err) != 400 {
		t.Errorf("gắn 1 hồ sơ cho 2 ứng viên phải 400: %v", err)
	}
}

func hasID(xs []any, id float64) bool {
	for _, x := range xs {
		if x.(*omap.Map).Val("id") == id {
			return true
		}
	}
	return false
}

// Nhật ký của giao diện (hr.ui) đọc lại được; xoá dữ liệu HR chỉ cho admin có công ty + đúng xác nhận (không chạy xoá thật).
func TestNhatKyGiaoDienVaReset(t *testing.T) {
	db, cts := testDB(t)
	sa, ctx, adm := svcAs(db, "admin", "", cts[0])
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from audit_logs where action = 'hr.ui' and detail like '%ZZ_ui_log%'`)
	})
	if _, err := sa.AddAudit(ctx, adm, omap.Of("entries", []any{omap.Of("time", "04/11/2026 · 08:00", "module", "auth", "action", "login", "target", "ZZ_ui_log")})); err != nil {
		t.Fatal(err)
	}
	sec, err := sa.SecurityState(ctx, adm)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range sec.(*omap.Map).Val("uiAudit").([]any) {
		found = found || jsval.Str(x.(*omap.Map).Val("target")) == "ZZ_ui_log"
	}
	if !found {
		t.Error("không đọc lại được dòng nhật ký của giao diện")
	}
	if _, err := sa.ResetData(ctx, adm, omap.New()); status(err) != 400 {
		t.Errorf("thiếu xác nhận phải 400: %v", err)
	}
	ok := omap.Of("confirm", "XOA_DU_LIEU_HR")
	su, sctx, sup := svcAs(db, "super", "", nil)
	if _, err := su.ResetData(sctx, sup, ok); err == nil {
		t.Error("super không chọn công ty phải bị từ chối")
	}
	us, uctx, u := svcAs(db, "user", "hr", cts[0])
	if _, err := us.ResetData(uctx, u, ok); status(err) != 403 {
		t.Errorf("không phải admin phải 403: %v", err)
	}
}

// Phân quyền 3 cấp (N21) chồng lên vai trò HR: thao tác cần cả 2; Sơ đồ tổ chức kiểm vai trò theo Hồ sơ nhân sự, phân quyền
// theo tab org; n21 nil (super / chưa nối Access) = không giới hạn.
func TestN21TrongHR(t *testing.T) {
	x := &access{role: "sysadmin", perms: DefaultPerms(), n21: map[string]map[string]bool{
		"employees": {"view": true}, "org": {"view": true, "edit": true}, "payroll": {"view": true, "edit": true},
	}}
	cases := []struct {
		module, action string
		want           bool
	}{
		{"employees", "view", true},
		{"employees", "edit", false},
		{"payroll", "edit", true},
		{"attendance", "view", false},
	}
	for _, c := range cases {
		if got := x.can(c.module, c.action); got != c.want {
			t.Errorf("can(%s, %s) = %v", c.module, c.action, got)
		}
	}
	if err := x.need("employees", "edit"); err == nil || err.Error() != "Tài khoản chưa được cấp quyền này ở HR - nhờ quản trị viên cấp quyền" {
		t.Errorf("need employees edit: %v", err)
	}
	if err := x.needAt("employees", "org", "edit"); err != nil {
		t.Errorf("sơ đồ tổ chức: %v", err)
	}
	// vai trò thiếu quyền: báo theo vai trò dù phân quyền 3 cấp có
	y := &access{role: "employee", perms: DefaultPerms(), n21: x.n21}
	if err := y.needAt("employees", "org", "edit"); err == nil || err.Error() != "Vai trò HR của bạn không có quyền này" {
		t.Errorf("vai trò employee: %v", err)
	}
	if perms := x.meOut().Val("perms").(*omap.Map); jsval.ToString(perms.Val("employees")) != "view" || jsval.ToString(perms.Val("payroll")) != "view,edit" {
		t.Errorf("meOut = %v", perms)
	}
	z := &access{role: "sysadmin", perms: DefaultPerms()}
	if !z.can("security", "edit") {
		t.Error("n21 nil = không giới hạn")
	}
}

// n21Of: quyền theo tab hr từ AccessChecker; chưa phân quyền (perms hr) = mọi tab; super / chưa nối Access = nil.
func TestN21Of(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	s := New(Deps{Access: legacyAccess{perms: "hr"}})
	m, err := s.n21Of(ctx, a)
	if err != nil || len(m) != 8 || !m["org"]["edit"] || !m["admin"]["create"] {
		t.Errorf("cách cũ: %v %v", m, err)
	}
	s = New(Deps{Access: legacyAccess{grant: omap.Of("hr", omap.Of("org", []any{"view", "edit"}))}})
	if m, _ = s.n21Of(ctx, a); !m["org"]["edit"] || m["employees"]["view"] || m["org"]["delete"] {
		t.Errorf("dòng riêng: %v", m)
	}
	if m, _ = s.n21Of(ctx, &actor.Actor{UID: "s", R: "super"}); m != nil {
		t.Errorf("super: %v", m)
	}
	if m, _ = New(Deps{}).n21Of(ctx, a); m != nil {
		t.Errorf("chưa nối Access: %v", m)
	}
}

// Tài khoản super thuộc công ty (Decox): admin cùng công ty không thấy trong danh sách tài khoản của Phân quyền & bảo mật,
// không gắn được vào hồ sơ HR; super thì thấy và gắn được.
func TestSuperAnVoiAdmin(t *testing.T) {
	db, cts := testDB(t)
	sa, ctx, adm := svcAs(db, "admin", "", cts[0])
	ss, sctx, sup := svcAs(db, "super", "", cts[0])
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	clean := func() {
		_, _ = pool.Exec(bg, `update hr_employees set user_id = null where employee_code like 'ZZ\_hrS%'`)
		_, _ = pool.Exec(bg, `delete from users where username like 'zz\_hrs\_%'`)
	}
	clean()
	t.Cleanup(func() {
		clean()
		_, _ = pool.Exec(bg, `delete from audit_logs where action like 'hr.security.%' and detail like '%ZZ_hrS%'`)
	})
	var uS string
	if err := pool.QueryRow(bg, `insert into users (username, full_name, password_hash, role, is_active, company_id)
		values ('zz_hrs_super', 'zz_hrs_super', 'x', 'super', true, $1) returning id`, cts[0]).Scan(&uS); err != nil {
		t.Fatal(err)
	}
	if _, err := sa.SaveOrg(ctx, adm, omap.Of("units", []any{omap.Of("key", "zzhrsa", "label", "SA", "type", "dept")})); err != nil {
		t.Fatal(err)
	}
	e := idFn(t)(sa.CreateEmployee(ctx, adm, omap.Of("code", "ZZ_hrS1", "name", "NV S", "dept", "zzhrsa")))
	has := func(s *Service, c context.Context, a *actor.Actor) bool {
		sec, err := s.SecurityState(c, a)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range sec.(*omap.Map).Val("accounts").([]any) {
			if jsval.Str(x.(*omap.Map).Val("id")) == uS {
				return true
			}
		}
		return false
	}
	if has(sa, ctx, adm) {
		t.Error("admin thấy tài khoản super trong danh sách tài khoản HR")
	}
	if !has(ss, sctx, sup) {
		t.Error("super phải thấy tài khoản super cùng công ty")
	}
	if _, err := sa.SetUserRole(ctx, adm, omap.Of("empId", e, "userId", uS)); status(err) != 400 || err.Error() != "Không tìm thấy tài khoản trong công ty" {
		t.Errorf("admin gắn tài khoản super phải 400 như không có: %v", err)
	}
	if rows, _ := db.Select(ctx, "hr_nhan_vien", database.SelectOpt{Select: "tai_khoan_id", Filter: database.Eq("id", e), Limit: 1}); len(rows) != 1 || rows[0].Val("tai_khoan_id") != nil {
		t.Errorf("bị từ chối thì không được gắn: %v", rows)
	}
	if _, err := ss.SetUserRole(sctx, sup, omap.Of("empId", e, "userId", uS)); err != nil {
		t.Errorf("super gắn tài khoản super: %v", err)
	}
}
