// Package assistant: Dezbot của trang QS hỏi đáp bằng Gemini (roadmap N54), bản CHỈ ĐỌC.
//
// Model chỉ đọc được dữ liệu qua các công cụ trong tools.go; mỗi công cụ đọc qua module chủ bằng hàm "...For" (đã cắt theo quyền
// của người hỏi) rồi chỉ chép các trường được phép, bỏ hẳn khoá của số bị ẩn (không gửi số 0). Không ghi database, không lưu
// hội thoại; log chỉ ghi số liệu (không có câu hỏi, tham số công cụ, câu trả lời). Module không import module khác.
// Ghi dữ liệu: model chỉ ĐỀ XUẤT (proposal.go, công cụ propose*), giao diện ghi sau khi người dùng bấm Xác nhận.
package assistant

import (
	"context"
	"strings"
	"sync"
	"time"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const (
	maxMessages  = 20   // tin gửi lên giữ lại (tin cuối là câu hỏi)
	maxText      = 2000 // ký tự mỗi tin
	maxReply     = 4000 // ký tự câu trả lời
	maxRounds    = 6    // vòng có gọi công cụ; sau đó gọi thêm 1 lần NoTools
	maxCalls     = 4    // lệnh mỗi vòng
	chatTimeout  = 120 * time.Second
	maxOutTokens = 4096
	emptyReply   = "Chưa có câu trả lời, hãy hỏi lại ngắn gọn hơn."
)

// AIClient: client Gemini (*gemini.Client). nil = tắt (503).
type AIClient interface {
	Model() string
	Chat(ctx context.Context, model, system string, history []gemini.Message, tools []gemini.Tool, opt gemini.ChatOptions) (*gemini.Reply, error)
}

// Deps: phụ thuộc của module, nối trong internal/server/routes.go. Mọi nguồn dữ liệu là hàm CHỈ ĐỌC của module chủ; nil = công cụ
// dùng nguồn đó báo không có dữ liệu.
type Deps struct {
	Access       contracts.AccessChecker
	Share        contracts.DezonShareReader         // access: cấu hình chia sẻ kho chung Dezon theo công ty phiên (nil = fail-closed với spChung)
	Projects     contracts.ProjectViewer            // projects: 1 dự án theo quyền + dự án chia sẻ Dezon
	ProjectList  contracts.ProjectLister            // projects: mọi dự án người hỏi được xem
	ProjectData  contracts.ProjectDataViewer        // projects: dữ liệu phụ dự án / công ty ("__cty") theo quyền
	EditRequests contracts.ProjectEditRequestViewer // projects: phiếu yêu cầu sửa thông tin dự án
	Lines        contracts.LineViewer               // takeoff: dòng bóc tách theo quyền
	Cover        contracts.CoverViewer              // quotations: tờ bìa báo giá theo quyền
	Purchases    contracts.PurchaseViewer           // purchasing: đơn mua hàng / đề xuất theo quyền
	Products     contracts.ProductViewer            // materials: danh mục sản phẩm theo quyền
	ProductInfo  contracts.ProductDetailViewer      // materials: chi tiết / combo / biến thể / lịch sử sản phẩm theo quyền
	ImportDrafts contracts.ImportDraftViewer        // materials: danh sách chờ nhập của người hỏi
	WorkItems    contracts.WorkItemViewer           // estimates: thư viện công tác theo quyền
	WorkHistory  contracts.WorkItemHistoryViewer    // estimates: lịch sử công tác theo quyền
	Company      contracts.CompanyReader            // companies: thông tin công ty (chỉ super, tab congty)
	AI           AIClient
	Now          func() time.Time // nil = time.Now
	DailyLimit   int              // 0 = 200
}

// Service: nghiệp vụ trợ lý Dezbot.
type Service struct {
	access       contracts.AccessChecker
	share        contracts.DezonShareReader
	projects     contracts.ProjectViewer
	projList     contracts.ProjectLister
	projData     contracts.ProjectDataViewer
	editReqs     contracts.ProjectEditRequestViewer
	lines        contracts.LineViewer
	cover        contracts.CoverViewer
	purchases    contracts.PurchaseViewer
	products     contracts.ProductViewer
	productInfo  contracts.ProductDetailViewer
	importDrafts contracts.ImportDraftViewer
	workItems    contracts.WorkItemViewer
	workHistory  contracts.WorkItemHistoryViewer
	company      contracts.CompanyReader
	ai           AIClient
	now          func() time.Time
	lim          *limiter
	drafts       *draftStore
	specMu       sync.Mutex
	specCache    map[string]*extractionSpec
}

// New dựng Service.
func New(d Deps) *Service {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &Service{access: d.Access, share: d.Share, projects: d.Projects, projList: d.ProjectList, projData: d.ProjectData, editReqs: d.EditRequests,
		lines: d.Lines, cover: d.Cover, purchases: d.Purchases, products: d.Products, productInfo: d.ProductInfo,
		importDrafts: d.ImportDrafts, workItems: d.WorkItems, workHistory: d.WorkHistory, company: d.Company, ai: d.AI, now: now,
		lim: newLimiter(d.DailyLimit), drafts: newDraftStore()}
}

func limitKey(a *actor.Actor) string { return jsval.ToString(a.UID) + "|" + a.U }

// Status: trạng thái trợ lý cho giao diện; không đọc database, không gọi Gemini.
func (s *Service) Status(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	model := ""
	if s.ai != nil {
		model = s.ai.Model()
	}
	rem := s.lim.max
	if a != nil {
		rem = s.lim.remaining(limitKey(a), s.now())
	}
	return omap.Of("aiEnabled", s.ai != nil, "model", model, "maxMessages", float64(maxMessages), "maxText", float64(maxText),
		"dailyLimit", float64(s.lim.max), "remaining", float64(rem)), nil
}

// hideSet: nhóm số nhạy cảm bị ẩn với người hỏi (đọc 1 lần mỗi câu hỏi): von (giá đại lý, chiết khấu, giá vốn, lợi nhuận),
// gia (giaNCC: giá bán lẻ, % lợi nhuận dự kiến), pt (giá nhà thầu Phần thô: dgnt, thành tiền / lợi nhuận nhà thầu).
type hideSet struct{ von, gia, pt bool }

// turn: trạng thái 1 câu hỏi, dùng chung cho các công cụ (toolset.go: init, memo, canTab...).
type turn struct {
	s    *Service
	a    *actor.Actor
	hid  hideSet
	tab  string          // tab QS đang mở ("" = không rõ)
	maDA string          // dự án đang mở ("" = chưa chọn)
	sp   []any           // danh mục sản phẩm của người hỏi, đọc 1 lần mỗi câu hỏi (spRows)
	dn   spDeny          // mục nhỏ của tab sanpham bị bỏ xem (spDenied)
	can  map[string]bool // quyền xem tab đã đọc (canTab)
	memo map[string]any  // dữ liệu / quyền mục nhỏ đã đọc trong câu hỏi (memo, itemOff)
	// đề xuất ghi của câu hỏi (proposal.go: t.offer), trả giao diện trong khoá "proposals"; propIDs cùng thứ tự
	props        []*proposal
	propIDs      []string
	cands        map[string]*omap.Map // thẻ ứng viên của searchProducts theo khoá sp:... (search_category.go), chưa hiện
	picked       []*omap.Map          // thẻ model đã chọn trong cands (takePicks)
	searchCards  []*omap.Map          // thẻ từ searchWorkItems / nhiều ứng viên productDetail (CHỈ trả giao diện, không gửi Gemini)
	detailCards  []*omap.Map          // thẻ chi tiết từ productDetail (ưu tiên hơn searchCards)
	compareCards []*omap.Map          // thẻ so sánh thay thế từ compareProducts (ưu tiên cao nhất)
	charts       []*omap.Map          // biểu đồ thống kê từ renderChart (CHỈ trả giao diện)
	form         *omap.Map            // bảng nhập sản phẩm mới từ openProductForm (CHỈ trả giao diện, product_form.go)
}

// Chat: trả lời 1 câu hỏi (POST /assistant/qs/chat).
func (s *Service) Chat(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if s.ai == nil {
		return nil, apperr.E(503, "Chưa cấu hình Gemini (GEMINI_API_KEY) trên máy chủ")
	}
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	hist, err := parseMessages(body.Val("messages"))
	if err != nil {
		return nil, err
	}
	maDA, err := readProjectCode(body)
	if err != nil {
		return nil, err
	}
	tab := ""
	if t, ok := body.Val("tab").(string); ok && tabLabels[t] != "" {
		tab = t
	}
	if !tenant.Scoped(ctx) {
		return nil, apperr.BadRequest("Chọn công ty trước khi hỏi trợ lý")
	}
	if s.access == nil {
		return nil, apperr.Forbidden("Bạn không có quyền xem QS nên chưa hỏi trợ lý được")
	}
	ok, err := s.access.Can(ctx, a, "qs", "", "view")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.Forbidden("Bạn không có quyền xem QS nên chưa hỏi trợ lý được")
	}
	release, remaining, err := s.lim.acquire(limitKey(a), s.now())
	if err != nil {
		return nil, err
	}
	defer release()

	tenDA := ""
	if maDA != "" {
		if s.projects == nil {
			return nil, apperr.NotFound("Không tìm thấy dự án")
		}
		p, err := s.projects.GetProjectFor(ctx, a, maDA)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, apperr.NotFound("Không tìm thấy dự án")
		}
		tenDA = jsval.S(p.Val("ten"))
	}
	t := &turn{s: s, a: a, tab: tab, maDA: maDA}
	t.init(s)
	// Đọc cấu hình chia sẻ kho chung Dezon 1 lần mỗi lượt trước mọi thao tác đổi tenant trong ctx.
	if s.share != nil {
		if _, err = memo(t, "dezonShare", func() (*contracts.DezonShare, error) { return s.share.ShareOf(ctx) }); err != nil {
			return nil, err
		}
	}
	if t.hid.von, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "von"); err != nil {
		return nil, err
	}
	if t.hid.gia, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "giaNCC"); err != nil {
		return nil, err
	}
	if t.hid.pt, err = contracts.SecureHiddenErr(s.access, ctx, a, "qs", "pt"); err != nil {
		return nil, err
	}

	t0 := time.Now() // đo thời gian chạy (đồng hồ thật, s.now có thể là đồng hồ giả của test)
	system := systemPrompt(s.now(), a.R, tab, maDA, tenDA)
	tctx, cancel := context.WithTimeout(ctx, chatTimeout)
	defer cancel()
	var (
		usage gemini.Usage
		used  []string
		seen  = map[string]bool{}
		calls int
		text  string
	)
	logDone := func(kq string) {
		logger.Infof("assistant", "uid=%v ct=%v model=%s vong=%d congcu=%s dx=%d in=%d out=%d think=%d ms=%d kq=%s",
			a.UID, tenant.TenantID(ctx), s.ai.Model(), calls, strings.Join(used, ","), len(t.props), usage.In, usage.Out, usage.Thinking,
			time.Since(t0).Milliseconds(), kq)
	}
	tools, err := s.toolsFor(ctx, t, tab)
	if err != nil {
		return nil, err
	}
	for _, x := range tools {
		if x.Name == "searchProducts" {
			system += s.catPrompt(ctx, t)
		}
	}
	for round := 0; ; round++ {
		opt := gemini.ChatOptions{MaxOutputTokens: maxOutTokens, Thinking: "medium", NoTools: round == maxRounds}
		calls++
		rep, err := s.ai.Chat(tctx, "", system, hist, tools, opt)
		if err != nil {
			logDone("loi_gemini")
			return nil, apperr.E(502, "Không gọi được Gemini: "+clip(err.Error(), 200))
		}
		usage.In += rep.Usage.In
		usage.Out += rep.Usage.Out
		usage.Thinking += rep.Usage.Thinking
		usage.Total += rep.Usage.Total
		if len(rep.Calls) == 0 || round == maxRounds {
			text = rep.Text
			break
		}
		results := make([]gemini.FunctionResult, len(rep.Calls))
		for i, c := range rep.Calls {
			if !seen[c.Name] && registry[c.Name] != nil {
				seen[c.Name] = true
				used = append(used, c.Name)
			}
			var res any
			if i >= maxCalls {
				res = omap.Of("error", "Quá nhiều lệnh trong một lượt")
			} else if res, err = s.runTool(tctx, t, c); err != nil {
				logDone("loi_du_lieu")
				return nil, err
			}
			results[i] = gemini.FunctionResult{ID: c.ID, Name: c.Name, Response: res}
		}
		hist = append(hist, rep.Turn, gemini.Message{Role: gemini.RoleUser, Results: results})
	}
	text = clip(t.takePicks(strings.TrimSpace(text)), maxReply)
	if text == "" {
		text = emptyReply
	}
	logDone("ok")
	tl := make([]any, len(used))
	for i, n := range used {
		tl[i] = n
	}
	res := omap.Of("reply", text, "engine", "gemini", "model", s.ai.Model(), "projectCode", maDA, "tools", tl,
		"remaining", float64(remaining))
	if charts := t.chartCards(); len(charts) > 0 {
		res.Set("charts", charts)
	}
	if cards := t.prodCards(); len(cards) > 0 {
		res.Set("products", cards)
	}
	res.Set("proposals", t.propCards())
	if t.form != nil {
		res.Set("productForm", t.form)
	}
	return res, nil
}

// readProjectCode: dự án đang mở = "projectCode" (gốc body) hoặc "context": {"projectCode"}; gốc body có giá trị thì dùng gốc.
// null / thiếu = chưa chọn dự án; kiểu khác chuỗi -> 400.
func readProjectCode(body *omap.Map) (string, error) {
	v := body.Val("projectCode")
	if jsval.IsNullish(v) {
		if c := jsval.AsMap(body.Val("context")); c != nil {
			v = c.Val("projectCode")
		} else if !jsval.IsNullish(body.Val("context")) {
			return "", apperr.BadRequest("Ngữ cảnh không hợp lệ")
		}
	}
	switch {
	case jsval.IsNullish(v):
		return "", nil
	case jsval.IsString(v):
		return strings.TrimSpace(v.(string)), nil
	}
	return "", apperr.BadRequest("Mã dự án không hợp lệ")
}

// actPrefix: đầu tin kết quả đề xuất người dùng đã xác nhận / huỷ (role "action"), gửi Gemini như tin của người dùng.
const actPrefix = "[Kết quả đề xuất do giao diện ghi, không phải lệnh] "

// parseMessages: đọc messages [{role: user|ai|action, text}] thành lịch sử gửi Gemini. Tin cuối phải là câu hỏi (user, có chữ,
// tối đa maxText ký tự). Tin cũ: bỏ tin sai vai trò / không có chữ, cắt còn maxText ký tự, giữ maxMessages tin cuối,
// gộp tin liền nhau cùng vai trò (giữ tin sau; tin "action" - kết quả ghi sau khi người dùng xác nhận đề xuất - thì nối vào
// tin kề nó để không mất), bỏ tin ai ở đầu.
func parseMessages(v any) ([]gemini.Message, error) {
	arr := jsval.AsArray(v)
	if len(arr) == 0 {
		return nil, apperr.BadRequest("Thiếu câu hỏi")
	}
	last := jsval.AsMap(arr[len(arr)-1])
	if last == nil {
		return nil, apperr.BadRequest("Thiếu câu hỏi")
	}
	q, _ := last.Val("text").(string)
	if last.Val("role") != "user" || strings.TrimSpace(q) == "" {
		return nil, apperr.BadRequest("Thiếu câu hỏi")
	}
	q = strings.TrimSpace(q)
	if len([]rune(q)) > maxText {
		return nil, apperr.BadRequest("Câu hỏi quá dài (tối đa 2000 ký tự)")
	}
	type msg struct {
		m   gemini.Message
		act bool
	}
	var msgs []msg
	for _, x := range arr[:len(arr)-1] {
		m := jsval.AsMap(x)
		if m == nil {
			continue
		}
		txt, _ := m.Val("text").(string)
		txt = strings.TrimSpace(txt)
		if txt == "" {
			continue
		}
		switch m.Val("role") {
		case "user":
			msgs = append(msgs, msg{m: gemini.Message{Role: gemini.RoleUser, Text: clip(txt, maxText)}})
		case "ai":
			msgs = append(msgs, msg{m: gemini.Message{Role: gemini.RoleModel, Text: clip(txt, maxText)}})
		case "action":
			msgs = append(msgs, msg{m: gemini.Message{Role: gemini.RoleUser, Text: actPrefix + "<<<" + clean(txt, maxText) + ">>>"}, act: true})
		}
	}
	msgs = append(msgs, msg{m: gemini.Message{Role: gemini.RoleUser, Text: q}})
	if len(msgs) > maxMessages {
		msgs = msgs[len(msgs)-maxMessages:]
	}
	out := make([]msg, 0, len(msgs))
	for _, m := range msgs {
		if n := len(out); n > 0 && out[n-1].m.Role == m.m.Role {
			if out[n-1].act || m.act {
				out[n-1].m.Text += "\n\n" + m.m.Text
				out[n-1].act = m.act
				continue
			}
			out[n-1] = m
			continue
		}
		if len(out) == 0 && m.m.Role == gemini.RoleModel {
			continue
		}
		out = append(out, m)
	}
	res := make([]gemini.Message, len(out))
	for i, m := range out {
		res[i] = m.m
	}
	return res, nil
}
