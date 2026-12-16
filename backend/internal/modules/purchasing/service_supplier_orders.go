package purchasing

// Quản lý đơn hàng phía nhà cung cấp (phiếu IT #116, #117; migration 0094): danh sách đơn mua hàng gửi tới nhà cung cấp, trạng
// thái xử lý đơn do nhà cung cấp cập nhật (tt_ncc, khác trang_thai duyệt phía người mua), các lần thanh toán -> công nợ.
// Ai dùng: tài khoản nhà cung cấp (quyen_ncc.tai_khoan_ncc) chỉ thấy / sửa đơn có nha_cung_cap thuộc nhà cung cấp đã mở;
// admin công ty / super / Mod thấy mọi đơn của công ty (super không chọn công ty: mọi công ty). Người khác: 403.
// Route chỉ bản Go: GET /supplier-orders, GET /supplier-orders/:code, PATCH /supplier-orders/:code/status,
// POST /supplier-orders/:code/payments, DELETE /supplier-orders/:code/payments/:pid.

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const tblThanhToan = "thanh_toan_ncc"

// Trạng thái xử lý đơn phía nhà cung cấp (ck_purchase_orders_supplier_status).
const (
	ttnMoi = "Mới"
	ttnHuy = "Huỷ"
)

var ttnAll = []string{ttnMoi, "Đã xác nhận", "Đang giao", "Đã giao", ttnHuy}

const (
	msgSoNoAuth    = "Chỉ tài khoản nhà cung cấp và quản trị viên công ty xem được Quản lý đơn hàng"
	msgSoNoOrder   = "Không tìm thấy đơn hàng"
	msgSoStatus    = "Trạng thái đơn phải là một trong: Mới, Đã xác nhận, Đang giao, Đã giao, Huỷ"
	msgSoAmount    = "Số tiền thanh toán phải là số lớn hơn 0"
	msgSoOverpay   = "Số tiền vượt công nợ còn lại của đơn: "
	msgSoDate      = "Ngày thanh toán phải có dạng YYYY-MM-DD"
	msgSoNote      = "Ghi chú tối đa 500 ký tự"
	msgSoCancelled = "Đơn đã huỷ, không ghi nhận thanh toán"
	msgSoNoPay     = "Không tìm thấy lần thanh toán"
	msgSoMig       = "Chưa có bảng thanh toán đơn hàng (migration 0094_supplier_order_management). "
	msgSoNoCompany = "Đơn chưa gắn công ty, không ghi nhận thanh toán được"
)

// supplierBook: phần kho dữ liệu riêng của Quản lý đơn hàng (pgRepo cài); repo giả của test cũ không cài -> báo thiếu migration.
type supplierBook interface {
	AllPayments(ctx context.Context) ([]*omap.Map, error)
	PaymentsOf(ctx context.Context, maDon string) ([]*omap.Map, error)
	InsertPayment(ctx context.Context, row *omap.Map) (*omap.Map, error)
	DeletePayment(ctx context.Context, maDon string, id int64) (int, error)
}

func (r *pgRepo) AllPayments(ctx context.Context) ([]*omap.Map, error) {
	return r.docHet(ctx, tblThanhToan, "*", "")
}

func (r *pgRepo) PaymentsOf(ctx context.Context, maDon string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tblThanhToan, database.SelectOpt{Filter: database.Eq("ma_don", maDon), Order: "ngay_tra.asc,id.asc"})
}

func (r *pgRepo) InsertPayment(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, tblThanhToan, row))
}

func (r *pgRepo) DeletePayment(ctx context.Context, maDon string, id int64) (int, error) {
	rows, err := r.db.Remove(ctx, tblThanhToan, database.Eq("ma_don", maDon)+"&"+database.Eq("id", id))
	return len(rows), err
}

func (s *Service) book() (supplierBook, error) {
	if b, ok := s.repo.(supplierBook); ok {
		return b, nil
	}
	return nil, apperr.New(msgSoMig + apperr.HDMig)
}

// soScope: phạm vi xem của a. all = mọi đơn của công ty; open = nhà cung cấp đã mở (soNorm) khi !all.
type soScope struct {
	all    bool
	seller bool
	open   map[string]bool
}

func soNorm(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(s)), " "))
}

func (sc soScope) sees(ncc any) bool { return sc.all || sc.open[soNorm(jsval.S(ncc))] }

// soScopeOf: admin công ty / super / Mod -> mọi đơn; tài khoản nhà cung cấp -> đơn của nhà cung cấp đã mở; còn lại 403.
func (s *Service) soScopeOf(ctx context.Context, a *actor.Actor) (soScope, error) {
	if a == nil {
		return soScope{}, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if a.IsAdmin() || a.Mod {
		return soScope{all: true}, nil
	}
	rd, ok := s.access.(contracts.SupplierAccountReader)
	if !ok {
		return soScope{}, apperr.Forbidden(msgSoNoAuth)
	}
	seller, all, list, err := rd.SupplierAccountOf(ctx, a)
	if err != nil {
		return soScope{}, err
	}
	if !seller {
		return soScope{}, apperr.Forbidden(msgSoNoAuth)
	}
	sc := soScope{all: all, seller: true, open: map[string]bool{}}
	for _, x := range list {
		sc.open[soNorm(x)] = true
	}
	return sc, nil
}

// soOrder: đơn đọc được theo phạm vi; không có / ngoài phạm vi -> 404 (không lộ đơn của nhà cung cấp khác).
func (s *Service) soOrder(ctx context.Context, sc soScope, code string) (*omap.Map, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, apperr.NotFound(msgSoNoOrder)
	}
	h, err := s.repo.OrderByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if h == nil || !sc.sees(h.Val("nha_cung_cap")) {
		return nil, apperr.NotFound(msgSoNoOrder)
	}
	return h, nil
}

func soStatus(h *omap.Map) string {
	if t := jsval.S(h.Val("tt_ncc")); t != "" {
		return t
	}
	return ttnMoi
}

func soDate(v any) string {
	t := jsval.S(v)
	if len(t) >= 10 {
		return t[:10]
	}
	return t
}

// soHead: 1 dòng của danh sách; paid = tổng đã trả của đơn.
func soHead(h *omap.Map, paid float64) *omap.Map {
	total := jsval.Num0(h.Val("tong_cong"))
	st := soStatus(h)
	debt := 0.0
	if st != ttnHuy {
		debt = math.Max(0, total-paid)
	}
	pay := "Còn nợ"
	switch {
	case st == ttnHuy:
		pay = "Đã huỷ"
	case debt <= 0.5:
		pay = "Đã thanh toán"
	case paid > 0:
		pay = "Trả một phần"
	}
	return omap.Of("maDon", jsval.S(h.Val("ma_don")), "maDA", jsval.S(h.Val("ma_du_an")), "duAn", jsval.S(h.Val("ten_du_an")),
		"ncc", jsval.S(h.Val("nha_cung_cap")), "hangMuc", jsval.S(h.Val("hang_muc")), "ngayGui", jsval.S(h.Val("ngay_gui")),
		"soSp", jsval.Num0(h.Val("so_sp")), "tongTruocVat", jsval.Num0(h.Val("tong_truoc_vat")), "vat", jsval.Num0(h.Val("vat")),
		"tongCong", total, "trangThaiMua", jsval.S(h.Val("trang_thai")), "trangThai", st,
		"ngayCapNhat", jsval.S(h.Val("ngay_tt_ncc")), "nguoiCapNhat", jsval.S(h.Val("nguoi_tt_ncc")),
		"daTra", paid, "conNo", debt, "thanhToan", pay, "nguoiGui", jsval.S(h.Val("nguoi_gui")), "ghiChu", jsval.S(h.Val("ghi_chu")))
}

// SupplierOrders: GET /supplier-orders -> {orders, summary: {tongDon, doanhThu, daThu, congNo}, suppliers, statuses, seller}.
// Doanh thu / đã thu / công nợ không tính đơn Huỷ.
func (s *Service) SupplierOrders(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	sc, err := s.soScopeOf(ctx, a)
	if err != nil {
		return nil, err
	}
	b, err := s.book()
	if err != nil {
		return nil, err
	}
	heads, err := s.repo.AllOrders(ctx)
	if err != nil {
		return nil, err
	}
	pays, err := b.AllPayments(ctx)
	if err != nil {
		return nil, err
	}
	paid := map[string]float64{}
	for _, p := range pays {
		paid[jsval.S(p.Val("ma_don"))] += jsval.Num0(p.Val("so_tien"))
	}
	orders := []any{}
	seen := map[string]bool{}
	suppliers := []any{}
	var doanhThu, daThu, congNo float64
	for _, h := range heads {
		if !sc.sees(h.Val("nha_cung_cap")) {
			continue
		}
		row := soHead(h, paid[jsval.S(h.Val("ma_don"))])
		orders = append(orders, row)
		if n := jsval.S(h.Val("nha_cung_cap")); !seen[soNorm(n)] {
			seen[soNorm(n)] = true
			suppliers = append(suppliers, n)
		}
		if row.Val("trangThai") != ttnHuy {
			doanhThu += row.Val("tongCong").(float64)
			daThu += row.Val("daTra").(float64)
			congNo += row.Val("conNo").(float64)
		}
	}
	st := make([]any, len(ttnAll))
	for i, x := range ttnAll {
		st[i] = x
	}
	return omap.Of("orders", orders,
		"summary", omap.Of("tongDon", len(orders), "doanhThu", doanhThu, "daThu", daThu, "congNo", congNo),
		"suppliers", suppliers, "statuses", st, "seller", sc.seller), nil
}

// SupplierOrder: GET /supplier-orders/:code -> dòng danh sách + items + payments.
func (s *Service) SupplierOrder(ctx context.Context, a *actor.Actor, code string) (*omap.Map, error) {
	sc, err := s.soScopeOf(ctx, a)
	if err != nil {
		return nil, err
	}
	return s.soDetail(ctx, sc, code)
}

func (s *Service) soDetail(ctx context.Context, sc soScope, code string) (*omap.Map, error) {
	b, err := s.book()
	if err != nil {
		return nil, err
	}
	h, err := s.soOrder(ctx, sc, code)
	if err != nil {
		return nil, err
	}
	maDon := jsval.S(h.Val("ma_don"))
	dt, err := s.repo.OrderItems(ctx, maDon)
	if err != nil {
		return nil, err
	}
	ps, err := b.PaymentsOf(ctx, maDon)
	if err != nil {
		return nil, err
	}
	items := make([]any, len(dt))
	for i, r := range dt {
		items[i] = omap.Of("ma", jsval.S(r.Val("ma_sp")), "ten", jsval.S(r.Val("ten_sp")), "thuongHieu", jsval.S(r.Val("thuong_hieu")),
			"phong", jsval.S(r.Val("phong")), "dvt", jsval.S(r.Val("dvt")), "sl", jsval.Num0(r.Val("so_luong")),
			"donGia", jsval.Num0(r.Val("don_gia")), "thanhTien", jsval.Num0(r.Val("thanh_tien")), "hinhAnh", jsval.S(r.Val("hinh_anh")))
	}
	paid := 0.0
	pays := make([]any, len(ps))
	for i, p := range ps {
		amt := jsval.Num0(p.Val("so_tien"))
		paid += amt
		pays[i] = omap.Of("id", p.Val("id"), "soTien", amt, "ngay", soDate(p.Val("ngay_tra")), "ghiChu", jsval.S(p.Val("ghi_chu")),
			"nguoiTao", jsval.S(p.Val("nguoi_tao")), "ngayTao", jsval.S(p.Val("ngay_tao")))
	}
	return soHead(h, paid).Set("vatPct", jsval.Num0(h.Val("vat_pct"))).Set("items", items).Set("payments", pays), nil
}

// SetSupplierOrderStatus: PATCH /supplier-orders/:code/status {status} -> chi tiết đơn sau khi đổi.
func (s *Service) SetSupplierOrderStatus(ctx context.Context, a *actor.Actor, code string, status any) (*omap.Map, error) {
	sc, err := s.soScopeOf(ctx, a)
	if err != nil {
		return nil, err
	}
	st := strings.TrimSpace(jsval.S(status))
	ok := false
	for _, x := range ttnAll {
		if x == st {
			ok = true
		}
	}
	if !ok {
		return nil, apperr.BadRequest(msgSoStatus)
	}
	h, err := s.soOrder(ctx, sc, code)
	if err != nil {
		return nil, err
	}
	if err := s.repo.PatchOrder(ctx, h.Val("ma_don"), omap.Of("tt_ncc", st, "ngay_tt_ncc", s.now().UTC().Format(time.RFC3339),
		"nguoi_tt_ncc", a.U)); err != nil {
		return nil, err
	}
	return s.soDetail(ctx, sc, code)
}

// AddSupplierPayment: POST /supplier-orders/:code/payments {amount, date, note} -> chi tiết đơn. Không vượt công nợ còn lại.
func (s *Service) AddSupplierPayment(ctx context.Context, a *actor.Actor, code string, body any) (*omap.Map, error) {
	sc, err := s.soScopeOf(ctx, a)
	if err != nil {
		return nil, err
	}
	b, err := s.book()
	if err != nil {
		return nil, err
	}
	in := objOr(body)
	amt := qscore.ToNumber(in.Val("amount"))
	if math.IsNaN(amt) || math.IsInf(amt, 0) || amt <= 0 || amt > 1e15 {
		return nil, apperr.BadRequest(msgSoAmount)
	}
	amt = math.Round(amt)
	if amt <= 0 {
		return nil, apperr.BadRequest(msgSoAmount)
	}
	date := strings.TrimSpace(jsval.S(in.Val("date")))
	if date == "" {
		date = s.now().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, apperr.BadRequest(msgSoDate)
	}
	note := strings.TrimSpace(jsval.S(in.Val("note")))
	if len([]rune(note)) > 500 {
		return nil, apperr.BadRequest(msgSoNote)
	}
	err = s.tx(ctx, func(ctx context.Context) error {
		h, err := s.soOrder(ctx, sc, code)
		if err != nil {
			return err
		}
		if soStatus(h) == ttnHuy {
			return apperr.BadRequest(msgSoCancelled)
		}
		ct := jsval.S(h.Val("cong_ty_id"))
		if ct == "" {
			return apperr.BadRequest(msgSoNoCompany)
		}
		maDon := jsval.S(h.Val("ma_don"))
		ps, err := b.PaymentsOf(ctx, maDon)
		if err != nil {
			return err
		}
		paid := 0.0
		for _, p := range ps {
			paid += jsval.Num0(p.Val("so_tien"))
		}
		if rest := jsval.Num0(h.Val("tong_cong")) - paid; amt > rest+0.5 {
			return apperr.BadRequest(msgSoOverpay + strconv.FormatFloat(math.Max(0, math.Round(rest)), 'f', 0, 64))
		}
		_, err = b.InsertPayment(ctx, omap.Of("cong_ty_id", ct, "ma_don", maDon, "so_tien", amt, "ngay_tra", date, "ghi_chu", note,
			"nguoi_tao", a.U))
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.soDetail(ctx, sc, code)
}

// DeleteSupplierPayment: DELETE /supplier-orders/:code/payments/:pid -> chi tiết đơn (sửa nhầm khi ghi thanh toán).
func (s *Service) DeleteSupplierPayment(ctx context.Context, a *actor.Actor, code, pid string) (*omap.Map, error) {
	sc, err := s.soScopeOf(ctx, a)
	if err != nil {
		return nil, err
	}
	b, err := s.book()
	if err != nil {
		return nil, err
	}
	id, perr := strconv.ParseInt(strings.TrimSpace(pid), 10, 64)
	if perr != nil || id <= 0 {
		return nil, apperr.NotFound(msgSoNoPay)
	}
	h, err := s.soOrder(ctx, sc, code)
	if err != nil {
		return nil, err
	}
	n, err := b.DeletePayment(ctx, jsval.S(h.Val("ma_don")), id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, apperr.NotFound(msgSoNoPay)
	}
	return s.soDetail(ctx, sc, code)
}
