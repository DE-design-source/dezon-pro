package hr

import (
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

func TestWorkbenchCreatePureValidation(t *testing.T) {
	if k, err := normalizeWorkbenchKey(" AAAAAAAA-BBBB-4CCC-8DDD-EEEEEEEEEEEE "); err != nil || k != "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee" {
		t.Fatalf("key normalize = %q %v", k, err)
	}
	if _, err := normalizeWorkbenchKey(""); err == nil {
		t.Fatal("key rỗng phải lỗi")
	}
	if _, err := normalizeWorkbenchKey("11111111-1111-1111-1111-111111111111"); err == nil {
		t.Fatal("UUID không phải v4 phải lỗi")
	}
	d := 1.5
	base := contracts.WorkbenchHRRequestInput{Type: "leave", From: "2026-12-30", To: "2026-12-31", LeaveKind: "annual", Days: &d, Reason: "ốm", IdempotencyKey: "11111111-1111-4111-8111-111111111111"}
	a := workbenchFingerprint(base)
	if a == "" || a != workbenchFingerprint(base) {
		t.Fatal("fingerprint phải ổn định")
	}
	b := base
	otherDays := 2.0
	b.Days = &otherDays
	if a == workbenchFingerprint(b) {
		t.Fatal("fingerprint phải đổi khi payload đổi")
	}
	norm, err := normalizeWorkbenchHRInput(contracts.WorkbenchHRRequestInput{Type: "late", From: "2026-12-30", Reason: "  muộn  "})
	if err != nil || norm.To != "2026-12-30" || norm.Reason != "muộn" {
		t.Fatalf("late normalize = %+v %v", norm, err)
	}
	if _, err := normalizeWorkbenchHRInput(contracts.WorkbenchHRRequestInput{Type: "leave", From: "2026-12-30", LeaveKind: "annual", Days: &d}); err != nil {
		t.Fatal(err)
	}
	bad := mutDate()
	if _, err := normalizeWorkbenchHRInput(bad); err == nil {
		t.Fatal("ngày không tồn tại phải lỗi")
	}
}

func TestWorkbenchCreateOTAndStepRules(t *testing.T) {
	h := 1.0
	base := contracts.WorkbenchHRRequestInput{Type: "ot", From: "2026-12-30", Hours: &h, Start: "17:00", End: "18:00", Reason: "x"}
	if _, err := normalizeWorkbenchHRInput(base); err != nil {
		t.Fatalf("OT 17:00-18:00 với 1 giờ phải hợp lệ: %v", err)
	}
	badH := 9.0
	bad := base
	bad.Hours = &badH
	if _, err := normalizeWorkbenchHRInput(bad); err == nil {
		t.Fatal("OT 17:00-18:00 với 9 giờ phải lỗi")
	}
	// 17:30-18:45 = 75 phút -> 1.3 giờ (cùng bước làm tròn 0,1 giờ của FE)
	okH := 1.3
	odd := base
	odd.Start, odd.End, odd.Hours = "17:30", "18:45", &okH
	if _, err := normalizeWorkbenchHRInput(odd); err != nil {
		t.Fatalf("OT 17:30-18:45 với 1.3 giờ phải hợp lệ: %v", err)
	}
	// Đơn HR chỉ hỗ trợ 1 người duyệt mỗi bước.
	one := contracts.WorkbenchHRRequestInput{Type: "late", From: "2026-12-30", Reason: "x", Steps: []contracts.WorkbenchHRStep{{Label: "A", ApproverIDs: []string{"u1"}}}}
	if _, err := normalizeWorkbenchHRInput(one); err != nil {
		t.Fatalf("1 người/bước phải hợp lệ: %v", err)
	}
	two := one
	two.Steps = []contracts.WorkbenchHRStep{{Label: "A", ApproverIDs: []string{"u1", "u2"}}}
	if _, err := normalizeWorkbenchHRInput(two); err == nil {
		t.Fatal("2 người trong 1 bước HR phải lỗi")
	}
	// Chỉ đúng người được phân công mới duyệt bước có uid; bước cũ không có uid giữ hành vi cũ.
	if !hrStepAllowsActor(omap.Of("uid", "u-1", "state", "active"), "u-1") || hrStepAllowsActor(omap.Of("uid", "u-1", "state", "active"), "u-2") {
		t.Fatal("kiểm uid bước HR sai")
	}
	if !hrStepAllowsActor(omap.Of("state", "active"), "anyone") {
		t.Fatal("bước legacy không có uid phải cho phép như cũ")
	}
}

func mutDate() contracts.WorkbenchHRRequestInput {
	d := 1.0
	return contracts.WorkbenchHRRequestInput{Type: "leave", From: "2026-02-30", LeaveKind: "annual", Days: &d}
}
