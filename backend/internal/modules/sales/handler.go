package sales

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

var leadBody = func() []rpc.GoField {
	f := []rpc.GoField{
		{Name: "name", In: "body", Desc: "Tên khách hàng (bắt buộc khi tạo)"},
		{Name: "stage", In: "body", Desc: "Giai đoạn: tiep-can / tu-van / bao-gia / dam-phan / chot-hd / bao-gia-thi-cong / thiet-ke / thi-cong / truot-thau"},
		{Name: "sub", In: "body", Desc: "Giai đoạn trên bảng Thiết kế / Thi công; rỗng = chưa xếp"},
		{Name: "dept", In: "body", Desc: "dan-dung / du-an"},
		{Name: "valueVnd", In: "body", Type: "number", Desc: "Giá trị dự kiến (đồng), dùng khi chưa gắn dự án QS"},
		{Name: "maDA", In: "body", Desc: "Mã dự án QS gắn với khách hàng; rỗng = bỏ gắn"},
		{Name: "partner", In: "body", Type: "boolean", Desc: "Chuyển giao cho đối tác"},
		{Name: "categories", In: "body", Type: "array", Desc: "Hạng mục công việc (chuỗi)"},
		{Name: "assignees", In: "body", Type: "array", Desc: "Người phụ trách [{name, role}]"},
		{Name: "handoff", In: "body", Type: "object", Desc: "Phiếu bàn giao gần nhất {status, dept, requestedAt, assignee, stage}; stage = giai đoạn gửi phiếu, dept Thiết kế / Thi công quyết định trang triển khai; null = không có"},
	}
	for _, k := range []string{"phone", "email", "address", "source", "projectType", "scale", "concept", "notes", "creator", "manager", "boqFile"} {
		f = append(f, rpc.GoField{Name: k, In: "body", Desc: "Chuỗi tự do"})
	}
	// thông tin đăng trên Vua Thầu (service_bid.go), tuỳ chọn; khách hiện ở bid.vuathau.com.vn khi đang ở tab Mời thầu
	for _, k := range [][2]string{{"bidTitle", "Tiêu đề dự án công khai; rỗng = loại công trình – tên khách"}, {"bidProvince", "Tỉnh / Thành phố"}, {"bidWard", "Phường / Xã"},
		{"bidDescription", `Mô tả công khai: dòng "1. ..." là tiêu đề, dòng "- ..." là gạch đầu dòng`}, {"bidResult", "Thông báo kết quả"}} {
		f = append(f, rpc.GoField{Name: k[0], In: "body", Desc: k[1]})
	}
	for _, k := range [][2]string{{"bidOpenDate", "Ngày mở thầu (rỗng = ngày gạt Mời thầu)"}, {"bidDeadline", "Hạn đóng thầu (rỗng = 30 ngày sau ngày gạt Mời thầu)"}, {"bidStartDate", "Ngày dự tính khởi công"},
		{"bidFinishDate", "Ngày dự tính hoàn công"}} {
		f = append(f, rpc.GoField{Name: k[0], In: "body", Desc: k[1] + " yyyy-mm-dd; rỗng = bỏ ngày"})
	}
	return f
}()

var (
	idPath   = rpc.GoField{Name: "id", In: "path", Desc: "Mã khách hàng (số)"}
	apptPath = rpc.GoField{Name: "apptId", In: "path", Desc: "Mã lịch hẹn (số)"}
	taskPath = rpc.GoField{Name: "taskId", In: "path", Desc: "Mã task (số)"}
	recPath  = rpc.GoField{Name: "recId", In: "path", Desc: "Mã hội thoại (số)"}
	apptBody = []rpc.GoField{
		{Name: "date", In: "body", Desc: "Ngày hẹn yyyy-mm-dd (bắt buộc khi tạo)"},
		{Name: "start", In: "body", Desc: "Giờ bắt đầu HH:MM (rỗng = chưa đặt)"}, {Name: "end", In: "body", Desc: "Giờ kết thúc HH:MM, sau giờ bắt đầu"},
		{Name: "title", In: "body", Desc: "Tiêu đề (bắt buộc khi tạo)"}, {Name: "mode", In: "body", Desc: "Hình thức (Họp trực tiếp, Online...)"},
		{Name: "place", In: "body", Desc: "Địa điểm"}, {Name: "goal", In: "body", Desc: "Mục tiêu buổi hẹn"},
		{Name: "members", In: "body", Type: "array", Desc: "Người tham gia [tên]"},
		{Name: "prep", In: "body", Type: "array", Desc: "Danh sách chuẩn bị [{text, done}]"},
		{Name: "status", In: "body", Desc: "planned / done / cancelled (mặc định planned)"},
		{Name: "by", In: "body", Desc: "Tên người ghi (trống = họ tên tài khoản)"},
	}
	taskBody = []rpc.GoField{
		{Name: "title", In: "body", Desc: "Việc cần làm (bắt buộc khi tạo)"}, {Name: "dueDate", In: "body", Desc: "Hạn yyyy-mm-dd; rỗng = không hạn"},
		{Name: "assignees", In: "body", Type: "array", Desc: "Người làm [{name, username}]"}, {Name: "note", In: "body", Desc: "Ghi chú"},
		{Name: "done", In: "body", Type: "boolean", Desc: "Đã xong (ghi kèm thời điểm xong)"}, {Name: "source", In: "body", Desc: "rỗng / ai (tạo từ gợi ý AI)"},
		{Name: "by", In: "body", Desc: "Tên người ghi (trống = họ tên tài khoản)"},
	}
)

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn). Quyền tab kiểm trong service.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	tag := "Kinh doanh"
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListLeads", Method: "GET", Path: "/sales/leads", Perm: rpc.Login, Tag: tag,
		Summary: "Danh sách khách hàng tiềm năng của công ty, kèm tổng báo giá QS (chưa VAT) nếu đã gắn dự án"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListStaff", Method: "GET", Path: "/sales/staff", Perm: rpc.Login, Tag: tag,
		Summary: "Tài khoản đang hoạt động của công ty để giao phụ trách khách hàng: {staff: [{username, name, department, role, sales}]}, sales = vào được Kinh doanh"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdCreateLead", Method: "POST", Path: "/sales/leads", Perm: rpc.Login, Tag: tag,
		Summary: "Thêm khách hàng tiềm năng", Fields: leadBody})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdUpdateLead", Method: "PATCH", Path: "/sales/leads/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa khách hàng (chỉ các khoá gửi lên): kéo-thả giai đoạn, bảng con, người phụ trách, form", Fields: append([]rpc.GoField{idPath}, leadBody...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdDeleteLead", Method: "DELETE", Path: "/sales/leads/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá khách hàng và lịch sử chăm sóc", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListActivities", Method: "GET", Path: "/sales/leads/:id/activities", Perm: rpc.Login, Tag: tag,
		Summary: "Lịch sử chăm sóc khách hàng, mới nhất trước", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdAddActivity", Method: "POST", Path: "/sales/leads/:id/activities", Perm: rpc.Login, Tag: tag,
		Summary: "Ghi một lần chăm sóc khách hàng (khách đang hoạt động: bắt buộc nextStep + nextDueAt; miễn giai đoạn kết thúc / log hệ thống)",
		Fields: []rpc.GoField{idPath,
			{Name: "type", In: "body", Desc: "call / meeting / site / zalo / email / quote / note"},
			{Name: "title", In: "body", Desc: "Tiêu đề (bắt buộc)"}, {Name: "content", In: "body", Desc: "Nội dung"},
			{Name: "date", In: "body", Desc: "Ngày yyyy-mm-dd (trống = hôm nay)"}, {Name: "outcome", In: "body", Desc: "good / neutral / bad / rỗng"},
			{Name: "nextStep", In: "body", Desc: "Bước tiếp theo (bắt buộc với khách đang hoạt động, tối đa 200 ký tự)"},
			{Name: "nextDueAt", In: "body", Desc: "Hạn chót bước tiếp theo: ISO 8601 (yyyy-mm-ddTHH:mm[:ss] giờ VN hoặc RFC3339), phải sau hiện tại"},
			{Name: "next", In: "body", Desc: "Tương thích cũ: ngày hẹn chăm sóc tiếp yyyy-mm-dd (quy đổi nextDueAt 09:00 VN nếu thiếu nextDueAt)"},
			{Name: "nextNote", In: "body", Desc: "Tương thích cũ: việc cần làm lần sau (dùng làm nextStep khi thiếu nextStep)"},
			{Name: "by", In: "body", Desc: "Tên người ghi (trống = tên đăng nhập)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdNextStepBoard", Method: "GET", Path: "/sales/leads/next-steps", Perm: rpc.Login, Tag: tag,
		Summary: "Khách đang hoạt động chờ việc tiếp theo: {summary: {overdue, missing}, items: [{leadId, name, projectName, stage, stageLabel, nextStep, nextDueAt, overdueDays, status}]}",
		Fields: []rpc.GoField{
			{Name: "filter", In: "query", Desc: "waiting (mặc định = overdue + missing) / overdue / missing"},
			{Name: "limit", In: "query", Type: "number", Desc: "Mặc định 20, tối đa 100"},
			{Name: "offset", In: "query", Type: "number", Desc: "Bỏ qua bao nhiêu mục đầu (mặc định 0)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdNextStepSummary", Method: "GET", Path: "/sales/leads/:id/next-step", Perm: rpc.Login, Tag: tag,
		Summary: "Trạng thái việc tiếp theo của khách: {leadId, required, status: ok|overdue|missing, nextStep, nextDueAt, overdueDays, source}",
		Fields:  []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdStageSuggestion", Method: "GET", Path: "/sales/leads/:id/stage-suggestion", Perm: rpc.Login, Tag: tag,
		Summary: "Gợi ý bước kế tiếp theo checklist: {currentStage, currentLabel, nextStage, nextLabel, eligible, checklist: [{key, label, required, loai: auto|manual, met, evidence}], missing, snoozedUntil, updatedAt}",
		Fields:  []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdAdvanceStage", Method: "POST", Path: "/sales/leads/:id/advance-stage", Perm: rpc.Login, Tag: tag,
		Summary: "Chuyển giai đoạn qua gợi ý checklist (cần quyền Sửa): body {toStage, checklistAck: [key manual đã tích], note}; thiếu mục bắt buộc -> 422 CHECKLIST_INCOMPLETE kèm missing; trả {lead, suggestion}",
		Fields: []rpc.GoField{idPath,
			{Name: "toStage", In: "body", Desc: "Bước kế tiếp trong luồng 9 bước (bắt buộc)"},
			{Name: "checklistAck", In: "body", Type: "array", Desc: "Các key mục manual đã tích (mục auto tính từ dữ liệu)"},
			{Name: "note", In: "body", Desc: "Ghi chú chuyển bước, tối đa 1000 ký tự"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdExtractScope", Method: "POST", Path: "/sales/leads/:id/scope-extract", Perm: rpc.Login, Tag: tag,
		Summary: "AI tách số liệu Phạm vi / Ngân sách / Khởi công / Diện tích sàn / Đất từ ghi chú / concept / quy mô / tối đa 10 hoạt động (không lưu DB, dùng quyền Sửa): {suggestion: {workScope, floorAreaM2, dimensions, budgetVnd, startDate, land, categories, notesKeep, warnings, evidence}, engine: gemini|rules, model, ms}",
		Fields: []rpc.GoField{idPath,
			{Name: "includeActivities", In: "body", Type: "boolean", Desc: "Có đưa tối đa 10 hoạt động chăm sóc gần nhất vào nguồn không (mặc định true)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdDeleteActivity", Method: "DELETE", Path: "/sales/leads/:id/activities/:actId", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá một lần chăm sóc của khách hàng (log hệ thống không xoá được; hội thoại ghi lại gắn kèm giữ nguyên): {ok, deleted, id}",
		Fields:  []rpc.GoField{idPath, {Name: "actId", In: "path", Desc: "Mã lần chăm sóc (số)"}}})

	// trang khách hàng dạng dashboard (migration 0053)
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdGetScore", Method: "GET", Path: "/sales/leads/:id/score", Perm: rpc.Login, Tag: tag,
		Summary: "Chỉ số chính: 6 tiêu chí × 4 câu -> {checks, criteria, critScore, dealScore, locks, prevWeek, updatedAt, updatedBy}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdSaveScore", Method: "PUT", Path: "/sales/leads/:id/score", Perm: rpc.Login, Tag: tag,
		Summary: "Lưu câu trả lời 6 tiêu chí và thêm 1 điểm lịch sử (So với tuần trước)", Fields: []rpc.GoField{idPath,
			{Name: "checks", In: "body", Type: "object", Desc: "{tien, quyetdinh, dat, thoidiem, nhucau, canhtranh: [bool×4]}"},
			{Name: "options", In: "body", Type: "object", Desc: "Lựa chọn con của câu có lựa chọn (tuỳ chọn): {nhucau: [[bool×5], [], [], []]}; tích ít nhất 1 = câu có"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListAppointments", Method: "GET", Path: "/sales/leads/:id/appointments", Perm: rpc.Login, Tag: tag,
		Summary: "Lịch hẹn của khách hàng, theo ngày giờ tăng dần: {appointments: [...]}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdAddAppointment", Method: "POST", Path: "/sales/leads/:id/appointments", Perm: rpc.Login, Tag: tag,
		Summary: "Thêm lịch hẹn với khách hàng", Fields: append([]rpc.GoField{idPath}, apptBody...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdUpdateAppointment", Method: "PATCH", Path: "/sales/appointments/:apptId", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa lịch hẹn (chỉ các khoá gửi lên): dời lịch, chuẩn bị, xong / huỷ", Fields: append([]rpc.GoField{apptPath}, apptBody...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdDeleteAppointment", Method: "DELETE", Path: "/sales/appointments/:apptId", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá lịch hẹn", Fields: []rpc.GoField{apptPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListTasks", Method: "GET", Path: "/sales/leads/:id/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Task của khách hàng, chưa xong trước rồi theo hạn: {tasks: [...]}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdAddTask", Method: "POST", Path: "/sales/leads/:id/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Thêm task cho khách hàng", Fields: append([]rpc.GoField{idPath}, taskBody...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdUpdateTask", Method: "PATCH", Path: "/sales/tasks/:taskId", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa task (chỉ các khoá gửi lên): tick xong, hạn, người làm; khách đang hoạt động tick xong mà không còn việc tiếp theo -> 409 NEXT_STEP_REQUIRED (gửi kèm nextStep + nextDueAt để tạo bước tiếp theo rồi hoàn thành task)",
		Fields: append(append([]rpc.GoField{taskPath}, taskBody...),
			rpc.GoField{Name: "nextStep", In: "body", Desc: "Bước tiếp theo tạo kèm khi done=true (tuỳ chọn, cùng nextDueAt)"},
			rpc.GoField{Name: "nextDueAt", In: "body", Desc: "Hạn chót bước tiếp theo tạo kèm khi done=true (ISO 8601)"})})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdDeleteTask", Method: "DELETE", Path: "/sales/tasks/:taskId", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá task", Fields: []rpc.GoField{taskPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdGetInsights", Method: "GET", Path: "/sales/leads/:id/insights", Perm: rpc.Login, Tag: tag,
		Summary: "Bản phân tích AI mới nhất của khách hàng: {insight: {...} | null}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdGenerateInsights", Method: "POST", Path: "/sales/leads/:id/insights/generate", Perm: rpc.Login, Tag: tag,
		Summary: "Lập phân tích mới bằng Gemini (chưa có GEMINI_API_KEY / lỗi -> gợi ý theo quy tắc, engine rules), lưu lại và trả {insight}",
		Fields: []rpc.GoField{idPath, {Name: "start", In: "body", Desc: "Khởi công dự kiến yyyy-mm-dd (tuỳ chọn)"},
			{Name: "extra", In: "body", Type: "array", Desc: "Tài liệu bổ sung [{name, url}] (tuỳ chọn)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdUpdateInsight", Method: "PATCH", Path: "/sales/leads/:id/insights", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa tay bản phân tích mới nhất (chuẩn hoá như kết quả Gemini, phần thiếu giữ nguyên, ghi editedBy / editedAt), trả {insight}",
		Fields: []rpc.GoField{idPath, {Name: "content", In: "body", Type: "object", Required: true, Desc: "{actions, strategy, ideas, roadmap}; actions.main.title bắt buộc; mảng rỗng = xoá hết"},
			{Name: "generatedAt", In: "body", Desc: "generatedAt của bản đang sửa; khác bản mới nhất -> 409 (tuỳ chọn)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdInsightChat", Method: "POST", Path: "/sales/leads/:id/insights/chat", Perm: rpc.Login, Tag: tag,
		Summary: "Hỏi AI về khách hàng / bản phân tích hoặc nhờ sửa 1 phần (không lưu): {reply, proposal: {section, summary, content, generatedAt, editedAt} | null, engine, model}",
		Fields: []rpc.GoField{idPath, {Name: "messages", In: "body", Type: "array", Required: true, Desc: "Cuộc trò chuyện [{role: user | ai, text}], tin cuối là câu hỏi của người dùng; giữ 20 tin gần nhất, mỗi tin tối đa 2000 ký tự"},
			{Name: "generatedAt", In: "body", Desc: "generatedAt của bản phân tích đang xem (tuỳ chọn; đề xuất luôn dựa trên bản mới nhất)"}}})

	// hội thoại ghi lại từ khối Live (service_recording.go, migration 0055)
	recSum := " -> {id, leadId, kind, title, durationSec, status, engine, model, error, summary, lines, liveLines, audioUrl, audioMime, audioBytes, staffName, customerName, authorName, activityId, createdAt, updatedAt}"
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListRecordings", Method: "GET", Path: "/sales/leads/:id/recordings", Perm: rpc.Login, Tag: tag,
		Summary: "Hội thoại đã ghi của khách hàng, mới nhất trước: {recordings: [...]}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdAddRecording", Method: "POST", Path: "/sales/leads/:id/recordings", Perm: rpc.Login, Tag: tag,
		Summary: "Lưu hội thoại (multipart/form-data): tạo lần chăm sóc, AI (Gemini) tách người nói Nhân viên / Khách + tóm tắt chạy nền" + recSum,
		Fields: []rpc.GoField{idPath,
			{Name: "meta", In: "body", Required: true, Desc: `Chuỗi JSON {kind: meeting|call, durationSec, staffName, customerName, liveLines: [{who: nv|kh, t, at (giây)}], audioComplete}`},
			{Name: "audio", In: "body", Desc: "File ghi âm (tuỳ chọn, tối đa 20 MB): audio/webm, ogg, mp4, mpeg, wav"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdUpdateRecording", Method: "PATCH", Path: "/sales/recordings/:recId", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa tay lời thoại (đổi người nói / sửa chữ), ghi lại nội dung lần chăm sóc" + recSum,
		Fields:  []rpc.GoField{recPath, {Name: "lines", In: "body", Type: "array", Required: true, Desc: "[{who: nv|kh, t, at (giây)}]"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdReprocessRecording", Method: "POST", Path: "/sales/recordings/:recId/reprocess", Perm: rpc.Login, Tag: tag,
		Summary: "Chạy lại AI cho hội thoại (đang xử lý chưa quá 10 phút -> 409; chưa cấu hình Gemini -> 400)" + recSum, Fields: []rpc.GoField{recPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdDeleteRecording", Method: "DELETE", Path: "/sales/recordings/:recId", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá hội thoại + file ghi âm (lần chăm sóc giữ nguyên): {ok}", Fields: []rpc.GoField{recPath}})

	// Cấu hình AI (service_aiconfig.go): hướng dẫn cho khối "Đề xuất hành động", lưu ở cài đặt công ty khoá kdAiConfig
	aiDraft := []rpc.GoField{{Name: "leadId", In: "body", Type: "number", Required: true, Desc: "Mã khách hàng dùng để thử"},
		{Name: "instructions", In: "body", Desc: "Hướng dẫn nháp (thiếu / null = bản đang lưu; rỗng = mặc định)"}}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdGetAiConfig", Method: "GET", Path: "/sales/ai-config", Perm: rpc.Login, Tag: tag,
		Summary: "Cấu hình AI: {instructions, defaultInstructions, custom, fixedRules, outputShape, aiEnabled, model, modelChoice, defaultModel, models, modelsError, updatedAt, updatedBy, canEdit, maxLength, history}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdSaveAiConfig", Method: "PUT", Path: "/sales/ai-config", Perm: rpc.Admin, Tag: tag,
		Summary: "Lưu hướng dẫn + model cho AI (rỗng / trùng mặc định -> dùng mặc định; bản cũ vào lịch sử, giữ 20 bản), trả như GET",
		Fields: []rpc.GoField{{Name: "instructions", In: "body", Required: true, Desc: "Hướng dẫn cho AI, tối đa 8000 ký tự"},
			{Name: "model", In: "body", Desc: "Model Gemini (thiếu / null = giữ; rỗng = mặc định máy chủ; sai -> 400)"}}})
	aiTest := append(append([]rpc.GoField{}, aiDraft...),
		rpc.GoField{Name: "model", In: "body", Desc: "Model nháp (thiếu / null = model đã lưu; rỗng = mặc định máy chủ; sai -> 400)"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdGetLiveKnowledge", Method: "GET", Path: "/sales/live-knowledge", Perm: rpc.Login, Tag: tag,
		Summary: "Kiến thức bán hàng cho AI gợi ý khi Live: {text, updatedAt, updatedBy, canEdit, maxLength, aiEnabled}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdSaveLiveKnowledge", Method: "PUT", Path: "/sales/live-knowledge", Perm: rpc.Admin, Tag: tag,
		Summary: "Lưu kiến thức bán hàng (bảng giá, gói dịch vụ, câu trả lời mẫu) cho AI gợi ý khi Live, trả như GET",
		Fields:  []rpc.GoField{{Name: "text", In: "body", Required: true, Desc: "Nội dung, tối đa 8000 ký tự; rỗng = xoá"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdReadLandCert", Method: "POST", Path: "/sales/land-cert/read", Perm: rpc.Login, Tag: tag,
		Summary: "AI đọc ảnh sổ đỏ đã tải lên (không lưu): {docType, area (m²), width, length (m), shapeNote, plotNo, mapSheet, purpose, address, note, model}",
		Fields:  []rpc.GoField{{Name: "url", In: "body", Required: true, Desc: "Đường dẫn ảnh trong kho tệp (/files/...), JPG / PNG / WEBP / GIF, tối đa 15 MB"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdFixDictation", Method: "POST", Path: "/sales/dictation", Perm: rpc.Login, Tag: tag,
		Summary: "AI nghe lại đoạn đọc bằng micro, chỉnh chính tả, giữ đúng từ tiếng Anh (multipart/form-data, không lưu): {text, model}",
		Fields: []rpc.GoField{
			{Name: "meta", In: "body", Required: true, Desc: `Chuỗi JSON {text: bản nháp trình duyệt nhận dạng, tối đa 8000 ký tự}`},
			{Name: "audio", In: "body", Desc: "Đoạn ghi âm (tuỳ chọn, tối đa 10 MB): audio/webm, ogg, mp4, mpeg, wav; không có thì chỉ sửa chính tả bản nháp"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdLiveSuggest", Method: "POST", Path: "/sales/leads/:id/live-suggest", Perm: rpc.Login, Tag: tag,
		Summary: "AI gợi ý cho nhân viên trong lúc Live (lưu lại lượt gợi ý): {stage, insight, answers: [{q, a}], ask, missing, engine, model, at}",
		Fields: []rpc.GoField{idPath, {Name: "lines", In: "body", Type: "array", Required: true, Desc: "Hội thoại gần nhất [{who: nv | kh, t, at (giây)}]; giữ 60 dòng / 8000 ký tự cuối"},
			{Name: "elapsedSec", In: "body", Type: "number", Desc: "Số giây đã ghi (tuỳ chọn)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListLiveSuggestions", Method: "GET", Path: "/sales/leads/:id/live-suggestions", Perm: rpc.Login, Tag: tag,
		Summary: "Các lượt gợi ý Live đã lưu của khách, mới nhất trước (tối đa 100): {suggestions: [{id, stage, insight, answers, ask, missing, model, at}]}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdLiveSuggestStream", Method: "POST", Path: "/sales/leads/:id/live-suggest/stream", Perm: rpc.Login, Tag: tag,
		Summary: "Như live-suggest, trả dần từng dòng JSON {part} rồi {ok, result}: AI gợi ý cho nhân viên trong lúc Live (lưu lại lượt gợi ý): {stage, insight, answers: [{q, a}], ask, missing, engine, model, at}",
		Fields: []rpc.GoField{idPath, {Name: "lines", In: "body", Type: "array", Required: true, Desc: "Hội thoại gần nhất [{who: nv | kh, t, at (giây)}]; giữ 60 dòng / 8000 ký tự cuối"},
			{Name: "elapsedSec", In: "body", Type: "number", Desc: "Số giây đã ghi (tuỳ chọn)"}}})
	// huấn luyện tư vấn (service_training.go): AI đóng vai khách, không lưu
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdTrainingOptions", Method: "GET", Path: "/sales/training/options", Perm: rpc.Login, Tag: tag,
		Summary: "Lựa chọn cho huấn luyện tư vấn: {aiEnabled, maxSec, scenarios: [{id, label, desc}], voices: [{id, label}]}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdTrainingSession", Method: "POST", Path: "/sales/leads/:id/training/session", Perm: rpc.Login, Tag: tag,
		Summary: "Mở buổi huấn luyện nói chuyện với AI đóng vai khách này (token tạm dùng 1 lần, không lưu): {token, wsUrl, model, kickoff, maxSec, expiresAt, scenario: {id, label}}",
		Fields: []rpc.GoField{idPath, {Name: "scenario", In: "body", Desc: "tu-nhien (mặc định: theo hồ sơ khách) / lan-dau / che-gia / so-sanh / kho-tinh / phan-van"},
			{Name: "voice", In: "body", Desc: "nu / nam (trống = theo giới tính khách)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdTrainingReview", Method: "POST", Path: "/sales/leads/:id/training/review", Perm: rpc.Login, Tag: tag,
		Summary: "AI chấm buổi huấn luyện (không lưu): {score, summary, criteria: [{label, score, note}], strengths, improvements: [{issue, suggestion}], engine, model, at}",
		Fields: []rpc.GoField{idPath, {Name: "scenario", In: "body", Desc: "Tình huống đã luyện (trống = tu-nhien)"},
			{Name: "durationSec", In: "body", Type: "number", Desc: "Số giây đã nói (tuỳ chọn)"},
			{Name: "lines", In: "body", Type: "array", Required: true, Desc: "Hội thoại [{who: nv | kh, t, at (giây)}]; tối đa 600 dòng / 40000 ký tự (quá thì lược phần giữa), phải có câu của nhân viên"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdPreviewAiPrompt", Method: "POST", Path: "/sales/ai-config/preview", Perm: rpc.Admin, Tag: tag,
		Summary: "Xem trước {system, prompt} sẽ gửi Gemini cho 1 khách với hướng dẫn nháp; không gọi AI", Fields: aiDraft})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdTestAiPrompt", Method: "POST", Path: "/sales/ai-config/test", Perm: rpc.Admin, Tag: tag,
		Summary: "Chạy thử hướng dẫn / model nháp với 1 khách (không lưu phân tích): {content, engine, model, warning, ms, raw}; cùng người trong 5 giây -> 429",
		Fields:  aiTest})

	// phạm vi khách hàng được thấy theo tài khoản (N25, service_lead_scope.go, migration 0058)
	userPath := rpc.GoField{Name: "userId", In: "path", Desc: "Mã tài khoản (uuid) thuộc công ty đang làm việc"}
	scopeSum := " -> {userId, restricted, leadIds, updatedAt, updatedBy}"
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdGetLeadScope", Method: "GET", Path: "/sales/lead-scopes/:userId", Perm: rpc.Login, Tag: tag,
		Summary: "Khách hàng 1 tài khoản được thấy (quản trị công ty / super đã chọn công ty: mọi tài khoản; subadmin: tài khoản nhân viên); restricted false = thấy mọi khách" + scopeSum,
		Fields:  []rpc.GoField{userPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdSaveLeadScope", Method: "PUT", Path: "/sales/lead-scopes/:userId", Perm: rpc.Login, Tag: tag,
		Summary: "Đặt khách hàng 1 tài khoản được thấy (quyền như GET); restricted false = bỏ giới hạn, id khách không có bị bỏ" + scopeSum,
		Fields: []rpc.GoField{userPath, {Name: "restricted", In: "body", Type: "boolean", Required: true, Desc: "true = chỉ thấy khách trong leadIds"},
			{Name: "leadIds", In: "body", Type: "array", Desc: "Mã khách hàng được thấy (số); subadmin chỉ đặt được khách chính mình thấy"}}})

	// Vua Thầu (service_bid.go, migration 0062): công khai cho bid.vuathau.com.vn + nhà thầu đăng ký ở thẻ Mời thầu
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdPublicBids", Method: "GET", Path: "/public/bids", Perm: rpc.Public, Tag: tag,
		Summary: "Công khai (không đăng nhập): khách của công ty Dezon đang ở tab Mời thầu (kdOptions.moiThau), mới gạt trước: [{id, code, slug, title, customer, province, ward, projectType, stage, bidStage, closed, categories, scale, valueVnd, publishedAt, openDate, deadline, startDate, finishDate, description, result, photos, files}]; không có SĐT, email, địa chỉ, ghi chú"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdRegisterBid", Method: "POST", Path: "/public/bids/:id/registrations", Perm: rpc.Public, Tag: tag,
		Summary: "Không đăng nhập, header X-Bid-Key = BID_SYNC_KEY (chưa đặt / sai -> 403): bid.vuathau.com.vn ghi 1 nhà thầu đăng ký -> {id}; khách không thuộc Dezon / không ở tab Mời thầu -> 404",
		Fields: []rpc.GoField{idPath, {Name: "name", In: "body", Required: true, Desc: "Tên nhà thầu, 2 đến 200 ký tự"},
			{Name: "phone", In: "body", Required: true, Desc: "Số điện thoại, 9 đến 12 chữ số sau khi bỏ dấu cách, \".\", \"+\""},
			{Name: "ref", In: "body", Desc: "Mã đăng ký bên Vua Thầu, tối đa 100 ký tự"}, {Name: "source", In: "body", Desc: "Nguồn, vd Vua Thầu, tối đa 100 ký tự"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "kdListBidRegistrations", Method: "GET", Path: "/sales/leads/:id/bid-registrations", Perm: rpc.Login, Tag: tag,
		Summary: "Nhà thầu đã đăng ký mời thầu của khách (ghi từ bid.vuathau.com.vn), mới nhất trước: [{id, name, phone, ref, source, createdAt}]", Fields: []rpc.GoField{idPath}})
}

// RegisterRoutes: REST /api/v1/sales, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	// công khai, ngoài nhóm /sales (không middleware đăng nhập); bid.vuathau.com.vn đọc phía máy chủ và tự cache
	v1.GET("/public/bids", func(c *gin.Context) {
		r, err := s.PublicBids(c.Request.Context())
		if err == nil {
			c.Header("Cache-Control", "public, max-age=60")
		}
		response.Result(c, r, err)
	})
	// công khai; tự xác thực bằng header X-Bid-Key trong service
	v1.POST("/public/bids/:id/registrations", func(c *gin.Context) {
		id, err := validator.ParamNum(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.RegisterBid(c.Request.Context(), c.GetHeader("X-Bid-Key"), id, body)
		response.Result(c, r, err)
	})
	g := v1.Group("/sales", s.readKeyAuth(), middleware.RequireLogin()) // readKeyAuth: khoá API chỉ đọc, apikey.go
	withID := func(fn func(ctx context.Context, a *actor.Actor, id float64, c *gin.Context) (any, error)) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, err := validator.ParamNum(c, "id")
			if err != nil {
				response.Error(c, err)
				return
			}
			r, err := fn(c.Request.Context(), actor.FromGin(c), id, c)
			response.Result(c, r, err)
		}
	}
	// withParam: đọc tham số số trên path (+ body JSON nếu withBody) rồi gọi service
	withParam := func(name string, withBody bool, fn func(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (any, error)) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, err := validator.ParamNum(c, name)
			if err != nil {
				response.Error(c, err)
				return
			}
			body := omap.New()
			if withBody {
				if body, err = validator.Body(c); err != nil {
					response.Error(c, err)
					return
				}
			}
			r, err := fn(c.Request.Context(), actor.FromGin(c), id, body)
			response.Result(c, r, err)
		}
	}
	noBody := func(fn func(ctx context.Context, a *actor.Actor, id float64) (any, error)) func(context.Context, *actor.Actor, float64, *omap.Map) (any, error) {
		return func(ctx context.Context, a *actor.Actor, id float64, _ *omap.Map) (any, error) { return fn(ctx, a, id) }
	}
	g.GET("/leads/:id/score", withParam("id", false, noBody(s.GetScore)))
	g.PUT("/leads/:id/score", withParam("id", true, s.SaveScore))
	g.GET("/leads/:id/appointments", withParam("id", false, noBody(s.ListAppointments)))
	g.POST("/leads/:id/appointments", withParam("id", true, s.AddAppointment))
	g.PATCH("/appointments/:apptId", withParam("apptId", true, s.UpdateAppointment))
	g.DELETE("/appointments/:apptId", withParam("apptId", false, noBody(s.DeleteAppointment)))
	g.GET("/leads/:id/tasks", withParam("id", false, noBody(s.ListTasks)))
	g.GET("/leads/next-steps", func(c *gin.Context) {
		filter := c.Query("filter")
		limit, offset := 20, 0
		if v := c.Query("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				response.Error(c, apperr.BadRequest("limit phải là số dương"))
				return
			}
			limit = n
		}
		if v := c.Query("offset"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				response.Error(c, apperr.BadRequest("offset không hợp lệ"))
				return
			}
			offset = n
		}
		r, err := s.ListNextStepBoard(c.Request.Context(), actor.FromGin(c), filter, limit, offset)
		response.Result(c, r, err)
	})
	g.GET("/leads/:id/next-step", withParam("id", false, noBody(s.NextStepSummary)))
	g.GET("/leads/:id/stage-suggestion", withParam("id", false, noBody(s.StageSuggestion)))
	g.POST("/leads/:id/advance-stage", withParam("id", true, s.AdvanceStage))
	g.POST("/leads/:id/scope-extract", withParam("id", true, s.ExtractScope))
	g.POST("/leads/:id/tasks", withParam("id", true, s.AddTask))
	g.PATCH("/tasks/:taskId", withParam("taskId", true, s.UpdateTask))
	g.DELETE("/tasks/:taskId", withParam("taskId", false, noBody(s.DeleteTask)))
	g.GET("/leads/:id/insights", withParam("id", false, noBody(s.GetInsights)))
	g.PATCH("/leads/:id/insights", withParam("id", true, s.UpdateInsight))
	g.POST("/leads/:id/insights/generate", withParam("id", true, s.GenerateInsights))
	g.POST("/leads/:id/insights/chat", withParam("id", true, s.ChatInsight))
	g.GET("/leads/:id/recordings", withParam("id", false, noBody(s.ListRecordings)))
	g.POST("/leads/:id/recordings", func(c *gin.Context) {
		id, err := validator.ParamNum(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		up, err := readRecordingForm(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateRecording(c.Request.Context(), actor.FromGin(c), id, up)
		response.Result(c, r, err)
	})
	g.PATCH("/recordings/:recId", withParam("recId", true, s.UpdateRecording))
	g.POST("/recordings/:recId/reprocess", withParam("recId", false, noBody(s.ReprocessRecording)))
	g.DELETE("/recordings/:recId", withParam("recId", false, noBody(s.DeleteRecording)))
	withBody := func(fn func(ctx context.Context, a *actor.Actor, body *omap.Map) (any, error)) gin.HandlerFunc {
		return func(c *gin.Context) {
			body, err := validator.Body(c)
			if err != nil {
				response.Error(c, err)
				return
			}
			r, err := fn(c.Request.Context(), actor.FromGin(c), body)
			response.Result(c, r, err)
		}
	}
	g.GET("/ai-config", func(c *gin.Context) {
		r, err := s.GetAiConfig(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.PUT("/ai-config", middleware.RequireAdmin(), withBody(s.SaveAiConfig))
	g.GET("/live-knowledge", func(c *gin.Context) {
		r, err := s.GetLiveKnowledge(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.PUT("/live-knowledge", middleware.RequireAdmin(), withBody(s.SaveLiveKnowledge))
	g.POST("/leads/:id/live-suggest", withParam("id", true, s.LiveSuggest))
	g.GET("/training/options", func(c *gin.Context) {
		r, err := s.TrainingOptions(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/leads/:id/training/session", func(c *gin.Context) { c.Header("Cache-Control", "no-store") }, withParam("id", true, s.TrainingSession))
	g.POST("/leads/:id/training/review", withParam("id", true, s.TrainingReview))
	g.GET("/leads/:id/live-suggestions", withParam("id", false, noBody(s.ListLiveSuggestions)))
	g.GET("/leads/:id/bid-registrations", withParam("id", false, noBody(s.ListBidRegistrations)))
	// trả từng dòng JSON (NDJSON): {"part": {answers, ask}} mỗi khi có thêm câu, cuối cùng {"ok": true, "result": ...} hoặc {"error": ...};
	// lỗi trước câu đầu tiên thì trả như route thường
	g.POST("/leads/:id/live-suggest/stream", func(c *gin.Context) {
		id, err := validator.ParamNum(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		started := false
		line := func(m *omap.Map) {
			b, err := omap.Marshal(m)
			if err != nil {
				return
			}
			if !started {
				started = true
				c.Header("Content-Type", "application/x-ndjson; charset=utf-8")
				c.Header("Cache-Control", "no-store, no-transform")
				c.Header("X-Accel-Buffering", "no")
				c.Status(http.StatusOK)
			}
			_, _ = c.Writer.Write(append(b, '\n'))
			c.Writer.Flush()
		}
		ctx, stop := clientContext(c)
		defer stop()
		r, err := s.LiveSuggestStream(ctx, actor.FromGin(c), id, body, func(p *omap.Map) { line(omap.Of("part", p)) })
		switch {
		case !started:
			response.Result(c, r, err)
		case err != nil:
			line(omap.Of("error", err.Error()))
		default:
			line(omap.Of("ok", true, "result", r))
		}
	})
	g.POST("/land-cert/read", withBody(s.ReadLandCert))
	g.POST("/dictation", func(c *gin.Context) {
		up, err := readRecordingForm(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.FixDictation(c.Request.Context(), actor.FromGin(c), up)
		response.Result(c, r, err)
	})
	g.POST("/ai-config/preview", middleware.RequireAdmin(), withBody(s.PreviewAiPrompt))
	g.POST("/ai-config/test", middleware.RequireAdmin(), withBody(s.TestAiPrompt))
	g.GET("/lead-scopes/:userId", func(c *gin.Context) {
		r, err := s.GetUserLeadScope(c.Request.Context(), actor.FromGin(c), c.Param("userId"))
		response.Result(c, r, err)
	})
	g.PUT("/lead-scopes/:userId", func(c *gin.Context) {
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SaveUserLeadScope(c.Request.Context(), actor.FromGin(c), c.Param("userId"), body)
		response.Result(c, r, err)
	})
	g.GET("/leads", func(c *gin.Context) {
		r, err := s.ListLeads(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/staff", func(c *gin.Context) {
		r, err := s.ListStaff(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/leads", func(c *gin.Context) {
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateLead(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
	g.PATCH("/leads/:id", withID(func(ctx context.Context, a *actor.Actor, id float64, c *gin.Context) (any, error) {
		body, err := validator.Body(c)
		if err != nil {
			return nil, err
		}
		return s.UpdateLead(ctx, a, id, body)
	}))
	g.DELETE("/leads/:id", withID(func(ctx context.Context, a *actor.Actor, id float64, _ *gin.Context) (any, error) {
		return s.DeleteLead(ctx, a, id)
	}))
	g.GET("/leads/:id/activities", withID(func(ctx context.Context, a *actor.Actor, id float64, _ *gin.Context) (any, error) {
		return s.ListActivities(ctx, a, id)
	}))
	g.POST("/leads/:id/activities", withID(func(ctx context.Context, a *actor.Actor, id float64, c *gin.Context) (any, error) {
		body, err := validator.Body(c)
		if err != nil {
			return nil, err
		}
		return s.AddActivity(ctx, a, id, body)
	}))
	g.DELETE("/leads/:id/activities/:actId", withID(func(ctx context.Context, a *actor.Actor, id float64, c *gin.Context) (any, error) {
		actID, err := validator.ParamNum(c, "actId")
		if err != nil {
			return nil, err
		}
		return s.DeleteActivity(ctx, a, id, actID)
	}))
}

// readRecordingForm: đọc multipart/form-data của POST /sales/leads/:id/recordings - trường "meta" (chuỗi JSON) + file "audio"
// (tuỳ chọn, Content-Type của phần file = kiểu ghi âm). Thân tối đa recMaxBody; file quá 20 MB -> 413. Phần khác bỏ qua.
func readRecordingForm(c *gin.Context) (RecordingUpload, error) {
	var up RecordingUpload
	tooBig := apperr.E(http.StatusRequestEntityTooLarge, "File ghi âm quá lớn (tối đa 20 MB)")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, recMaxBody)
	mr, err := c.Request.MultipartReader()
	if err != nil {
		return up, apperr.BadRequest("Dữ liệu gửi lên phải là multipart/form-data")
	}
	read := func(p io.Reader, max int64, over error) ([]byte, error) {
		b, err := io.ReadAll(io.LimitReader(p, max+1))
		var mbe *http.MaxBytesError
		switch {
		case errors.As(err, &mbe):
			return nil, tooBig
		case err != nil:
			return nil, apperr.BadRequest("Dữ liệu gửi lên không hợp lệ")
		case int64(len(b)) > max:
			return nil, over
		}
		return b, nil
	}
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			return up, nil
		}
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return up, tooBig
		}
		if err != nil {
			return up, apperr.BadRequest("Dữ liệu gửi lên không hợp lệ")
		}
		switch p.FormName() {
		case "meta":
			b, err := read(p, recMaxMeta, apperr.BadRequest("Thông tin hội thoại (meta) quá lớn"))
			if err != nil {
				return up, err
			}
			v, err := omap.Decode(b)
			m, ok := v.(*omap.Map)
			if err != nil || !ok {
				return up, apperr.BadRequest("Thông tin hội thoại (meta) phải là JSON object")
			}
			up.Meta = m
		case "audio":
			b, err := read(p, recMaxAudio, tooBig)
			if err != nil {
				return up, err
			}
			up.Audio, up.AudioMIME = b, p.Header.Get("Content-Type")
		default:
			if _, err := read(p, recMaxBody, tooBig); err != nil {
				return up, err
			}
		}
		_ = p.Close()
	}
}

// clientContext: context của request, huỷ khi trình duyệt ngắt kết nối. Middleware tenant cố ý bỏ tín hiệu huỷ (ghi dở vẫn làm trọn như
// bản Node); gợi ý Live bị bỏ thì dừng gọi AI và không lưu. Gọi stop khi xong.
func clientContext(c *gin.Context) (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancel(c.Request.Context())
	gone := func() (ch <-chan bool) {
		defer func() { _ = recover() }() // ResponseWriter không hỗ trợ (test): không theo dõi
		return c.Writer.CloseNotify()
	}()
	if gone != nil {
		go func() {
			select {
			case <-gone:
				cancel()
			case <-ctx.Done():
			}
		}()
	}
	return ctx, cancel
}
