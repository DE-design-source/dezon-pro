package assistant

// Công cụ ĐỀ XUẤT ghi nhóm Dự án (proposal.go): proposeProjectUpdate = sửa thông tin của dự án đang mở, đúng luồng nút "Sửa thông
// tin / Yêu cầu sửa" của trang chi tiết dự án (ProjectDetail.jsx -> api.requestProjectEdit, projects/service_edit_requests.go):
// người duyệt (admin / super / quyền da_duyet) thì lưu thẳng, người khác thì tạo phiếu chờ duyệt - máy chủ tự quyết lúc ghi.
// Quyền như giao diện: Sửa ở QS > Dự án hoặc Danh sách dự án (accProjTab của projects); mục "Thông tin nâng cao" (dsduan/infoAdv)
// bị bỏ thì không đề xuất các trường nâng cao; VAT theo itemLocked (vatItems) của projects. Không đề xuất trường liên hệ / nội bộ
// (sdt, diaChi, linkDezon, maBaoGia) và KHÔNG có đề xuất xoá dự án (làm trên giao diện).

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// daField: 1 trường dự án được đề xuất sửa: khoá client (projects/model.go projMap), nhãn (ProjectDetail.jsx), kiểu
// ("s" chữ, "pct" số 0-100, "tt" trạng thái), adv = thuộc "Thông tin nâng cao" (INFO_ROWS).
type daField struct {
	key, label, kind string
	adv              bool
}

var daFields = []daField{
	{"ten", "Tên dự án", "s", false},
	{"khachHang", "Khách hàng", "s", true},
	{"trangThai", "Trạng thái", "tt", true},
	{"tienDo", "Tiến độ (%)", "pct", true},
	{"vat", "VAT (%)", "pct", true},
	{"phanKhuc", "Phân khúc", "s", true},
	{"nenTang", "Nền tảng", "s", true},
	{"quyMo", "Quy mô", "s", true},
	{"tongDT", "Tổng diện tích", "s", true},
	{"dtBaoGia", "Diện tích báo giá", "s", true},
	{"loaiHinh", "Loại hình dự án", "s", false},
	{"studio", "Công ty thiết kế", "s", false},
	{"kienTrucSu", "Kiến trúc sư", "s", false},
	{"nhomThietKe", "Nhóm thiết kế", "s", false},
	{"nhiepAnhGia", "Nhiếp ảnh gia", "s", false},
	{"nhaThauThiCong", "Nhà thầu thi công", "s", false},
	{"namHoanThien", "Năm hoàn thiện", "s", false},
	{"nhuCau", "Nhu cầu", "s", false},
	{"hienTrang", "Hiện trạng", "s", false},
	{"ghiChu", "Ghi chú", "s", false},
}

// daTrangThai: trạng thái giao diện cho chọn (ProjectDetail.jsx TRANG_THAI + dashModel.js TT_DU_AN).
var daTrangThai = []string{"Bản nháp", "Đang báo giá", "Đang thực hiện", "Đã thực hiện", "Hoàn thành"}

// daVatItems: mục VAT ở các tab (projects/item_scope.go vatItems).
var daVatItems = [][2]string{{"boc", "kpiVat"}, {"chiphi", "kpiVat"}, {"duan", "statVat"}}

const daMaxStr = 500 // ký tự tối đa mỗi trường chữ (như lý do của phiếu yêu cầu sửa)

func init() {
	props := map[string]*gemini.Schema{
		"projectCode": str("Mã dự án; trống = dự án đang mở. Chỉ sửa được dự án đang mở"),
		"lyDo":        str("Lý do / ghi chú gửi người duyệt (tuỳ chọn, khi người dùng nêu)"),
	}
	for _, f := range daFields {
		switch f.kind {
		case "pct":
			props[f.key] = &gemini.Schema{Type: gemini.TypeNumber, Description: f.label + " mới, 0-100"}
		case "tt":
			props[f.key] = &gemini.Schema{Type: gemini.TypeString, Description: f.label + " mới", Format: "enum", Enum: daTrangThai}
		default:
			props[f.key] = str(f.label + " mới")
		}
	}
	register(toolSpec{Name: "proposeProjectUpdate", Tabs: []string{"duan", "dsduan"}, NoTab: noProjTab, Act: "edit",
		Desc: "ĐỀ XUẤT (chưa ghi) sửa thông tin dự án đang mở: tên, khách hàng, trạng thái, tiến độ, VAT, phân khúc, quy mô, diện tích, " +
			"loại hình, kiến trúc sư, ghi chú... Chỉ dùng khi người dùng yêu cầu rõ; chỉ truyền trường cần đổi. Người dùng phải bấm Xác nhận; " +
			"người không có quyền duyệt thì thành phiếu yêu cầu sửa chờ duyệt. Không sửa SĐT, địa chỉ, link, mã báo giá; không xoá dự án.",
		Params: obj(nil, props),
		Run:    daProposeUpdate})
}

// daVatLocked: như itemLocked(vatItems) của projects: có mục VAT bị bỏ sửa và không còn chỗ nào (tab sửa được) sửa được VAT.
func daVatLocked(ctx context.Context, t *turn) (bool, error) {
	den := make([]bool, len(daVatItems))
	n := 0
	for i, it := range daVatItems {
		if fieldLocked(ctx, t, it[0], it[1], "") {
			den[i] = true
			n++
		}
	}
	if n == 0 {
		return false, nil
	}
	for i, it := range daVatItems {
		if den[i] {
			continue
		}
		ok, err := canAct(ctx, t, it[0], "edit")
		if err != nil || ok {
			return false, err
		}
	}
	return true, nil
}

// daVal: giá trị đang lưu -> giá trị so sánh (như ycVal của projects: vat / tienDo là số, còn lại chuỗi đã trim).
func daVal(kind string, v any) any {
	if kind == "pct" {
		n := jsval.ToNumber(v)
		if n != n { // NaN
			return float64(0)
		}
		return n
	}
	return strings.TrimSpace(jsval.ToString(jsval.Or(v, "")))
}

// daArg: giá trị mới của trường f do model gửi; ok = có gửi; msg != "" = giá trị sai.
func daArg(f daField, args map[string]any) (v any, ok bool, msg string) {
	raw, has := args[f.key]
	if !has || raw == nil {
		return nil, false, ""
	}
	if f.kind == "pct" {
		n, isNum := raw.(float64)
		if !isNum || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 100 {
			return nil, true, f.label + " phải là số từ 0 đến 100"
		}
		return n, true, ""
	}
	var s string
	switch x := raw.(type) {
	case string:
		s = strings.TrimSpace(x)
	case float64:
		s = jsval.ToString(x)
	default:
		return nil, true, f.label + " không hợp lệ"
	}
	if utf8.RuneCountInString(s) > daMaxStr {
		return nil, true, f.label + " tối đa 500 ký tự"
	}
	if s == "" {
		if f.key == "ten" {
			return nil, true, "Tên dự án không được để trống"
		}
		return nil, false, ""
	}
	if f.kind == "s" && f.key != "ten" && qscore.Normalize(s) == "XOA" {
		return "", true, ""
	}
	if f.kind == "tt" && !contains(daTrangThai, s) {
		return nil, true, "Trạng thái chỉ nhận: " + strings.Join(daTrangThai, ", ")
	}
	return s, true, ""
}

func daProposeUpdate(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code := projectArg(t, args)
	if t.maDA == "" {
		return errRes("Chưa mở dự án nào: hãy mở dự án cần sửa trên giao diện rồi hỏi lại"), nil
	}
	if code != t.maDA {
		return errRes("Chỉ đề xuất sửa dự án đang mở (" + clean(t.maDA, maxStr) + "): hãy mở dự án " + clean(code, maxStr) + " trên giao diện rồi hỏi lại"), nil
	}
	p, msg, err := projectOf(ctx, t, code)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	if m := projectWritable(p); m != "" {
		return errRes(m), nil
	}
	adv := fieldLocked(ctx, t, "dsduan", "infoAdv", "")
	fields, truoc := omap.New(), omap.New()
	pr := newProposal("da", "sua", "")
	var bad []string
	for _, f := range daFields {
		nv, has, m := daArg(f, args)
		if !has {
			continue
		}
		if m != "" {
			return errRes(m), nil
		}
		if f.adv && adv {
			bad = append(bad, f.label)
			continue
		}
		if f.key == "vat" {
			lk, err := daVatLocked(ctx, t)
			if err != nil {
				return nil, err
			}
			if lk {
				bad = append(bad, f.label)
				continue
			}
		}
		ov := daVal(f.kind, p.Val(f.key))
		if jsval.StrictEquals(nv, ov) {
			continue
		}
		fields.Set(f.key, nv)
		truoc.Set(f.key, ov)
		pr.change("", f.key, f.label, ov, nv)
	}
	if len(bad) > 0 {
		return errRes("Bạn không được sửa " + strings.Join(bad, ", ") + " của dự án nên không đề xuất"), nil
	}
	if fields.Len() == 0 {
		return errRes("Không có thay đổi nào so với thông tin hiện tại của dự án"), nil
	}
	ten := strings.TrimSpace(jsval.S(p.Val("ten")))
	if nt, ok := fields.Val("ten").(string); ok {
		if m, err := daNameClash(ctx, t, p, nt); err != nil || m != "" {
			return errRes(m), err
		}
	}
	duyet, err := daCanApprove(ctx, t, code)
	if err != nil {
		return nil, err
	}
	lyDo := ""
	if s, ok := args["lyDo"].(string); ok {
		lyDo = strings.TrimSpace(s)
		if utf8.RuneCountInString(lyDo) > daMaxStr {
			return errRes("Lý do tối đa 500 ký tự"), nil
		}
	}
	if duyet {
		pr.tieuDe = "Sửa " + jsval.ToString(float64(fields.Len())) + " thông tin dự án " + ten
	} else {
		pr.tieuDe = "Gửi yêu cầu sửa " + jsval.ToString(float64(fields.Len())) + " thông tin dự án " + ten + " (chờ duyệt)"
		pr.warn("Bạn không có quyền duyệt: Xác nhận sẽ gửi phiếu yêu cầu sửa, thông tin chỉ đổi khi Admin / người có quyền duyệt chấp nhận")
		if lyDo != "" {
			pr.warn("Lý do gửi người duyệt: " + lyDo)
		}
	}
	cachGhi := "yeuCau"
	if duyet {
		cachGhi = "luuThang"
	}
	pr.target(ten, code)
	ex := omap.Of("maDA", code, "cachGhi", cachGhi, "fields", fields, "truoc", truoc)
	if lyDo != "" && !duyet {
		ex.Set("lyDo", lyDo)
	}
	return t.offer(pr.exec(ex))
}

// daCanApprove: người hỏi lưu thẳng được không (canApprove của danh sách phiếu yêu cầu sửa = CanApproveEdit của projects).
// Chưa nối nguồn -> coi như phải gửi phiếu (máy chủ vẫn tự quyết lúc ghi).
func daCanApprove(ctx context.Context, t *turn, code string) (bool, error) {
	if t.s.editReqs == nil {
		return false, nil
	}
	r, err := memo(t, "da|canApprove", func() (*omap.Map, error) {
		return t.s.editReqs.ListProjectEditRequests(ctx, t.a, code, "pending")
	})
	if err != nil {
		return false, err
	}
	return r != nil && r.Val("canApprove") == true, nil
}

// daNameClash: đổi tên dự án: trùng tên dự án khác -> câu báo (giao diện chặn như ProjectDetail saveEdit); dự án có nhiều bản
// nháp -> câu báo (đổi tên 1 bản nháp làm tách nhóm, đổi ở hộp Thông tin dự án để áp cho mọi bản nháp).
func daNameClash(ctx context.Context, t *turn, p *omap.Map, nt string) (string, error) {
	ds, err := msDrafts(ctx, t, p)
	if err != nil {
		return "", err
	}
	if len(ds) > 1 {
		return "Dự án có " + jsval.ToString(float64(len(ds))) + " bản nháp: đổi tên ở hộp Thông tin dự án trên giao diện để áp cho mọi bản nháp", nil
	}
	if t.s.projList == nil {
		return "", nil
	}
	rows, err := memo(t, "ms|projects", func() ([]any, error) { return t.s.projList.GetProjectsFor(ctx, t.a) })
	if err != nil {
		return "", err
	}
	cur := strings.ToLower(strings.TrimSpace(jsval.S(p.Val("ten"))))
	k := strings.ToLower(strings.TrimSpace(nt))
	if k == cur {
		return "", nil
	}
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m != nil && strings.ToLower(strings.TrimSpace(jsval.S(m.Val("ten")))) == k {
			return "Đã có dự án tên \"" + clean(nt, maxStr) + "\": hãy đặt tên khác (vd thêm khu vực) để không trùng", nil
		}
	}
	return "", nil
}
