// Package larkreport (N26): kênh thông báo Lark theo lịch do siêu quản trị đặt cho từng công ty. Mỗi kênh = Webhook URL bot
// Lark + nội dung chọn + lịch nhiều buổi / tuần (giờ Việt Nam); đến giờ máy chủ gom thay đổi từ lần gửi trước thành 1 thẻ.
// File này là khung dùng chung giữa các phần: types.go (kiểu + Service), webhook.go / service.go / handler.go (kênh, API,
// gửi), schedule.go / job.go (lịch, job mỗi phút), content.go / card.go / postgres_content.go (lấy dữ liệu, dựng thẻ).
package larkreport

import (
	"context"
	"net/http"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// Khoá nội dung (cột contents) theo thứ tự hiển thị trên thẻ.
const (
	KeyDuAnMoi      = "du_an_moi"      // Dự án mới
	KeyDuAnCapNhat  = "du_an_cap_nhat" // Cập nhật dữ liệu dự án
	KeySpMoi        = "sp_moi"         // Sản phẩm mới
	KeySpCapNhat    = "sp_cap_nhat"    // Cập nhật dữ liệu sản phẩm
	KeyNccMoi       = "ncc_moi"        // Nhà cung ứng mới
	KeyBaoGiaTuan   = "bao_gia_tuan"   // Báo giá khởi tạo trong tuần
	KeySpGhiDanh    = "sp_ghi_danh"    // Sản phẩm được ghi danh vào dự án
	maxSlots        = 14               // số buổi tối đa / tuần của 1 kênh
	maxItemsSection = 10               // số dòng / trang của bảng trên thẻ (Lark tự phân trang) và số dòng xem trước dạng chữ
	maxRowsSection  = 50               // số dòng tối đa / mục lấy ra và đưa vào bảng; nhiều hơn -> "…và N mục khác"
	maxRowsAll      = 2000             // số dòng tối đa / mục của danh sách đầy đủ (GET /lark-reports/items, nút "Xem tất cả")
)

// ContentKeys: mọi khoá hợp lệ, đúng thứ tự trên thẻ.
var ContentKeys = []string{KeyDuAnMoi, KeyDuAnCapNhat, KeySpMoi, KeySpCapNhat, KeyNccMoi, KeyBaoGiaTuan, KeySpGhiDanh}

// ContentLabel: nhãn tiếng Việt của từng khoá.
var ContentLabel = map[string]string{
	KeyDuAnMoi:     "Dự án mới",
	KeyDuAnCapNhat: "Cập nhật dữ liệu dự án",
	KeySpMoi:       "Sản phẩm mới",
	KeySpCapNhat:   "Cập nhật dữ liệu sản phẩm",
	KeyNccMoi:      "Nhà cung ứng mới",
	KeyBaoGiaTuan:  "Báo giá khởi tạo trong tuần",
	KeySpGhiDanh:   "Sản phẩm được ghi danh vào dự án",
}

// Slot: 1 buổi gửi trong tuần. Dow 1 = Thứ 2 ... 6 = Thứ 7, 7 = Chủ nhật; Time "HH:MM" 24 giờ, giờ Việt Nam.
type Slot struct {
	Dow  int    `json:"dow"`
	Time string `json:"time"`
}

// Channel: 1 dòng bảng lark_report_channels (code kenh_lark).
type Channel struct {
	ID         int64
	CompanyID  string
	Name       string
	WebhookURL string // KHÔNG bao giờ trả ra API / log: dùng maskWebhook
	Contents   []string
	Schedule   []Slot
	Active     bool
	LastSlot   string // khoá buổi đã gửi gần nhất, vd "2026-11-30 09:00" (giờ VN)
	LastSentAt *time.Time
	LastStatus string // "ok" | "error" | ""
	LastError  string
	CreatedBy  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Item: 1 dòng chi tiết trong 1 mục của thẻ.
type Item struct {
	Title string    // tên dự án / sản phẩm / nhà cung ứng / báo giá
	Sub   string    // thông tin phụ dạng chữ (xem trước): người tạo / sửa, thương hiệu, dự án của báo giá...
	Who   string    // cột Người tạo / Người sửa trên thẻ (họ tên); "" = không rõ. Mục sp_ghi_danh: số lượng + đơn vị
	Extra string    // cột thứ 2 trên thẻ: khách hàng / nhà cung ứng / số sản phẩm / dự án + phiên bản báo giá
	At    time.Time // thời điểm tạo / sửa (zero = không có)
	Link  string    // tham số mở đúng đối tượng trên /qs (vd "da=DA-1&tab=dsduan" = trang chi tiết dự án, "sp=SP01&spid=12"); "" = không có link
	// Changes: nhãn ngắn các phần đã đổi trong khoảng (mục du_an_cap_nhat, sp_cap_nhat; tối đa contentMaxChanges nhãn,
	// dư thì nhãn cuối "+k mục khác"); chỉ là tên phần / tên trường, không bao giờ mang giá trị. nil = không có.
	Changes []string
	// ProjLink: mục sp_ghi_danh - tham số mở dự án = trang chi tiết dự án ở Danh sách dự án ("da=<mã>&tab=dsduan"); "" = không có.
	ProjLink string
	cat      string // mã hạng mục của dòng bóc tách (mục sp_ghi_danh) để lọc theo phân quyền hạng mục
	// upd: mục du_an_cap_nhat - các phần đã đổi chưa cắt theo quyền (dòng bóc tách theo hạng mục) để "Xem tất cả" tính lại
	// Changes / At / Link sau khi bỏ hạng mục bị ẩn với người xem. Không ra JSON / thẻ.
	upd *contentProjUpd
	// quyền theo người tạo (GET /lark-reports/items): khoá chủ (contracts.OwnerKey: người tạo + thương hiệu) của sản phẩm
	// nguồn và mã SP của dòng (Title == ma: tên trống nên hiện mã). Thẻ gửi theo lịch không dùng; không ra JSON.
	owners []string
	ma     string
}

// Section: 1 mục nội dung của thẻ.
type Section struct {
	Key   string // 1 khoá trong ContentKeys
	Label string
	Count int       // tổng số (có thể > len(Items))
	Items []Item    // tối đa maxRowsSection
	From  time.Time // khoảng thật của mục (bao_gia_tuan theo lịch = 7 ngày kết thúc ở To)
	To    time.Time
}

// Report: nội dung 1 lần gửi của 1 kênh.
type Report struct {
	CompanyName string
	ChannelName string
	From, To    time.Time
	Sections    []Section // theo thứ tự ContentKeys, chỉ các khoá kênh đã chọn
	part        string    // "" hoặc " (1/2)" khi báo cáo tách thành nhiều thẻ (Report.Cards)
	appURL      string    // địa chỉ giao diện cho link (Service.appURL); rỗng = cardDefaultURL
}

// Repository: lưu kênh (phần "core": repository.go không có - interface ở đây; postgres.go cài).
type Repository interface {
	ListChannels(ctx context.Context, companyID string) ([]*Channel, error)
	GetChannel(ctx context.Context, id int64) (*Channel, error) // không có -> nil, nil
	InsertChannel(ctx context.Context, ch *Channel) (*Channel, error)
	UpdateChannel(ctx context.Context, id int64, patch *omap.Map) (*Channel, error) // patch: khoá cột tên trong code
	DeleteChannel(ctx context.Context, id int64) error
	ListActiveChannels(ctx context.Context) ([]*Channel, error) // mọi công ty (job)
	// ClaimSlot: đặt last_slot = key nếu đang khác (UPDATE ... WHERE id = ? AND last_slot <> ? RETURNING) -> true khi giành được
	ClaimSlot(ctx context.Context, id int64, key string) (bool, error)
	// SaveSendResult: ghi kết quả 1 lần gửi (last_sent_at chỉ đổi khi ok)
	SaveSendResult(ctx context.Context, id int64, ok bool, at time.Time, errMsg string) error
	CompanyName(ctx context.Context, companyID string) (string, error)
}

// ContentRepo: đọc dữ liệu của 1 công ty trong khoảng thời gian (phần "content": postgres_content.go cài).
// Mọi hàm CHỈ đọc dữ liệu của companyID (tự lọc theo công ty, không lộ công ty khác).
type ContentRepo interface {
	NewProjects(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
	UpdatedProjects(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
	NewProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
	UpdatedProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
	NewSuppliers(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
	WeekQuotations(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
	ProjectProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error)
}

// Deps: phụ thuộc của module.
type Deps struct {
	DB      *database.DB
	Repo    Repository  // nil = NewRepository(DB)
	Content ContentRepo // nil = NewContentRepo(DB, Share)
	Client  *http.Client
	AppURL  string                  // địa chỉ giao diện cho link trên thẻ (config APP_URL); rỗng = https://pro.dezon.vn
	Access  contracts.AccessChecker // kiểm quyền xem tab của GET /lark-reports/items; nil = không kiểm (test)
	// Share: mức sản phẩm của kho chung Dezon với công ty đang xem / công ty của kênh (access, contracts.DezonShareReader); nil = như cũ (có giá).
	Share contracts.DezonShareReader
}

// Service: nghiệp vụ kênh Lark.
type Service struct {
	appURL      string // địa chỉ giao diện cho link trên thẻ (không có "/" cuối)
	access      contracts.AccessChecker
	repo        Repository
	content     ContentRepo
	client      *http.Client           // gửi webhook (test thay bằng httptest)
	validateURL func(raw string) error // test thay để trỏ tới httptest; mặc định validateWebhook
	now         func() time.Time       // giờ hiện tại (test thay)
	share       contracts.DezonShareReader
}
