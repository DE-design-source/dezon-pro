package assistant

// Công cụ CHỈ ĐỌC của tab Dự án và danh mục cài đặt QS: projectDetail (chi tiết 1 dự án: giai đoạn, tiến độ, ngày, bản nháp,
// nhân sự phụ trách, số tài liệu), listSuppliers (Nhà cung cấp), listDesigners (Đơn vị thiết kế), companyInfo (Công ty, chỉ super).
// Không bao giờ gửi liên hệ (SĐT / email / địa chỉ / MST / ngân hàng / người đại diện), link file, số tiền: chỉ chép khoá trong
// danh sách trắng. Helper riêng có tiền tố ms (master) để không trùng tên với file khác.

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

const (
	msMaxDraft = 10 // bản nháp tối đa liệt kê trong projectDetail
	msMaxName  = 10 // tên tối đa mỗi danh sách con (nhân sự, nhóm hàng, nhà phân phối, thương hiệu...)
)

func init() {
	projTabs := []string{"duan", "dsduan", "dash"}
	register(toolSpec{Name: "projectDetail", Tabs: projTabs, Show: projTabs, NoTab: noProjTab,
		Desc: "Chi tiết 1 dự án ở tab Dự án: giai đoạn, % tiến độ, ngày tạo / cập nhật, các bản nháp cùng dự án, nhân sự phụ trách " +
			"(quản lý / điều phối / thực hiện), kiến trúc sư / studio / nhà thầu, số ảnh công trình và số file BOQ. Không có tiền.",
		Params: obj(nil, map[string]*gemini.Schema{"projectCode": str("Mã dự án; trống = dự án đang mở")}),
		Run:    msProjectDetail})
	register(toolSpec{Name: "listSuppliers", Tabs: []string{"dsncc"}, Show: []string{"dsncc", "sanpham"},
		Desc: "Danh sách nhà cung cấp (thương hiệu) trong danh mục sản phẩm: tên, số sản phẩm, nhóm hàng chính, nhà phân phối. " +
			"Không có thông tin liên hệ, không có giá.",
		Params: obj(nil, map[string]*gemini.Schema{
			"q":     str("Từ khoá trong tên thương hiệu / nhóm hàng / nhà phân phối"),
			"limit": integer("Số nhà cung cấp tối đa, 1-40, mặc định 20")}),
		Run: msListSuppliers})
	register(toolSpec{Name: "listDesigners", Tabs: []string{"dsntk"}, Show: []string{"dsntk", "duan", "dsduan"},
		Desc: "Danh sách đơn vị thiết kế (kiến trúc sư, studio): tên, loại, số dự án, có hồ sơ không, khu vực, phong cách. " +
			"Không có thông tin liên hệ.",
		Params: obj(nil, map[string]*gemini.Schema{
			"q":     str("Từ khoá trong tên / studio / khu vực"),
			"loai":  &gemini.Schema{Type: gemini.TypeString, Description: "Loại, mặc định tat_ca", Format: "enum", Enum: []string{"tat_ca", "kts", "studio"}},
			"limit": integer("Số mục tối đa, 1-40, mặc định 20")}),
		Run: msListDesigners})
	register(toolSpec{Name: "companyInfo", Tabs: []string{"congty"},
		Desc:   "Thông tin công ty đang làm việc (Cài đặt > Công ty): tên, mã, tính năng bật, giới hạn tài khoản, hạn dùng, màu chính.",
		Params: nil,
		Run:    msCompanyInfo})
}

// ───────────── projectDetail ─────────────

// msMail: địa chỉ email trong chữ tự do.
var msMail = regexp.MustCompile(`[\w.+-]+@[\w-]+(\.[\w-]+)+`)

// msProjFields: khoá dự án được gửi (projects/model.go projMap); không có diaChi, sdt, linkDezon, maBaoGia, tên bản nháp.
var msProjFields = []string{"maDA", "ten", "khachHang", "trangThai", "tienDo", "loaiHinh", "phanKhuc", "nenTang", "quyMo", "tongDT",
	"dtBaoGia", "nhuCau", "hienTrang", "kienTrucSu", "studio", "nhomThietKe", "nhaThauThiCong", "namHoanThien", "ghiChu", "ngayTao", "capNhat"}

// msAdvFields: trường "Thông tin nâng cao" (ProjectDetail.jsx INFO_ROWS): bị bỏ cả khi mục dsduan/infoAdv bị bỏ xem.
var msAdvFields = []string{"khachHang", "phanKhuc", "nenTang", "quyMo", "tongDT", "dtBaoGia", "trangThai", "tienDo"}

// msGiaiDoan: các giai đoạn dự án theo thứ tự (lib/dashModel.js TT_DU_AN).
var msGiaiDoan = []string{"Đang báo giá", "Đang thực hiện", "Đã thực hiện"}

// msTtChuan: trạng thái bản nháp -> giai đoạn (ttChuan_ của dashModel.js): "Hoàn thành" = Đã thực hiện, lạ / trống = Đang báo giá.
func msTtChuan(v any) int {
	s := strings.TrimSpace(jsval.S(v))
	if s == "Hoàn thành" {
		s = "Đã thực hiện"
	}
	for i, g := range msGiaiDoan {
		if g == s {
			return i
		}
	}
	return 0
}

// msDrafts: các bản nháp cùng dự án với p (cùng tên, không phân biệt hoa thường; projectGroups của dashModel.js), xếp theo ngày tạo.
func msDrafts(ctx context.Context, t *turn, p *omap.Map) ([]*omap.Map, error) {
	self := []*omap.Map{p}
	if t.s.projList == nil {
		return self, nil
	}
	rows, err := memo(t, "ms|projects", func() ([]any, error) { return t.s.projList.GetProjectsFor(ctx, t.a) })
	if err != nil {
		return nil, err
	}
	key := func(m *omap.Map) string {
		ten := strings.TrimSpace(jsval.S(m.Val("ten")))
		if ten == "" {
			ten = "(Chưa đặt tên)"
		}
		return strings.ToLower(ten)
	}
	k := key(p)
	var out []*omap.Map
	for _, r := range rows {
		if m := jsval.AsMap(r); m != nil && key(m) == k {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return self, nil
	}
	sort.SliceStable(out, func(i, j int) bool { return jsval.S(out[i].Val("ngayTao")) < jsval.S(out[j].Val("ngayTao")) })
	return out, nil
}

// msNames: danh sách tên đăng nhập (chữ), cắt msMaxName.
func msNames(v any) []any {
	out := []any{}
	for _, x := range jsval.AsArray(v) {
		if s := clean(strings.TrimSpace(jsval.S(x)), 64); s != "" && len(out) < msMaxName {
			out = append(out, s)
		}
	}
	return out
}

// msPhuTrach: nhân sự phụ trách {quanLy, dieuPhoi, thucHien} từ daPhuTrach của công ty (khoá = mã bản nháp đầu; bản cũ là mảng
// = quản lý, như ptRoles_ của ptStore.js). Chưa giao -> nil.
func msPhuTrach(v any) *omap.Map {
	var ql, dp, th any
	if arr := jsval.AsArray(v); arr != nil {
		ql = arr
	} else if m := jsval.AsMap(v); m != nil {
		ql, dp, th = m.Val("ql"), m.Val("dp"), m.Val("th")
	} else {
		return nil
	}
	o := omap.New()
	for _, kv := range [][2]any{{"quanLy", ql}, {"dieuPhoi", dp}, {"thucHien", th}} {
		if n := msNames(kv[1]); len(n) > 0 {
			o.Set(kv[0].(string), n)
		}
	}
	if o.Len() == 0 {
		return nil
	}
	return o
}

func msProjectDetail(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code := projectArg(t, args)
	p, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	o := whitelist(p, msProjFields...)
	// chữ tự do (ghi chú, nhu cầu, hiện trạng) có thể chứa số điện thoại / tài khoản của khách: che dãy số dài như phiếu yêu cầu sửa
	for _, k := range []string{"ghiChu", "nhuCau", "hienTrang"} {
		if s, ok := o.Val(k).(string); ok {
			o.Set(k, msMail.ReplaceAllString(prjMask(s), "(đã ẩn email)"))
		}
	}
	adv := !itemOff(ctx, t, "dsduan", "infoAdv")
	if !adv {
		for _, k := range msAdvFields {
			o.Delete(k)
		}
	}
	drafts, err := msDrafts(ctx, t, p)
	if err != nil {
		return nil, err
	}
	if adv {
		gd := 0
		for _, d := range drafts {
			gd = max(gd, msTtChuan(d.Val("trangThai")))
		}
		o.Set("giaiDoan", msGiaiDoan[gd])
	}
	if len(drafts) > 1 {
		list := []any{}
		for _, d := range drafts {
			if len(list) >= msMaxDraft {
				break
			}
			b := whitelist(d, "maDA", "ngayTao", "capNhat")
			if adv {
				b.Set("trangThai", txt(d.Val("trangThai")))
			}
			list = append(list, b)
		}
		o.Set("soBanNhap", float64(len(drafts)))
		o.Set("banNhap", list)
	}
	cty, err := projDataOf(ctx, t, "__cty")
	if err != nil {
		return nil, err
	}
	if pt := msPhuTrach(jsval.AsMap(cty.Val("daPhuTrach")).Val(jsval.S(drafts[0].Val("maDA")))); pt != nil {
		o.Set("phuTrach", pt)
	} else {
		o.Set("phuTrach", "Chưa giao nhân sự phụ trách")
	}
	pd, err := projDataOf(ctx, t, code)
	if err != nil {
		return nil, err
	}
	tl := omap.New()
	if !itemOff(ctx, t, "dsduan", "tabImg") {
		tl.Set("soAnhCongTrinh", float64(len(jsval.AsArray(pd.Val("anhDuAn")))))
	}
	if !itemOff(ctx, t, "dsduan", "tabBoq") {
		tl.Set("soFileBoq", float64(len(jsval.AsArray(pd.Val("boqFiles")))))
	}
	if tl.Len() > 0 {
		o.Set("taiLieu", tl)
	}
	return o, nil
}

// ───────────── listSuppliers ─────────────

// msCount: đếm theo tên (giữ tên gặp đầu tiên), xếp giảm dần rồi theo tên; cắt msMaxName.
type msCount struct {
	n    map[string]int
	name map[string]string
}

func newMsCount() *msCount { return &msCount{n: map[string]int{}, name: map[string]string{}} }

func (c *msCount) add(v string) {
	v = strings.TrimSpace(v)
	if v == "" {
		return
	}
	k := qscore.Normalize(v)
	if _, ok := c.name[k]; !ok {
		c.name[k] = clean(v, maxStr)
	}
	c.n[k]++
}

func (c *msCount) top() []any {
	keys := make([]string, 0, len(c.n))
	for k := range c.n {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if c.n[keys[i]] != c.n[keys[j]] {
			return c.n[keys[i]] > c.n[keys[j]]
		}
		return keys[i] < keys[j]
	})
	out := []any{}
	for _, k := range keys {
		if len(out) >= msMaxName {
			break
		}
		out = append(out, c.name[k])
	}
	return out
}

func (c *msCount) hay() string {
	var b strings.Builder
	for k := range c.n {
		b.WriteString(k)
		b.WriteByte(' ')
	}
	return b.String()
}

type msSup struct {
	ten     string
	sp      int
	hm, ncc *msCount
}

func msListSuppliers(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	dn := t.s.spDenied(ctx, t)
	if dn["thuongHieu"] {
		return errRes("Thương hiệu sản phẩm bị ẩn theo quyền, không lập được danh sách nhà cung cấp"), nil
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	sup := map[string]*msSup{}
	var order []string
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		an := anSet(p)
		ten := strings.TrimSpace(jsval.S(p.Val("thuongHieu")))
		if an["thuongHieu"] || ten == "" {
			continue
		}
		k := qscore.Normalize(ten)
		o := sup[k]
		if o == nil {
			o = &msSup{ten: clean(ten, maxStr), hm: newMsCount(), ncc: newMsCount()}
			sup[k] = o
			order = append(order, k)
		}
		o.sp++
		if !dn["hangMuc"] && !an["hangMuc"] {
			o.hm.add(jsval.S(p.Val("hangMuc")))
		}
		if !dn["ncc"] && !an["ncc"] {
			o.ncc.add(jsval.S(p.Val("ncc")))
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := sup[order[i]], sup[order[j]]
		if a.sp != b.sp {
			return a.sp > b.sp
		}
		return order[i] < order[j]
	})
	cty, err := projDataOf(ctx, t, "__cty")
	if err != nil {
		return nil, err
	}
	info := jsval.AsMap(cty.Val("nccInfo"))
	hoSo := map[string]*omap.Map{}
	if info != nil {
		info.Each(func(k string, v any) {
			if m := jsval.AsMap(v); m != nil {
				hoSo[qscore.Normalize(k)] = m
			}
		})
	}
	ws := words(argStr(args, "q"))
	list := []any{}
	for _, k := range order {
		o := sup[k]
		if !matchAll(ws, k+" "+o.hm.hay()+" "+o.ncc.hay()) {
			continue
		}
		m := omap.Of("ten", o.ten, "soSanPham", float64(o.sp))
		if !dn["hangMuc"] {
			m.Set("nhomHang", o.hm.top())
		}
		if !dn["ncc"] && !itemOff(ctx, t, "dsncc", "tabDist") {
			m.Set("nhaPhanPhoi", o.ncc.top())
		}
		if h := hoSo[k]; h != nil {
			m.Set("coHoSo", true)
			if xx := txt(h.Val("xuatXu")); xx != "" {
				m.Set("xuatXu", xx)
			}
		}
		list = append(list, m)
	}
	res := fitRows("suppliers", list, argInt(args, "limit", 20, 1, maxRows))
	res.Set("tongSanPham", float64(len(rows)))
	return res, nil
}

// ───────────── listDesigners ─────────────

// msNtkFields: khoá hồ sơ đơn vị thiết kế được gửi (DesignerPage.jsx HS_GROUPS / HS_CHIPS); KHÔNG có nhóm Liên hệ (dienThoai,
// zalo, email, website, diaChi), mst, tenPhapLy, daiDien, chungChi, mạng xã hội, ảnh.
var msNtkFields = []string{"chucDanh", "studio", "namKN", "namTL", "nhanSu", "khuVuc"}

var msNtkChips = []string{"phongCach", "loaiCT", "phanKhuc"}

type msNtk struct {
	loai, ten string
	duAn      map[string]bool
	hs        *omap.Map
	brands    map[string]bool
}

func msLoai(v any) string {
	switch n := qscore.Normalize(jsval.S(v)); {
	case n == "KTS" || strings.Contains(n, "KIEN TRUC"):
		return "kts"
	case n == "STUDIO" || strings.Contains(n, "CONG TY"):
		return "studio"
	}
	return ""
}

func msListDesigners(ctx context.Context, t *turn, args map[string]any) (any, error) {
	loai := argStr(args, "loai")
	if loai != "kts" && loai != "studio" {
		loai = ""
	}
	subOn := map[string]bool{"kts": !itemOff(ctx, t, "dsntk", "tabKts"), "studio": !itemOff(ctx, t, "dsntk", "tabStudio")}
	all := map[string]*msNtk{}
	var order []string
	get := func(l, ten string) *msNtk {
		ten = strings.TrimSpace(ten)
		if ten == "" || !subOn[l] || (loai != "" && l != loai) {
			return nil
		}
		k := l + "|" + qscore.Normalize(ten)
		o := all[k]
		if o == nil {
			o = &msNtk{loai: l, ten: clean(ten, maxStr), duAn: map[string]bool{}, brands: map[string]bool{}}
			all[k] = o
			order = append(order, k)
		}
		return o
	}
	cty, err := projDataOf(ctx, t, "__cty")
	if err != nil {
		return nil, err
	}
	for _, x := range jsval.AsArray(cty.Val("ntkInfo")) {
		h := jsval.AsMap(x)
		if h == nil {
			continue
		}
		if o := get(jsval.S(h.Val("loai")), jsval.S(h.Val("ten"))); o != nil {
			o.hs = h
		}
	}
	if t.s.projList != nil {
		rows, err := memo(t, "ms|projects", func() ([]any, error) { return t.s.projList.GetProjectsFor(ctx, t.a) })
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			p := jsval.AsMap(r)
			if p == nil {
				continue
			}
			g := strings.ToLower(strings.TrimSpace(jsval.S(p.Val("ten"))))
			for _, f := range [][2]string{{"kts", "kienTrucSu"}, {"studio", "studio"}} {
				if o := get(f[0], jsval.S(p.Val(f[1]))); o != nil {
					o.duAn[g] = true
				}
			}
		}
	}
	if info := jsval.AsMap(cty.Val("nccInfo")); info != nil {
		info.Each(func(brand string, v any) {
			for _, x := range jsval.AsArray(jsval.AsMap(v).Val("doiTac")) {
				d := jsval.AsMap(x)
				if d == nil {
					continue
				}
				if o := get(msLoai(d.Val("loai")), jsval.S(d.Val("ten"))); o != nil {
					o.brands[clean(brand, maxStr)] = true
				}
			}
		})
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := all[order[i]], all[order[j]]
		if len(a.duAn) != len(b.duAn) {
			return len(a.duAn) > len(b.duAn)
		}
		return order[i] < order[j]
	})
	dgOn := !itemOff(ctx, t, "dsntk", "danhGia")
	ws := words(argStr(args, "q"))
	list := []any{}
	for _, k := range order {
		o := all[k]
		m := omap.Of("ten", o.ten, "loai", map[string]string{"kts": "Kiến trúc sư", "studio": "Studio"}[o.loai],
			"soDuAn", float64(len(o.duAn)), "coHoSo", o.hs != nil)
		hay := o.ten
		if o.hs != nil {
			h := whitelist(o.hs, msNtkFields...)
			h.Each(func(k string, v any) { m.Set(k, v) })
			hay += " " + jsval.S(h.Val("studio")) + " " + jsval.S(h.Val("khuVuc"))
			for _, c := range msNtkChips {
				if n := msNames(o.hs.Val(c)); len(n) > 0 {
					m.Set(c, n)
				}
			}
			if f, ok := num(o.hs.Val("danhGia")); dgOn && ok && f > 0 {
				m.Set("danhGia", f)
			}
		}
		if len(o.brands) > 0 {
			b := make([]string, 0, len(o.brands))
			for x := range o.brands {
				b = append(b, x)
			}
			sort.Strings(b)
			if len(b) > msMaxName {
				b = b[:msMaxName]
			}
			arr := make([]any, len(b))
			for i, x := range b {
				arr[i] = x
			}
			m.Set("doiTacThuongHieu", arr)
		}
		if !matchAll(ws, qscore.Normalize(hay)) {
			continue
		}
		list = append(list, m)
	}
	return fitRows("designers", list, argInt(args, "limit", 20, 1, maxRows)), nil
}

// ───────────── companyInfo ─────────────

func msCompanyInfo(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.s.company == nil {
		return errRes("Chưa có dữ liệu công ty"), nil
	}
	id := tenant.TenantID(ctx)
	if !jsval.Truthy(id) {
		return errRes("Chưa chọn công ty: hãy chọn công ty đang xem rồi hỏi lại"), nil
	}
	ct, err := t.s.company.GetCongTy(ctx, id)
	if err != nil {
		return nil, err
	}
	if ct == nil {
		return errRes("Không tìm thấy công ty"), nil
	}
	// Không gửi: id, logoUrl (link), email, sdt, ghiChu (ghi chú nội bộ của quản trị hệ thống).
	o := whitelist(ct, "ten", "ma", "mauChinh", "gioiHanUser", "active", "hanDung", "ngayTao", "dungSpDezon")
	tn := []any{}
	for _, x := range jsval.AsArray(ct.Val("tinhNang")) {
		if s := clean(strings.TrimSpace(jsval.S(x)), 64); s != "" && len(tn) < maxRows {
			tn = append(tn, s)
		}
	}
	o.Set("tinhNang", tn)
	o.Set("hetHan", t.s.company.HetHan(ct))
	return o, nil
}
