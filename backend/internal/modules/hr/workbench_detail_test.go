package hr

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func wbDetailRow(steps any) *omap.Map {
	return omap.Of(
		"id", "9007199254740993", "loai", "leave", "tieu_de", "Đơn thử",
		"tu_ngay", "2026-12-29", "den_ngay", "2026-12-30", "loai_nghi", "annual",
		"so_ngay", 1.5, "so_gio", nil, "ly_do", "Lý do",
		"ngay_tao", "2026-12-29T03:00:00Z", "cac_buoc", steps,
	)
}

func wbStepKeys(step any) string {
	return strings.Join(jsval.AsMap(step).Keys(), ",")
}

func TestWorkbenchRequestDetailStepsEnrichedAndSafe(t *testing.T) {
	steps := []any{
		omap.Of("state", "done", "name", "Trần Văn Dự Kiến", "role", "Quản lý trực tiếp", "empId", 999999,
			"by", "nguoiduyet_that", "time", "29/12/2026 · 08:00", "note", "Đồng ý <b>an toàn</b>", "secret", "hidden"),
		omap.Of("state", "rejected", "name", "Phòng Nhân sự", "role", "Nhân sự (HR)",
			"by", "hr_user", "time", "30/12/2026 · 17:45", "note", "Thiếu chứng từ"),
		omap.Of("state", "active", "name", "Nguyễn Văn Chờ", "role", "Quản lý trực tiếp",
			"by", "zz_wait", "time", "29/12/2026 · 08:00", "note", "Không lộ bước chờ"),
		omap.Of("state", "waiting", "name", "Phòng Nhân sự", "role", "HR"),
		omap.Of("state", "done"),
	}
	out, err := workbenchRequestDetailSteps(wbDetailRow(steps))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 5 {
		t.Fatalf("steps=%d", len(out))
	}
	wantKeys := []string{
		"order,state,assigneeName,assigneeRole,handledBy,handledAt,note",
		"order,state,assigneeName,assigneeRole,handledBy,handledAt,note",
		"order,state,assigneeName,assigneeRole",
		"order,state,assigneeName,assigneeRole",
		"order,state",
	}
	for i, want := range wantKeys {
		if got := wbStepKeys(out[i]); got != want {
			t.Errorf("step %d keys=%q muốn %q", i, got, want)
		}
	}
	s0 := jsval.AsMap(out[0])
	if s0.Val("order") != 1 || s0.Val("state") != "done" ||
		s0.Val("assigneeName") != "Trần Văn Dự Kiến" || s0.Val("assigneeRole") != "Quản lý trực tiếp" ||
		s0.Val("handledBy") != "nguoiduyet_that" || s0.Val("handledAt") != "29/12/2026 · 08:00" ||
		s0.Val("note") != "Đồng ý <b>an toàn</b>" {
		t.Errorf("step 1 = %v", s0)
	}
	if s0.Has("empId") || s0.Has("secret") || s0.Has("name") || s0.Has("role") || s0.Has("by") || s0.Has("time") {
		t.Errorf("step 1 lộ/giữ tên trường cũ: %v", s0)
	}
	raw, _ := omap.MarshalString(out)
	for _, forbidden := range []string{"999999", "hidden", `"empId"`, `"secret"`, "Không lộ bước chờ", "zz_wait"} {
		if strings.Contains(raw, forbidden) {
			t.Errorf("detail steps lộ dữ liệu bị cấm %q: %s", forbidden, raw)
		}
	}
	if !strings.Contains(raw, "Đồng ý <b>an toàn</b>") {
		t.Errorf("note phải giữ nguyên text, không HTML-escape: %s", raw)
	}
	s1 := jsval.AsMap(out[1])
	if s1.Val("state") != "rejected" || s1.Val("handledBy") != "hr_user" || s1.Val("handledAt") != "30/12/2026 · 17:45" || s1.Val("note") != "Thiếu chứng từ" {
		t.Errorf("step rejected = %v", s1)
	}
	// Bước chưa xử lý chỉ có người dự kiến, không lộ note/by/time.
	for _, i := range []int{2, 3} {
		s := jsval.AsMap(out[i])
		if s.Has("handledBy") || s.Has("handledAt") || s.Has("note") {
			t.Errorf("bước chưa xử lý %d lộ handled/note: %v", i, s)
		}
	}
}

func TestWorkbenchRequestDetailFieldsMalformedAndOversized(t *testing.T) {
	longName := strings.Repeat("a", 201)
	longNote := strings.Repeat("b", 2001)
	badSteps := []any{
		omap.Of("state", "done", "name", omap.Of("x", "y"), "role", 12.0, "by", true,
			"time", "2026-12-29T08:00:00Z", "note", omap.Of("bad", "object")),
		omap.Of("state", "done", "name", "   ", "role", longName, "by", strings.Repeat("u", 201),
			"time", "31/02/2026 · 08:00", "note", longNote),
		omap.Of("state", "done", "name", "  Tên Unicode 李  ", "role", "  Vai trò  ", "by", "  user_ok  ",
			"time", " 29/12/2026 · 08:00 ", "note", "  Dòng 1\nDòng 2  "),
		omap.Of("state", "done", "by", "bad\x00user", "time", "29/12/2026 · 24:00", "note", "bad\x00note"),
		omap.Of("state", "active", "time", "29/12/2026 · 08:00", "note", "Không lộ"),
		omap.Of("state", "done", "by", "user_control", "time", "1/2/2026 · 8:00", "note", "bad\x01ctrl"),
	}
	out, err := workbenchRequestDetailSteps(wbDetailRow(badSteps))
	if err != nil {
		t.Fatal(err)
	}
	if keys := wbStepKeys(out[0]); keys != "order,state" {
		t.Errorf("bước sai kiểu phải chỉ còn order,state: %q", keys)
	}
	if keys := wbStepKeys(out[1]); keys != "order,state" {
		t.Errorf("bước oversized sai: %q", keys)
	}
	s2 := jsval.AsMap(out[2])
	if s2.Val("assigneeName") != "Tên Unicode 李" || s2.Val("assigneeRole") != "Vai trò" ||
		s2.Val("handledBy") != "user_ok" || s2.Val("handledAt") != "29/12/2026 · 08:00" ||
		s2.Val("note") != "Dòng 1\nDòng 2" {
		t.Errorf("bước hợp lệ bị trim/sai: %v", s2)
	}
	if keys := wbStepKeys(out[3]); keys != "order,state" {
		t.Errorf("bước NUL/giờ 24:00 phải bỏ field xấu: %q", keys)
	}
	if keys := wbStepKeys(out[4]); keys != "order,state" {
		t.Errorf("bước active không lộ time/note: %q", keys)
	}
	if keys := wbStepKeys(out[5]); keys != "order,state,handledBy" {
		t.Errorf("bước time không đủ 2 chữ số/control phải giữ đúng field: %q", keys)
	}
	for _, bad := range []any{
		[]any{},
		"không phải mảng",
		[]any{omap.Of("state", "bogus")},
		[]any{"x"},
	} {
		if _, err := workbenchRequestDetailSteps(wbDetailRow(bad)); err == nil {
			t.Errorf("steps hỏng %v phải lỗi", bad)
		}
	}
	if _, ok := workbenchSafeText(longName, workbenchStepNameMax); ok {
		t.Error("text quá dài phải bị từ chối")
	}
	if _, ok := workbenchSafeText("bad\x00", 200); ok {
		t.Error("NUL phải bị từ chối")
	}
	if _, ok := workbenchSafeStepTime("29/12/2026 · 08:00"); !ok {
		t.Error("giờ VN hợp lệ phải nhận")
	}
	for _, bad := range []any{
		"30/02/2026 · 08:00", "29/12/2026 · 25:00", "29/12/2026 · 8:00", "29-12-2026 · 08:00",
		"2026-12-29T08:00:00Z", 123.0, nil, omap.Of("x", "y"),
	} {
		if _, ok := workbenchSafeStepTime(bad); ok {
			t.Errorf("giờ sai %v phải bị ẩn", bad)
		}
	}
}

func TestWorkbenchRequestDetailItemListMinimalAndRequester(t *testing.T) {
	steps := []any{
		omap.Of("state", "done", "name", "Người Dự Kiến", "role", "Quản lý", "by", "nguoixuly",
			"time", "29/12/2026 · 08:00", "note", "Ý kiến thật", "empId", 123.0),
		omap.Of("state", "active", "name", "Phòng Nhân sự", "role", "HR", "note", "Không lộ"),
	}
	row := wbDetailRow(steps)
	dest := omap.Of("kind", "record", "path", "/cham-cong?request=9007199254740993#attendance", "label", "Mở đơn HR")

	detail, err := workbenchRequestDetailItem(row, dest, "Nguyễn Văn Chủ")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Val("requesterName") != "Nguyễn Văn Chủ" || detail.Val("status") != "pending" || detail.Val("progressState") != "available" {
		t.Fatalf("detail sai: %v", detail)
	}
	dsteps := jsval.AsArray(detail.Val("steps"))
	if len(dsteps) != 2 || wbStepKeys(dsteps[0]) != "order,state,assigneeName,assigneeRole,handledBy,handledAt,note" ||
		wbStepKeys(dsteps[1]) != "order,state,assigneeName,assigneeRole" {
		t.Fatalf("detail steps sai: %v", dsteps)
	}
	noReq, err := workbenchRequestDetailItem(row, dest, "")
	if err != nil {
		t.Fatal(err)
	}
	if noReq.Has("requesterName") {
		t.Fatalf("không có tên người gửi phải bỏ khoá: %v", noReq)
	}

	listItem, err := workbenchRequestItem(row, dest)
	if err != nil {
		t.Fatal(err)
	}
	if listItem.Has("requesterName") || listItem.Has("assigneeName") || listItem.Has("handledBy") || listItem.Has("note") {
		t.Fatalf("list lộ field detail: %v", listItem)
	}
	lsteps := jsval.AsArray(listItem.Val("steps"))
	for i, st := range lsteps {
		if keys := wbStepKeys(st); keys != "order,state" {
			t.Fatalf("list step %d lộ field: %q", i, keys)
		}
	}
	listRaw, _ := omap.MarshalString(listItem)
	for _, secret := range []string{"Người Dự Kiến", "Quản lý", "nguoixuly", "29/12/2026", "Ý kiến thật", "Phòng Nhân sự", "Không lộ", "Nguyễn Văn Chủ"} {
		if strings.Contains(listRaw, secret) {
			t.Errorf("list lộ %q: %s", secret, listRaw)
		}
	}

	// Record malformed: detail vẫn unknown, steps rỗng, không lộ field bước; requesterName vẫn có nếu xác định.
	badRow := wbDetailRow([]any{omap.Of("state", "done", "name", "Bí mật", "note", "Ghi chú nội bộ"), omap.Of("state", "bogus")})
	badDetail, err := workbenchRequestDetailItem(badRow, dest, "Người Gửi")
	if err != nil {
		t.Fatal(err)
	}
	if badDetail.Val("status") != "unknown" || badDetail.Val("progressState") != "unavailable" ||
		len(jsval.AsArray(badDetail.Val("steps"))) != 0 || badDetail.Val("requesterName") != "Người Gửi" {
		t.Fatalf("detail unknown sai: %v", badDetail)
	}
	badRaw, _ := omap.MarshalString(badDetail)
	if strings.Contains(badRaw, "Bí mật") || strings.Contains(badRaw, "Ghi chú nội bộ") {
		t.Fatalf("detail unknown lộ bước: %s", badRaw)
	}
}
