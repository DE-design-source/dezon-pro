package estimates

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeChu: OwnerRules giả - chủ (chữ thường) -> "mục/thao tác" bị bỏ (bỏ view = bỏ mọi thao tác).
type fakeChu map[string]map[string]bool

func (f fakeChu) Denied(_, owner, item, action string) bool {
	if action == "" {
		action = "view"
	}
	d := f[strings.ToLower(owner)]
	return owner != "" && (d[item+"/view"] || d[item+"/"+action])
}
func (f fakeChu) Has(owner string) bool { return owner != "" && len(f[strings.ToLower(owner)]) > 0 }

// chuAccess: itemAccess + OwnerChecker giả.
type chuAccess struct {
	itemAccess
	rules fakeChu
	err   error
}

func (c chuAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if c.err != nil {
		return nil, c.err
	}
	if c.rules == nil {
		return nil, nil
	}
	return c.rules, nil
}

// chuRows: c1 do Binh tạo (đủ cột giá), c2 do chi tạo.
func chuRows() []*omap.Map {
	return []*omap.Map{
		omap.Of("id", "c1", "che_do", "item", "ten", "Giàn ép cọc", "dvt", "bộ", "nha_cung_cap", "NT A", "khoi_luong", 2.0,
			"don_gia_nha_thau", 135000.0, "don_gia", 162000.0, "ghi_chu", "gc1", "thong_so", "Lắp giàn", "ma_sp", "KSHT-01",
			"gia_cost", 150000.0, "ck_nha_thau_pct", 10.0, "ln_muc_tieu_pct", 20.0, "ck_khach_pct", 5.0, "nguoi_tao", "Binh"),
		omap.Of("id", "c2", "che_do", "item", "ten", "Sơn tường", "dvt", "m2", "khoi_luong", 1.0, "don_gia_nha_thau", 60000.0,
			"don_gia", 80000.0, "nguoi_tao", "chi"),
	}
}

func chuSvc(acc chuAccess) (*Service, *fakeRepo, *omap.Map) {
	ghi := omap.New()
	r := &fakeRepo{
		list: func() ([]*omap.Map, error) { return chuRows(), nil },
		get:  func(any) (*omap.Map, error) { return chuRows()[0], nil },
		hist: func(any) ([]*omap.Map, error) {
			return []*omap.Map{omap.Of("field", "ĐƠN GIÁ NHÀ THẦU"), omap.Of("field", "ĐƠN GIÁ"), omap.Of("field", "gia_cost"),
				omap.Of("field", "GHI CHÚ")}, nil
		},
		update: func(_ any, p *omap.Map) ([]*omap.Map, error) {
			omap.Assign(ghi, p)
			return []*omap.Map{omap.Assign(chuRows()[0], p)}, nil
		},
	}
	s, _ := newSvc(r, fakePerms{edit: true})
	s.access = acc
	return s, r, ghi
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func chuBo(items ...string) fakeChu { return fakeChu{"binh": tap(items...)} }

func TestChuList(t *testing.T) {
	ctx := context.Background()
	plain, _, _ := chuSvc(chuAccess{})
	base, err := plain.CtListFor(ctx, testActor)
	if err != nil {
		t.Fatal(err)
	}
	keys := strings.Join(jsval.AsMap(base[0]).Keys(), ",")
	for _, c := range []struct {
		name  string
		rules fakeChu
		an    string
		want  string
	}{
		{"giá nhà thầu + mã", chuBo("ptDgnt/view", "ma_sp/view"), `["dgnt","maSP","giaNCC","ckNT","mkPct"]`,
			"dgnt=0 dg=162000 maSP= giaNCC=0 ckNT=0 mkPct=0 ckKH=5 gc=gc1"},
		{"đơn giá kéo theo %LN mục tiêu", chuBo("ptDg/view"), `["dg","mkPct","ckKH"]`,
			"dgnt=135000 dg=0 maSP=KSHT-01 giaNCC=150000 ckNT=10 mkPct=0 ckKH=0 gc=gc1"},
		{"chữ", chuBo("ghi_chu/view", "thongSo/view", "dvt/view"), `["dvt","gc","thongSo"]`,
			"dgnt=135000 dg=162000 maSP=KSHT-01 giaNCC=150000 ckNT=10 mkPct=20 ckKH=5 gc="},
		{"chỉ bỏ sửa: vẫn thấy", chuBo("ptDgnt/edit"), "",
			"dgnt=135000 dg=162000 maSP=KSHT-01 giaNCC=150000 ckNT=10 mkPct=20 ckKH=5 gc=gc1"},
	} {
		s, _, _ := chuSvc(chuAccess{rules: c.rules})
		r, err := s.CtListFor(ctx, testActor)
		if err != nil {
			t.Fatal(err)
		}
		m := jsval.AsMap(r[0])
		var got []string
		for _, k := range []string{"dgnt", "dg", "maSP", "giaNCC", "ckNT", "mkPct", "ckKH", "gc"} {
			got = append(got, k+"="+jsval.ToString(m.Val(k)))
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%s:\n %s\n %s", c.name, g, c.want)
		}
		ks := strings.TrimSuffix(strings.Join(m.Keys(), ","), ",_khoa") // "_khoa": TestRA7CtKhoa
		if c.an == "" {
			if ks != keys {
				t.Errorf("%s: đổi bộ khoá %s", c.name, ks)
			}
		} else if ks != keys+",_an" || mustJSON(t, m.Val("_an")) != c.an {
			t.Errorf("%s: khoá %s _an %s", c.name, ks, mustJSON(t, m.Val("_an")))
		}
		if c2 := jsval.AsMap(r[1]); c2.Has("_an") || c2.Val("dgnt") != 60000.0 {
			t.Errorf("%s: công tác của chủ khác bị cắt %s", c.name, mustJSON(t, c2))
		}
	}
	// lỗi đọc quyền: báo lỗi, không gửi số 0
	s, _, _ := chuSvc(chuAccess{err: errors.New("db")})
	if r, err := s.CtListFor(ctx, testActor); err == nil {
		t.Errorf("lỗi đọc quyền phải trả lỗi: %v", r)
	}
}

func TestChuHistory(t *testing.T) {
	ctx := context.Background()
	s, _, _ := chuSvc(chuAccess{rules: chuBo("ptDgnt/view")})
	r, err := s.CtGetHistoryFor(ctx, testActor, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if b := mustJSON(t, r); strings.Contains(b, "NHÀ THẦU") || strings.Contains(b, "gia_cost") || !strings.Contains(b, `"ĐƠN GIÁ"`) || !strings.Contains(b, "GHI CHÚ") {
		t.Errorf("lịch sử: %s", b)
	}
	s, rp, _ := chuSvc(chuAccess{})
	if r, err := s.CtGetHistoryFor(ctx, testActor, "c1"); err != nil || len(r) != 4 || strings.Contains(strings.Join(rp.calls, ","), "get") {
		t.Errorf("không có luật phải như cũ: %v %v %v", len(r), err, rp.calls)
	}
}

func TestChuUpdate(t *testing.T) {
	ctx := context.Background()
	// bỏ xem: khoá bị bỏ khỏi bản vá (giữ số đang lưu), kết quả đã cắt; tên gửi lại đúng tên đang lưu (đổi tên: TestRA7CtXoaDoiDinhDanh)
	s, _, ghi := chuSvc(chuAccess{rules: chuBo("ptDgnt/view", "ghi_chu/view")})
	p := omap.Of("ten", "Giàn ép cọc", "dgnt", 0.0, "giaNCC", 0.0, "gc", "", "dg", 170000.0)
	r, err := s.CtUpdateGated(ctx, testActor, "c1", p)
	if err != nil {
		t.Fatal(err)
	}
	if ghi.Has("don_gia_nha_thau") || ghi.Has("gia_cost") || ghi.Has("ghi_chu") || ghi.Val("don_gia") != 170000.0 || ghi.Val("ten") != "Giàn ép cọc" || p.Len() != 5 {
		t.Errorf("bản vá: %s", mustJSON(t, ghi))
	}
	if r.Val("dgnt") != 0.0 || r.Val("gc") != "" || !r.Has("_an") {
		t.Errorf("kết quả lộ số: %s", mustJSON(t, r))
	}
	// chỉ bỏ sửa: đổi giá trị -> 403 (không ghi); gửi lại giá trị đang lưu -> được, không ghi khoá đó
	s, rp, _ := chuSvc(chuAccess{rules: chuBo("ptDg/edit", "ma_sp/edit")})
	_, err = s.CtUpdateGated(ctx, testActor, "c1", omap.Of("dg", 1.0))
	if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != "Bạn chưa được cấp quyền sửa Đơn giá của sản phẩm do Binh tạo" {
		t.Errorf("đổi giá bị bỏ sửa: %v", err)
	}
	if strings.Contains(strings.Join(rp.calls, ","), "update") {
		t.Errorf("đã ghi: %v", rp.calls)
	}
	s, _, ghi = chuSvc(chuAccess{rules: chuBo("ptDg/edit", "ma_sp/edit")})
	if _, err = s.CtUpdateGated(ctx, testActor, "c1", omap.Of("dg", 162000.0, "maSP", " KSHT-01 ", "ten", "Mới")); err != nil {
		t.Fatal(err)
	}
	if ghi.Has("don_gia") || ghi.Has("ma_sp") || ghi.Val("ten") != "Mới" {
		t.Errorf("gửi lại giá trị cũ: %s", mustJSON(t, ghi))
	}
	if _, err = s.CtUpdateGated(ctx, testActor, "c1", omap.Of("maSP", "KHAC")); err == nil || !strings.Contains(err.Error(), "Mã sản phẩm") {
		t.Errorf("đổi mã bị bỏ sửa: %v", err)
	}
	// luật của chủ khác: ghi như cũ
	s, _, ghi = chuSvc(chuAccess{rules: fakeChu{"chi": tap("ptDg/view")}})
	if _, err = s.CtUpdateGated(ctx, testActor, "c1", omap.Of("dg", 1.0)); err != nil || ghi.Val("don_gia") != 1.0 {
		t.Errorf("không bị giới hạn: %v %s", err, mustJSON(t, ghi))
	}
	// lỗi đọc quyền: từ chối ghi
	s, rp, _ = chuSvc(chuAccess{err: errors.New("db")})
	if _, err = s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "x")); err == nil || strings.Contains(strings.Join(rp.calls, ","), "update") {
		t.Errorf("lỗi đọc quyền phải từ chối: %v %v", err, rp.calls)
	}
}

func TestChuExport(t *testing.T) {
	s, _, _ := chuSvc(chuAccess{rules: chuBo("ptDg/view", "thongSo/view")})
	res, err := s.ExportWorkItemsXlsx(context.Background(), testActor, []any{omap.Of("id", "c1"), omap.Of("id", "c2")})
	if err != nil {
		t.Fatal(err)
	}
	rows, _, all := cxRead(t, res.Buf)
	if len(rows) != 2 {
		t.Fatalf("số dòng: %d", len(rows))
	}
	c1, c2 := rows[0], rows[1]
	for _, h := range []string{"Đơn giá (Dezon)", "Chiết khấu cho khách hàng (%)", "Đơn giá (sau chiết khấu)", "Lợi nhuận (VND)",
		"Lợi nhuận/giá vốn mục tiêu (%)", "Thông số kỹ thuật", "Mô tả"} {
		if c1[h] != "" {
			t.Errorf("c1 lộ %s = %s", h, c1[h])
		}
	}
	if c1["Giá đại lý (giá Dezon)"] != "135000" || c2["Đơn giá (Dezon)"] != "80000" || strings.Contains(all, "162000") || strings.Contains(all, "Lắp giàn") {
		t.Errorf("file: %v / %v", c1, c2)
	}
}

// Lịch sử công tác đã xoá (work_item_histories không có FK): không đọc được chủ -> người có luật không thấy dòng của cột theo chủ.
func TestCtLichSuDaXoaDong(t *testing.T) {
	ctx := context.Background()
	s, r, _ := chuSvc(chuAccess{rules: chuBo("ptDgnt/view")})
	r.hist = func(any) ([]*omap.Map, error) {
		return []*omap.Map{omap.Of("field", "XOÁ CÔNG TÁC", "old_value", "Giàn ép cọc", "new_value", "đã xoá"),
			omap.Of("field", "ĐƠN GIÁ NHÀ THẦU", "old_value", "120000", "new_value", "135000"),
			omap.Of("field", "GIÁ COST NHÀ THẦU", "old_value", "140000", "new_value", "150000")}, nil
	}
	co := func(h []any, ten ...string) bool {
		for _, x := range h {
			for _, f := range ten {
				if jsval.S(jsval.AsMap(x).Val("field")) == f {
					return true
				}
			}
		}
		return false
	}
	h, err := s.CtGetHistoryFor(ctx, testActor, "c1")
	if err != nil || co(h, "ĐƠN GIÁ NHÀ THẦU", "GIÁ COST NHÀ THẦU") || !co(h, "XOÁ CÔNG TÁC") {
		t.Fatalf("công tác còn: phải ẩn dòng giá, giữ dòng khác: %v %s", err, mustJSON(t, h))
	}
	r.get = func(any) (*omap.Map, error) { return nil, nil }
	h, err = s.CtGetHistoryFor(ctx, testActor, "c1")
	if err != nil || co(h, "ĐƠN GIÁ NHÀ THẦU", "GIÁ COST NHÀ THẦU") || !co(h, "XOÁ CÔNG TÁC") {
		t.Fatalf("công tác đã xoá: phải ẩn dòng giá, giữ dòng khác: %v %s", err, mustJSON(t, h))
	}
	plain, rp, _ := chuSvc(chuAccess{})
	rp.hist, rp.get = r.hist, r.get
	if h, err = plain.CtGetHistoryFor(ctx, testActor, "c1"); err != nil || len(h) != 3 {
		t.Fatalf("không có luật: lịch sử nguyên vẹn: %v %s", err, mustJSON(t, h))
	}
}
