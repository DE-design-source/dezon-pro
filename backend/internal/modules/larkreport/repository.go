package larkreport

import (
	"context"
	"time"
)

// Change: 1 dòng "nội dung cập nhật" của GET /lark-reports/changes.
type Change struct {
	At     time.Time
	Who    string // họ tên người sửa; "" = không rõ
	What   string // nhãn phần đã đổi (changeDataLabel / changeFieldLabel / "Bóc tách"...)
	Detail string // chi tiết dạng chữ; "" khi bị ẩn theo quyền hoặc không có
	Hidden bool   // chi tiết bị ẩn theo quyền của người xem (không bao giờ kèm giá trị)
	field  string // sản phẩm: trường gốc của dòng lịch sử (db_san_pham_history.field) để xét quyền
	cat    string // bóc tách: mã hạng mục (mã cây TREE) để lọc theo quyền hạng mục
	ma     string // dự án: mã bản nháp của dòng lịch sử thông tin (projectInfoChanges đặt; "" = không rõ, coi như mọi bản nháp)
}

// ProjectChanges: thay đổi của 1 dự án (nhóm các bản nháp cùng tên) trong khoảng.
type ProjectChanges struct {
	Title   string
	Changes []Change
}

// ProductChanges: thay đổi của 1 sản phẩm trong khoảng (lịch sử theo MÃ: các sản phẩm trùng mã dùng chung lịch sử).
type ProductChanges struct {
	Title     string
	Ma        string // mã SP ("" = sản phẩm không mã)
	CompanyID string // công ty sở hữu sản phẩm: công ty đang xem hoặc kho chung Dezon công ty được dùng
	Owner     string // contracts.OwnerKey(người tạo, thương hiệu) của chính sản phẩm
	Brand     string // thương hiệu của chính sản phẩm (mức thương hiệu Dezon khi là sản phẩm kho chung)
	Supplier  string // nhà cung cấp ghi trên chính sản phẩm (phần kho Dezon được chỉ định cho tài khoản nhà cung cấp)
	Changes   []Change
	// SameKey: sản phẩm kho chung: các sản phẩm KHÁC của công ty sở hữu dùng chung lịch sử (cùng mã, hoặc cùng tên khi không có mã).
	SameKey []ProductBrand
	// CodeLeft: sản phẩm kho chung: lịch sử của mã có dòng xoá sản phẩm / đổi mã (mọi thời điểm): có sản phẩm đã rời mã, không còn trong
	// SameKey nhưng dòng lịch sử của nó vẫn nằm chung.
	CodeLeft bool
}

// ProductBrand: thương hiệu + nhà cung cấp của 1 sản phẩm.
type ProductBrand struct{ Brand, Supplier string }

// ChangesRepo: đọc chi tiết thay đổi cho GET /lark-reports/changes (postgres: changes.go trên pgContent). Mọi hàm lọc công ty
// tường minh; đối tượng không thuộc công ty -> nil, nil. Service lấy qua ép kiểu Deps.Content (ContentRepo mặc định cài cả hai).
type ChangesRepo interface {
	// ProjectChanges: dự án ma của companyID (cả nhóm bản nháp cùng tên) trong [from, to); không có -> nil.
	ProjectChanges(ctx context.Context, companyID, ma string, from, to time.Time) (*ProjectChanges, error)
	// ProductChanges: sản phẩm id của companyID hoặc kho chung Dezon công ty được dùng, lịch sử trong [from, to); không có -> nil.
	ProductChanges(ctx context.Context, companyID, id string, from, to time.Time) (*ProductChanges, error)
	// ProductOwners: khoá chủ để áp quyền theo người tạo lên lịch sử mã ma của công ty productCo (như materials.anLichSu):
	// mọi sản phẩm mang mã (kèm khoá theo NCC cũ trong lịch sử). closed = không biết chủ chắc chắn (không còn sản phẩm mang mã,
	// lịch sử có dòng xoá / đổi mã, quá nhiều dòng đổi NCC) -> owners là mọi sản phẩm của công ty, nơi gọi ẩn cả ba giá.
	ProductOwners(ctx context.Context, productCo, ma string) (owners []string, closed bool, err error)
}
