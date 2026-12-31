package requests

import (
	"strings"
	"testing"
)

func TestParseSubmitStepsAndFingerprint(t *testing.T) {
	key := "2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11"
	u1 := "11111111-1111-1111-1111-111111111111"
	u2 := "22222222-2222-2222-2222-222222222222"
	base := `{"type":"advance","fields":{"from":"2026-12-31","amount":"5000000"},"reason":"Tạm ứng","idempotencyKey":"` + key + `"}`

	in, err := parseSubmitBody(mustObj(t, base))
	if err != nil {
		t.Fatal(err)
	}
	if in.HasSteps || len(in.Steps) != 0 {
		t.Fatalf("vắng steps phải giữ legacy: %+v", in)
	}
	legacyFP := in.Fingerprint

	withSteps := base[:len(base)-1] + `,"steps":[{"label":" Quản lý ","approverIds":["` + strings.ToUpper(u1) + `","` + u2 + `"]}]}`
	in2, err := parseSubmitBody(mustObj(t, withSteps))
	if err != nil {
		t.Fatal(err)
	}
	if !in2.HasSteps || len(in2.Steps) != 1 || in2.Steps[0].Label != "Quản lý" || len(in2.Steps[0].ApproverIDs) != 2 ||
		in2.Steps[0].ApproverIDs[0] != u1 || in2.Steps[0].ApproverIDs[1] != u2 {
		t.Fatalf("steps parse sai: %+v", in2.Steps)
	}
	if in2.Fingerprint == legacyFP {
		t.Fatalf("fingerprint có steps phải khác v1")
	}
	// Cùng nội dung chuẩn hóa -> cùng fingerprint; khác nhãn/thứ tự/người -> khác.
	withSteps2 := base[:len(base)-1] + `,"steps":[{"label":"Quản lý","approverIds":["` + u1 + `","` + u2 + `"]}]}`
	in3, err := parseSubmitBody(mustObj(t, withSteps2))
	if err != nil || in3.Fingerprint != in2.Fingerprint {
		t.Fatalf("fingerprint v2 không ổn định: %v %s %s", err, in2.Fingerprint, in3.Fingerprint)
	}
	reordered := base[:len(base)-1] + `,"steps":[{"label":"Quản lý","approverIds":["` + u2 + `","` + u1 + `"]}]}`
	in4, err := parseSubmitBody(mustObj(t, reordered))
	if err != nil || in4.Fingerprint == in2.Fingerprint {
		t.Fatalf("đổi thứ tự người phải đổi fingerprint: %v", err)
	}

	bad := []string{
		base[:len(base)-1] + `,"steps":[]}`,
		base[:len(base)-1] + `,"steps":null}`,
		base[:len(base)-1] + `,"steps":[{"label":"A","approverIds":["` + u1 + `","` + u1 + `"]}]}`,
		base[:len(base)-1] + `,"steps":[{"label":"A","approverIds":[]}]}`,
		base[:len(base)-1] + `,"steps":[{"label":"","approverIds":["` + u1 + `"]}]}`,
		base[:len(base)-1] + `,"steps":[{"label":"` + strings.Repeat("x", 101) + `","approverIds":["` + u1 + `"]}]}`,
		base[:len(base)-1] + `,"steps":[{"label":"A","approverIds":["not-uuid"]}]}`,
		base[:len(base)-1] + `,"steps":[{"label":"A","approverIds":["` + u1 + `"],"name":"Giả"}]}`,
	}
	for _, b := range bad {
		_, err := parseSubmitBody(mustObj(t, b))
		wantErrCode(t, err, 400, "INVALID_INPUT")
	}
	// Quá 10 bước.
	var many []string
	for i := 0; i < 11; i++ {
		many = append(many, `{"label":"B","approverIds":["`+u1+`"]}`)
	}
	_, err = parseSubmitBody(mustObj(t, base[:len(base)-1]+`,"steps":[`+strings.Join(many, ",")+`]}`))
	wantErrCode(t, err, 400, "INVALID_INPUT")
}

func TestSearchNorm(t *testing.T) {
	cases := map[string]string{
		"  Nguyễn Văn Đức ": "nguyen van duc",
		"KỸ THUẬT":          "ky thuat",
		"Phòng Kế toán":     "phong ke toan",
	}
	for in, want := range cases {
		if got := searchNorm(in); got != want {
			t.Fatalf("searchNorm(%q)=%q muốn %q", in, got, want)
		}
	}
}
