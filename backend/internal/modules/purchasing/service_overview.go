package purchasing

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Mua hàng ▸ đọc gộp cả công ty (chỉ bản Go, GET /purchase-overview): thay cho việc gọi từng dự án. Mỗi bảng đọc 1 lần vào bộ nhớ
// (gopRepo, gopLines) rồi chạy đúng phần dựng object + cắt giá (giaFor) của đường đọc từng dự án.

// dxMoiDuAn: số phiếu đề xuất tối đa ProposalsOfProject đọc của 1 dự án (ttAn xét đúng phạm vi đó).
const dxMoiDuAn = 300

// PurchaseOverview: {"orders": [...], "proposals": [...], "projects": [{maDA, ten, tenBanNhap}], "soDuAn": n} của công ty. Đơn / phiếu
// như GetPurchaseOrders / GetDeXuatList sau giaFor; đơn thêm khoá cuối maDA. Chưa có bảng đề xuất -> proposals = []. projects = dự án có
// đơn / phiếu mà người xem thấy ở GET /projects (cùng thứ tự), soDuAn = số dự án họ thấy ở đó; cả hai không tính mã bắt đầu "__".
// Quyền xem Mua hàng do route kiểm (accMW). Tài khoản nhà cung cấp: chỉ đơn / phiếu của dự án được thấy (chiDuAnThay).
func (s *Service) PurchaseOverview(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	g, err := s.docGop(ctx)
	if err != nil {
		return nil, err
	}
	thay, err := s.chiDuAnThay(ctx, a, g)
	if err != nil {
		return nil, err
	}
	v := *s
	v.repo = g
	if s.lines != nil { // chưa nối bộ đọc dòng: giữ nil để giaFor vẫn đóng
		v.lines = &gopLines{repo: s.repo, maDAs: g.maDAs()}
	}
	orders, err := v.donKemDong(ctx, g.orders)
	if err != nil {
		return nil, err
	}
	dxs, err := v.dxKemDong(ctx, g.dxs)
	if err != nil {
		return nil, err
	}
	// giaFor sửa tại chỗ: gộp 2 danh sách để luật, danh mục, dòng bóc tách chỉ đọc 1 lần
	if _, err := v.giaFor(ctx, a, append(append([]any{}, orders...), dxs...), nil); err != nil {
		return nil, err
	}
	for i, o := range orders {
		jsval.AsMap(o).Set("maDA", jsval.S(g.orders[i].Val("ma_du_an")))
	}
	projects, n := []any{}, 0
	for _, p := range thay {
		if strings.HasPrefix(p.MaDA, "__") {
			continue
		}
		n++
		if len(g.ordersDA[p.MaDA])+len(g.dxsDA[p.MaDA]) > 0 {
			projects = append(projects, omap.Of("maDA", p.MaDA, "ten", p.Ten, "tenBanNhap", p.TenBanNhap))
		}
	}
	return omap.Of("orders", orders, "proposals", dxs, "projects", projects, "soDuAn", n), nil
}

// chiDuAnThay: dự án người xem thấy ở GET /projects; người xem mặc định "Ẩn" theo thương hiệu -> bỏ đơn / phiếu của dự án không được thấy và loại không gắn
// dự án. API đọc từng dự án phải biết mã dự án (GET /projects đã giấu), đường gộp không có rào đó nên lọc ở đây.
func (s *Service) chiDuAnThay(ctx context.Context, a *actor.Actor, g *gopRepo) ([]contracts.ProjectBrief, error) {
	if s.projs == nil {
		return nil, apperr.New("Chưa nối bộ đọc dự án được thấy")
	}
	thay, supplier, err := s.projs.VisibleProjects(ctx, a)
	if err != nil || !supplier {
		return thay, err
	}
	mo := map[string]bool{}
	for _, p := range thay {
		mo[p.MaDA] = true
	}
	an := func(r *omap.Map) bool {
		da := jsval.S(r.Val("ma_du_an"))
		return da == "" || !mo[da]
	}
	g.orders = slices.DeleteFunc(slices.Clone(g.orders), an)
	g.dxs = slices.DeleteFunc(slices.Clone(g.dxs), an)
	return thay, nil
}

// gopRepo: Repository đọc từ bộ nhớ cho các hàm mà dựng object và giaFor gọi; hàm khác đi thẳng kho thật.
type gopRepo struct {
	Repository
	orders, dxs     []*omap.Map
	byMa            map[string]*omap.Map              // mã đơn -> đơn
	ordersDA, dxsDA map[string][]*omap.Map            // mã dự án -> đơn / phiếu
	items           map[string]map[string][]*omap.Map // bảng chi tiết -> mã đơn / phiếu -> dòng
}

func (s *Service) docGop(ctx context.Context) (*gopRepo, error) {
	g := &gopRepo{Repository: s.repo, byMa: map[string]*omap.Map{}, items: map[string]map[string][]*omap.Map{}}
	var err error
	if g.orders, err = s.repo.AllOrders(ctx); err != nil {
		return nil, err
	}
	if g.dxs, err = s.repo.AllProposals(ctx); err != nil {
		if !dxThieuBang(err) {
			return nil, err
		}
		g.dxs = nil
	}
	for _, o := range g.orders {
		if ma := o.Val("ma_don"); !jsval.IsNullish(ma) {
			g.byMa[jsval.ToString(ma)] = o
		}
	}
	g.ordersDA, g.dxsDA = gomTheo(g.orders, "ma_du_an"), gomTheo(g.dxs, "ma_du_an")
	if len(g.orders) > 0 {
		rows, err := s.repo.AllOrderItems(ctx)
		if err != nil {
			return nil, err
		}
		g.items[tblDonCT] = gomTheo(rows, "ma_don")
	}
	for _, d := range g.dxs {
		t := dxBang(d.Val("loai"))
		if g.items[t] != nil {
			continue
		}
		rows, err := s.repo.AllProposalItems(ctx, t)
		if err != nil {
			return nil, err
		}
		g.items[t] = gomTheo(rows, "ma_de_xuat")
	}
	return g, nil
}

// gomTheo: gom dòng theo giá trị cột col, giữ thứ tự; dòng không có giá trị thì bỏ (lọc eq không bao giờ khớp null).
func gomTheo(rows []*omap.Map, col string) map[string][]*omap.Map {
	out := map[string][]*omap.Map{}
	for _, r := range rows {
		if k := r.Val(col); !jsval.IsNullish(k) {
			out[jsval.ToString(k)] = append(out[jsval.ToString(k)], r)
		}
	}
	return out
}

func (g *gopRepo) OrdersOfProject(_ context.Context, maDA any) ([]*omap.Map, error) {
	return g.ordersDA[jsval.ToString(maDA)], nil
}

func (g *gopRepo) OrderItems(_ context.Context, maDon any) ([]*omap.Map, error) {
	return g.items[tblDonCT][jsval.ToString(maDon)], nil
}

func (g *gopRepo) OrderByCode(_ context.Context, maDon any) (*omap.Map, error) {
	return g.byMa[jsval.ToString(maDon)], nil
}

func (g *gopRepo) ProposalsOfProject(_ context.Context, maDA any) ([]*omap.Map, error) {
	ds := g.dxsDA[jsval.ToString(maDA)]
	return ds[:min(len(ds), dxMoiDuAn)], nil
}

func (g *gopRepo) ProposalItems(_ context.Context, table string, ma any) ([]*omap.Map, error) {
	return g.items[table][jsval.ToString(ma)], nil
}

// maDAs: mã các dự án có đơn / phiếu (bỏ trống, bỏ trùng; cắt khoảng trắng như btOf).
func (g *gopRepo) maDAs() []string {
	out, co := []string{}, map[string]bool{"": true}
	for _, rows := range [][]*omap.Map{g.orders, g.dxs} {
		for _, r := range rows {
			if da := jsval.Trim(jsval.S(r.Val("ma_du_an"))); !co[da] {
				co[da] = true
				out = append(out, da)
			}
		}
	}
	return out
}

// gopLines: contracts.LineReader cho giaFor - lần gọi đầu đọc dòng bóc tách của mọi dự án maDAs trong 1 lượt (người xem không có
// luật theo người tạo / nhà cung cấp thì không bao giờ gọi). Chỉ có các khoá mà owner_scope.go dùng, giá trị như lineToObj.
type gopLines struct {
	repo  Repository
	maDAs []string
	byDA  map[string][]any
}

func (l *gopLines) GetLines(ctx context.Context, maDA any) ([]any, error) {
	if l.byDA == nil {
		rows, err := l.repo.LinesOfProjects(ctx, l.maDAs)
		if err != nil {
			return nil, err
		}
		l.byDA = map[string][]any{}
		for _, r := range rows {
			da, st := jsval.ToString(r.Val("ma_du_an")), jsval.S
			l.byDA[da] = append(l.byDA[da], omap.Of("maSP", st(r.Val("ma_sp")), "ten", st(r.Val("ten_sp")),
				"thuongHieu", st(r.Val("thuong_hieu")), "ncc", st(r.Val("nha_cung_cap")), "dvt", strOr(r.Val("dvt"), "Cái"),
				"extra", r.Val("extra")))
		}
	}
	return l.byDA[jsval.ToString(maDA)], nil
}
