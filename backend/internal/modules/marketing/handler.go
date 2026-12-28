package marketing

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

const tag = "Marketing"

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn). Quyền marketing/tasks kiểm trong service.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktListTasks", Method: "GET", Path: "/marketing/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Mọi việc Marketing của công ty, deadline mới trước -> {tasks: [...], pages, types, canCreate, running}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktCreateTask", Method: "POST", Path: "/marketing/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Head giao việc mới cho thành viên phòng Marketing -> object việc",
		Fields: []rpc.GoField{
			{Name: "title", In: "body", Required: true, Desc: "Tên việc (tối đa 300 ký tự)"},
			{Name: "page", In: "body", Required: true, Desc: "Khoá page (pages của GET /marketing/tasks)"},
			{Name: "type", In: "body", Required: true, Desc: "Khoá loại việc (types của GET /marketing/tasks): post / video / long / quay hoặc loại công ty tự thêm"},
			{Name: "shootTime", In: "body", Desc: "Buổi quay: giờ quay HH:MM, trống = 09:00"},
			{Name: "shootPlace", In: "body", Desc: "Buổi quay: địa điểm (tối đa 300 ký tự)"},
			{Name: "shootEquipment", In: "body", Type: "array", Desc: "Buổi quay: mã thiết bị mang theo (shoot.options của chi tiết việc)"},
			{Name: "assignees", In: "body", Type: "array", Required: true, Desc: "1 đến 20 mã người (members và ctvs của GET /marketing/members)"},
			{Name: "deadline", In: "body", Required: true, Desc: "Hạn gửi duyệt YYYY-MM-DD"},
			{Name: "contentBy", In: "body", Desc: "Mã tài khoản viết content; không gửi = theo content của team, trống / null = không cần"},
			{Name: "publishDate", In: "body", Desc: "Ngày đăng dự kiến YYYY-MM-DD"},
			{Name: "publishTime", In: "body", Desc: "Giờ đăng HH:MM (phải có ngày đăng)"},
			{Name: "description", In: "body", Desc: "Mô tả / brief (tối đa 5000 ký tự)"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktGetTask", Method: "GET", Path: "/marketing/tasks/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Chi tiết 1 việc -> object việc + {sessions, submissions, canWork, post, comments, history, canSubmit}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktEditTask", Method: "PATCH", Path: "/marketing/tasks/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Head sửa thông tin việc; chỉ đổi khoá được gửi -> chi tiết việc",
		Fields: []rpc.GoField{
			{Name: "updatedAt", In: "body", Required: true, Desc: "updatedAt của bản đang thấy; việc đã đổi sau đó -> 409"},
			{Name: "title", In: "body", Desc: "Các khoá title, page, type, assignees, deadline, contentBy, publishDate, publishTime, description, shootTime, shootPlace, shootEquipment như khi tạo"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktDeleteTask", Method: "DELETE", Path: "/marketing/tasks/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Head xoá việc, mọi đồng hồ của việc dừng; hoàn tác được trong 30 giây -> {id}",
		Fields:  []rpc.GoField{{Name: "updatedAt", In: "query", Required: true, Desc: "updatedAt của bản đang thấy; việc đã đổi sau đó -> 409"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktRestoreTask", Method: "POST", Path: "/marketing/tasks/:id/restore", Perm: rpc.Login, Tag: tag,
		Summary: "Head hoàn tác việc vừa xoá (quá 30 giây -> 409) -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktStartTask", Method: "POST", Path: "/marketing/tasks/:id/start", Perm: rpc.Login, Tag: tag,
		Summary: "Người của việc bắt đầu / tiếp tục bấm giờ (việc khác đang chạy tự tạm dừng) -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktPauseTask", Method: "POST", Path: "/marketing/tasks/:id/pause", Perm: rpc.Login, Tag: tag,
		Summary: "Người của việc tạm dừng giờ của mình -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSubmitTask", Method: "POST", Path: "/marketing/tasks/:id/submit", Perm: rpc.Login, Tag: tag,
		Summary: "Người của việc nộp sản phẩm để duyệt, dừng mọi đồng hồ của việc; người làm không có tài khoản thì Head nộp thay -> chi tiết việc",
		Fields: []rpc.GoField{
			{Name: "lastVersion", In: "body", Type: "number", Required: true, Desc: "Số bản đã nộp mà người gửi đang thấy (0 = chưa có); lệch -> 409"},
			{Name: "items", In: "body", Type: "array", Desc: "Tối đa 20 mục {kind: file / link, name, url, size}; file: url /files/... của POST /upload/file"},
			{Name: "caption", In: "body", Desc: "Nội dung bài (tối đa 10000 ký tự). Phải có ít nhất 1 file, link hoặc caption"},
			{Name: "note", In: "body", Desc: "Ghi chú cho Head (tối đa 1000 ký tự)"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktContentDone", Method: "POST", Path: "/marketing/tasks/:id/content-done", Perm: rpc.Login, Tag: tag,
		Summary: "Người viết content (không phải người làm) xong phần của mình: dừng giờ, báo người làm -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktShootDone", Method: "POST", Path: "/marketing/tasks/:id/shoot-done", Perm: rpc.Login, Tag: tag,
		Summary: "Buổi quay: người của việc hoặc Head bấm Đã quay xong, đồng hồ dừng, Head nhận thông báo -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktShootCancel", Method: "POST", Path: "/marketing/tasks/:id/shoot-cancel", Perm: rpc.Login, Tag: tag,
		Summary: "Buổi quay: người đi quay, người giao hoặc Head hủy buổi chưa quay xong, người của việc nhận thông báo -> chi tiết việc",
		Fields:  []rpc.GoField{{Name: "reason", In: "body", Required: true, Desc: "Lý do hủy (tối đa 1000 ký tự)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktShootRestore", Method: "POST", Path: "/marketing/tasks/:id/shoot-restore", Perm: rpc.Login, Tag: tag,
		Summary: "Buổi quay: người giao hoặc Head khôi phục buổi đã hủy (có giờ làm thì về Đang làm, chưa có thì về Cần làm) -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktShootEquipment", Method: "POST", Path: "/marketing/tasks/:id/shoot-equipment", Perm: rpc.Login, Tag: tag,
		Summary: "Buổi quay: người của việc hoặc Head chọn thiết bị mang theo -> chi tiết việc",
		Fields:  []rpc.GoField{{Name: "equipment", In: "body", Type: "array", Required: true, Desc: "Mã thiết bị quay (shoot.options của chi tiết việc), tối đa 50"}}})
	last := rpc.GoField{Name: "lastVersion", In: "body", Type: "number", Required: true, Desc: "Số bản đã nộp mà Head đang thấy (từ 1); lệch -> 409"}
	seen := rpc.GoField{Name: "updatedAt", In: "body", Desc: "updatedAt của bản đang thấy; có gửi mà việc đã đổi sau đó -> 409"}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktApproveTask", Method: "POST", Path: "/marketing/tasks/:id/approve", Perm: rpc.Login, Tag: tag,
		Summary: "Head duyệt bản nộp mới nhất của việc Chờ duyệt -> chi tiết việc",
		Fields: []rpc.GoField{last, seen,
			{Name: "stars", In: "body", Type: "number", Required: true, Desc: "Số sao 1 đến 5"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktReturnTask", Method: "POST", Path: "/marketing/tasks/:id/return", Perm: rpc.Login, Tag: tag,
		Summary: "Head trả lại bản nộp mới nhất của việc Chờ duyệt để sửa -> chi tiết việc",
		Fields: []rpc.GoField{last, seen,
			{Name: "reason", In: "body", Required: true, Desc: "Lý do trả lại (tối đa 1000 ký tự)"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktPostTask", Method: "POST", Path: "/marketing/tasks/:id/post", Perm: rpc.Login, Tag: tag,
		Summary: "Head hoặc người của việc đánh dấu việc Đã duyệt là Đã đăng -> chi tiết việc",
		Fields: []rpc.GoField{
			{Name: "url", In: "body", Required: true, Desc: "Link bài đã đăng, http(s), tối đa 2000 ký tự"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetTaskStatus", Method: "POST", Path: "/marketing/tasks/:id/status", Perm: rpc.Login, Tag: tag,
		Summary: "Head chuyển việc sang trạng thái bất kỳ, tới hay lùi -> chi tiết việc",
		Fields: []rpc.GoField{
			{Name: "status", In: "body", Required: true, Desc: "todo / doing / review / fix / approved / posted"},
			{Name: "updatedAt", In: "body", Required: true, Desc: "updatedAt của bản đang thấy; việc đã đổi sau đó -> 409"},
			{Name: "stars", In: "body", Type: "number", Desc: "Sang approved: số sao 1 đến 5, bắt buộc khi việc đã có bản nộp; chưa có bản nộp thì không gửi"},
			{Name: "reason", In: "body", Desc: "Sang fix: lý do, bắt buộc (tối đa 1000 ký tự)"},
			{Name: "url", In: "body", Desc: "Sang posted: link bài đã đăng, bắt buộc"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktCommentTask", Method: "POST", Path: "/marketing/tasks/:id/comments", Perm: rpc.Login, Tag: tag,
		Summary: "Gửi trao đổi trong việc, ai xem được tab; người được gọi @tên nhận thông báo -> chi tiết việc",
		Fields:  []rpc.GoField{{Name: "text", In: "body", Required: true, Desc: "Nội dung, tối đa 2000 ký tự"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktAddTaskCost", Method: "POST", Path: "/marketing/tasks/:id/costs", Perm: rpc.Login, Tag: tag,
		Summary: "Người của việc, người giao việc hoặc Head ghi một khoản chi phí phát sinh -> chi tiết việc",
		Fields: []rpc.GoField{
			{Name: "label", In: "body", Required: true, Desc: "Booking diễn viên / Booking quay chụp / CTV dựng video / Thuê địa điểm / Khác"},
			{Name: "amount", In: "body", Type: "number", Required: true, Desc: "Số tiền, số nguyên 1 đến 10 tỷ"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktRemoveTaskCost", Method: "DELETE", Path: "/marketing/tasks/:id/costs/:costId", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá một khoản phát sinh: người đã ghi, người giao việc hoặc Head; khoản không còn -> 409 -> chi tiết việc"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktAddPage", Method: "POST", Path: "/marketing/pages", Perm: rpc.Login, Tag: tag,
		Summary: "Head thêm page cho công ty; trùng tên -> 409 -> {id, name, team, code}",
		Fields: []rpc.GoField{
			{Name: "name", In: "body", Required: true, Desc: "Tên page (tối đa 60 ký tự)"},
			{Name: "team", In: "body", Required: true, Desc: "BRANDS / THAU"},
			{Name: "code", In: "body", Desc: "Mã ngắn (tối đa 10 ký tự); trống = lấy chữ đầu của tên"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktAddType", Method: "POST", Path: "/marketing/types", Perm: rpc.Login, Tag: tag,
		Summary: "Head thêm loại việc cho công ty; trùng tên -> 409 -> {id, name, points}",
		Fields: []rpc.GoField{
			{Name: "name", In: "body", Required: true, Desc: "Tên loại (tối đa 60 ký tự)"},
			{Name: "points", In: "body", Type: "number", Required: true, Desc: "Điểm quy đổi, số nguyên 0 đến 1000"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktMembers", Method: "GET", Path: "/marketing/members", Perm: rpc.Login, Tag: tag,
		Summary: "Người giao việc được, ai xem được tab: tài khoản phòng Marketing đang hoạt động, cộng tác viên không có tài khoản -> {members: [{id, username, name}], ctvs: [{id, name}]}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktPerformance", Method: "GET", Path: "/marketing/performance", Perm: rpc.Login, Tag: tag,
		Summary: "Hiệu suất phòng Marketing trong kỳ: tổng quan, KPI theo page, số lead theo nguồn, nhân sự (Head: cả phòng; vị trí ads: trống; người khác: chỉ mình) -> {overview, staff, pages, shoots, leads, ...}",
		Fields: []rpc.GoField{
			{Name: "from", In: "query", Required: true, Desc: "Từ ngày YYYY-MM-DD (giờ VN)"},
			{Name: "to", In: "query", Required: true, Desc: "Đến hết ngày YYYY-MM-DD; kỳ tối đa 366 ngày"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktTargets", Method: "GET", Path: "/marketing/targets", Perm: rpc.Login, Tag: tag,
		Summary: "KPI tháng và điểm quy đổi đang áp dụng tháng này -> {month, points, pages, shoots, canEdit}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetTarget", Method: "PATCH", Path: "/marketing/targets", Perm: rpc.Login, Tag: tag,
		Summary: "Head sửa một ô KPI hoặc điểm, áp dụng từ tháng này, tháng trước không đổi -> như GET",
		Fields: []rpc.GoField{
			{Name: "kind", In: "body", Required: true, Desc: "page_kpi / team_shoot / points"},
			{Name: "subject", In: "body", Desc: "Khoá page (page_kpi) hoặc BRANDS / THAU (team_shoot)"},
			{Name: "type", In: "body", Desc: "post / video / long (page_kpi, points)"},
			{Name: "value", In: "body", Type: "number", Required: true, Desc: "KPI: số nguyên 0 đến 1000, 0 = không KPI; điểm: 0 đến 1000, lẻ tới 0,5"},
			{Name: "was", In: "body", Type: "number", Required: true, Desc: "Số đang thấy; máy chủ đã khác -> 409"},
			{Name: "month", In: "body", Desc: "Tháng đang thấy YYYY-MM (month của GET); đã sang tháng khác -> 409"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktTeamWriters", Method: "GET", Path: "/marketing/team-writers", Perm: rpc.Login, Tag: tag,
		Summary: "Người viết content của mỗi team, ai xem được tab Nhân sự & thiết lập -> {teams, members, canEdit}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetTeamWriter", Method: "PATCH", Path: "/marketing/team-writers", Perm: rpc.Login, Tag: tag,
		Summary: "Head chọn người viết content của một team, việc tạo sau đó tự gắn -> như GET",
		Fields: []rpc.GoField{
			{Name: "team", In: "body", Required: true, Desc: "BRANDS / THAU"},
			{Name: "userId", In: "body", Required: true, Desc: "Mã tài khoản (members của GET); rỗng = bỏ chọn"},
			{Name: "was", In: "body", Required: true, Desc: "Mã đang thấy (rỗng = chưa chọn); máy chủ đã khác -> 409"},
		}})
	staff := func(first ...rpc.GoField) []rpc.GoField {
		return append(first,
			rpc.GoField{Name: "position", In: "body", Desc: "Khoá vị trí (positions của GET /marketing/staff)"},
			rpc.GoField{Name: "team", In: "body", Desc: "BRANDS / THAU / ALL; vị trí ads luôn là ADS"},
			rpc.GoField{Name: "status", In: "body", Desc: "work / trial / left"},
			rpc.GoField{Name: "trialEnd", In: "body", Desc: "Thử việc đến YYYY-MM-DD, chỉ khi trial"},
			rpc.GoField{Name: "leftDate", In: "body", Desc: "Nghỉ từ YYYY-MM-DD, bắt buộc khi left"})
	}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktListStaff", Method: "GET", Path: "/marketing/staff", Perm: rpc.Login, Tag: tag,
		Summary: "Nhân sự phòng Marketing: tài khoản đang hoạt động và người thêm tay -> {staff: [...], positions, canEdit}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktAddStaff", Method: "POST", Path: "/marketing/staff", Perm: rpc.Login, Tag: tag,
		Summary: "Thêm người không có tài khoản; position, team bắt buộc -> nhân sự",
		Fields:  staff(rpc.GoField{Name: "name", In: "body", Required: true, Desc: "Họ tên (tối đa 100 ký tự)"})})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktEditStaff", Method: "PATCH", Path: "/marketing/staff/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Đổi vị trí, team, trạng thái của người đã có dòng; chỉ đổi khoá được gửi -> nhân sự",
		Fields:  staff(rpc.GoField{Name: "updatedAt", In: "body", Required: true, Desc: "updatedAt của bản đang thấy; đã đổi sau đó -> 409"})})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktLinkStaff", Method: "POST", Path: "/marketing/staff/:id/link", Perm: rpc.Login, Tag: tag,
		Summary: "Head nối người thêm tay với tài khoản: việc, giờ làm chuyển sang tài khoản, không hoàn tác được -> {tasks}",
		Fields: []rpc.GoField{
			{Name: "userId", In: "body", Required: true, Desc: "Mã tài khoản phòng Marketing đang hoạt động"},
			{Name: "updatedAt", In: "body", Required: true, Desc: "updatedAt của dòng đang thấy; đã đổi sau đó -> 409"},
		}})
	month := func(in string) rpc.GoField {
		return rpc.GoField{Name: "month", In: in, Required: true, Desc: "Tháng YYYY-MM"}
	}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSalaries", Method: "GET", Path: "/marketing/salaries", Perm: rpc.Login, Tag: tag,
		Summary: "Lương, giá job của tháng; chỉ Head (tài khoản quản trị) và super -> {month, items, former, total}",
		Fields:  []rpc.GoField{month("query")}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetSalary", Method: "PUT", Path: "/marketing/salaries", Perm: rpc.Login, Tag: tag,
		Summary: "Nhập lương / giá job, áp dụng từ tháng đó tới lần đổi kế tiếp -> như GET /marketing/salaries",
		Fields: []rpc.GoField{month("body"),
			{Name: "staffId", In: "body", Type: "number", Desc: "Mã dòng nhân sự; không có thì gửi userId"},
			{Name: "userId", In: "body", Desc: "Tài khoản chưa có dòng nhân sự: máy chủ tạo dòng rồi ghi lương"},
			{Name: "amount", In: "body", Type: "number", Required: true, Desc: "Số tiền, số nguyên 0 đến 10 tỷ"},
			{Name: "kind", In: "body", Required: true, Desc: "month (lương tháng) / job (giá mỗi job) đang thấy; đã đổi -> 409"},
			{Name: "was", In: "body", Type: "number", Required: true, Desc: "Số đang thấy, null = chưa nhập; máy chủ đã khác -> 409"},
		}})
	item := []rpc.GoField{
		{Name: "name", In: "body", Desc: "Tên (tối đa 100 ký tự)"},
		{Name: "price", In: "body", Type: "number", Desc: "Đơn giá thiết bị / chi phí mỗi chu kỳ của phần mềm, số nguyên 1 đến 10 tỷ"},
		{Name: "qty", In: "body", Type: "number", Desc: "Thiết bị: số lượng 1 đến 10000"},
		{Name: "years", In: "body", Type: "number", Desc: "Thiết bị: số năm khấu hao 0,5 đến 50, lẻ tới 0,5"},
		{Name: "shoot", In: "body", Type: "boolean", Desc: "Thiết bị: dùng khi quay"},
		{Name: "cycle", In: "body", Desc: "Phần mềm: month / year"},
	}
	seenItem := func(in string) rpc.GoField {
		return rpc.GoField{Name: "updatedAt", In: in, Required: true, Desc: "updatedAt của bản đang thấy; đã đổi sau đó -> 409"}
	}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktItems", Method: "GET", Path: "/marketing/items", Perm: rpc.Login, Tag: tag,
		Summary: "Thiết bị, phần mềm đang dùng ở tháng đó và giờ chuẩn, ai xem được tab Nhân sự & thiết lập -> {month, equipment, software, hours, canEdit}",
		Fields:  []rpc.GoField{month("query")}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktAddItem", Method: "POST", Path: "/marketing/items", Perm: rpc.Login, Tag: tag,
		Summary: "Thêm thiết bị / phần mềm từ tháng đó -> như GET /marketing/items",
		Fields:  append([]rpc.GoField{month("body"), {Name: "kind", In: "body", Required: true, Desc: "equipment / software"}}, item...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktEditItem", Method: "PATCH", Path: "/marketing/items/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa từ tháng đó tới lần đổi kế tiếp, tháng trước không đổi; chỉ đổi khoá được gửi -> như GET /marketing/items",
		Fields:  append([]rpc.GoField{month("body"), seenItem("body")}, item...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktRemoveItem", Method: "DELETE", Path: "/marketing/items/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ từ tháng đó trở đi, tháng trước vẫn còn -> như GET /marketing/items",
		Fields:  []rpc.GoField{month("query"), seenItem("query")}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetStandardHour", Method: "PATCH", Path: "/marketing/standard-hours", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa giờ chuẩn của một loại việc, dùng chung mọi tháng -> {type, value}",
		Fields: []rpc.GoField{
			{Name: "type", In: "body", Required: true, Desc: "post / video / long / quay"},
			{Name: "value", In: "body", Type: "number", Required: true, Desc: "0 đến 1000, lẻ tới 0,5"},
			{Name: "was", In: "body", Type: "number", Required: true, Desc: "Số đang thấy; máy chủ đã khác -> 409"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktCosts", Method: "GET", Path: "/marketing/costs", Perm: rpc.Login, Tag: tag,
		Summary: "Chi phí Marketing trong kỳ chia theo page và nguồn riêng; chỉ Head (tài khoản quản trị) và super -> {from, to, rows, unallocated, noPay}",
		Fields: []rpc.GoField{
			{Name: "from", In: "query", Required: true, Desc: "Ngày đầu kỳ YYYY-MM-DD"},
			{Name: "to", In: "query", Required: true, Desc: "Ngày cuối kỳ YYYY-MM-DD, kỳ tối đa 366 ngày"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktAdsKpi", Method: "GET", Path: "/marketing/ads-kpi", Perm: rpc.Login, Tag: tag,
		Summary: "KPI, page phụ trách, số lead và thưởng của nhân sự chạy ads trong tháng; chỉ Head (tài khoản quản trị) và super -> {month, staff, pages}",
		Fields:  []rpc.GoField{month("query")}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetAdsKpi", Method: "PUT", Path: "/marketing/ads-kpi", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa một tham số KPI Ads, áp dụng từ tháng đó tới lần đổi kế tiếp -> như GET /marketing/ads-kpi",
		Fields: []rpc.GoField{month("body"),
			{Name: "staffId", In: "body", Type: "number", Required: true, Desc: "Mã dòng nhân sự ở vị trí Chạy ads"},
			{Name: "key", In: "body", Required: true, Desc: "min / moc / start (số lead), atMoc / h1 / h2 (đồng), pages (mảng khoá page)"},
			{Name: "value", In: "body", Required: true, Desc: "Lead: số nguyên 0 đến 100000; tiền: số nguyên 0 đến 10 tỷ; pages: mảng khoá page của công ty"},
			{Name: "was", In: "body", Required: true, Desc: "Giá trị đang thấy; máy chủ đã khác -> 409"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktSetAccountStaff", Method: "PUT", Path: "/marketing/staff/accounts/:userId", Perm: rpc.Login, Tag: tag,
		Summary: "Xếp lần đầu cho tài khoản chưa có dòng (id null); đã có -> 409 -> nhân sự", Fields: staff()})
}

// RegisterRoutes: REST /api/v1/marketing, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/marketing", middleware.RequireLogin())
	g.GET("/tasks", func(c *gin.Context) {
		r, err := s.ListTasks(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/tasks", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateTask(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/tasks/:id", func(c *gin.Context) {
		r, err := s.GetTask(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.PATCH("/tasks/:id", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.EditTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.DELETE("/tasks/:id", func(c *gin.Context) {
		r, err := s.DeleteTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), c.Query("updatedAt"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/restore", func(c *gin.Context) {
		r, err := s.RestoreTask(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/start", func(c *gin.Context) {
		r, err := s.StartTask(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/pause", func(c *gin.Context) {
		r, err := s.PauseTask(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/content-done", func(c *gin.Context) {
		r, err := s.ContentDone(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/shoot-done", func(c *gin.Context) {
		r, err := s.ShootDone(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/shoot-restore", func(c *gin.Context) {
		r, err := s.RestoreShoot(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/shoot-cancel", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CancelShoot(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/shoot-equipment", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetShootEquipment(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/submit", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SubmitTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/approve", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.ApproveTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/return", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.ReturnTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/post", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.PostTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/status", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetTaskStatus(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/comments", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CommentTask(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/tasks/:id/costs", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.AddCost(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.DELETE("/tasks/:id/costs/:costId", func(c *gin.Context) {
		r, err := s.RemoveCost(c.Request.Context(), actor.FromGin(c), c.Param("id"), c.Param("costId"))
		response.Result(c, r, err)
	})
	g.POST("/pages", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.AddPage(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.POST("/types", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.AddType(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/targets", func(c *gin.Context) {
		r, err := s.Targets(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.PATCH("/targets", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetTarget(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/team-writers", func(c *gin.Context) {
		r, err := s.TeamWriters(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.PATCH("/team-writers", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetTeamWriter(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/members", func(c *gin.Context) {
		r, err := s.Members(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/performance", func(c *gin.Context) {
		r, err := s.Performance(c.Request.Context(), actor.FromGin(c), c.Query("from"), c.Query("to"))
		response.Result(c, r, err)
	})
	g.GET("/staff", func(c *gin.Context) {
		r, err := s.ListStaff(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/staff", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.AddStaff(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.PATCH("/staff/:id", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.EditStaff(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.POST("/staff/:id/link", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.LinkStaff(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.GET("/salaries", func(c *gin.Context) {
		r, err := s.Salaries(c.Request.Context(), actor.FromGin(c), c.Query("month"))
		response.Result(c, r, err)
	})
	g.PUT("/salaries", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetSalary(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/items", func(c *gin.Context) {
		r, err := s.Items(c.Request.Context(), actor.FromGin(c), c.Query("month"))
		response.Result(c, r, err)
	})
	g.POST("/items", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.AddItem(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.PATCH("/items/:id", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.EditItem(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
		response.Result(c, r, err)
	})
	g.DELETE("/items/:id", func(c *gin.Context) {
		r, err := s.RemoveItem(c.Request.Context(), actor.FromGin(c), c.Param("id"), c.Query("month"), c.Query("updatedAt"))
		response.Result(c, r, err)
	})
	g.PATCH("/standard-hours", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetStandardHour(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/costs", func(c *gin.Context) {
		r, err := s.CostReport(c.Request.Context(), actor.FromGin(c), c.Query("from"), c.Query("to"))
		response.Result(c, r, err)
	})
	g.GET("/ads-kpi", func(c *gin.Context) {
		r, err := s.AdsKPI(c.Request.Context(), actor.FromGin(c), c.Query("month"))
		response.Result(c, r, err)
	})
	g.PUT("/ads-kpi", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetAdsKPI(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.PUT("/staff/accounts/:userId", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetAccountStaff(c.Request.Context(), actor.FromGin(c), c.Param("userId"), b)
		response.Result(c, r, err)
	})
}
