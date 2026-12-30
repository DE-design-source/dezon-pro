// Package contracts: interface gọi chéo giữa các module (PORTING_MAP mục C, D).
//
// Luật: module CHỦ cài interface bằng phương thức của *Service với chữ ký ĐÚNG như dưới đây; module DÙNG nhận
// interface qua Deps của nó; internal/server/routes.go nối lại. Gói này chỉ import omap, actor và thư viện chuẩn.
// Giá trị trao đổi theo JS value model: object là *omap.Map, mảng là []any (phần tử *omap.Map / string / float64...).
// Chú thích dòng: S = server/store_supa.js, A = server/auth.js, I = server/index.js, X = server/export.js.
//
// sessionActor (A:43-56) đã có interface riêng: middleware.SessionResolver (module auth cài) - không lặp lại ở đây.
package contracts

import (
	"context"
	"io"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Auditor - chủ: users. Gộp audit (A:59-69) và logAudit_ (S:587-594): cùng một dạng dòng audit_log.
//
// Ghi 1 dòng {user_id, username, action, detail[, cong_ty_id]} bằng insert CÓ phạm vi công ty của ctx:
//   - user_id = a.UID nếu truthy, ngược lại null; username = a.U, a == nil -> "".
//     a có thể là actor "khuyết": login thất bại truyền &actor.Actor{U: username}, job truyền &actor.Actor{R: "super"}.
//   - congTyID truthy -> thêm khoá cong_ty_id (login chạy ngoài ngữ cảnh công ty, A:237, 254); nơi khác truyền nil.
//     logAudit_ của store không có tham số này -> truyền nil.
//   - NUỐT mọi lỗi, không log, không panic, không trả gì: nhật ký không được làm hỏng nghiệp vụ.
//   - Chạy ĐỒNG BỘ (Node await): trả về sau khi insert xong, nên thứ tự so với thao tác DB kế tiếp được giữ.
//
// Nơi gọi tự ghép chuỗi action / detail (String(x || "") của Node đã nằm ở nơi gọi vì mọi nơi đều truyền chuỗi).
type Auditor interface {
	Audit(ctx context.Context, a *actor.Actor, action, detail string, congTyID any)
}

// UserReader - chủ: users. getUserById (A:212-215).
//
// Đọc bảng users theo id, noScope, limit 1. Trả DÒNG THÔ của database (khoá tên cột: id, username, ho_ten,
// password_hash, role, perms, active, cong_ty_id, email, phong_ban, ui_prefs, created_at, last_login...).
// Không có dòng -> (nil, nil). Lỗi database trả nguyên (nơi gọi không nuốt).
type UserReader interface {
	GetByID(ctx context.Context, id any) (*omap.Map, error)
}

// UserFormatter - chủ: users. userOut (A:73-77) và permsArr_ (A:72). Hàm thuần, không đọc database.
//
// UserOut đổi dòng thô users thành object cho client, khoá theo thứ tự:
// id, username, hoTen, role, perms, active, createdAt, lastLogin, congTyId, email, phongBan.
// Mỗi lần gọi trả một map MỚI (auth gắn thêm uiPrefs / congTy vào đó, A:255, 261-262). row không được nil.
//
// PermsArr = String(v || "").split(",") -> trim -> bỏ phần tử rỗng; trả []any gồm string, không bao giờ nil
// (ra JSON là [] chứ không phải null).
type UserFormatter interface {
	UserOut(row *omap.Map) *omap.Map
	PermsArr(v any) []any
}

// UserCreator - chủ: users. adminCreateUser (A:319-362).
//
// data theo khoá của client (username, password, role, perms, hoTen, email, phongBan, congTyId); nil coi như {}.
// Công ty của tài khoản mới: super có data.congTyId -> lấy nó; ngược lại tenant.TenantID(ctx) || a.CT (A:329-330),
// nên ctx phải mang ngữ cảnh công ty của request. Trả userOut của dòng vừa tạo; đã tự ghi audit "create_user".
// Lỗi kiểm tra (tên đăng nhập, mật khẩu, trùng tên, vượt giới hạn gói...) trả nguyên văn của Node.
// a không được nil.
type UserCreator interface {
	AdminCreateUser(ctx context.Context, a *actor.Actor, data *omap.Map) (*omap.Map, error)
}

// SessionInvalidator - chủ: auth. forgetSession_ (A:39) + thu hồi phiên (M1.2).
//
// ForgetSession: xoá mục cache phiên của String(uid) (cache 30 giây của sessionActor). Không đụng database, không lỗi,
// an toàn khi gọi song song. users gọi sau khi sửa / khoá / xoá tài khoản (A:407, 422, 431).
//
// RevokeUserSessions: xoá mọi phiên đăng nhập (bảng phien_dang_nhap) của uid trừ phiên keep ("" -> tất cả) và bỏ cache
// của chúng -> token đang giữ hết hiệu lực ngay. users gọi sau khi admin đặt lại mật khẩu. Thiếu bảng phiên ->
// *middleware.SessionStoreError.
type SessionInvalidator interface {
	ForgetSession(uid any)
	RevokeUserSessions(ctx context.Context, uid any, keep string) error
}

// CompanyReader - chủ: companies. getCongTy (A:107-111), hetHan_ (A:42, dùng todayVN_ A:41).
//
// GetCongTy: id falsy -> (nil, nil) KHÔNG đọc database; ngược lại đọc cong_ty noScope, limit 1 và trả ctOut_
// (A:100-106) với khoá: id, ten, ma, logoUrl, mauChinh, tinhNang ([]any string), gioiHanUser (float64), active (bool),
// hanDung, ghiChu, ngayTao, email, sdt, dungSpDezon (bool). Không có dòng -> (nil, nil).
//
// HetHan: !!(ct && ct.hanDung && String(ct.hanDung).slice(0, 10) < hôm nay theo giờ VN "YYYY-MM-DD") - so CHUỖI;
// ct nil -> false. Hàm thuần (chỉ đọc đồng hồ).
type CompanyReader interface {
	GetCongTy(ctx context.Context, id any) (*omap.Map, error)
	HetHan(ct *omap.Map) bool
}

// Notifier - chủ: notifications. notify_ (A:451-454).
//
// userID falsy -> không làm gì. Ngược lại insert notifications {user_id, kind, title, body, ref_id, is_read: false}
// (có phạm vi công ty của ctx); title / body rỗng giữ ""; refID falsy (nil, "", 0) -> null, ngược lại ghi nguyên giá trị
// (nơi gọi tự String(...) khi Node làm vậy: A:612, 652, 677, 706; A:475, 499, 503 truyền id dạng số).
// NUỐT lỗi insert (chỉ log "[notify] insert lỗi:"), không trả gì. Chạy đồng bộ.
type Notifier interface {
	Notify(ctx context.Context, userID any, kind, title, body string, refID any)
}

// UnreadNotices - chủ: notifications. Thông báo chưa đọc của CHÍNH người nhận theo loại, để tab đếm việc mới và tự hết khi đã xem.
type UnreadNotices interface {
	// UnreadRefs: ref_id khác nhau của các thông báo loại kind mà userID chưa đọc.
	UnreadRefs(ctx context.Context, userID any, kind string) ([]string, error)
	// ReadByRef: đánh dấu đã đọc mọi thông báo loại kind trỏ tới ref của userID.
	ReadByRef(ctx context.Context, userID any, kind, ref string) error
}

// AdminLister - chủ: notifications. getAdmins_ (A:450).
//
// Đọc users có role = admin THEO phạm vi công ty của ctx, không limit, rồi bỏ dòng active === false.
// Super không có viewAs -> admin của MỌI công ty (PORTING_MAP F60). Trả []any gồm *omap.Map dòng thô users
// (nơi gọi chỉ dùng khoá id), không bao giờ nil. Lỗi database trả nguyên.
type AdminLister interface {
	ActiveAdmins(ctx context.Context) ([]any, error)
}

// PurchaseNotifier - chủ: notifications. notifyPurchaseAdmins (A:605-616), notifyDeXuatAdmins (A:670-680), DX_TEN (A:669).
//
// NotifyPurchaseAdmins: orders nil coi như []; mỗi phần tử là *omap.Map {maDon, supplier} (I:304). Với mỗi đơn x mỗi
// admin đang hoạt động gửi thông báo kind "purchase_request" (refId = String(maDon)), rồi audit "request_purchase".
// NotifyDeXuatAdmins: dx = {ma, loai, supplier} (I:281); kind "de_xuat" (refId = String(ma)), rồi audit "request_de_xuat".
// Cả hai: a không được nil (đọc a.UID); lỗi đọc users được TRẢ VỀ - nơi gọi (purchasing, I:280-282, 301-306) tự nuốt và log.
//
// DeXuatTen = DX_TEN[loai] || "đề xuất": "ck" -> "đề xuất chiết khấu", "tt" -> "đề xuất thanh toán", còn lại -> "đề xuất"
// (đã gồm giá trị mặc định của A:674, 703; nơi gọi không cần || thêm).
type PurchaseNotifier interface {
	NotifyPurchaseAdmins(ctx context.Context, a *actor.Actor, orders []any) error
	NotifyDeXuatAdmins(ctx context.Context, a *actor.Actor, dx *omap.Map) error
	DeXuatTen(loai string) string
}

// ProductPerms - chủ: materials. spPerms_ (A:517-526).
//
// Ba dạng kết quả của Node gói vào 3 cờ:
//   - a == nil                      -> edit=false, duyet=false, admin=false   ({edit:false, duyet:false})
//   - a.R là "admin" hoặc "super"   -> true, true, true                       ({edit, duyet, admin:true}); không đọc database
//   - còn lại: đọc perms của users  -> admin=false; chưa cấu hình sp_edit lẫn sp_duyet -> edit=true, duyet=true;
//     ngược lại duyet = có sp_duyet, edit = duyet || có sp_edit.
//
// Lỗi đọc users trả nguyên. Nơi gọi (takeoff A:548, estimates A:575-590) chỉ dùng edit / duyet và tự ném thông báo riêng.
// Khoá "admin" chỉ có mặt trong JSON của spMyPerms khi admin == true (materials tự dựng object).
type ProductPerms interface {
	SpPerms(ctx context.Context, a *actor.Actor) (edit, duyet, admin bool, err error)
}

// ApprovalChecker - chủ: materials (chỉ bản Go, roadmap M14.6: sản phẩm chưa duyệt không vào bóc tách).
//
// ChuaDuyet: mã sản phẩm ma (trim) có trong danh mục của công ty trong ctx mà KHÔNG dòng nào đã duyệt -> true.
// ma rỗng, không thấy sản phẩm (dòng tự nhập, mã của kho chung) -> false. Lỗi database trả nguyên.
type ApprovalChecker interface {
	ChuaDuyet(ctx context.Context, ma string) (bool, error)
}

// ProductSaver - chủ: materials. saveDbProduct (S:503-560).
//
//   - a có thể nil (saveLineAsProduct không kèm actor, S:956): khi đó không đóng dấu nguoi_tao / nguoi_sua, lịch sử ghi "ẩn danh".
//   - data: khoá là NHÃN tiếng Việt của DB_LABEL2COL ("TÊN SẢN PHẨM", "MÃ SẢN PHẨM"...), duyệt theo thứ tự khoá của map;
//     giá trị nil / Undefined / "" bị bỏ qua. nil coi như {}. Bước hoán đổi tham số saveDbProduct(data) (S:506) là việc của
//     handler rpc của materials, KHÔNG thuộc hợp đồng này: nơi gọi luôn truyền đủ (a, data).
//   - opts: nil coi như {}; khoá được đọc: noAudit (truthy -> không ghi audit), macDinh (*omap.Map cột -> giá trị, chỉ áp khi TẠO MỚI).
//
// Trả {updated: true, ma, ten, id} hoặc {created: true, ma, ten, id}. Lỗi: "Chưa có Tên sản phẩm." và lỗi database đã qua colErr_.
// Tác dụng phụ: xoá cache danh mục của MỌI công ty, ghi db_san_pham_history và audit (lỗi của hai việc này bị nuốt).
type ProductSaver interface {
	SaveDbProduct(ctx context.Context, a *actor.Actor, data *omap.Map, opts *omap.Map) (*omap.Map, error)
}

// CatalogReader - chủ: materials. getProductsCached (S:209-213).
//
// Danh mục sản phẩm của công ty trong ctx (khoá cache = String(tenantId || "_all")), giữ 5 phút, xoá khi có sản phẩm thay đổi;
// hết hạn thì gọi getProducts. Phần tử là *omap.Map dạng prodToObj. Slice trả về là CHÍNH bản trong cache (Node trả cùng
// một mảng): nơi gọi chỉ đọc, không sửa phần tử, không sort / append tại chỗ.
type CatalogReader interface {
	GetProductsCached(ctx context.Context) ([]any, error)
}

// HiddenSharedReader - chủ: materials; phần tuỳ chọn của CatalogReader. Sản phẩm kho chung Dezon KHÔNG có trong danh mục của người gọi vì
// mức Ẩn (danh mục khác nhau theo tài khoản: đồng nghiệp được chỉ định nhà cung cấp vẫn thấy). Còn đủ giá: chỉ để xét quyền ở máy chủ,
// không trả ra client. Cùng quy ước chỉ-đọc.
type HiddenSharedReader interface {
	HiddenShared(ctx context.Context) ([]any, error)
}

// ProductLister - chủ: materials. getProducts (S:177-200).
//
// Luôn đọc lại database (kèm kho chung Dezon, đóng dấu yeuThich / comboN) và GHI ĐÈ cache của công ty trong ctx.
// Dùng cho xuất Excel danh sách sản phẩm (I:654: lọc theo String(p.recordId) hoặc String(p.ma)).
// Cùng quy ước chỉ-đọc như CatalogReader.
type ProductLister interface {
	GetProducts(ctx context.Context) ([]any, error)
}

// LineReader - chủ: takeoff. getLines (S:331-334).
//
// Dòng bóc tách của dự án maDA (bảng db_bao_gia, có phạm vi công ty, order sort_no.asc, limit LIM = 20000, có cảnh báo chạm trần).
// Phần tử là *omap.Map dạng lineToObj (S:315-330); không có dòng -> slice rỗng khác nil. Lỗi database trả nguyên:
// bootstrap (S:1020) tự nuốt thành [], getQuote (S:1007) và buildCoverFromTemplate (S:417) thì không.
// Nơi gọi tự quyết định có gọi hay không khi maDA falsy (S:417, 1020).
type LineReader interface {
	GetLines(ctx context.Context, maDA any) ([]any, error)
}

// ProjectReader - chủ: projects. getProject (S:236-239).
//
// Đọc du_an theo ma_da (có phạm vi công ty, limit 1), trả projToObj (S:227-231: maDA, ngayTao, capNhat rồi các khoá PROJ_MAP;
// vat và tienDo là float64, còn lại string). Không có -> (nil, nil) (JSON null).
type ProjectReader interface {
	GetProject(ctx context.Context, maDA any) (*omap.Map, error)
}

// ProjectViewer - chủ: projects. GetProjectFor: 1 dự án mà a được thấy (lọc SupplierAccount và hỗ trợ dự án Dezon chia sẻ
// với dungChung: true). Không có / không được thấy -> (nil, nil). Chỉ đọc (assistant, N54).
type ProjectViewer interface {
	GetProjectFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error)
}

// MediaDownloader - chủ: files. lark.mediaDownload (lark.js:25-32).
//
// Tải 1 file_token từ Lark (tự lấy / giữ tenant_access_token). contentType = header content-type của Lark,
// thiếu -> "application/octet-stream". Lỗi: "Thiếu LARK_APP_ID / LARK_APP_SECRET", "Lấy tenant_access_token lỗi: ...",
// "Tải media lỗi HTTP <status>", lỗi mạng. Nơi gọi tự xử lý: /media trả 502 (I:644), fetchImage bỏ qua ảnh (X:353).
// fileToken là giá trị ĐÃ giải mã (X:333 gọi decodeURIComponent trước); hàm tự encodeURIComponent khi ghép URL.
type MediaDownloader interface {
	MediaDownload(ctx context.Context, fileToken string) (buf []byte, contentType string, err error)
}

// Uploader - chủ: platform/storage (*storage.Client đã khớp sẵn). Thay uploadToStorage (supa.js:461-469).
//
// Ghi buf vào kho trên đĩa (UPLOAD_DIR/<path>, ghi đè nếu trùng tên). Trả URL công khai tương đối "/files/<path>"
// (từng đoạn của path qua encodeURIComponent). contentType không được lưu: khi phục vụ, kiểu lấy theo đuôi file.
// Path không hợp lệ -> "Đường dẫn file không hợp lệ"; lỗi đĩa -> "Không lưu được file lên máy chủ" (chi tiết ghi log).
type Uploader interface {
	Upload(ctx context.Context, buf []byte, path, contentType string) (url string, err error)
}

// DocUploader - chủ: platform/storage (*storage.Client). Uploader + ghi file lớn theo luồng (POST /upload/file),
// không giữ cả file trong RAM: CreateTemp mở tệp tạm trong kho (UPLOAD_DIR/.tmp, không phục vụ công khai, cùng ổ
// đĩa nên Commit chỉ là đổi tên). Lỗi đĩa -> "Không lưu được file lên máy chủ" (chi tiết ghi log).
type DocUploader interface {
	Uploader
	CreateTemp(ctx context.Context) (TempFile, error)
}

// TempFile: tệp tạm của DocUploader. Commit đóng tệp rồi đổi tên vào <path> (ghi đè nếu trùng), trả URL công khai
// như Upload; lỗi thì tệp tạm đã bị xoá. Discard đóng và xoá tệp tạm; gọi sau Commit thì không làm gì.
type TempFile interface {
	io.Writer
	Commit(path, contentType string) (url string, err error)
	Discard()
}

// FileReader - chủ: platform/storage (*storage.Client). Đọc file của kho theo URL công khai "/files/<path>"
// (URL tương đối nên máy chủ không tải qua HTTP được).
//
// ReadURL: URL không thuộc kho, đường dẫn sai / leo khỏi kho, không có file hoặc lớn hơn max byte -> lỗi.
type FileReader interface {
	ReadURL(url string, max int64) ([]byte, error)
}

// ReportRunner - chủ: reports. baoCaoNhapSP (I:451-552), daGuiBaoCaoHomNay_ (I:554-564).
//
// BaoCaoNhapSP: a không được dùng tới trong thân hàm (job truyền &actor.Actor{R: "super"}); opts nil coi như {}, khoá được đọc:
// tuVN, dryRun. Mọi truy vấn là noScope nên ctx không cần ngữ cảnh công ty. Kết quả luôn có sent (bool) và count (float64);
// có message khi không gửi (I:456, 462, 463, 468); các dạng khác xem PORTING_MAP F65. Lỗi đọc database, webhook, audit đều bị
// nuốt hoặc đổi thành message bên trong (I:462, 472, 478, 541, 549) nên err khác nil chỉ dành cho lỗi bất ngờ; job chỉ log nó (I:575).
//
// DaGuiHomNay: trong 5 dòng audit_log mới nhất có action "bao_cao_nhap_sp" nào thuộc hôm nay (giờ VN) không; mọi lỗi -> false.
type ReportRunner interface {
	BaoCaoNhapSP(ctx context.Context, a *actor.Actor, opts *omap.Map) (*omap.Map, error)
	DaGuiHomNay(ctx context.Context) bool
}

// DeliveryFromLead - chủ: delivery (chỉ bản Go). Khách hàng Kinh doanh gửi tới phòng nào thì có dự án ở trang của phòng đó
// (kind "design" = Quản lý thiết kế, "construction" = Quản lý dự án); sales quyết định trang nào (deliveryKinds). Module sales
// chỉ gọi khi trang cần có đổi (giai đoạn / phòng nhận phiếu bàn giao) hoặc tên / loại công trình đổi, không gọi khi sửa thứ
// khác của khách. Chạy trong ctx của nơi gọi (cùng transaction nếu có). Không bao giờ xoá dự án đội thiết kế / thi công đã đụng tới.
//
// EnsureFromLead: khách cần có dự án ở trang kind. lead là dòng kd_khach_hang (tên cột trong code), valueVnd = giá trị ước tính
// khách nhập (chỉ dùng khi tạo). Chưa có dự án (lead, kind) -> tạo, trả (true, nil); có rồi (kể cả đang ẩn) -> hiện lại,
// KHÔNG ghi đè tên / khách / giá trị HĐ, trả (false, nil). Dự án người dùng đã xoá chỉ được tạo lại qua lời gọi này.
//
// RenameFromLead: khách đổi tên / loại công trình / quy mô khi vẫn còn dự án. Chỉ đổi tên dự án còn đúng tên
// sinh từ old (đội chưa tự đặt tên khác), tên khách của dự án còn đúng tên khách cũ; không đụng giá trị HĐ.
//
// DetachFromLead: khách không còn cần dự án ở trang kind ("" = mọi trang) (leadDeleted = false) hoặc bị xoá (true, kind "").
// Dự án còn nguyên như lúc tạo (chưa sửa thông tin, chỉ có 2 đề mục cốt lõi trống, không công việc / thành viên / thầu phụ /
// bình luận) -> xoá. Còn lại: rời -> ẩn khỏi danh sách, giữ liên kết để quay lại thì hiện đúng dự án cũ; khách bị xoá ->
// bỏ liên kết, hiện như dự án tạo tay.
type DeliveryFromLead interface {
	EnsureFromLead(ctx context.Context, a *actor.Actor, lead *omap.Map, valueVnd float64, kind string) (bool, error)
	RenameFromLead(ctx context.Context, old, lead *omap.Map) error
	DetachFromLead(ctx context.Context, leadID any, kind string, leadDeleted bool) error
}

// AccessChecker - chủ: access (chỉ bản Go, roadmap N21: phân quyền 3 cấp Module > Tab > Thao tác).
//
// Can: người đăng nhập a có thao tác action ("view" | "create" | "edit" | "delete" | "approve" | "export"; "" = "view")
// ở tab của module không, theo quyền thực (trần công ty ∩ quyền của tài khoản ∩ quyền của admin đã cấp; chưa phân quyền
// = cách cũ theo companies.features / users.permissions). tab "" hoặc "*" = ở ít nhất 1 tab của module.
// a == nil -> false; super -> true (không đọc database); module / thao tác lạ -> false. Lỗi database trả nguyên.
// Khoá module / tab: backend/internal/modules/access/catalog.json.
//
// LegacyAny: a chưa phân quyền theo N21 (không có dòng riêng, công ty không có dòng trần) và xem được ít nhất 1 tab của
// module -> true; super / a nil -> false. Cổng ghi của QS dùng để giữ cách cũ (đăng nhập + vào được QS là ghi được).
type AccessChecker interface {
	Can(ctx context.Context, a *actor.Actor, module, tab, action string) (bool, error)
	LegacyAny(ctx context.Context, a *actor.Actor, module string) (bool, error)
}

// ItemChecker - chủ: access (chỉ bản Go, N21 cấp 4: mục nhỏ trong tab). Phần TUỲ CHỌN của AccessChecker: gọi qua hai hàm
// ItemDenied / SecureHidden dưới đây (tự ép kiểu; AccessChecker nil hoặc không cài phần này = không bị bỏ gì).
//
//   - ItemDenied: a có thao tác action ("" = "view") ở tab nhưng mục item của tab bị bỏ thao tác đó (bỏ "view" = bỏ mọi thao tác).
//     Không có quyền tab, mục / tab lạ, a nil, super -> false (quyền tab hỏi AccessChecker.Can).
//   - SecureHidden: số nhạy cảm nhóm secure ("von" | "giaNCC" | "pt") của module bị ẩn với a: có ít nhất 1 mục nhóm đó bị bỏ "view"
//     và không còn mục nào của nhóm xem được ở tab nào a xem được. a nil, super -> false.
//
// Lỗi đọc quyền (database) -> true ở cả hai (đóng); gọi sau AccessChecker.Can trong cùng request thì dùng bộ đệm, không đọc lại.
type ItemChecker interface {
	ItemDenied(ctx context.Context, a *actor.Actor, module, tab, item, action string) bool
	SecureHidden(ctx context.Context, a *actor.Actor, module, secure string) bool
}

// ItemDenied: xem ItemChecker.
func ItemDenied(acc AccessChecker, ctx context.Context, a *actor.Actor, module, tab, item, action string) bool {
	ic, ok := acc.(ItemChecker)
	return ok && ic.ItemDenied(ctx, a, module, tab, item, action)
}

// SecureHidden: xem ItemChecker.
func SecureHidden(acc AccessChecker, ctx context.Context, a *actor.Actor, module, secure string) bool {
	ic, ok := acc.(ItemChecker)
	return ok && ic.SecureHidden(ctx, a, module, secure)
}

// SecureReader (tuỳ chọn): như SecureHidden nhưng trả lỗi đọc quyền, để đường ĐỌC báo lỗi thay vì gửi số 0 (client lưu lại số 0).
type SecureReader interface {
	SecureHiddenErr(ctx context.Context, a *actor.Actor, module, secure string) (bool, error)
}

// SecureHiddenErr: xem SecureReader; acc không cài thì theo SecureHidden.
func SecureHiddenErr(acc AccessChecker, ctx context.Context, a *actor.Actor, module, secure string) (bool, error) {
	if sr, ok := acc.(SecureReader); ok {
		return sr.SecureHiddenErr(ctx, a, module, secure)
	}
	return SecureHidden(acc, ctx, a, module, secure), nil
}

// CatChecker (tuỳ chọn của AccessChecker) - chủ: access: quyền theo hạng mục (mã cây TREE "3.2.6.1" = cột nhom của dòng bóc tách;
// con theo cha) ở tab có hạng mục (QS: boc, chiphi, export). Gọi qua CatRulesOf.
type CatChecker interface {
	CatRules(ctx context.Context, a *actor.Actor, module string) (CatRules, error)
}

// CatRules: luật hạng mục đã tính sẵn của 1 người (giao trần công ty, người cấp, tài khoản).
//   - Can(tab, action): quyền tab ("" = "view").
//   - Hidden(tab, code): dòng thuộc hạng mục code không xem được ở tab (không có quyền xem tab cũng = true).
//   - Denied(tab, code, item, action): cột item (khoá mục của tab trong catalog.json) không được action ở hạng mục code của tab:
//     không có quyền tab, dòng bị ẩn, mục bị bỏ chung của tab hoặc bỏ riêng ở hạng mục (bỏ "view" = bỏ mọi thao tác). Mục lạ -> false.
type CatRules interface {
	Can(tab, action string) bool
	Hidden(tab, code string) bool
	Denied(tab, code, item, action string) bool
}

// CatExplicit (tuỳ chọn của CatRules): mục item ("*" = cả dòng) của hạng mục code bị bỏ xem ĐÍCH DANH ở tab, không xét người xem có tab
// đó hay không. Dùng khi dữ liệu hạng mục hiện ở nơi khác cho người không có tab nào của bảng dòng.
type CatExplicit interface {
	CatDenied(tab, code, item string) bool
}

// CatRulesOf: luật hạng mục của a ở module; nil (không lỗi) = không có hạng mục nào bị giới hạn (super, chưa đặt, acc không cài).
func CatRulesOf(acc AccessChecker, ctx context.Context, a *actor.Actor, module string) (CatRules, error) {
	if cc, ok := acc.(CatChecker); ok {
		return cc.CatRules(ctx, a, module)
	}
	return nil, nil
}

// OwnerChecker (tuỳ chọn của AccessChecker) - chủ: access: quyền theo CHỦ DỮ LIỆU (bảng access_owner_grants, migration 0078):
// quản trị viên bỏ quyền Xem / Sửa từng mục (khoá mục của catalog.json, vd qs/sanpham#gia_ban_le) của tài khoản người xem trên
// các dòng do một tài khoản khác tạo (cột created_by = username). Gọi qua OwnerRulesOf.
type OwnerChecker interface {
	OwnerRules(ctx context.Context, a *actor.Actor, module string) (OwnerRules, error)
}

// OwnerRules: luật theo chủ dữ liệu đã tính sẵn của 1 người xem (đọc 1 lần mỗi request).
//   - Denied(tab, owner, item, action): mục item của tab bị bỏ thao tác action ("" = "view"; bỏ "view" = bỏ mọi thao tác) trên dòng
//     có người tạo owner (username, so không phân biệt hoa thường). owner "" (dòng không rõ người tạo) / chủ không có luật -> false.
//   - Has(owner): có ít nhất 1 mục bị bỏ với chủ owner (để bỏ qua nhanh dòng không bị giới hạn).
type OwnerRules interface {
	Denied(tab, owner, item, action string) bool
	Has(owner string) bool
}

// OwnerKey: khoá chủ dữ liệu của 1 SẢN PHẨM truyền cho OwnerRules.Denied / Has / HidesRow: người tạo (createdBy, username) +
// THƯƠNG HIỆU (trường thuong_hieu) của sản phẩm, để áp cả 3 mức xem theo thương hiệu (Ẩn / Thấy, không giá / Thấy, có giá;
// bảng access_supplier_scopes, migration 0093). Dòng không phải sản phẩm (công tác, dữ liệu khác) truyền thẳng username:
// không áp giới hạn theo thương hiệu.
func OwnerKey(createdBy, brand string) string {
	return createdBy + ownerBrandSep + strings.TrimSpace(brand)
}

const ownerBrandSep = "\x1f"

// OwnerUser: username người tạo trong khoá chủ (OwnerKey hoặc username thường), dùng cho câu báo lỗi / so người xem.
func OwnerUser(key string) string {
	if i := strings.Index(key, ownerBrandSep); i >= 0 {
		return key[:i]
	}
	return key
}

// OwnerBrand: thương hiệu trong khoá chủ; ok = false khi khoá không phải của sản phẩm (không áp giới hạn theo thương hiệu).
func OwnerBrand(key string) (brand string, ok bool) {
	if i := strings.Index(key, ownerBrandSep); i >= 0 {
		return key[i+len(ownerBrandSep):], true
	}
	return "", false
}

// OwnerRulesOf: luật theo chủ dữ liệu của a ở module; nil (không lỗi) = không giới hạn gì (super, chưa đặt luật nào, acc không cài).
// Lỗi đọc quyền trả nguyên: đường ĐỌC báo lỗi (không gửi số 0), đường GHI từ chối.
func OwnerRulesOf(acc AccessChecker, ctx context.Context, a *actor.Actor, module string) (OwnerRules, error) {
	if oc, ok := acc.(OwnerChecker); ok && a != nil {
		return oc.OwnerRules(ctx, a, module)
	}
	return nil, nil
}

// OwnerRulesInheritor (tuỳ chọn của AccessGranter) - chủ: access: subadmin creator vừa tạo tài khoản newUID -> tài khoản mới
// nhận đúng luật theo người tạo (access_owner_grants) creator đang chịu; creator không phải subadmin / không có luật -> nil.
// users gọi sau khi tạo; lỗi thì huỷ / khoá tài khoản vừa tạo (như LeadScopeManager.InheritLeadScope).
type OwnerRulesInheritor interface {
	InheritOwnerRules(ctx context.Context, creator *actor.Actor, newUID string) error
}

// OwnerRuleCounter (tuỳ chọn của AccessGranter) - chủ: access: số tài khoản người xem đang có luật theo người tạo (bỏ ít nhất
// 1 mục) với chủ dữ liệu là tài khoản ownerUID. users gọi trước khi xoá tài khoản: khoá ngoại 0078 xoá luật theo chủ.
type OwnerRuleCounter interface {
	OwnerRuleCount(ctx context.Context, ownerUID string) (int, error)
}

// CreatorNameChecker (tuỳ chọn của AccessGranter) - chủ: access: username đang là người tạo (created_by, không phân biệt hoa
// thường) của sản phẩm nào đó ở mọi công ty. Giá theo nhà cung cấp (N47) cho người xem thấy giá sản phẩm có người tạo = username
// của mình: users gọi trước khi tạo tài khoản để tài khoản mới không dùng lại username của tài khoản đã xoá. Lỗi đọc -> không tạo.
type CreatorNameChecker interface {
	CreatorNameInUse(ctx context.Context, username string) (bool, error)
}

// WorkItemLister - chủ: estimates. ctList: thư viện công tác của công ty trong ctx (dạng ctToObj, CHƯA cắt theo quyền, có
// nguoiTao); chưa có bảng -> []. Dùng để tìm chủ / giá nguồn của dòng Phần thô (projects, quyền theo người tạo). Chỉ đọc.
type WorkItemLister interface {
	CtList(ctx context.Context) ([]any, error)
}

// ProjectLister - chủ: projects. GetProjectsFor: mọi dự án a được thấy (lọc SupplierAccount và nối dự án Dezon chia sẻ). Chỉ đọc
// (assistant, N54).
type ProjectLister interface {
	GetProjectsFor(ctx context.Context, a *actor.Actor) ([]any, error)
}

// ProjectBrief: mã, tên, tên bản nháp của 1 dự án (khoá maDA, ten, tenBanNhap của projToObj).
type ProjectBrief struct{ MaDA, Ten, TenBanNhap string }

// ProjectVisibility - chủ: projects. list = đúng các dự án GET /projects trả cho a, cùng thứ tự. supplier = true: a là tài khoản nhà
// cung cấp (migration 0084), dữ liệu của dự án ngoài list phải bỏ ở máy chủ. Lỗi đọc quyền trả nguyên. Chỉ đọc (purchasing).
type ProjectVisibility interface {
	VisibleProjects(ctx context.Context, a *actor.Actor) (list []ProjectBrief, supplier bool, err error)
}

// LineViewer - chủ: takeoff. GetLines đã cắt theo quyền của a (số nhạy cảm bị ẩn đặt 0 giữ khoá, trường bị ẩn theo hạng mục
// = "", dòng ẩn giá theo người tạo có khoá "_an"); nơi dùng tự bỏ các trường đó trước khi đưa ra ngoài. Chỉ đọc (assistant, N54).
type LineViewer interface {
	GetLinesFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error)
}

// SnapshotRule: phần bị ẩn của 1 bản chụp dòng bóc tách. Hidden = không tab có dòng nào cho xem hạng mục của dòng; NoCost = không
// được xem giá của nhà cung cấp trên dòng (giá NCC bị bỏ ở hạng mục, hoặc giá sản phẩm / công tác nguồn bị ẩn theo thương hiệu, người tạo).
// NoSale = không được xem đơn giá bán của dòng (theo thương hiệu, người tạo của sản phẩm / công tác nguồn; giá bán bị bỏ ở hạng mục nằm trong Blank).
// Blank = khoá của dòng (như lineToObj: maSP, moTa, hinhAnh, soLuong...) mà GetLinesFor đặt rỗng ở hạng mục của dòng.
type SnapshotRule struct {
	Hidden, NoCost, NoSale bool
	Blank                  []string
}

// SnapshotViewer - chủ: takeoff. SnapshotRules: luật theo hạng mục, thương hiệu và người tạo của a trên các bản chụp dòng (khoá lineId,
// nhom, maSP, ten, dvt, thuongHieu như lineToObj; lineId rỗng = dòng không có dòng bóc tách gốc), cùng thứ tự với lines; nil = a không bị giới hạn gì. Dòng và dự án gốc có thể đã xoá. Lỗi đọc
// quyền trả nguyên. Chỉ đọc (quoterequests).
type SnapshotViewer interface {
	SnapshotRules(ctx context.Context, a *actor.Actor, lines []*omap.Map) ([]SnapshotRule, error)
}

// LineStatViewer - chủ: takeoff. Dòng gọn của MỌI dự án trong công ty theo mã dự án, từng dòng như GetLinesFor của a nhưng chỉ giữ
// khoá mà công thức giá của giao diện đọc; số lệnh đọc không tăng theo số dự án. Chỉ đọc (projects, GET /project-stats).
type LineStatViewer interface {
	StatLinesFor(ctx context.Context, a *actor.Actor) (map[string][]any, error)
}

// ProductViewer - chủ: materials. getProducts đã cắt theo quyền mục nhỏ / người tạo của a (giá bị ẩn = 0). Chỉ đọc (assistant, N54).
type ProductViewer interface {
	GetProductsFor(ctx context.Context, a *actor.Actor) ([]any, error)
}

// WorkItemViewer - chủ: estimates. ctList đã cắt theo quyền của a (giá nhà thầu bị ẩn: dgnt = 0, bỏ giaNCC / ckNT / mkPct).
// Chỉ đọc (assistant, N54).
type WorkItemViewer interface {
	CtListFor(ctx context.Context, a *actor.Actor) ([]any, error)
}

// WorkItemHistoryViewer - chủ: estimates. Lịch sử sửa 1 công tác đã cắt theo quyền của a (giá nhà thầu bị ẩn bỏ khỏi bản ghi).
// Chỉ đọc (assistant, N54).
type WorkItemHistoryViewer interface {
	CtGetHistoryFor(ctx context.Context, a *actor.Actor, id any) ([]any, error)
}

// ProjectDataViewer - chủ: projects. Dữ liệu phụ của dự án (cài đặt công ty, rồi khoá riêng của dự án đè lên; maDA "__cty" = chỉ
// cài đặt công ty) đã cắt theo quyền của a: số nhạy cảm bị bỏ, nhóm bị bỏ ở khoá "_an"; kdOptions theo phạm vi khách (N25).
// Không kiểm quyền tab: nơi dùng tự kiểm. Chỉ đọc (assistant, N54).
type ProjectDataViewer interface {
	GetProjDataFor(ctx context.Context, a *actor.Actor, maDA any) (*omap.Map, error)
}

// ProjectEditRequestViewer - chủ: projects. Phiếu yêu cầu sửa thông tin dự án {canApprove, items}: người duyệt thấy mọi phiếu
// của công ty, người khác chỉ phiếu mình gửi; status "" / pending / approved / rejected. Chỉ đọc (assistant, N54).
type ProjectEditRequestViewer interface {
	ListProjectEditRequests(ctx context.Context, a *actor.Actor, maDA any, status any) (*omap.Map, error)
}

// CoverViewer - chủ: quotations. Tờ bìa báo giá của dự án (bản đã lưu, chưa có thì dựng từ mẫu, KHÔNG ghi) đã cắt theo quyền
// hạng mục / người tạo của a. Không kiểm quyền tab. Chỉ đọc (assistant, N54).
type CoverViewer interface {
	GetCoverOrInitFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error)
}

// PurchaseViewer - chủ: purchasing (access_view.go). Đơn mua hàng / phiếu đề xuất của 1 dự án cho người xem a: kiểm quyền xem
// Mua hàng (403 khi không có) rồi cắt giá (nhóm "von" bị ẩn -> số tiền 0 + "an": ["von"]; ẩn theo người tạo -> "_an" ở dòng,
// "an" ở đầu phiếu). Chỉ đọc (assistant, N54).
type PurchaseViewer interface {
	PurchaseOrdersFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error)
	ProposalsFor(ctx context.Context, a *actor.Actor, maDA any) ([]any, error)
}

// ProductDetailViewer - chủ: materials (access_items.go). Chi tiết 1 sản phẩm / combo / biến thể / lịch sử sửa đã cắt theo quyền
// mục nhỏ và người tạo của a (giá bị ẩn = 0 hoặc bỏ). Không kiểm quyền tab. Chỉ đọc (assistant, N54).
type ProductDetailViewer interface {
	GetDbProductFor(ctx context.Context, a *actor.Actor, key any) (*omap.Map, error)
	GetComboFor(ctx context.Context, a *actor.Actor, key any) ([]any, error)
	GetBienTheFor(ctx context.Context, a *actor.Actor, key any) ([]any, error)
	GetProductHistoryFor(ctx context.Context, a *actor.Actor, ma any) ([]any, error)
}

// ImportDraftViewer - chủ: materials. Danh sách chờ nhập (tab Nhập dữ liệu) của chính tài khoản a {items, updatedAt}; giá trong
// items là số người đó tự gõ, CHƯA cắt theo quyền. Chỉ đọc (assistant, N54).
type ImportDraftViewer interface {
	GetImportDraft(ctx context.Context, a *actor.Actor) (*omap.Map, error)
}

// AccessGranter - chủ: access (chỉ bản Go, N21). Gọi từ users (cửa ngõ Admin*Gated).
//
//   - CheckLegacyPerms: admin công ty / subadmin (a không phải super) cấp users.perms cho nhân viên - phần quyền perms cấp
//     THÊM so với cur (nil khi tạo mới), giao trần công ty, phải nằm trong quyền thực của a; không thì lỗi 403 tiếng Việt.
//     perms / cur: mảng của client hoặc chuỗi "a,b". a nil / super -> nil.
//   - FreezeGrantsBy: gọi TRƯỚC khi tài khoản admin công ty / subadmin adminID bị xoá / đổi vai trò / chuyển công ty - cắt
//     dòng phân quyền của nhân viên do tài khoản này cấp theo quyền thực cuối của nó (giới hạn không mất theo người cấp).
//     Không phải admin / subadmin -> nil.
//   - CheckUserWithin (M14.7): subadmin a quản lý tài khoản targetID - toàn bộ quyền thực (N21) của đích phải nằm trong quyền
//     thực của a; không thì lỗi 403 tiếng Việt. a nil / không phải subadmin -> nil.
//   - PinGrantedBy (M14.7): sau khi subadmin a tạo / sửa perms tài khoản userID - đích chưa có dòng phân quyền riêng thì ghi
//     dòng theo quyền thực hiện tại (không vượt quyền của a) với người cấp = a, để a giới hạn quyền đích về sau.
//     Admin công ty a: chỉ ghim khi a bị bỏ mục nhỏ (phân quyền cấp 4). super / đích đã có dòng -> nil.
//   - ReleaseGrantsBy (M14.7): gọi SAU khi tài khoản admin công ty granterID đã bị hạ xuống subadmin - dòng phân quyền nhân
//     viên do nó cấp chuyển người cấp sang a, để quyền thực của nhân viên không bị giới hạn thêm theo quyền subadmin (đã cắt
//     sẵn bằng FreezeGrantsBy). a nil / tài khoản không phải subadmin -> nil.
type AccessGranter interface {
	CheckLegacyPerms(ctx context.Context, a *actor.Actor, cur, perms any) error
	FreezeGrantsBy(ctx context.Context, adminID any) error
	CheckUserWithin(ctx context.Context, a *actor.Actor, targetID any) error
	PinGrantedBy(ctx context.Context, a *actor.Actor, userID any) error
	ReleaseGrantsBy(ctx context.Context, a *actor.Actor, granterID any) error
}

// HRRoleReader - chủ: hr (chỉ bản Go, M14.7). Gọi từ users (subTargetGate: subadmin không quản lý tài khoản có vai trò HR
// cao hơn mình).
//
//   - HRRoleRank: hạng vai trò HR của tài khoản userID (hr_nhan_vien.vai_tro_hr của hồ sơ gắn tài khoản, công ty đang làm
//     việc): sysadmin 4, hradmin 3, manager 2, employee 1; chưa gắn hồ sơ / vai trò lạ 0. Lỗi database trả nguyên.
type HRRoleReader interface {
	HRRoleRank(ctx context.Context, userID any) (int, error)
}

// LeadScoper (N25, sales -> projects): phạm vi khách hàng Kinh doanh của tài khoản a ở công ty đang làm việc.
// nil = không giới hạn (admin / super / chưa đặt phạm vi); khác nil = tập id khách được thấy (có thể rỗng).
// projects dùng để lọc / gộp các map theo id khách trong cài đặt công ty kdOptions.
type LeadScoper interface {
	VisibleLeads(ctx context.Context, a *actor.Actor) (map[int64]bool, error)
}

// LeadScopeManager (N25, sales -> users): giữ phạm vi khách hàng khi quản trị cấp dưới (subadmin) bị giới hạn quản lý tài khoản.
//   - InheritLeadScope: creator đang bị giới hạn -> tài khoản mới newUID nhận phạm vi = phạm vi của creator; không giới hạn -> không làm gì.
//   - LeadScopeWithin: a không bị giới hạn -> true; a bị giới hạn -> chỉ true khi targetUID cũng bị giới hạn và mọi khách
//     của targetUID nằm trong phạm vi của a.
type LeadScopeManager interface {
	InheritLeadScope(ctx context.Context, creator *actor.Actor, newUID string) error
	LeadScopeWithin(ctx context.Context, a *actor.Actor, targetUID string) (bool, error)
}

// LarkScheduler (N26, larkreport -> jobs): job nền gọi mỗi phút với giờ hiện tại. Mỗi kênh Lark đang bật mà buổi gần nhất
// trong lịch (giờ VN) đã tới và chưa gửi thì gửi đúng 1 lần (chống trùng ở database); lỗi của 1 kênh không chặn kênh khác,
// trả về gộp các lỗi để job log. Không bao giờ đưa Webhook URL vào lỗi / log.
type LarkScheduler interface {
	RunDueLarkChannels(ctx context.Context, now time.Time) error
}

// CalendarAppointmentSource: lịch hẹn Kinh doanh hiện trong trang Lịch (sales cài, calendar dùng).
type CalendarAppointmentSource interface {
	// MyAppointments: lịch hẹn trong [from, to] (YYYY-MM-DD) của khách a được thấy (quyền kinhdoanh view + phạm vi N25),
	// mà a là người tạo hoặc tên hiển thị của a có trong members; bỏ lịch hẹn đã huỷ. Không có quyền Kinh doanh -> (nil, nil).
	MyAppointments(ctx context.Context, a *actor.Actor, from, to string) ([]*omap.Map, error)
}

// CalendarTaskSource: việc cần làm của người dùng hiện ở tab Nhiệm vụ của trang Lịch (sales, delivery cài; calendar gom).
type CalendarTaskSource interface {
	TaskSourceKey() string // "sales" | "delivery" (tiền tố id)
	// MyTasks: việc a tạo hoặc được giao (theo tên hiển thị / id có trong danh sách phụ trách), hạn trong [from, to] (YYYY-MM-DD),
	// CỘNG việc chưa xong quá hạn (hạn < from). Không có quyền xem module -> (nil, nil). Tối đa 200 việc, sắp theo hạn tăng dần.
	// Mỗi phần tử omap: id (string, id gốc của nguồn, KHÔNG tiền tố), title, due ("" nếu không hạn), done (bool), context (tên khách /
	// tên dự án), contextId (id khách / dự án, string), note.
	MyTasks(ctx context.Context, a *actor.Actor, from, to string) ([]*omap.Map, error)
	// SetTaskDone: đánh dấu xong / chưa xong 1 việc (id KHÔNG tiền tố), kiểm quyền sửa của module + phạm vi như route sửa việc sẵn có.
	SetTaskDone(ctx context.Context, a *actor.Actor, id string, done bool) error
}
