package sales

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestScopeExtractRules(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	reset := func() { s.scopeAt = nil }
	reset()

	id := newLead(t, s, ctx, omap.Of("name", "Chị Hoa",
		"notes", "Diện tích sàn 165,6 m2, kích thước 4.6 x 18m. Gia đình 2 vợ chồng + 1 bé, cần giếng trời, 2-3 phòng ngủ. LH 0912 345 678, minhthu@example.com",
		"categories", []any{"Thiết kế kiến trúc", "Thi công phần thô"}))
	r, err := s.ExtractScope(ctx, a, id, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	m := r.(*omap.Map)
	sug := m.Val("suggestion").(*omap.Map)
	if m.Val("engine") != "rules" || m.Val("model") != "" || m.Val("ms") != float64(0) {
		t.Errorf("engine rules: %s", mustJSON(t, m))
	}
	if got := mustJSON(t, sug.Val("workScope")); got != `["thiet-ke-kien-truc","thi-cong-phan-tho"]` {
		t.Errorf("workScope: %s", got)
	}
	if jsval.ToNumber(sug.Val("floorAreaM2")) != 165.6 || sug.Val("dimensions") != "4.6 x 18 m" {
		t.Errorf("số liệu: %s", mustJSON(t, sug))
	}
	if got := mustJSON(t, sug.Val("categories")); got != `["Thiết kế kiến trúc","Thi công phần thô"]` {
		t.Errorf("categories: %s", got)
	}
	warns := mustJSON(t, sug.Val("warnings"))
	if strings.Contains(warns, "Ghi chú") {
		t.Errorf("không cảnh báo ghi chú còn số liệu nữa: %s", warns)
	}
	ev := mustJSON(t, sug.Val("evidence"))
	if !strings.Contains(ev, `"field":"floorAreaM2"`) || !strings.Contains(ev, `"field":"dimensions"`) || !strings.Contains(ev, `"from":"note"`) {
		t.Errorf("evidence: %s", ev)
	}
	// đã che SĐT/email trước khi trả/ gửi AI
	all := mustJSON(t, m)
	if strings.Contains(all, "0912") || strings.Contains(all, "minhthu@example.com") || strings.Contains(all, "@") {
		t.Errorf("lộ SĐT/email: %s", all)
	}
	if !strings.Contains(all, "(số điện thoại)") || !strings.Contains(all, "(email)") {
		t.Errorf("chưa che SĐT/email: %s", all)
	}
	if f.leads[id].Has("pham_vi") || f.leads[id].Has("dien_tich_san") || f.leads[id].Has("kich_thuoc") {
		t.Errorf("extract không được ghi DB: %s", mustJSON(t, f.leads[id]))
	}

	// ưu tiên diện tích có nhãn "diện tích sàn" so với diện tích đất
	reset()
	l2 := newLead(t, s, ctx, omap.Of("name", "Anh Ưu Tiên", "notes", "Diện tích sàn 165,6 m2; diện tích đất 90 m2"))
	r, err = s.ExtractScope(ctx, a, l2, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	sug = r.(*omap.Map).Val("suggestion").(*omap.Map)
	if jsval.ToNumber(sug.Val("floorAreaM2")) != 165.6 {
		t.Errorf("ưu tiên diện tích sàn: %s", mustJSON(t, sug))
	}
	if lm, ok := sug.Val("land").(*omap.Map); !ok || jsval.ToNumber(lm.Val("area")) != 90 {
		t.Errorf("diện tích đất phải vào land.area: %s", mustJSON(t, sug))
	}

	// nhiều giá trị mâu thuẫn -> để trống + cảnh báo
	reset()
	l3 := newLead(t, s, ctx, omap.Of("name", "Anh Mơ Hồ", "notes", "Diện tích sàn 120 m2; diện tích sàn 150 m2; kích thước 4 x 15m hoặc 5 x 18m"))
	r, err = s.ExtractScope(ctx, a, l3, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	sug = r.(*omap.Map).Val("suggestion").(*omap.Map)
	warns = mustJSON(t, sug.Val("warnings"))
	if sug.Val("floorAreaM2") != nil || sug.Val("dimensions") != "" ||
		!strings.Contains(warns, "nhiều giá trị diện tích") || !strings.Contains(warns, "nhiều giá trị kích thước") {
		t.Errorf("mơ hồ phải để trống + cảnh báo: %s", mustJSON(t, sug))
	}

	// nguồn từ hoạt động chăm sóc (includeActivities)
	reset()
	l4 := newLead(t, s, ctx, omap.Of("name", "Anh Hoạt Động"))
	if _, err := s.AddActivity(ctx, a, l4, withNext(omap.Of("type", "call", "title", "Gọi tư vấn", "content", "Khách muốn thiết kế kiến trúc, diện tích sàn 80m2"))); err != nil {
		t.Fatal(err)
	}
	r, err = s.ExtractScope(ctx, a, l4, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	sug = r.(*omap.Map).Val("suggestion").(*omap.Map)
	if jsval.ToNumber(sug.Val("floorAreaM2")) != 80 || mustJSON(t, sug.Val("workScope")) != `["thiet-ke-kien-truc"]` ||
		!strings.Contains(mustJSON(t, sug.Val("evidence")), `"from":"activity"`) {
		t.Errorf("tách từ hoạt động: %s", mustJSON(t, sug))
	}
	reset()
	r, err = s.ExtractScope(ctx, a, l4, omap.Of("includeActivities", false))
	if err != nil {
		t.Fatal(err)
	}
	sug = r.(*omap.Map).Val("suggestion").(*omap.Map)
	if sug.Val("floorAreaM2") != nil || !strings.Contains(mustJSON(t, sug.Val("warnings")), "Chưa có ghi chú") {
		t.Errorf("không lấy hoạt động: %s", mustJSON(t, sug))
	}

	// không có nguồn nào -> suggestion rỗng + cảnh báo, không lỗi
	reset()
	l5 := newLead(t, s, ctx, omap.Of("name", "Anh Trống"))
	r, err = s.ExtractScope(ctx, a, l5, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(*omap.Map); m.Val("engine") != "rules" || !strings.Contains(mustJSON(t, m), "Chưa có ghi chú") {
		t.Errorf("không nguồn: %s", mustJSON(t, m))
	}

	// includeActivities sai kiểu -> 400
	reset()
	if _, err := s.ExtractScope(ctx, a, l5, omap.Of("includeActivities", "true")); status(err) != 400 {
		t.Errorf("includeActivities sai kiểu phải 400: %v", err)
	}
}

func TestScopeExtractGeminiAndFallback(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	reset := func() { s.scopeAt = nil }
	reset()
	id := newLead(t, s, ctx, omap.Of("name", "Chị Lan", "notes", "Diện tích sàn 165,6 m2, kích thước 4.6 x 18m. LH 0987 654 321, lan.nguyen@example.com"))

	// Gemini trả JSON hợp lệ: chuẩn hoá key lạ, số dạng chuỗi; prompt đã che SĐT/email
	ai := &fakeAI{text: `{"workScope":["thiet-ke-kien-truc","key-la","thiet-ke-kien-truc"],"floorAreaM2":"165,6","dimensions":"4.6 x 18 m","budgetVnd":"2 tỷ","startDate":"01/07/2027","land":{"area":"69m2","dai":"4.6","rong":15},"categories":["Thiết kế kiến trúc"],"notesKeep":"Gia đình trẻ thích phong cách hiện đại","warnings":["Ghi chú còn số liệu"],"evidence":[{"field":"floorAreaM2","text":"Diện tích sàn 165,6 m2","from":"note"}]}`}
	s.ai = ai
	r, err := s.ExtractScope(ctx, a, id, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	m := r.(*omap.Map)
	sug := m.Val("suggestion").(*omap.Map)
	if m.Val("engine") != "gemini" || m.Val("model") != "gemini-test" || jsval.ToNumber(m.Val("ms")) < 0 {
		t.Errorf("engine gemini: %s", mustJSON(t, m))
	}
	if got := mustJSON(t, sug.Val("workScope")); got != `["thiet-ke-kien-truc"]` {
		t.Errorf("workScope lọc key lạ: %s", got)
	}
	if jsval.ToNumber(sug.Val("floorAreaM2")) != 165.6 || sug.Val("dimensions") != "4.6 x 18 m" ||
		jsval.ToNumber(sug.Val("budgetVnd")) != 2000000000 || sug.Val("startDate") != "2027-07-01" ||
		sug.Val("notesKeep") != "Gia đình trẻ thích phong cách hiện đại" || len(sug.Val("evidence").([]any)) != 1 {
		t.Errorf("suggestion AI: %s", mustJSON(t, sug))
	}
	if lm, ok := sug.Val("land").(*omap.Map); !ok || jsval.ToNumber(lm.Val("area")) != 69 || jsval.ToNumber(lm.Val("dai")) != 4.6 || jsval.ToNumber(lm.Val("rong")) != 15 {
		t.Errorf("land AI: %s", mustJSON(t, sug))
	}
	if ai.calls != 1 || !strings.Contains(ai.system, "DỮ LIỆU") || !strings.Contains(ai.system, "budgetVnd") || !strings.Contains(ai.prompt, "[note]") {
		t.Errorf("prompt AI: calls %d system/prompt thiếu", ai.calls)
	}
	if strings.Contains(ai.prompt, "0987") || strings.Contains(ai.prompt, "lan.nguyen@example.com") ||
		!strings.Contains(ai.prompt, "(số điện thoại)") || !strings.Contains(ai.prompt, "(email)") {
		t.Errorf("prompt chưa che SĐT/email: %s", ai.prompt)
	}
	// không ghi DB
	if f.leads[id].Has("pham_vi") || f.leads[id].Has("dien_tich_san") {
		t.Errorf("AI extract không được ghi DB: %s", mustJSON(t, f.leads[id]))
	}

	// AI trả sai định dạng / lỗi -> fallback quy tắc, không 500
	reset()
	ai.text, ai.err = "không phải json", nil
	r, err = s.ExtractScope(ctx, a, id, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	m = r.(*omap.Map)
	if m.Val("engine") != "rules" || m.Val("model") != "" || jsval.ToNumber(m.Val("suggestion").(*omap.Map).Val("floorAreaM2")) != 165.6 ||
		!strings.Contains(mustJSON(t, m), "AI chưa xử lý được") {
		t.Errorf("AI sai dạng fallback: %s", mustJSON(t, m))
	}
	reset()
	ai.err = errors.New("gemini: HTTP 503")
	r, err = s.ExtractScope(ctx, a, id, omap.New())
	if err != nil || r.(*omap.Map).Val("engine") != "rules" {
		t.Errorf("AI lỗi fallback: %v %v", js(r), err)
	}

	// giới hạn tần suất: gọi liên tiếp -> 429
	reset()
	if _, err := s.ExtractScope(ctx, a, id, omap.New()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExtractScope(ctx, a, id, omap.New()); status(err) != 429 {
		t.Errorf("gọi quá nhanh phải 429: %v", err)
	}
	reset()
}

func TestScopeExtractRulesBudgetDateLand(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	reset := func() { s.scopeAt = nil }
	reset()

	id := newLead(t, s, ctx, omap.Of("name", "Chị Ngân",
		"notes", "Ngân sách khoảng 2 tỷ, khởi công 01/07/2027. Diện tích sàn 165,6 m2, đất 4.6 x 15m (69 m2). Gia đình cần giếng trời."))
	r, err := s.ExtractScope(ctx, a, id, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	sug := r.(*omap.Map).Val("suggestion").(*omap.Map)
	if jsval.ToNumber(sug.Val("budgetVnd")) != 2000000000 {
		t.Errorf("ngân sách: %s", mustJSON(t, sug))
	}
	if strings.Contains(mustJSON(t, sug.Val("workScope")), "noi-that") {
		t.Errorf("'chưa làm nội thất' không được gợi ý phạm vi nội thất: %s", mustJSON(t, sug))
	}
	if sug.Val("startDate") != "2027-07-01" {
		t.Errorf("ngày khởi công: %s", mustJSON(t, sug))
	}
	if jsval.ToNumber(sug.Val("floorAreaM2")) != 165.6 {
		t.Errorf("diện tích sàn: %s", mustJSON(t, sug))
	}
	lm, ok := sug.Val("land").(*omap.Map)
	if !ok || jsval.ToNumber(lm.Val("area")) != 69 || jsval.ToNumber(lm.Val("dai")) != 4.6 || jsval.ToNumber(lm.Val("rong")) != 15 {
		t.Errorf("đất: %s", mustJSON(t, sug))
	}
	ev := mustJSON(t, sug.Val("evidence"))
	if !strings.Contains(ev, `"field":"budgetVnd"`) || !strings.Contains(ev, `"field":"startDate"`) || !strings.Contains(ev, `"field":"land"`) {
		t.Errorf("evidence ngân sách/ngày/đất: %s", ev)
	}
	if strings.Contains(mustJSON(t, sug.Val("warnings")), "Ghi chú") {
		t.Errorf("không cảnh báo ghi chú còn số liệu nữa: %s", mustJSON(t, sug.Val("warnings")))
	}

	// nhiều giá trị mâu thuẫn -> để trống + cảnh báo
	reset()
	l2 := newLead(t, s, ctx, omap.Of("name", "Anh Nhiều",
		"notes", "Ngân sách 2 tỷ hoặc 3 tỷ. Khởi công 01/07/2027 hoặc 15/08/2027."))
	r, err = s.ExtractScope(ctx, a, l2, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	sug = r.(*omap.Map).Val("suggestion").(*omap.Map)
	warns := mustJSON(t, sug.Val("warnings"))
	if sug.Val("budgetVnd") != nil || sug.Val("startDate") != "" ||
		!strings.Contains(warns, "nhiều giá trị ngân sách") || !strings.Contains(warns, "nhiều ngày khởi công") {
		t.Errorf("ngân sách/ngày mơ hồ: %s", mustJSON(t, sug))
	}

	// ngân sách ghép "2 tỷ 500 triệu"; dài/rộng tính diện tích đất
	reset()
	l3 := newLead(t, s, ctx, omap.Of("name", "Anh Ghép",
		"notes", "Ngân sách 2 tỷ 500 triệu. Đất dài 15m rộng 4,6m."))
	r, err = s.ExtractScope(ctx, a, l3, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	sug = r.(*omap.Map).Val("suggestion").(*omap.Map)
	lm, ok = sug.Val("land").(*omap.Map)
	if jsval.ToNumber(sug.Val("budgetVnd")) != 2500000000 || !ok ||
		jsval.ToNumber(lm.Val("area")) != 69 || jsval.ToNumber(lm.Val("dai")) != 15 || jsval.ToNumber(lm.Val("rong")) != 4.6 {
		t.Errorf("ngân sách ghép / dài rộng: %s", mustJSON(t, sug))
	}

	// ngày kiểu Việt Nam 1 chữ số: 9/6/2027 -> 2027-06-09
	reset()
	l4 := newLead(t, s, ctx, omap.Of("name", "Anh Ngày Ngắn", "notes", "Khởi công ngày 9/6/2027"))
	r, err = s.ExtractScope(ctx, a, l4, omap.New())
	if err != nil {
		t.Fatal(err)
	}
	if sug := r.(*omap.Map).Val("suggestion").(*omap.Map); sug.Val("startDate") != "2027-06-09" {
		t.Errorf("ngày 9/6/2027 phải chuẩn hoá 2027-06-09: %s", mustJSON(t, sug))
	}
}

func TestScopeFieldsLeadOut(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")

	// tạo mới có đủ trường mới; khoá mới nối cuối object
	l, err := s.CreateLead(ctx, a, omap.Of("name", "Anh Phạm Vi",
		"workScope", []any{"thiet-ke-kien-truc", "tron-goi", "thiet-ke-kien-truc"}, "workScopeNote", " gói đặc biệt ",
		"floorAreaM2", 123.456, "dimensions", " 4.5 x 18 m "))
	if err != nil {
		t.Fatal(err)
	}
	m := l.(*omap.Map)
	if got := mustJSON(t, m.Val("workScope")); got != `["thiet-ke-kien-truc","tron-goi"]` {
		t.Errorf("workScope tạo: %s", got)
	}
	if m.Val("workScopeNote") != "gói đặc biệt" || jsval.ToNumber(m.Val("floorAreaM2")) != 123.46 || m.Val("dimensions") != "4.5 x 18 m" {
		t.Errorf("trường mới: %s", mustJSON(t, m))
	}
	keys := strings.Join(m.Keys(), ",")
	if !strings.HasSuffix(keys, ",workScope,workScopeNote,floorAreaM2,dimensions") {
		t.Errorf("khoá mới phải nối cuối leadOut: %s", keys)
	}
	id := m.Val("id").(float64)

	// sửa 1 phần chỉ đổi dimensions -> giữ nguyên phạm vi / diện tích
	u, err := s.UpdateLead(ctx, a, id, omap.Of("dimensions", "5 x 20 m"))
	if err != nil {
		t.Fatal(err)
	}
	um := u.(*omap.Map)
	if um.Val("dimensions") != "5 x 20 m" || mustJSON(t, um.Val("workScope")) != `["thiet-ke-kien-truc","tron-goi"]` || jsval.ToNumber(um.Val("floorAreaM2")) != 123.46 {
		t.Errorf("sửa 1 phần giữ trường khác: %s", mustJSON(t, um))
	}
	// xoá diện tích (null) + phạm vi rỗng
	u, err = s.UpdateLead(ctx, a, id, omap.Of("floorAreaM2", nil, "workScope", []any{}, "workScopeNote", ""))
	if err != nil {
		t.Fatal(err)
	}
	um = u.(*omap.Map)
	if um.Val("floorAreaM2") != nil || len(um.Val("workScope").([]any)) != 0 || um.Val("workScopeNote") != "" {
		t.Errorf("xoá trường: %s", mustJSON(t, um))
	}
	// khách cũ không có cột mới -> mặc định rỗng / null
	old := newLead(t, s, ctx, omap.Of("name", "Khách Cũ"))
	lo, err := s.UpdateLead(ctx, a, old, omap.Of("workScope", []any{}))
	if err != nil {
		t.Fatal(err)
	}
	lm := lo.(*omap.Map)
	if len(lm.Val("workScope").([]any)) != 0 || lm.Val("workScopeNote") != "" || lm.Val("floorAreaM2") != nil || lm.Val("dimensions") != "" {
		t.Errorf("khách cũ mặc định: %s", mustJSON(t, lm))
	}

	// validate
	bad := []struct {
		name string
		body *omap.Map
		msg  string
	}{
		{"scope key lạ", omap.Of("workScope", []any{"thiet-ke-kien-truc", "khong-co"}), "Phạm vi công việc không hợp lệ"},
		{"scope không phải mảng", omap.Of("workScope", "thiet-ke-kien-truc"), "Phạm vi công việc không hợp lệ"},
		{"scope phần tử không phải chuỗi", omap.Of("workScope", []any{1.0}), "Phạm vi công việc không hợp lệ"},
		{"scope note quá dài", omap.Of("workScopeNote", strings.Repeat("a", 301)), "Ghi chú phạm vi tối đa 300 ký tự"},
		{"diện tích âm", omap.Of("floorAreaM2", -1.0), "Diện tích sàn không hợp lệ"},
		{"diện tích quá lớn", omap.Of("floorAreaM2", 1000001.0), "Diện tích sàn không hợp lệ"},
		{"diện tích chuỗi", omap.Of("floorAreaM2", "abc"), "Diện tích sàn không hợp lệ"},
		{"diện tích bool", omap.Of("floorAreaM2", true), "Diện tích sàn không hợp lệ"},
		{"kích thước quá dài", omap.Of("dimensions", strings.Repeat("x", 101)), "Kích thước quá dài"},
		{"kích thước không phải chuỗi", omap.Of("dimensions", 12.0), "Kích thước không hợp lệ"},
	}
	for _, c := range bad {
		if _, err := s.UpdateLead(ctx, a, id, c.body); status(err) != 400 || err.Error() != c.msg {
			t.Errorf("%s: %v (mong 400 %q)", c.name, err, c.msg)
		}
	}
	// giá trị biên hợp lệ: 0 và 1.000.000 m2
	for _, v := range []float64{0, 1000000} {
		if _, err := s.UpdateLead(ctx, a, id, omap.Of("floorAreaM2", v)); err != nil {
			t.Errorf("diện tích biên %v: %v", v, err)
		}
	}
}

func TestScopeExtractPermissions(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	id := newLead(t, s, ctx, omap.Of("name", "Anh Quyền", "notes", "diện tích sàn 50 m2"))
	other := newLead(t, s, ctx, omap.Of("name", "Khách Khác", "notes", "diện tích sàn 60 m2"))

	// chỉ view: không được gọi extract (cần quyền Sửa)
	view := newSvc(f, "kinhdoanh")
	view.access = legacyAccess{perms: "kinhdoanh", grant: omap.Of("kinhdoanh", omap.Of("pipeline", []any{"view"}))}
	uctx, ua := ctxAs("user", "ct-1")
	if _, err := view.ExtractScope(uctx, ua, id, omap.New()); status(err) != 403 {
		t.Errorf("chỉ view gọi extract phải 403: %v", err)
	}

	// phạm vi khách N25: khách ngoài phạm vi -> 404
	f.setScope("u-staff", id)
	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	s.scopeAt = nil
	if _, err := s.ExtractScope(scopeCtx(), staff, other, omap.New()); status(err) != 404 {
		t.Errorf("extract khách ngoài phạm vi phải 404: %v", err)
	}
	if _, err := s.ExtractScope(scopeCtx(), staff, id, omap.New()); err != nil {
		t.Errorf("extract khách trong phạm vi: %v", err)
	}
	// khách không có -> 404
	if _, err := s.ExtractScope(ctx, a, 999, omap.New()); status(err) != 404 {
		t.Errorf("extract khách không có phải 404: %v", err)
	}
}
