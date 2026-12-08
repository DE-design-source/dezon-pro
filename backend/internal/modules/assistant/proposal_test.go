package assistant

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/omap"
)

// zzPropose: công cụ đề xuất mẫu cho test: sửa ghi chú n dòng (n = args["n"]).
func zzPropose(t *testing.T, name string, act string) {
	t.Helper()
	withSpec(t, toolSpec{Name: name, Desc: "x", Tabs: []string{"boc"}, Act: act,
		Params: obj(nil, map[string]*gemini.Schema{"n": integer("số dòng")}),
		Run: func(ctx context.Context, tn *turn, args map[string]any) (any, error) {
			p := newProposal("boc", "sua", "Sửa ghi chú")
			for i := 0; i < argInt(args, "n", 1, 0, 100); i++ {
				p.target("Dòng", "L"+string(rune('a'+i%26)))
			}
			p.change("", "ghiChu", "Ghi chú", "gọi 0909123456", "mới").exec(omap.Of("maDA", tn.maDA, "lineIds", []any{"La"}))
			return tn.offer(p)
		}})
}

// Công cụ đề xuất chỉ gửi / chạy khi có quyền thao tác ở tab; thiếu quyền -> {"error"}.
func TestProposeToolNeedsAct(t *testing.T) {
	zzPropose(t, "zzProposeEdit", "edit")
	acc := &fakeAccess{noAct: map[string]bool{"boc/edit": true}}
	s := newSvcView(nil, acc, newData(), nil)
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	ts, err := s.toolsFor(ctxCo(), tn, "boc")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(toolNamesOf(ts), "zzProposeEdit") {
		t.Errorf("không có quyền Sửa mà vẫn gửi công cụ đề xuất")
	}
	if got := runView(s, staff, "boc", "DA-1", "zzProposeEdit", nil); !strings.Contains(got, "Bạn không có quyền Sửa ở QS > Bóc tách") {
		t.Errorf("chạy khi thiếu quyền: %s", got)
	}
	s2 := newSvcView(nil, &fakeAccess{}, newData(), nil)
	ts, _ = s2.toolsFor(ctxCo(), &turn{s: s2, a: staff, tab: "boc"}, "boc")
	if !strings.Contains(toolNamesOf(ts), "zzProposeEdit") {
		t.Errorf("có quyền Sửa mà không gửi công cụ đề xuất")
	}
}

// canAct: theo Can từng thao tác; Công ty không bao giờ; lỗi đọc quyền -> lỗi.
func TestCanAct(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{noAct: map[string]bool{"*/delete": true}}, newData(), nil)
	tn := &turn{s: s, a: staff}
	tn.init(s)
	if ok, _ := canAct(ctxCo(), tn, "boc", "edit"); !ok {
		t.Errorf("edit phải được")
	}
	if ok, _ := canAct(ctxCo(), tn, "boc", "delete"); ok {
		t.Errorf("delete phải bị cấm")
	}
	if msg, _ := needAct(ctxCo(), tn, "delete", "boc", "chiphi"); msg != "Bạn không có quyền Xoá ở QS > Bóc tách" {
		t.Errorf("needAct: %q", msg)
	}
	if ok, _ := canAct(ctxCo(), tn, "congty", "edit"); ok {
		t.Errorf("congty không bao giờ đề xuất ghi")
	}
	s3 := newSvcView(nil, &fakeAccess{canErr: errors.New("hỏng")}, newData(), nil)
	tn3 := &turn{s: s3, a: staff}
	tn3.init(s3)
	if _, err := canAct(ctxCo(), tn3, "boc", "edit"); err == nil {
		t.Errorf("lỗi đọc quyền phải trả lỗi")
	}
}

// Chat: thẻ đề xuất nằm ở khoá "proposals" CUỐI reply, có thucThi; model chỉ nhận bản đã che (không thucThi, SĐT bị che).
func TestChatProposals(t *testing.T) {
	zzPropose(t, "zzProposeEdit", "edit")
	ai := &fakeAI{script: []*gemini.Reply{calls(call("zzProposeEdit", map[string]any{"n": 2.0})), say("Đã tạo đề xuất, bấm Xác nhận")}}
	s := newSvc(ai, &fakeAccess{}, newData())
	body := ask("sửa ghi chú 2 dòng")
	body.Set("projectCode", "DA-1").Set("tab", "boc")
	r, err := s.Chat(ctxCo(), staff, body)
	if err != nil {
		t.Fatal(err)
	}
	keys := r.Keys()
	if keys[len(keys)-1] != "proposals" {
		t.Fatalf("proposals phải là khoá cuối: %v", keys)
	}
	out, _ := omap.MarshalString(r.Val("proposals"))
	for _, want := range []string{`"nhom":"boc","thaoTac":"sua","tieuDe":"Sửa ghi chú"`, `"soDong":2`, `"truoc":"gọi 0909123456"`,
		`"thucThi":{"maDA":"DA-1","lineIds":["La"]}`, `"nguyHiem":false`, `"hetHan":`} {
		if !strings.Contains(out, want) {
			t.Errorf("thẻ thiếu %s: %s", want, out)
		}
	}
	h := ai.allHist()
	if strings.Contains(h, "thucThi") || strings.Contains(h, "0909123456") || !strings.Contains(h, "CHƯA ghi gì") {
		t.Errorf("model nhận sai bản tóm tắt: %s", h)
	}
	// không gọi công cụ đề xuất: proposals là mảng rỗng
	ai2 := &fakeAI{script: []*gemini.Reply{say("chào")}}
	r2, err := newSvc(ai2, &fakeAccess{}, newData()).Chat(ctxCo(), staff, ask("chào"))
	if err != nil {
		t.Fatal(err)
	}
	if o, _ := omap.MarshalString(r2.Val("proposals")); o != "[]" {
		t.Errorf("proposals rỗng: %s", o)
	}
}

// Giới hạn: > 20 dòng / đề xuất, > 5 đề xuất / câu hỏi, thẻ thiếu thucThi -> {"error"}, không thêm thẻ.
func TestProposalLimits(t *testing.T) {
	zzPropose(t, "zzProposeEdit", "edit")
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	res, err := s.runTool(ctxCo(), tn, call("zzProposeEdit", map[string]any{"n": 21.0}))
	if err != nil {
		t.Fatal(err)
	}
	if o, _ := omap.MarshalString(res); !strings.Contains(o, "tối đa 20 dòng") || len(tn.props) != 0 {
		t.Errorf("21 dòng: %s", o)
	}
	for i := 0; i < 6; i++ {
		res, _ = s.runTool(ctxCo(), tn, call("zzProposeEdit", map[string]any{"n": 1.0}))
	}
	if o, _ := omap.MarshalString(res); !strings.Contains(o, "Đã có 5 đề xuất") || len(tn.props) != 5 {
		t.Errorf("quá 5 đề xuất: %s (%d)", o, len(tn.props))
	}
	if o, _ := tn.offer(newProposal("boc", "sua", "x").target("a", "b")); !strings.Contains(mustJSON(o), "Đề xuất không hợp lệ") {
		t.Errorf("thiếu thucThi phải lỗi")
	}
	if p := newProposal("sp", "xoa", "Xoá"); !p.nguyHiem {
		t.Errorf("xoá phải nguy hiểm")
	}
}

// fieldLocked: nhóm số ẩn / mục nhỏ bỏ xem / bỏ sửa đều khoá.
func TestFieldLocked(t *testing.T) {
	acc := &fakeAccess{denied: map[string]bool{"boc/ghiChu": true}}
	s := newSvcView(nil, acc, newData(), nil)
	tn := &turn{s: s, a: staff, hid: hideSet{von: true}}
	tn.init(s)
	if !fieldLocked(ctxCo(), tn, "boc", "chietKhau", "von") || !fieldLocked(ctxCo(), tn, "boc", "ghiChu", "") {
		t.Errorf("phải khoá")
	}
	if fieldLocked(ctxCo(), tn, "boc", "soLuong", "") {
		t.Errorf("số lượng không khoá")
	}
}

// Tin "action" (kết quả ghi đề xuất) được giữ, đánh dấu không phải lệnh, nối với câu hỏi sau (không bị gộp mất).
func TestParseMessagesAction(t *testing.T) {
	h, err := parseMessages([]any{
		omap.Of("role", "user", "text", "sửa ghi chú"), omap.Of("role", "ai", "text", "bấm xác nhận"),
		omap.Of("role", "action", "text", "Đã ghi 2 dòng <<<x>>>"), omap.Of("role", "user", "text", "giờ thế nào?")})
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 3 || h[2].Role != gemini.RoleUser {
		t.Fatalf("history: %+v", h)
	}
	if !strings.HasPrefix(h[2].Text, actPrefix+"<<<Đã ghi 2 dòng x>>>") || !strings.HasSuffix(h[2].Text, "\n\ngiờ thế nào?") {
		t.Errorf("tin action: %q", h[2].Text)
	}
}

func mustJSON(v any) string { s, _ := omap.MarshalString(v); return s }

// lineTab: như qsAccess.js - tab đang mở có bảng dòng + hỗ trợ thao tác thì tính theo tab đó, không thì Bóc tách.
func TestLineTab(t *testing.T) {
	for _, c := range [][3]string{{"chiphi", "edit", "chiphi"}, {"chiphi", "create", "boc"}, {"muahang", "delete", "muahang"},
		{"dsduan", "edit", "duan"}, {"sanpham", "create", "boc"}, {"", "edit", "boc"}} {
		if got := lineTab(&turn{tab: c[0]}, c[1]); got != c[2] {
			t.Errorf("lineTab(%s, %s) = %s, muốn %s", c[0], c[1], got, c[2])
		}
	}
}
