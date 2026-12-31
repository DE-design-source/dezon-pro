package assistant

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// TestMain: tắt log của module khi chạy test (TestChatLogNoContent tự gắn bộ đệm riêng).
func TestMain(m *testing.M) {
	logger.SetDefault(logger.New(io.Discard, io.Discard))
	os.Exit(m.Run())
}

// ───────────── đồ giả ─────────────

// fakeAI: trả lần lượt các Reply trong script (hết script thì lặp Reply cuối), ghi lại history (dạng JSON) và tuỳ chọn mỗi lần gọi.
type fakeAI struct {
	mu     sync.Mutex
	script []*gemini.Reply
	err    error
	block  chan struct{} // khác nil: chờ đóng kênh rồi mới trả
	calls  int
	hist   []string
	opts   []gemini.ChatOptions
	system []string
}

func (f *fakeAI) Model() string { return "gemini-thu" }

func (f *fakeAI) Chat(ctx context.Context, model, system string, history []gemini.Message, tools []gemini.Tool, opt gemini.ChatOptions) (*gemini.Reply, error) {
	if f.block != nil {
		<-f.block
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hist = append(f.hist, histJSON(history))
	f.opts = append(f.opts, opt)
	f.system = append(f.system, system)
	i := f.calls
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if i >= len(f.script) {
		i = len(f.script) - 1
	}
	return f.script[i], nil
}

// allHist: mọi history fakeAI đã nhận, nối lại.
func (f *fakeAI) allHist() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.hist, "\n")
}

// histJSON: chữ + kết quả công cụ của history (dạng JSON giữ thứ tự khoá).
func histJSON(h []gemini.Message) string {
	var b strings.Builder
	for _, m := range h {
		b.WriteString(m.Role + ":" + m.Text)
		for _, r := range m.Results {
			s, err := omap.MarshalString(r.Response)
			if err != nil {
				s = "ERR"
			}
			b.WriteString(" [" + r.Name + "] " + s)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func say(text string) *gemini.Reply {
	return &gemini.Reply{Text: text, Turn: gemini.ModelTurn(text), Usage: gemini.Usage{In: 10, Out: 5, Total: 15}}
}

func call(name string, args map[string]any) gemini.FunctionCall {
	return gemini.FunctionCall{ID: name + "-1", Name: name, Args: args}
}

func calls(cs ...gemini.FunctionCall) *gemini.Reply {
	return &gemini.Reply{Calls: cs, Turn: gemini.ModelTurn("", cs...), Usage: gemini.Usage{In: 20, Out: 3, Total: 23}}
}

// fakeAccess: quyền giả. noTab: tab bị cấm xem ("" = cả QS); denied: "tab/item"; hidden: nhóm secure bị ẩn.
type fakeAccess struct {
	noTab  map[string]bool
	canErr error
	denied map[string]bool
	hidden map[string]bool
	hidErr error
	noAct  map[string]bool // "tab/action" bị cấm (action khác view); "*/action" = cấm ở mọi tab
}

func (f *fakeAccess) Can(ctx context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	if f.canErr != nil {
		return false, f.canErr
	}
	if action != "view" && (f.noAct[tab+"/"+action] || f.noAct["*/"+action]) {
		return false, nil
	}
	return module == "qs" && !f.noTab[""] && !f.noTab[tab], nil
}
func (f *fakeAccess) LegacyAny(ctx context.Context, a *actor.Actor, module string) (bool, error) {
	return false, nil
}
func (f *fakeAccess) ItemDenied(ctx context.Context, a *actor.Actor, module, tab, item, action string) bool {
	return f.denied[tab+"/"+item]
}
func (f *fakeAccess) SecureHidden(ctx context.Context, a *actor.Actor, module, secure string) bool {
	return f.hidden[secure]
}
func (f *fakeAccess) SecureHiddenErr(ctx context.Context, a *actor.Actor, module, secure string) (bool, error) {
	if f.hidErr != nil {
		return false, f.hidErr
	}
	return f.hidden[secure], nil
}

// fakeData: dữ liệu QS giả của 1 công ty (cài cả 5 interface đọc).
type fakeData struct {
	mu       sync.Mutex
	projects []any
	lines    map[string][]any
	products []any
	works    []any
	reads    int
}

func (f *fakeData) read() {
	f.mu.Lock()
	f.reads++
	f.mu.Unlock()
}

func (f *fakeData) GetProjects(ctx context.Context) ([]any, error) { f.read(); return f.projects, nil }
func (f *fakeData) GetProjectsFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	return f.GetProjects(ctx)
}
func (f *fakeData) GetProject(ctx context.Context, maDA any) (*omap.Map, error) {
	f.read()
	for _, p := range f.projects {
		if m := p.(*omap.Map); m.Val("maDA") == maDA {
			return m, nil
		}
	}
	return nil, nil
}
func (f *fakeData) GetProjectFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error) {
	return f.GetProject(ctx, maDA)
}
func (f *fakeData) GetLinesFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	f.read()
	return f.lines[maDA.(string)], nil
}
func (f *fakeData) GetProductsFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	f.read()
	return f.products, nil
}
func (f *fakeData) CtListFor(ctx context.Context, a *actor.Actor) ([]any, error) {
	f.read()
	return f.works, nil
}

const bait = 777777.0 // giá trị mồi của số nhạy cảm: không được lọt sang model khi bị ẩn

func line(stt float64, nhom, ten, ncc string, ban float64) *omap.Map {
	return omap.Of("lineId", "1", "maDA", "DA-1", "stt", stt, "nhom", nhom, "loai", "", "tang", "", "maSP", "SP"+ten, "ten", ten,
		"thuongHieu", "Hãng", "ncc", ncc, "moTa", "mô tả", "kichThuoc", "", "hinhAnh", "http://anh", "dvt", "Cái", "khuVuc", "Phòng khách",
		"maBanVe", "", "soLuong", 2.0, "donGiaVon", bait, "chietKhau", bait, "lnPct", 30.0, "donGiaBan", ban/2, "ckKhach", 0.0,
		"donGia", ban/2, "giamGiaNcc", bait, "thanhTienVon", bait, "thanhTienBan", ban, "trangThai", "", "ghiChu", "",
		"tuNhap", false, "daLuuDM", false, "extra", omap.New())
}

func newData() *fakeData {
	return &fakeData{
		projects: []any{
			omap.Of("maDA", "DA-1", "ngayTao", "2026-01-01", "capNhat", "2026-02-01", "ten", "Nhà phố Q7", "khachHang", "Anh Bình",
				"diaChi", "12 Lê Lợi", "sdt", "0909000111", "trangThai", "Đang thực hiện", "vat", 8.0, "tienDo", 40.0, "ghiChu", "",
				"linkDezon", "http://bi-mat", "loaiHinh", "Nhà phố"),
			omap.Of("maDA", "DA-2", "ten", "Biệt thự Thảo Điền", "khachHang", "Chị Lan", "trangThai", "Hoàn thành", "tienDo", 100.0),
		},
		lines: map[string][]any{"DA-1": {
			line(1, "3.2.1", "Tấm thạch cao", "Vĩnh Tường", 1000000),
			line(2, "3.2.6.1", "Bồn cầu", "Đông Á", 3000000),
			line(3, "3.2.6.1", "Lavabo", "Đông Á", 2000000),
		}},
		products: []any{omap.Of("ma", "DEN-01", "ten", "Đèn âm trần 9W", "hangMuc", "Đèn", "nhom", "Đèn âm trần", "thuongHieu", "Philips",
			"ncc", "Philips VN", "dvt", "Cái", "moTa", "", "kichThuoc", "D90", "tinhNang", "", "baoHanh", "2 năm", "giaBanLe", bait,
			"ckDaiLy", bait, "donGiaVon", bait, "daDuyet", true, "raw", omap.Of("gia_ban_le", bait), "nguoiTao", "an", "anhTatCa", "x")},
		works: []any{omap.Of("id", 7.0, "ten", "Xây tường 110", "maNhom", "PT-01", "hangMuc", "Xây", "deMuc", "", "dvt", "m2", "ncc", "",
			"dgnt", bait, "dg", 250000.0, "giaNCC", bait, "ckNT", bait, "mkPct", bait, "gc", "ghi chú", "daDuyet", true)},
	}
}

func ctxCo() context.Context {
	return tenant.With(context.Background(), tenant.Ctx{UID: 5.0, Role: "user", CongTyID: "ct-1"})
}

var staff = &actor.Actor{UID: 5.0, U: "an", R: "staff", CT: "ct-1"}

func ask(q string) *omap.Map {
	return omap.Of("messages", []any{omap.Of("role", "user", "text", q)})
}

// clock: đồng hồ giả, mỗi lần đọc +3 giây (qua giới hạn 2 giây giữa 2 câu).
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(3 * time.Second)
	return c.t
}

func newSvc(ai *fakeAI, acc *fakeAccess, d *fakeData) *Service {
	c := &clock{t: time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC)}
	deps := Deps{Access: acc, Projects: d, ProjectList: d, Lines: d, Products: d, WorkItems: d, Now: c.now}
	if ai != nil {
		deps.AI = ai
	}
	return New(deps)
}

func code(err error) int {
	if err == nil {
		return 200
	}
	st, _ := apperr.Status(err)
	return st
}

// ───────────── test ─────────────

func TestStatus(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, newData())
	r, _ := s.Status(ctxCo(), staff)
	if got, _ := omap.MarshalString(r); got != `{"aiEnabled":false,"model":"","maxMessages":20,"maxText":2000,"dailyLimit":200,"remaining":200}` {
		t.Errorf("status: %s", got)
	}
	s = newSvc(&fakeAI{script: []*gemini.Reply{say("ok")}}, &fakeAccess{}, newData())
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); err != nil {
		t.Fatal(err)
	}
	r, _ = s.Status(ctxCo(), staff)
	if got, _ := omap.MarshalString(r); got != `{"aiEnabled":true,"model":"gemini-thu","maxMessages":20,"maxText":2000,"dailyLimit":200,"remaining":199}` {
		t.Errorf("status có AI: %s", got)
	}
}

func TestChatNoAI(t *testing.T) {
	d := newData()
	s := newSvc(nil, &fakeAccess{}, d)
	_, err := s.Chat(ctxCo(), staff, omap.Of("projectCode", "DA-1", "messages", []any{omap.Of("role", "user", "text", "hỏi")}))
	if code(err) != 503 || err.Error() != "Chưa cấu hình Gemini (GEMINI_API_KEY) trên máy chủ" {
		t.Fatalf("không có AI phải 503: %v", err)
	}
	if d.reads != 0 {
		t.Errorf("không có AI mà vẫn đọc dữ liệu %d lần", d.reads)
	}
}

func TestChatBadRequest(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{say("ok")}}
	s := newSvc(ai, &fakeAccess{}, newData())
	for _, b := range []*omap.Map{omap.New(), omap.Of("messages", []any{}), omap.Of("messages", "x"),
		omap.Of("messages", []any{omap.Of("role", "user", "text", "hỏi"), omap.Of("role", "ai", "text", "đáp")}),
		omap.Of("messages", []any{omap.Of("role", "user", "text", "   ")}), omap.Of("messages", []any{omap.Of("role", "user", "text", 3.0)}),
		omap.Of("messages", []any{"hỏi"})} {
		if _, err := s.Chat(ctxCo(), staff, b); code(err) != 400 || err.Error() != "Thiếu câu hỏi" {
			t.Errorf("%v phải 400 Thiếu câu hỏi: %v", b, err)
		}
	}
	if _, err := s.Chat(ctxCo(), staff, ask(strings.Repeat("ạ", 2001))); code(err) != 400 || err.Error() != "Câu hỏi quá dài (tối đa 2000 ký tự)" {
		t.Errorf("quá dài: %v", err)
	}
	b := ask("hỏi")
	b.Set("projectCode", 12.0)
	if _, err := s.Chat(ctxCo(), staff, b); code(err) != 400 || err.Error() != "Mã dự án không hợp lệ" {
		t.Errorf("projectCode số: %v", err)
	}
	sup := tenant.With(context.Background(), tenant.Ctx{UID: 1.0, Role: "super"})
	if _, err := s.Chat(sup, &actor.Actor{UID: 1.0, U: "root", R: "super"}, ask("hỏi")); code(err) != 400 || err.Error() != "Chọn công ty trước khi hỏi trợ lý" {
		t.Errorf("super chưa chọn công ty: %v", err)
	}
	if ai.calls != 0 {
		t.Errorf("lỗi đầu vào mà vẫn gọi Gemini %d lần", ai.calls)
	}
	// 2000 ký tự đúng trần: được
	if _, err := s.Chat(ctxCo(), staff, ask(strings.Repeat("ạ", 2000))); err != nil {
		t.Errorf("2000 ký tự phải được: %v", err)
	}
}

func TestChatForbiddenNotFound(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{say("ok")}}
	s := newSvc(ai, &fakeAccess{noTab: map[string]bool{"": true}}, newData())
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); code(err) != 403 || err.Error() != "Bạn không có quyền xem QS nên chưa hỏi trợ lý được" {
		t.Errorf("không có quyền QS: %v", err)
	}
	s = newSvc(ai, &fakeAccess{canErr: errors.New("db hỏng")}, newData())
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); err == nil || err.Error() != "db hỏng" {
		t.Errorf("lỗi đọc quyền phải trả nguyên: %v", err)
	}
	s = newSvc(ai, &fakeAccess{}, newData())
	b := ask("hỏi")
	b.Set("projectCode", "DA-9")
	if _, err := s.Chat(ctxCo(), staff, b); code(err) != 404 || err.Error() != "Không tìm thấy dự án" {
		t.Errorf("dự án không có: %v", err)
	}
	if ai.calls != 0 {
		t.Errorf("403 / 404 mà vẫn gọi Gemini")
	}
}

func TestChatLimits(t *testing.T) {
	// gửi trong 2 giây: đồng hồ đứng yên
	ai := &fakeAI{script: []*gemini.Reply{say("ok")}}
	fixed := time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC)
	s := New(Deps{Access: &fakeAccess{}, Projects: newData(), ProjectList: newData(), AI: ai, Now: func() time.Time { return fixed }})
	if _, err := s.Chat(ctxCo(), staff, ask("1")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Chat(ctxCo(), staff, ask("2")); code(err) != 429 || err.Error() != "Gửi quá nhanh, đợi một chút" {
		t.Errorf("gửi nhanh: %v", err)
	}
	// người khác không bị ảnh hưởng
	if _, err := s.Chat(ctxCo(), &actor.Actor{UID: 6.0, U: "binh", R: "staff"}, ask("1")); err != nil {
		t.Errorf("người khác: %v", err)
	}

	// đang chạy
	blk := &fakeAI{script: []*gemini.Reply{say("ok")}, block: make(chan struct{})}
	s = newSvc(blk, &fakeAccess{}, newData())
	done := make(chan error, 1)
	go func() { _, err := s.Chat(ctxCo(), staff, ask("1")); done <- err }()
	for i := 0; i < 200; i++ {
		s.lim.mu.Lock()
		busy := s.lim.slots[limitKey(staff)] != nil && s.lim.slots[limitKey(staff)].busy
		s.lim.mu.Unlock()
		if busy {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := s.Chat(ctxCo(), staff, ask("2")); code(err) != 429 || err.Error() != "Đang trả lời câu trước, đợi một chút" {
		t.Errorf("đang chạy: %v", err)
	}
	close(blk.block)
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	// hết lượt ngày; câu lỗi Gemini vẫn tính lượt
	ai = &fakeAI{err: errors.New("hết hạn mức")}
	c := &clock{t: time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC)}
	s = New(Deps{Access: &fakeAccess{}, AI: ai, Now: c.now, DailyLimit: 2})
	if _, err := s.Chat(ctxCo(), staff, ask("1")); code(err) != 502 || err.Error() != "Không gọi được Gemini: hết hạn mức" {
		t.Errorf("Gemini lỗi phải 502: %v", err)
	}
	ai.err = nil
	ai.script = []*gemini.Reply{say("ok")}
	r, err := s.Chat(ctxCo(), staff, ask("2"))
	if err != nil || r.Val("remaining") != 0.0 {
		t.Fatalf("lượt 2: %v %v", r, err)
	}
	if _, err := s.Chat(ctxCo(), staff, ask("3")); code(err) != 429 || err.Error() != "Đã hết lượt hỏi trợ lý hôm nay (tối đa 2 câu), thử lại vào ngày mai" {
		t.Errorf("hết lượt: %v", err)
	}
	// sang ngày mới (giờ VN) thì hỏi lại được
	c.t = time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC) // 00:00 ngày 9 giờ VN
	if _, err := s.Chat(ctxCo(), staff, ask("4")); err != nil {
		t.Errorf("ngày mới: %v", err)
	}
}

func TestChatToolLoop(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("lineSummary", map[string]any{"projectCode": "DA-1"})),
		say("Tổng bóc tách chưa VAT là 6.000.000 đ."),
	}}
	s := newSvc(ai, &fakeAccess{}, newData())
	b := omap.Of("projectCode", "DA-1", "tab", "boc", "messages", []any{
		omap.Of("role", "ai", "text", "chào"), omap.Of("role", "user", "text", "cũ"), omap.Of("role", "ai", "text", "đáp cũ"),
		omap.Of("role", "user", "text", "bỏ"), omap.Of("role", "user", "text", "Dự án này tổng bao nhiêu?")})
	r, err := s.Chat(ctxCo(), staff, b)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := omap.MarshalString(r)
	if got != `{"reply":"Tổng bóc tách chưa VAT là 6.000.000 đ.","engine":"gemini","model":"gemini-thu","projectCode":"DA-1","tools":["lineSummary"],"remaining":199,"proposals":[]}` {
		t.Errorf("kết quả: %s", got)
	}
	if ai.calls != 2 {
		t.Fatalf("gọi Gemini %d lần", ai.calls)
	}
	// history lần 1: bỏ tin ai đầu, gộp 2 tin user liền nhau (giữ tin sau)
	if ai.hist[0] != "user:cũ\nmodel:đáp cũ\nuser:Dự án này tổng bao nhiêu?\n" {
		t.Errorf("history lần 1: %q", ai.hist[0])
	}
	if !strings.Contains(ai.hist[1], `[lineSummary] {"maDA":"DA-1","soDong":3,"tongTienBan":6000000,"tongVon":2333331,"loiNhuan":3666669`) {
		t.Errorf("history lần 2 thiếu kết quả công cụ: %s", ai.hist[1])
	}
	for _, o := range ai.opts {
		if o.NoTools || o.Thinking != "medium" || o.MaxOutputTokens != 4096 {
			t.Errorf("tuỳ chọn: %+v", o)
		}
	}
	sys := ai.system[0]
	for _, want := range []string{"Bạn là Dezbot, trợ lý CHỈ ĐỌC", "Hôm nay: 08/12/2026", "Vai trò người hỏi: nhân viên", "Tab đang mở: Bóc tách",
		"<<<DA-1 - Nhà phố Q7>>>"} {
		if !strings.Contains(sys, want) {
			t.Errorf("system prompt thiếu %q:\n%s", want, sys)
		}
	}
}

func TestChatMaxRounds(t *testing.T) {
	c := call("listProjects", nil)
	ai := &fakeAI{script: []*gemini.Reply{calls(c, c, c, c, c, c)}}
	s := newSvc(ai, &fakeAccess{}, newData())
	r, err := s.Chat(ctxCo(), staff, ask("liệt kê"))
	if err != nil {
		t.Fatal(err)
	}
	if ai.calls != 7 {
		t.Fatalf("phải gọi Gemini 7 lần, gọi %d", ai.calls)
	}
	for i, o := range ai.opts {
		if o.NoTools != (i == 6) {
			t.Errorf("lần %d NoTools = %v", i+1, o.NoTools)
		}
	}
	if r.Val("reply") != emptyReply {
		t.Errorf("chữ rỗng phải ra câu mặc định: %v", r.Val("reply"))
	}
	// lệnh thứ 5, 6 trong 1 vòng nhận lỗi "Quá nhiều lệnh"
	if n := strings.Count(ai.hist[1], `{"error":"Quá nhiều lệnh trong một lượt"}`); n != 2 {
		t.Errorf("lệnh thừa: %d\n%s", n, ai.hist[1])
	}
	if n := strings.Count(ai.hist[1], `[listProjects] {"total":2`); n != 4 {
		t.Errorf("4 lệnh đầu phải chạy: %d", n)
	}
}

func TestChatSecureHiddenErr(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{say("ok")}}
	s := newSvc(ai, &fakeAccess{hidErr: errors.New("đọc quyền lỗi")}, newData())
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); err == nil || err.Error() != "đọc quyền lỗi" {
		t.Errorf("lỗi đọc quyền phải trả lỗi: %v", err)
	}
	if ai.calls != 0 {
		t.Error("lỗi đọc quyền mà vẫn gọi Gemini")
	}
}

func TestChatNoTabPermission(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("lineSummary", map[string]any{"projectCode": "DA-1"}), call("searchProducts", map[string]any{"q": "đèn"}),
			call("listProjects", nil), call("khongCo", nil)),
		say("Bạn không có quyền xem phần này."),
	}}
	d := newData()
	s := newSvc(ai, &fakeAccess{noTab: map[string]bool{"boc": true, "chiphi": true, "export": true, "muahang": true, "sanpham": true, "duan": true, "dsduan": true, "dash": true}}, d)
	r, err := s.Chat(ctxCo(), staff, ask("tổng?"))
	if err != nil {
		t.Fatal(err)
	}
	h := ai.hist[1]
	for _, want := range []string{`[lineSummary] {"error":"Bạn không có quyền xem tab Bóc tách"}`,
		`[searchProducts] {"error":"Bạn không có quyền xem tab Danh sách sản phẩm"}`,
		`[listProjects] {"error":"Bạn không có quyền xem tab Dự án"}`, `[khongCo] {"error":"Không có công cụ khongCo"}`} {
		if !strings.Contains(h, want) {
			t.Errorf("thiếu %s:\n%s", want, h)
		}
	}
	if d.reads != 0 {
		t.Errorf("không có quyền tab mà vẫn đọc dữ liệu %d lần", d.reads)
	}
	if got, _ := omap.MarshalString(r.Val("tools")); got != `["lineSummary","searchProducts","listProjects"]` {
		t.Errorf("tools: %s", got)
	}
}

func TestChatLogNoContent(t *testing.T) {
	var buf bytes.Buffer
	old := logger.L()
	logger.SetDefault(logger.New(&buf, &buf))
	t.Cleanup(func() { logger.SetDefault(old) })
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("searchProducts", map[string]any{"q": "BÍ-MẬT-THAM-SỐ"})),
		say("CÂU-TRẢ-LỜI-RIÊNG"),
	}}
	s := newSvc(ai, &fakeAccess{}, newData())
	if _, err := s.Chat(ctxCo(), staff, ask("CÂU-HỎI-RIÊNG-TƯ")); err != nil {
		t.Fatal(err)
	}
	log := buf.String()
	for _, want := range []string{"[assistant]", "uid=5", "ct=ct-1", "model=gemini-thu", "vong=2", "congcu=searchProducts", "in=30", "out=8", "kq=ok"} {
		if !strings.Contains(log, want) {
			t.Errorf("log thiếu %s: %s", want, log)
		}
	}
	for _, bad := range []string{"CÂU-HỎI-RIÊNG-TƯ", "BÍ-MẬT-THAM-SỐ", "CÂU-TRẢ-LỜI-RIÊNG"} {
		if strings.Contains(log, bad) {
			t.Errorf("log lộ %s: %s", bad, log)
		}
	}
}

// Chốt chặn khi nối thiếu: không có người hỏi -> 401, không có bộ kiểm quyền -> 403; không gọi Gemini.
func TestChatGuards(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{say("ok")}}
	s := newSvc(ai, &fakeAccess{}, newData())
	if _, err := s.Chat(ctxCo(), nil, ask("hỏi")); code(err) != 401 || err.Error() != "Chưa đăng nhập" {
		t.Errorf("không có người hỏi: %v", err)
	}
	d := newData()
	s = New(Deps{Projects: d, ProjectList: d, Lines: d, Products: d, WorkItems: d, AI: ai})
	if _, err := s.Chat(ctxCo(), staff, ask("hỏi")); code(err) != 403 || err.Error() != "Bạn không có quyền xem QS nên chưa hỏi trợ lý được" {
		t.Errorf("thiếu Access: %v", err)
	}
	if ai.calls != 0 || d.reads != 0 {
		t.Errorf("chốt chặn mà vẫn gọi Gemini / đọc dữ liệu")
	}
}
