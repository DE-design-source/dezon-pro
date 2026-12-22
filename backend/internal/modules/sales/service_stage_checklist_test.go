package sales

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestStageSuggestionChecklist(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	sug := func(id float64) *omap.Map {
		t.Helper()
		r, err := s.StageSuggestion(ctx, a, id)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map)
	}
	itemByKey := func(m *omap.Map, key string) *omap.Map {
		t.Helper()
		for _, x := range m.Val("checklist").([]any) {
			if it := x.(*omap.Map); it.Val("key") == key {
				return it
			}
		}
		t.Fatalf("không có mục checklist %s: %s", key, mustJSON(t, m))
		return nil
	}

	// tiep-can chưa có nhân sự KD: bước kế tiếp là giao-ns (không có checklist -> UI ẩn panel, giữ StaffRequestModal)
	id := newLead(t, s, ctx, omap.Of("name", "Anh A"))
	m := sug(id)
	if m.Val("currentStage") != "tiep-can" || m.Val("currentLabel") != "Tiếp cận" || m.Val("nextStage") != "giao-ns" ||
		m.Val("eligible") != false || len(m.Val("checklist").([]any)) != 0 || m.Val("snoozedUntil") != nil {
		t.Errorf("tiep-can chưa có nhân sự: %s", mustJSON(t, m))
	}
	// đã có nhân sự phụ trách -> bỏ qua giao-ns, gợi ý tu-van + checklist 3 mục
	if _, err := s.UpdateLead(ctx, a, id, omap.Of("assignees", []any{omap.Of("name", "Lan", "role", "Kinh doanh")})); err != nil {
		t.Fatal(err)
	}
	m = sug(id)
	if m.Val("nextStage") != "tu-van" || m.Val("nextLabel") != "Tư vấn (Concept)" ||
		strings.Join([]string{m.Val("missing").([]any)[0].(string), m.Val("missing").([]any)[1].(string)}, ",") != "da_trao_doi,co_ghi_chu" {
		t.Errorf("gợi ý tu-van: %s", mustJSON(t, m))
	}
	items := m.Val("checklist").([]any)
	if len(items) != 3 {
		t.Fatalf("checklist tu-van: %s", mustJSON(t, m))
	}
	if it := itemByKey(m, "da_trao_doi"); it.Val("required") != true || it.Val("loai") != "auto" || it.Val("met") != false || it.Val("evidence") != "" {
		t.Errorf("da_trao_doi chưa có hoạt động: %s", mustJSON(t, it))
	}
	if it := itemByKey(m, "co_ghi_chu"); it.Val("required") != true || it.Val("loai") != "manual" || it.Val("met") != false {
		t.Errorf("co_ghi_chu: %s", mustJSON(t, it))
	}
	if it := itemByKey(m, "hen_xem_mau"); it.Val("required") != false || it.Val("loai") != "manual" {
		t.Errorf("hen_xem_mau: %s", mustJSON(t, it))
	}

	// hoạt động trước stage_changed_at không tính; sau stage_changed_at thì tính kèm evidence
	if _, err := s.AddActivity(ctx, a, id, withNext(omap.Of("type", "call", "title", "Gọi cũ", "date", "2026-10-27"))); err != nil {
		t.Fatal(err)
	}
	if m = sug(id); itemByKey(m, "da_trao_doi").Val("met") != false {
		t.Errorf("activity trước stage_changed_at không được tính: %s", mustJSON(t, m))
	}
	if _, err := s.AddActivity(ctx, a, id, withNext(omap.Of("type", "call", "title", "Gọi nhu cầu", "date", "2026-10-29"))); err != nil {
		t.Fatal(err)
	}
	m = sug(id)
	it := itemByKey(m, "da_trao_doi")
	if it.Val("met") != true || !strings.Contains(jsval.Str(it.Val("evidence")), "Gọi điện") || !strings.Contains(jsval.Str(it.Val("evidence")), "29/10") {
		t.Errorf("da_trao_doi phải đạt + evidence: %s", mustJSON(t, it))
	}
	if m.Val("missing").([]any)[0] != "co_ghi_chu" || len(m.Val("missing").([]any)) != 1 || m.Val("eligible") != false {
		t.Errorf("còn thiếu co_ghi_chu (manual): %s", mustJSON(t, m))
	}

	// log hệ thống không được tính là hoạt động trao đổi
	idSys := newLead(t, s, ctx, omap.Of("name", "Anh Log", "assignees", []any{omap.Of("name", "Lan", "role", "Kinh doanh")}))
	if _, err := s.AddActivity(ctx, a, idSys, omap.Of("type", "note", "title", "Chuyển giai đoạn: Tiếp cận → Tư vấn", "by", "Hệ thống", "date", "2026-10-29")); err != nil {
		t.Fatal(err)
	}
	if m := sug(idSys); itemByKey(m, "da_trao_doi").Val("met") != false {
		t.Errorf("log hệ thống không được tính: %s", mustJSON(t, m))
	}

	// bước cuối / giai đoạn kết thúc: không gợi ý
	for _, st := range []string{"thi-cong", "spam", "truot-thau", "khong-tham-gia"} {
		lid := newLead(t, s, ctx, omap.Of("name", "Kết "+st, "stage", st))
		m := sug(lid)
		if m.Val("nextStage") != "" || m.Val("nextLabel") != "" || m.Val("eligible") != false || len(m.Val("checklist").([]any)) != 0 || len(m.Val("missing").([]any)) != 0 {
			t.Errorf("%s phải không gợi ý: %s", st, mustJSON(t, m))
		}
	}
	// giao-ns -> tu-van (có checklist)
	gn := newLead(t, s, ctx, omap.Of("name", "Anh Giao", "stage", "giao-ns"))
	if m := sug(gn); m.Val("nextStage") != "tu-van" || len(m.Val("checklist").([]any)) != 3 {
		t.Errorf("giao-ns -> tu-van: %s", mustJSON(t, m))
	}

	// khách không có -> 404
	if _, err := s.StageSuggestion(ctx, a, 999); status(err) != 404 {
		t.Errorf("khách không có phải 404: %v", err)
	}
}

func TestStageChecklistAutoItems(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	sug := func(id float64) *omap.Map {
		t.Helper()
		r, err := s.StageSuggestion(ctx, a, id)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map)
	}
	item := func(m *omap.Map, key string) *omap.Map {
		t.Helper()
		for _, x := range m.Val("checklist").([]any) {
			if it := x.(*omap.Map); it.Val("key") == key {
				return it
			}
		}
		t.Fatalf("thiếu mục %s: %s", key, mustJSON(t, m))
		return nil
	}

	// bao-gia: khao_sat auto từ lịch hẹn đã xong hoặc hoạt động site/meeting
	lb := newLead(t, s, ctx, omap.Of("name", "Anh Báo Giá", "stage", "tu-van"))
	if _, err := s.AddAppointment(ctx, a, lb, omap.Of("date", "2026-10-28", "start", "09:00", "title", "Khảo sát", "status", "done")); err != nil {
		t.Fatal(err)
	}
	m := sug(lb)
	if it := item(m, "khao_sat"); it.Val("loai") != "auto" || it.Val("met") != true || !strings.Contains(jsval.Str(it.Val("evidence")), "Lịch hẹn đã xong") {
		t.Errorf("khao_sat từ lịch hẹn done: %s", mustJSON(t, it))
	}
	if it := item(m, "chot_nhu_cau"); it.Val("required") != true || it.Val("loai") != "manual" || it.Val("met") != false {
		t.Errorf("chot_nhu_cau: %s", mustJSON(t, it))
	}
	lb2 := newLead(t, s, ctx, omap.Of("name", "Anh Khảo Sát", "stage", "tu-van"))
	if _, err := s.AddActivity(ctx, a, lb2, withNext(omap.Of("type", "site", "title", "Khảo sát hiện trạng", "date", "2026-10-27"))); err != nil {
		t.Fatal(err)
	}
	if it := item(sug(lb2), "khao_sat"); it.Val("met") != true || !strings.Contains(jsval.Str(it.Val("evidence")), "Khảo sát công trình") {
		t.Errorf("khao_sat từ activity site: %s", mustJSON(t, it))
	}

	// dam-phan: da_bao_gia auto từ activity quote (hoặc email/zalo có chữ báo giá)
	ld := newLead(t, s, ctx, omap.Of("name", "Anh Đàm Phán", "stage", "bao-gia"))
	if it := item(sug(ld), "da_bao_gia"); it.Val("met") != false {
		t.Errorf("chưa gửi báo giá: %s", mustJSON(t, it))
	}
	if _, err := s.AddActivity(ctx, a, ld, withNext(omap.Of("type", "quote", "title", "Gửi báo giá thiết kế", "date", "2026-10-27"))); err != nil {
		t.Fatal(err)
	}
	m = sug(ld)
	if it := item(m, "da_bao_gia"); it.Val("met") != true || !strings.Contains(jsval.Str(it.Val("evidence")), "Gửi báo giá") {
		t.Errorf("da_bao_gia: %s", mustJSON(t, it))
	}
	if len(m.Val("missing").([]any)) != 1 || m.Val("missing").([]any)[0] != "phan_hoi_gia" {
		t.Errorf("thiếu phan_hoi_gia: %s", mustJSON(t, m))
	}

	// chot-hd: xac_nhan_nguoi_quyet_dinh auto từ điểm tiêu chí quyetdinh
	lh := newLead(t, s, ctx, omap.Of("name", "Anh Chốt", "stage", "dam-phan"))
	if it := item(sug(lh), "xac_nhan_nguoi_quyet_dinh"); it.Val("met") != false {
		t.Errorf("chưa chấm điểm quyết định: %s", mustJSON(t, it))
	}
	if _, err := s.SaveScore(ctx, a, lh, omap.Of("checks", omap.Of("quyetdinh", []any{true, false, false, false}))); err != nil {
		t.Fatal(err)
	}
	m = sug(lh)
	if it := item(m, "xac_nhan_nguoi_quyet_dinh"); it.Val("met") != true || !strings.Contains(jsval.Str(it.Val("evidence")), "người quyết định") {
		t.Errorf("xac_nhan_nguoi_quyet_dinh: %s", mustJSON(t, it))
	}

	// các bước còn lại có checklist cấu hình đúng
	for st, wantNext := range map[string]string{"chot-hd": "bao-gia-thi-cong", "bao-gia-thi-cong": "thiet-ke", "thiet-ke": "thi-cong"} {
		lid := newLead(t, s, ctx, omap.Of("name", "Bước "+st, "stage", st))
		if m := sug(lid); m.Val("nextStage") != wantNext || len(m.Val("checklist").([]any)) == 0 {
			t.Errorf("%s -> %s: %s", st, wantNext, mustJSON(t, m))
		}
	}
}

func TestAdvanceStage(t *testing.T) {
	f := newFake()
	s := newSvc(f, "kinhdoanh")
	ctx, a := ctxAs("admin", "ct-1")
	adv := func(id float64, body *omap.Map) (*omap.Map, error) {
		r, err := s.AdvanceStage(ctx, a, id, body)
		if err != nil {
			return nil, err
		}
		return r.(*omap.Map), nil
	}
	sug := func(id float64) *omap.Map {
		t.Helper()
		r, err := s.StageSuggestion(ctx, a, id)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map)
	}

	id := newLead(t, s, ctx, omap.Of("name", "Anh Tiến", "assignees", []any{omap.Of("name", "Lan", "role", "Kinh doanh")}))
	// thiếu mục bắt buộc -> 422 CHECKLIST_INCOMPLETE kèm missing, không đổi giai đoạn
	_, err := adv(id, omap.Of("toStage", "tu-van", "checklistAck", []any{"co_ghi_chu"}))
	var ce *checklistError
	if status(err) != 422 || errCode(err) != "CHECKLIST_INCOMPLETE" || !errors.As(err, &ce) {
		t.Fatalf("thiếu checklist: status %d code %q err %v", status(err), errCode(err), err)
	}
	if len(ce.Missing) != 1 || ce.Missing[0].Key != "da_trao_doi" || ce.Details().Val("missing").([]any)[0].(*omap.Map).Val("label") == "" {
		t.Errorf("missing: %+v", ce.Missing)
	}
	if f.leads[id].Val("giai_doan") != "tiep-can" {
		t.Errorf("giai đoạn bị đổi khi thiếu checklist: %v", f.leads[id].Val("giai_doan"))
	}
	// không thể tự tích mục auto bằng checklistAck khi dữ liệu chưa có
	if _, err := adv(id, omap.Of("toStage", "tu-van", "checklistAck", []any{"co_ghi_chu", "da_trao_doi"})); status(err) != 422 {
		t.Errorf("ack mục auto phải vẫn 422: %v", err)
	}

	// có hoạt động trao đổi + tích mục manual -> chuyển được, ghi nhật ký hệ thống
	if _, err := s.AddActivity(ctx, a, id, withNext(omap.Of("type", "call", "title", "Gọi khai thác nhu cầu", "date", "2026-10-29"))); err != nil {
		t.Fatal(err)
	}
	actsBefore := len(f.acts)
	res, err := adv(id, omap.Of("toStage", "tu-van", "checklistAck", []any{"co_ghi_chu"}, "note", "Khách đã trao đổi concept"))
	if err != nil {
		t.Fatal(err)
	}
	leadOutM := res.Val("lead").(*omap.Map)
	if leadOutM.Val("stage") != "tu-van" || leadOutM.Val("stageChangedAt") == nil {
		t.Errorf("lead sau chuyển: %s", mustJSON(t, leadOutM))
	}
	if sg := res.Val("suggestion").(*omap.Map); sg.Val("currentStage") != "tu-van" || sg.Val("nextStage") != "bao-gia" {
		t.Errorf("suggestion sau chuyển: %s", mustJSON(t, sg))
	}
	if len(f.acts) != actsBefore+1 {
		t.Fatalf("không ghi activity chuyển giai đoạn: %d -> %d", actsBefore, len(f.acts))
	}
	last := f.acts[len(f.acts)-1]
	if last.Val("loai") != "note" || !strings.HasPrefix(jsval.Str(last.Val("tieu_de")), "Chuyển giai đoạn: Tiếp cận → Tư vấn") ||
		last.Val("nguoi_viet") != "Hệ thống" {
		t.Errorf("activity chuyển giai đoạn: %s", mustJSON(t, last))
	}
	content := jsval.Str(last.Val("noi_dung"))
	if !strings.Contains(content, "✓ Đã gọi/trao đổi nhu cầu thiết kế") || !strings.Contains(content, "✓ Có ghi chú/hình buổi trao đổi") ||
		!strings.Contains(content, "Ghi chú: Khách đã trao đổi concept") {
		t.Errorf("nội dung activity: %q", content)
	}
	// activity hệ thống không làm bẩn checklist bước sau (isAutoLogRow)
	m := sug(id)
	for _, x := range m.Val("checklist").([]any) {
		if it := x.(*omap.Map); it.Val("key") == "khao_sat" && it.Val("met") != false {
			t.Errorf("activity chuyển giai đoạn phải bị bỏ qua: %s", mustJSON(t, it))
		}
	}

	// toStage sai / nhảy bước / giao-ns / note quá dài / checklistAck sai dạng -> 400
	if _, err := adv(id, omap.Of("toStage", "dam-phan", "checklistAck", []any{})); status(err) != 400 {
		t.Errorf("nhảy bước phải 400: %v", err)
	}
	if _, err := adv(id, omap.Of("toStage", "giao-ns")); status(err) != 400 {
		t.Errorf("toStage giao-ns phải 400: %v", err)
	}
	if _, err := adv(id, omap.Of("toStage", "bao-gia", "note", strings.Repeat("a", 1001))); status(err) != 400 {
		t.Errorf("note quá dài phải 400: %v", err)
	}
	if _, err := adv(id, omap.Of("toStage", "bao-gia", "checklistAck", "co_ghi_chu")); status(err) != 400 {
		t.Errorf("checklistAck sai dạng phải 400: %v", err)
	}
	// khách terminal -> 400
	term := newLead(t, s, ctx, omap.Of("name", "Anh Dừng", "stage", "spam"))
	if _, err := adv(term, omap.Of("toStage", "tu-van")); status(err) != 400 {
		t.Errorf("khách terminal phải 400: %v", err)
	}

	// chốt hợp đồng: tự đặt wonAt; mục auto lấy từ điểm + manual ack
	lh := newLead(t, s, ctx, omap.Of("name", "Anh Hợp Đồng", "stage", "dam-phan"))
	if _, err := s.SaveScore(ctx, a, lh, omap.Of("checks", omap.Of("quyetdinh", []any{true, false, false, false}))); err != nil {
		t.Fatal(err)
	}
	if _, err := adv(lh, omap.Of("toStage", "chot-hd", "checklistAck", []any{})); status(err) != 422 {
		t.Errorf("thiếu thong_nhat_dieu_khoan phải 422: %v", err)
	}
	res, err = adv(lh, omap.Of("toStage", "chot-hd", "checklistAck", []any{"thong_nhat_dieu_khoan"}))
	if err != nil {
		t.Fatal(err)
	}
	lo := res.Val("lead").(*omap.Map)
	if lo.Val("stage") != "chot-hd" || lo.Val("wonAt") == nil {
		t.Errorf("chot-hd phải có wonAt: %s", mustJSON(t, lo))
	}

	// ghi chú dài đúng 1000 ký tự vẫn được; bước sau: chỉ 1 mục manual
	// (dùng lead mới để tách dữ liệu) - bước bao-gia-thi-cong
	lbt := newLead(t, s, ctx, omap.Of("name", "Anh Báo Giá TC", "stage", "chot-hd"))
	res, err = adv(lbt, omap.Of("toStage", "bao-gia-thi-cong", "checklistAck", []any{"ho_so_thi_cong"}, "note", strings.Repeat("a", 1000)))
	if err != nil || res.Val("lead").(*omap.Map).Val("stage") != "bao-gia-thi-cong" {
		t.Errorf("bao-gia-thi-cong: %v %v", res, err)
	}

	// quyền: chỉ view -> xem suggestion được, advance 403
	sView := newSvc(f, "kinhdoanh")
	sView.access = legacyAccess{perms: "kinhdoanh", grant: omap.Of("kinhdoanh", omap.Of("pipeline", []any{"view"}))}
	uctx, ua := ctxAs("user", "ct-1")
	if _, err := sView.StageSuggestion(uctx, ua, id); err != nil {
		t.Errorf("chỉ view phải xem được gợi ý: %v", err)
	}
	if _, err := sView.AdvanceStage(uctx, ua, id, omap.Of("toStage", "bao-gia", "checklistAck", []any{})); status(err) != 403 {
		t.Errorf("chỉ view advance phải 403: %v", err)
	}

	// phạm vi khách N25: khách ngoài phạm vi -> 404 cho cả suggestion và advance
	f.setScope("u-staff", id)
	staff := &actor.Actor{UID: "u-staff", U: "binh", R: "user", CT: "ct-1"}
	if _, err := s.StageSuggestion(scopeCtx(), staff, lh); status(err) != 404 {
		t.Errorf("suggestion ngoài phạm vi phải 404: %v", err)
	}
	if _, err := s.AdvanceStage(scopeCtx(), staff, lh, omap.Of("toStage", "chot-hd", "checklistAck", []any{"thong_nhat_dieu_khoan"})); status(err) != 404 {
		t.Errorf("advance ngoài phạm vi phải 404: %v", err)
	}

	// PATCH / UpdateLead trực tiếp giữ hành vi cũ (không siết checklist ở v1 - Q-H2-2)
	lDirect := newLead(t, s, ctx, omap.Of("name", "Anh Kéo Thả", "stage", "tiep-can"))
	if _, err := s.UpdateLead(ctx, a, lDirect, omap.Of("stage", "tu-van")); err != nil {
		t.Errorf("UpdateLead cũ phải giữ nguyên: %v", err)
	}
	if f.leads[lDirect].Val("giai_doan") != "tu-van" {
		t.Errorf("UpdateLead không đổi giai đoạn: %v", f.leads[lDirect].Val("giai_doan"))
	}
}
