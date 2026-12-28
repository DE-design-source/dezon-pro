package marketing

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho việc Marketing. Mọi lệnh chạy trong công ty đang làm việc (mk_cong_viec thuộc TenantTables, các bảng con lọc
// công ty qua dòng cha), trừ RunningOf / EndRunningOf. Tên bảng / cột theo code (tiếng Việt), db-map.json dịch sang tiếng Anh.
type Repository interface {
	// Tasks: việc của công ty chưa bị xoá, deadline mới trước, tối đa limit.
	Tasks(ctx context.Context, limit int) ([]*omap.Map, error)
	// People: dòng người của các việc, theo thứ tự thêm.
	People(ctx context.Context, taskIDs []any) ([]*omap.Map, error)
	InsertTask(ctx context.Context, row *omap.Map) (*omap.Map, error)
	InsertPeople(ctx context.Context, rows []*omap.Map) error
	// RemovePeople: xoá dòng người theo id dòng.
	RemovePeople(ctx context.Context, ids []any) error
	// GetTask: 1 việc, nil = không có trong công ty hoặc đã xoá; lock = khoá dòng tới hết transaction.
	GetTask(ctx context.Context, id float64, lock bool) (*omap.Map, error)
	// DeletedTask: việc đã xoá, khoá dòng; nil = không có hoặc chưa xoá.
	DeletedTask(ctx context.Context, id float64) (*omap.Map, error)
	UpdateTask(ctx context.Context, id float64, patch *omap.Map) error

	// SourceRefs: {ma_nguon} của mọi việc đã nhập từ nơi khác, kể cả việc đã xoá.
	SourceRefs(ctx context.Context) ([]*omap.Map, error)

	// Sessions: các lượt bấm giờ của việc, cũ trước.
	Sessions(ctx context.Context, taskID float64) ([]*omap.Map, error)
	// SessionsOf: mọi lượt bấm giờ của các việc.
	SessionsOf(ctx context.Context, taskIDs []any) ([]*omap.Map, error)
	InsertSession(ctx context.Context, row *omap.Map) error
	// MyRunning: lượt đang chạy của tài khoản trong công ty đang làm việc, nil = không có.
	MyRunning(ctx context.Context, userID string) (*omap.Map, error)
	// RunningOf: khoá và trả lượt đang chạy của tài khoản ở MỌI công ty (tài khoản vừa chuyển công ty vẫn dừng được giờ cũ).
	RunningOf(ctx context.Context, userID string) (*omap.Map, error)
	EndRunningOf(ctx context.Context, userID, at string) error
	// LockRunningIn: khoá các lượt đang chạy của việc. EndRunningIn: đóng hết; userID khác "" = chỉ của tài khoản đó.
	LockRunningIn(ctx context.Context, taskID float64) error
	EndRunningIn(ctx context.Context, taskID float64, userID, at string) error

	// Submissions: các bản nộp của việc, v1 trước.
	Submissions(ctx context.Context, taskID float64) ([]*omap.Map, error)
	InsertSubmission(ctx context.Context, row *omap.Map) error
	// ReviewSubmission: ghi kết quả duyệt vào bản nộp theo id dòng.
	ReviewSubmission(ctx context.Context, id any, patch *omap.Map) error

	// Số liệu hiệu suất, bỏ việc đã xoá. from, to: thời điểm ISO, [from, to); riêng OverdueTasks là ngày YYYY-MM-DD, tính cả hai đầu.
	// CompletedTasks: việc có ngày hoàn thành trong khoảng, gồm buổi Đã quay xong. PostedTasks: việc đánh dấu Đã đăng trong khoảng.
	// PostedTasks, OverdueTasks, WaitingTasks bỏ buổi quay.
	CompletedTasks(ctx context.Context, from, to string) ([]*omap.Map, error)
	PostedTasks(ctx context.Context, from, to string) ([]*omap.Map, error)
	// OverdueTasks: việc có lịch đăng trong khoảng mà chưa đăng. WaitingTasks: việc đang Đã duyệt, chờ đăng.
	OverdueTasks(ctx context.Context, from, to string) ([]*omap.Map, error)
	WaitingTasks(ctx context.Context) ([]*omap.Map, error)
	// ClosedSessions: lượt bấm giờ đã dừng, bắt đầu trong khoảng, của mọi việc chưa xoá.
	ClosedSessions(ctx context.Context, from, to string) ([]*omap.Map, error)
	// ShootsDue: buổi quay (mọi trạng thái) có Ngày quay (han) trong khoảng ngày YYYY-MM-DD, tính cả hai đầu.
	ShootsDue(ctx context.Context, from, to string) ([]*omap.Map, error)
	// SubmissionsOf: {id, cong_viec_id, ban, ket_qua, sao, ngay_nop} các bản nộp của các việc; trong một việc v1 trước.
	SubmissionsOf(ctx context.Context, taskIDs []any) ([]*omap.Map, error)

	// Comments: các trao đổi mới nhất của việc, cũ trước, tối đa limit.
	Comments(ctx context.Context, taskID float64, limit int) ([]*omap.Map, error)
	InsertComment(ctx context.Context, row *omap.Map) error

	// Costs: các khoản phát sinh của việc, cũ trước.
	Costs(ctx context.Context, taskID float64) ([]*omap.Map, error)
	// AllCosts: khoản phát sinh của mọi việc. TasksByID: các việc chưa xoá trong ids.
	AllCosts(ctx context.Context) ([]*omap.Map, error)
	TasksByID(ctx context.Context, ids []any) ([]*omap.Map, error)
	InsertCost(ctx context.Context, row *omap.Map) error
	RemoveCost(ctx context.Context, id any) error

	// Events: các dòng lịch sử mới nhất của việc, mới trước, tối đa limit.
	Events(ctx context.Context, taskID float64, limit int) ([]*omap.Map, error)
	InsertEvents(ctx context.Context, rows []*omap.Map) error

	// Pages, Types: page / loại việc tự thêm của công ty, theo thứ tự thêm. Insert trùng tên hoặc khoá -> errTaken.
	Pages(ctx context.Context) ([]*omap.Map, error)
	Types(ctx context.Context) ([]*omap.Map, error)
	InsertPage(ctx context.Context, row *omap.Map) error
	InsertType(ctx context.Context, row *omap.Map) error

	// Staff: các dòng nhân sự đã xếp của công ty, theo thứ tự thêm. LockStaff: 1 dòng, khoá tới hết transaction, nil = không có.
	// InsertStaff: tài khoản đã có dòng -> errTaken. InsertStaff / UpdateStaff trả dòng sau khi ghi.
	Staff(ctx context.Context) ([]*omap.Map, error)
	LockStaff(ctx context.Context, id float64) (*omap.Map, error)
	InsertStaff(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateStaff(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)

	// Salaries: mọi dòng lương của công ty, thứ tự thêm (lọc công ty qua dòng nhân sự). SalariesOf: của một người.
	Salaries(ctx context.Context) ([]*omap.Map, error)
	SalariesOf(ctx context.Context, staffID float64) ([]*omap.Map, error)
	InsertSalary(ctx context.Context, row *omap.Map) error
	UpdateSalary(ctx context.Context, id any, patch *omap.Map) error

	// AdsKPIs: KPI Ads theo tháng của mọi người trong công ty, thứ tự thêm. AdsKPIsOf: của một người.
	AdsKPIs(ctx context.Context) ([]*omap.Map, error)
	AdsKPIsOf(ctx context.Context, staffID float64) ([]*omap.Map, error)
	InsertAdsKPI(ctx context.Context, row *omap.Map) error
	UpdateAdsKPI(ctx context.Context, id any, patch *omap.Map) error

	// Nối người thêm tay với tài khoản. UnlinkedPeople / UnlinkedSessions: dòng người, lượt bấm giờ của công ty không gắn tài khoản.
	UnlinkedPeople(ctx context.Context) ([]*omap.Map, error)
	UnlinkedSessions(ctx context.Context) ([]*omap.Map, error)
	UpdatePerson(ctx context.Context, id any, patch *omap.Map) error
	UpdateSession(ctx context.Context, id any, patch *omap.Map) error
	RemoveStaff(ctx context.Context, id float64) error

	// Targets: mọi lần sửa KPI, điểm của công ty, tháng cũ trước. LockTargets: các dòng của 1 ô, khoá tới hết transaction.
	// InsertTarget: ô đã có dòng của tháng đó -> errTaken.
	Targets(ctx context.Context) ([]*omap.Map, error)
	LockTargets(ctx context.Context, kind, subject, typ string) ([]*omap.Map, error)
	InsertTarget(ctx context.Context, row *omap.Map) error
	UpdateTarget(ctx context.Context, id any, patch *omap.Map) error

	// Writers: người viết content đã chọn của công ty. LockWriter: dòng của 1 team, khoá tới hết transaction, nil = chưa chọn.
	// InsertWriter: team đã có dòng -> errTaken.
	Writers(ctx context.Context) ([]*omap.Map, error)
	LockWriter(ctx context.Context, team string) (*omap.Map, error)
	InsertWriter(ctx context.Context, row *omap.Map) error
	UpdateWriter(ctx context.Context, id any, patch *omap.Map) error
	RemoveWriter(ctx context.Context, id any) error

	// Items: thiết bị, phần mềm của công ty kể cả đã xoá, theo thứ tự thêm. LockItem: 1 mục, khoá tới hết transaction, nil = không có.
	// ItemVersions: thông tin theo tháng của mọi mục, thứ tự thêm; ItemVersionsOf: của một mục.
	Items(ctx context.Context) ([]*omap.Map, error)
	LockItem(ctx context.Context, id float64) (*omap.Map, error)
	InsertItem(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateItem(ctx context.Context, id float64, patch *omap.Map) error
	ItemVersions(ctx context.Context) ([]*omap.Map, error)
	ItemVersionsOf(ctx context.Context, itemID float64) ([]*omap.Map, error)
	InsertItemVersion(ctx context.Context, row *omap.Map) error
	UpdateItemVersion(ctx context.Context, id any, patch *omap.Map) error

	// Hours: giờ chuẩn đã sửa của công ty. LockHour: dòng của 1 loại việc, khoá tới hết transaction, nil = chưa sửa.
	// InsertHour: loại đã có dòng -> errTaken.
	Hours(ctx context.Context) ([]*omap.Map, error)
	LockHour(ctx context.Context, typ string) (*omap.Map, error)
	InsertHour(ctx context.Context, row *omap.Map) error
	UpdateHour(ctx context.Context, id any, patch *omap.Map) error

	// Users: tài khoản {id, username, ho_ten, phong_ban, role, active} của công ty theo tên; activeOnly = chỉ tài khoản đang hoạt động.
	Users(ctx context.Context, activeOnly bool) ([]*omap.Map, error)
}
