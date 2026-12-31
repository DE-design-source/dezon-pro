package requests

import (
	"strings"
	"testing"
	"time"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func mustObj(t *testing.T, s string) *omap.Map {
	t.Helper()
	v, err := omap.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := v.(*omap.Map)
	if !ok {
		t.Fatalf("không phải object: %s", s)
	}
	return m
}

func wantErrCode(t *testing.T, err error, wantStatus int, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("muốn lỗi %d %s, nhận nil", wantStatus, wantCode)
	}
	st, code := apperr.Status(err)
	if st != wantStatus || (wantCode != "" && code != wantCode) {
		t.Fatalf("muốn %d %s, nhận %d %s (%v)", wantStatus, wantCode, st, code, err)
	}
}

func TestParseSubmitAllEightTypes(t *testing.T) {
	cases := []struct {
		typ, body, wantTitle string
	}{
		{TypeAttendanceExplain, `{"type":"attendance_explain","fields":{"from":"2026-12-30","start":"08:05","end":"17:30"},"reason":"Quên chấm","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, "Giải trình chấm công — 2026-12-30"},
		{TypeBusinessTrip, `{"type":"business_trip","fields":{"place":" Công trường Lô B12 ","from":"2026-12-31","to":"2027-01-02","amount":"3000000"},"reason":"Khảo sát","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12"}`, "Đi công tác — Công trường Lô B12 (2026-12-31 → 2027-01-02)"},
		{TypeAdvance, `{"type":"advance","fields":{"from":"2026-12-31","amount":"5000000"},"reason":"Tạm ứng công tác","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a13"}`, "Tạm ứng — 5.000.000 đ"},
		{TypeReimbursement, `{"type":"reimbursement","fields":{"from":"2026-12-31","amount":"1200000","advanceRefId":"123"},"reason":"Quyết toán","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a14"}`, "Hoàn ứng — 1.200.000 đ"},
		{TypePaymentRequest, `{"type":"payment_request","fields":{"payee":"Công ty Thép Hòa Phát","amount":"2500000","from":"2027-01-05"},"reason":"Thanh toán","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a15"}`, "Đề nghị thanh toán — Công ty Thép Hòa Phát — 2.500.000 đ"},
		{TypePurchaseRequest, `{"type":"purchase_request","fields":{"item":"Máy đo laser","qty":"2 cái","amount":"4000000","from":"2027-01-10"},"reason":"Cần dùng","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a16"}`, "Đề xuất mua sắm — Máy đo laser (2 cái)"},
		{TypeEquipmentRequest, `{"type":"equipment_request","fields":{"kind":"Laptop","item":"Laptop Revit RAM 32GB","from":"2027-01-15"},"reason":"Công việc","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a17"}`, "Cấp phát thiết bị — Laptop — Laptop Revit RAM 32GB"},
		{TypeResignation, `{"type":"resignation","fields":{"leaveDate":"2027-01-31","handoverNote":"Bàn giao hồ sơ"},"idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a18"}`, "Đề nghị thôi việc — 2027-01-31"},
	}
	for _, c := range cases {
		in, err := parseSubmitBody(mustObj(t, c.body))
		if err != nil {
			t.Fatalf("%s: %v", c.typ, err)
		}
		if in.Type != c.typ || in.Title != c.wantTitle || len(in.Fingerprint) != 64 {
			t.Fatalf("%s parsed sai: %+v", c.typ, in)
		}
	}
}

func TestParseSubmitOptionalFieldShapeAndNormalize(t *testing.T) {
	body1 := mustObj(t, `{"type":"business_trip","fields":{"place":"  A  ","from":"2026-12-31","to":"2026-12-31"},"reason":"  Lý do  ","idempotencyKey":"2F6C6E0E-6C9B-4D6E-8F4E-2F1D7B7E6A11"}`)
	in1, err := parseSubmitBody(body1)
	if err != nil {
		t.Fatal(err)
	}
	if in1.Fields.Val("place") != "A" || in1.Fields.Val("amount") != nil || in1.Reason != "Lý do" || in1.IdempotencyKey != "2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11" {
		t.Fatalf("normalize sai: %+v", in1)
	}
	body2 := mustObj(t, `{"type":"business_trip","fields":{"place":"A","from":"2026-12-31","to":"2026-12-31","amount":null},"reason":"Lý do","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12"}`)
	in2, err := parseSubmitBody(body2)
	if err != nil {
		t.Fatal(err)
	}
	if in1.Fingerprint != in2.Fingerprint {
		t.Fatal("cùng nội dung chuẩn hóa phải cùng fingerprint")
	}
	body3 := mustObj(t, `{"type":"business_trip","fields":{"place":"A","from":"2026-12-31","to":"2026-12-31","amount":"1000"},"reason":"Lý do","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12"}`)
	in3, _ := parseSubmitBody(body3)
	if in1.Fingerprint == in3.Fingerprint {
		t.Fatal("khác payload phải khác fingerprint")
	}
	// resignation reason vắng được, handoverNote null; output fields vẫn có đủ khoá.
	in4, err := parseSubmitBody(mustObj(t, `{"type":"resignation","fields":{"leaveDate":"2027-01-31"},"idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12"}`))
	if err != nil || in4.Reason != "" || in4.Fields.Val("handoverNote") != nil {
		t.Fatalf("resignation optional sai: %+v %v", in4, err)
	}
	// attendance chỉ cần một trong start/end.
	if _, err := parseSubmitBody(mustObj(t, `{"type":"attendance_explain","fields":{"from":"2026-12-30","start":"08:00"},"reason":"Quên","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12"}`)); err != nil {
		t.Fatalf("chỉ start: %v", err)
	}
	// reason trim trước khi đếm độ dài: 2000 ký tự thật + khoảng trắng hai đầu vẫn hợp lệ.
	trimmedReason := `{"type":"resignation","fields":{"leaveDate":"2027-01-31"},"reason":"  ` + strings.Repeat("ă", 2000) + `  ","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12"}`
	in5, err := parseSubmitBody(mustObj(t, trimmedReason))
	if err != nil || in5.Reason != strings.Repeat("ă", 2000) {
		t.Fatalf("reason trim trước khi đếm phải qua: %v", err)
	}
}

func TestParseSubmitStrictRejects(t *testing.T) {
	cases := []struct {
		name, body string
		status     int
		code       string
	}{
		{"thiếu key", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x"}`, 400, "IDEMPOTENCY_KEY_REQUIRED"},
		{"key rỗng", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x","idempotencyKey":" "}`, 400, "IDEMPOTENCY_KEY_REQUIRED"},
		{"key sai", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x","idempotencyKey":"abc"}`, 400, "INVALID_INPUT"},
		{"client company", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11","companyId":"ct"}`, 400, "INVALID_INPUT"},
		{"client requester", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11","requesterId":"u"}`, 400, "INVALID_INPUT"},
		{"client status", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11","status":"approved"}`, 400, "INVALID_INPUT"},
		{"trường lạ trong fields", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1","approverIds":[]},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"amount number float", `{"type":"advance","fields":{"from":"2026-12-31","amount":1000},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"amount 0", `{"type":"advance","fields":{"from":"2026-12-31","amount":"0"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"amount thập phân", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1.5"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"amount leading zero", `{"type":"advance","fields":{"from":"2026-12-31","amount":"01"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"amount quá dài", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1234567890123456789"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"ngày sai", `{"type":"advance","fields":{"from":"2026-02-30","amount":"1"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"thiếu reason", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"reason 2001", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"` + strings.Repeat("ă", 2001) + `","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"control trong text", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x\u0000y","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"control C1 trong text", `{"type":"advance","fields":{"from":"2026-12-31","amount":"1"},"reason":"x\u0085y","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"business trip đảo ngày", `{"type":"business_trip","fields":{"place":"A","from":"2026-12-31","to":"2026-12-30"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"attendance thiếu giờ", `{"type":"attendance_explain","fields":{"from":"2026-12-30"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"attendance giờ sai", `{"type":"attendance_explain","fields":{"from":"2026-12-30","start":"8:00"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"attendance end trước", `{"type":"attendance_explain","fields":{"from":"2026-12-30","start":"17:00","end":"08:00"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"equipment kind lạ", `{"type":"equipment_request","fields":{"kind":"Máy bay","item":"A","from":"2027-01-01"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"advanceRefId sai", `{"type":"reimbursement","fields":{"from":"2026-12-31","amount":"1","advanceRefId":"abc"},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"loại lạ", `{"type":"leave","fields":{},"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
		{"fields không object", `{"type":"advance","fields":[],"reason":"x","idempotencyKey":"2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"}`, 400, "INVALID_INPUT"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseSubmitBody(mustObj(t, c.body))
			wantErrCode(t, err, c.status, c.code)
		})
	}
}

func TestParsePolicyBody(t *testing.T) {
	ok := mustObj(t, `{"enabled":true,"steps":[{"label":"Quản lý","approverIds":["2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"]},{"label":"Kế toán","approverIds":["2F6C6E0E-6C9B-4D6E-8F4E-2F1D7B7E6A12","2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a13"]}],"version":0}`)
	in, err := parsePolicyBody(ok)
	if err != nil || !in.Enabled || len(in.Steps) != 2 || in.Steps[1].ApproverIDs[0] != "2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a12" {
		t.Fatalf("policy ok sai: %+v %v", in, err)
	}
	if len(policyStepsToJSON(in.Steps)) != 2 {
		t.Fatal("steps JSON sai")
	}
	bad := []string{
		`{"enabled":true,"steps":[],"version":0}`,
		`{"enabled":false,"steps":[],"version":-1}`,
		`{"enabled":false,"steps":[],"version":1.5}`,
		`{"enabled":false,"steps":[],"version":1,"extra":1}`,
		`{"enabled":"true","steps":[],"version":0}`,
		`{"enabled":true,"steps":[{"label":"","approverIds":["2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"]}],"version":0}`,
		`{"enabled":true,"steps":[{"label":"A","approverIds":[]}],"version":0}`,
		`{"enabled":true,"steps":[{"label":"A","approverIds":["2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11","2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"]}],"version":0}`,
		`{"enabled":true,"steps":[{"label":"A","approverIds":["x"]}],"version":0}`,
		`{"enabled":false,"steps":[{"label":"A","approverIds":["2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"],"x":1}],"version":0}`,
	}
	for i, b := range bad {
		_, err := parsePolicyBody(mustObj(t, b))
		wantErrCode(t, err, 400, "INVALID_INPUT")
		_ = i
	}
}

func TestDecisionBodyStrict(t *testing.T) {
	in, err := parseDecisionBody(mustObj(t, `{"version":1,"decision":"approve","note":"  ok  "}`))
	if err != nil || !in.Approved || in.Note != "ok" {
		t.Fatalf("approve sai: %+v %v", in, err)
	}
	if _, err := parseDecisionBody(mustObj(t, `{"version":1,"decision":"approve"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := parseDecisionBody(mustObj(t, `{"version":1,"decision":"reject","note":"   "}`)); err == nil {
		t.Fatal("reject thiếu note phải lỗi")
	}
	if _, err := parseDecisionBody(mustObj(t, `{"version":0,"decision":"approve"}`)); err == nil {
		t.Fatal("version 0 phải lỗi")
	}
	if _, err := parseDecisionBody(mustObj(t, `{"version":1.5,"decision":"approve"}`)); err == nil {
		t.Fatal("version float phải lỗi")
	}
	if _, err := parseDecisionBody(mustObj(t, `{"version":1,"decision":"ok"}`)); err == nil {
		t.Fatal("decision sai phải lỗi")
	}
	if _, err := parseDecisionBody(mustObj(t, `{"version":1,"decision":"approve","extra":1}`)); err == nil {
		t.Fatal("extra phải lỗi")
	}
}

func TestCursorContextAndTamper(t *testing.T) {
	s := &Service{cursorSecret: requestCursorKey("test-secret"), now: func() time.Time { return time.Unix(0, 0) }}
	raw := s.encodeCursor(requestCursorPos{CreatedAt: "2026-12-30T07:00:00Z", ID: "12"}, cursorKindMine, "ct1", "u1", "pending")
	pos, err := s.decodeCursor(raw, cursorKindMine, "ct1", "u1", "pending")
	if err != nil || pos.ID != "12" || pos.CreatedAt != "2026-12-30T07:00:00Z" {
		t.Fatalf("cursor decode: %+v %v", pos, err)
	}
	for _, c := range []struct{ raw, kind, ct, u, filter string }{
		{raw, cursorKindInbox, "ct1", "u1", "pending"},
		{raw, cursorKindMine, "ct2", "u1", "pending"},
		{raw, cursorKindMine, "ct1", "u2", "pending"},
		{raw, cursorKindMine, "ct1", "u1", "approved"},
		{raw + "x", cursorKindMine, "ct1", "u1", "pending"},
		{"bad", cursorKindMine, "ct1", "u1", "pending"},
	} {
		_, err := s.decodeCursor(c.raw, c.kind, c.ct, c.u, c.filter)
		wantErrCode(t, err, 400, "INVALID_CURSOR")
	}
}

func TestAmountMax18AndFieldHelpers(t *testing.T) {
	if !validMoney("999999999999999999") || validMoney("1000000000000000000") || validMoney("1e3") {
		t.Fatal("validMoney sai")
	}
	if jsval.Str(mustObj(t, `{"x":"y"}`).Val("x")) != "y" {
		t.Fatal("omap decode")
	}
}
