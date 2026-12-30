package quoterequests

import (
	"context"
	"errors"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const (
	tblReq  = "yeu_cau_bao_gia"
	tblItem = "yeu_cau_bao_gia_dong"

	// supplierReqCols: cột bên nhận cần, không có mã dự án và lô gửi.
	supplierReqCols = "id,cong_ty_id,ten_du_an,ncc_id,ten_ncc,loi_nhan,han,trang_thai,dong_boi,ly_do,nguoi_tao,ten_nguoi_tao,ngay_tao,xem_luc," +
		"bao_gia_luc,vat_pct,giao_hang,hieu_luc,ghi_chu_ncc,tam_tinh,phien_ban,cot_gui"
	itemCols         = "id,yeu_cau_id,thu_tu,dong_id,hang_muc,ma_sp,ten_sp,thuong_hieu,mo_ta,kich_thuoc,hinh_anh,dvt,so_luong,loai,tang,phong,ma_so_ban_ve,thong_so,don_gia,ghi_chu_ncc,gia_gui,ncc_them,so_luong_ncc,khong_bao_gia"
	supplierItemCols = "id,yeu_cau_id,thu_tu,hang_muc,ma_sp,ten_sp,thuong_hieu,mo_ta,kich_thuoc,hinh_anh,dvt,so_luong,loai,tang,phong,ma_so_ban_ve,thong_so,don_gia,ghi_chu_ncc,gia_gui,ncc_them,so_luong_ncc,khong_bao_gia"
	senderCountCols  = "id,yeu_cau_id,don_gia,dong_id,hang_muc,ma_sp,ten_sp,dvt,thuong_hieu,ncc_them,khong_bao_gia"
	countCols        = "id,yeu_cau_id,don_gia,khong_bao_gia"

	newestFirst = "ngay_tao.desc,id.desc"
	itemOrder   = "yeu_cau_id.asc,thu_tu.asc,id.asc"
)

var errNoSupplier = errors.New("quoterequests: thiếu công ty nhà cung cấp của phiên")

type pgRepo struct{ db *database.DB }

// NewRepository: Repository trên tầng dữ liệu chung.
func NewRepository(db *database.DB) Repository { return &pgRepo{db: db} }

func first(rows []*omap.Map, err error) (*omap.Map, error) {
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func inList(col string, ids []string) string {
	out := make([]string, len(ids))
	for i, x := range ids {
		out[i] = jsval.EncodeURIComponent(x)
	}
	return col + "=in.(" + strings.Join(out, ",") + ")"
}

func strs(ids []any) []string {
	out := make([]string, len(ids))
	for i, x := range ids {
		out[i] = jsval.Str(x)
	}
	return out
}

func (r *pgRepo) Requests(ctx context.Context, all bool) ([]*omap.Map, error) {
	// NoScope khi all: super không "xem như" thấy yêu cầu của mọi công ty (allCompanies)
	rows, err := r.db.Select(ctx, tblReq, database.SelectOpt{Order: newestFirst, Limit: qscore.LIM, NoScope: all})
	return qscore.ChamTran(rows, qscore.LIM, "Yêu cầu báo giá"), err
}

func (r *pgRepo) Request(ctx context.Context, id string, lock, all bool) (*omap.Map, error) {
	// NoScope khi all: như Requests; mọi việc sau đó chạy trong ngữ cảnh công ty của dòng này (ownerCtx)
	return first(r.db.Select(ctx, tblReq, database.SelectOpt{Filter: database.Eq("id", id), Limit: 1, Lock: lock, NoScope: all}))
}

func (r *pgRepo) Items(ctx context.Context, reqIDs []any, full, all bool) ([]*omap.Map, error) {
	if len(reqIDs) == 0 {
		return []*omap.Map{}, nil
	}
	// NoScope khi all: dòng của các yêu cầu vừa đọc bằng Requests(all)
	o := database.SelectOpt{Select: senderCountCols, Filter: inList("yeu_cau_id", strs(reqIDs)), NoScope: all}
	if full {
		o.Select, o.Order = itemCols, itemOrder
	}
	return r.db.Select(ctx, tblItem, o)
}

func (r *pgRepo) InsertRequest(ctx context.Context, row *omap.Map) (*omap.Map, error) {
	return first(r.db.InsertOne(ctx, tblReq, row))
}

func (r *pgRepo) InsertItems(ctx context.Context, rows []*omap.Map) error {
	_, err := r.db.Insert(ctx, tblItem, rows)
	return err
}

func (r *pgRepo) UpdateRequest(ctx context.Context, id string, patch *omap.Map) (*omap.Map, error) {
	return first(r.db.Update(ctx, tblReq, database.Eq("id", id), patch))
}

func (r *pgRepo) RemoveRequest(ctx context.Context, id string) error {
	_, err := r.db.Remove(ctx, tblReq, database.Eq("id", id))
	return err
}

// ───────────── Bên nhận ─────────────

// ofSupplier: điều kiện công ty nhận bắt buộc của mọi truy vấn NoScope bên nhận.
func ofSupplier(ncc, filter string) (string, error) {
	if ncc == "" {
		return "", errNoSupplier
	}
	f := database.Eq("ncc_id", ncc)
	if filter != "" {
		f = filter + "&" + f
	}
	return f, nil
}

func (r *pgRepo) SupplierRequests(ctx context.Context, ncc string) ([]*omap.Map, error) {
	f, err := ofSupplier(ncc, "")
	if err != nil {
		return nil, err
	}
	// NoScope: yêu cầu thuộc công ty gửi, nhà cung cấp là công ty khác; điều kiện ncc_id = công ty của phiên (ofSupplier)
	rows, err := r.db.Select(ctx, tblReq, database.SelectOpt{Select: supplierReqCols, Filter: f, Order: newestFirst, Limit: qscore.LIM, NoScope: true})
	return qscore.ChamTran(rows, qscore.LIM, "Yêu cầu báo giá của nhà cung cấp"), err
}

func (r *pgRepo) SupplierRequest(ctx context.Context, ncc, id string, lock bool) (*omap.Map, error) {
	f, err := ofSupplier(ncc, database.Eq("id", id))
	if err != nil {
		return nil, err
	}
	// NoScope: như SupplierRequests, điều kiện ncc_id = công ty của phiên (ofSupplier)
	return first(r.db.Select(ctx, tblReq, database.SelectOpt{Select: supplierReqCols, Filter: f, Limit: 1, Lock: lock, NoScope: true}))
}

func (r *pgRepo) SupplierItems(ctx context.Context, ncc string, reqIDs []any, full bool) ([]*omap.Map, error) {
	if ncc == "" {
		return nil, errNoSupplier
	}
	if len(reqIDs) == 0 {
		return []*omap.Map{}, nil
	}
	o := database.SelectOpt{Select: countCols, Filter: inList("yeu_cau_id", strs(reqIDs)),
		NoScope: true} // NoScope: bảng con lọc theo công ty gửi; reqIDs đều là yêu cầu vừa đọc theo ncc_id của phiên
	if full {
		o.Select, o.Order = supplierItemCols, itemOrder
	}
	return r.db.Select(ctx, tblItem, o)
}

func (r *pgRepo) SupplierUpdate(ctx context.Context, ncc, id string, patch *omap.Map) (*omap.Map, error) {
	f, err := ofSupplier(ncc, database.Eq("id", id))
	if err != nil {
		return nil, err
	}
	// NoScope: như SupplierRequests, điều kiện ncc_id = công ty của phiên (ofSupplier)
	return first(r.db.Update(ctx, tblReq, f, patch, database.Opt{NoScope: true}))
}

func (r *pgRepo) SupplierUpdateItem(ctx context.Context, ncc, reqID string, itemID any, patch *omap.Map) error {
	if ncc == "" {
		return errNoSupplier
	}
	// NoScope: như SupplierItems; yêu cầu reqID đã khoá theo ncc_id của phiên, dòng phải thuộc đúng yêu cầu đó
	_, err := r.db.Update(ctx, tblItem, database.Eq("id", itemID)+"&"+database.Eq("yeu_cau_id", reqID), patch, database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) SupplierInsertItems(ctx context.Context, ncc, reqID string, rows []*omap.Map) error {
	own, err := r.SupplierRequest(ctx, ncc, reqID, false)
	if err != nil {
		return err
	}
	if own == nil {
		return errNotFound
	}
	for _, x := range rows {
		x.Set("yeu_cau_id", own.Val("id"))
	}
	// NoScope: như SupplierItems; dòng mới gắn vào yêu cầu vừa đọc theo ncc_id của phiên
	_, err = r.db.Insert(ctx, tblItem, rows, database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) SupplierRemoveItems(ctx context.Context, ncc, reqID string, itemIDs []any) error {
	if ncc == "" {
		return errNoSupplier
	}
	if len(itemIDs) == 0 {
		return nil
	}
	// NoScope: như SupplierUpdateItem; chỉ dòng do nhà cung cấp thêm
	_, err := r.db.Remove(ctx, tblItem, inList("id", strs(itemIDs))+"&"+database.Eq("yeu_cau_id", reqID)+"&ncc_them=eq.true", database.Opt{NoScope: true})
	return err
}

func (r *pgRepo) MarkViewed(ctx context.Context, ncc, id, at string) error {
	f, err := ofSupplier(ncc, database.Eq("id", id)+"&xem_luc=is.null")
	if err != nil {
		return err
	}
	// NoScope: như SupplierRequests, điều kiện ncc_id = công ty của phiên (ofSupplier)
	_, err = r.db.Update(ctx, tblReq, f, omap.Of("xem_luc", at), database.Opt{NoScope: true})
	return err
}

// ───────────── Danh bạ ─────────────

func (r *pgRepo) Suppliers(ctx context.Context) ([]*omap.Map, error) {
	// NoScope: danh bạ công ty nhà cung cấp đang hoạt động để chọn người nhận, không trả ra ngoài gì khác mã và tên
	return r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ten,han_dung,trang_thai_dk",
		Filter: database.Eq("phan_loai", contracts.CompanyTypeNcc) + "&active=eq.true", Order: "ten.asc,id.asc", NoScope: true})
}

func (r *pgRepo) ActiveUsers(ctx context.Context, companyIDs []string) ([]*omap.Map, error) {
	if len(companyIDs) == 0 {
		return []*omap.Map{}, nil
	}
	// NoScope: đếm tài khoản / báo chuông cho công ty nhà cung cấp nhận yêu cầu; điều kiện công ty tường minh, chỉ mã
	return r.db.Select(ctx, "users", database.SelectOpt{Select: "id,cong_ty_id", Filter: inList("cong_ty_id", companyIDs) + "&active=eq.true",
		Order: "id.asc", NoScope: true})
}

func (r *pgRepo) User(ctx context.Context, id string) (*omap.Map, error) {
	if id == "" {
		return nil, nil
	}
	// NoScope: người đang gọi (super xem công ty khác) hoặc người đã gửi yêu cầu; điều kiện theo id
	return first(r.db.Select(ctx, "users", database.SelectOpt{Select: "id,username,ho_ten,role,active,cong_ty_id", Filter: database.Eq("id", id), Limit: 1, NoScope: true}))
}

func (r *pgRepo) CompanyNames(ctx context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	if len(ids) == 0 {
		return out, nil
	}
	// NoScope: tên công ty gửi hiện cho nhà cung cấp nhận yêu cầu; điều kiện theo id lấy từ yêu cầu
	rows, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ten", Filter: inList("id", ids), NoScope: true})
	for _, x := range rows {
		out[jsval.Str(x.Val("id"))] = jsval.Str(x.Val("ten"))
	}
	return out, err
}
