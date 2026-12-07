package projects

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"qspro-backend/internal/modules/estimates"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// ra8CtRepo: kho công tác giả của estimates, ListCongTac áp order loai, thu_tu, ngay_tao + limit LIM như pgRepo.
type ra8CtRepo struct{ rows []*omap.Map }

func (r *ra8CtRepo) ListCongTac(context.Context) ([]*omap.Map, error) {
	out := append([]*omap.Map(nil), r.rows...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if x, y := jsval.S(a.Val("loai")), jsval.S(b.Val("loai")); x != y {
			return x < y
		}
		if x, y := qscore.N(a.Val("thu_tu")), qscore.N(b.Val("thu_tu")); x != y {
			return x < y
		}
		return jsval.S(a.Val("ngay_tao")) < jsval.S(b.Val("ngay_tao"))
	})
	if len(out) > qscore.LIM {
		out = out[:qscore.LIM]
	}
	return out, nil
}
func (r *ra8CtRepo) GetCongTac(context.Context, any) (*omap.Map, error) { return nil, nil }
func (r *ra8CtRepo) InsertCongTac(_ context.Context, rows []*omap.Map) ([]*omap.Map, error) {
	for i, x := range rows {
		x.Set("id", fmt.Sprintf("a%d", len(r.rows)+i))
	}
	r.rows = append(r.rows, rows...)
	return rows, nil
}
func (r *ra8CtRepo) UpdateCongTac(context.Context, any, *omap.Map) ([]*omap.Map, error) {
	return nil, nil
}
func (r *ra8CtRepo) RemoveCongTac(context.Context, any) ([]*omap.Map, error) { return nil, nil }
func (r *ra8CtRepo) InsertHistory(context.Context, []*omap.Map) error        { return nil }
func (r *ra8CtRepo) ListHistory(context.Context, any) ([]*omap.Map, error)   { return nil, nil }

// RA8: Phần thô "Xây" lấy từ công tác wb của b (nv1 bị bỏ xem ptDgnt của b). nv1 gọi ctSave 1 lần với mảng 20000 công tác thu_tu -1
// (đứng trước theo order loai, thu_tu, ngay_tao) -> CtList (Limit LIM) không còn wb -> mục không ctId (tra theo tên + đơn vị) hết ẩn.
func TestRA8ThuVienChamLIM(t *testing.T) {
	repo := &ra8CtRepo{rows: []*omap.Map{omap.Of("id", "wb", "loai", "kt_chitiet", "thu_tu", 1.0, "ngay_tao", "2026-01-01", "ten", "Xây",
		"dvt", "m2", "don_gia", 100.0, "don_gia_nha_thau", 60.0, "nguoi_tao", "b")}}
	est := estimates.New(estimates.Deps{Repo: repo})
	ls, _ := est.CtList(context.Background())
	if len(ls) != 1 || jsval.S(jsval.Get(ls[0], "nguoiTao")) != "b" {
		t.Fatalf("thư viện giả sai: %s", mustJSON(t, ls))
	}
	pt := `[{"t":"A","mode":"item","items":[{"n":"Xây","dvt":"m2","ctId":"wb","kl":2,"dg":100,"dgnt":60,"giaNCC":70},` +
		`{"n":"Xây","dvt":"m2","kl":3,"dg":100,"dgnt":61,"giaNCC":71}]}]`
	read := func() []*omap.Map {
		s, _ := owFixSvc(t, owAcc(), `[]`, "phanTho", pt)
		s.works = est
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		var out []*omap.Map
		for _, x := range ptRows(jsval.AsArray(r.Val("phanTho"))) {
			out = append(out, x.it)
		}
		return out
	}
	for i, it := range read() {
		if qscore.N(it.Val("dgnt")) != 0 {
			t.Fatalf("trước khi tạo: mục %d phải ẩn: %s", i, mustJSON(t, it))
		}
	}
	rows := make([]any, qscore.LIM)
	for i := range rows {
		rows[i] = omap.Of("ten", fmt.Sprintf("Z%05d", i), "dvt", "m2", "thuTu", -1.0)
	}
	if _, err := est.CtSave(context.Background(), &actor.Actor{UID: "u1", U: "nv1", R: "staff"}, rows); err != nil {
		t.Fatal(err)
	}
	for i, it := range read() {
		if qscore.N(it.Val("dgnt")) != 0 || qscore.N(it.Val("giaNCC")) != 0 {
			t.Errorf("sau ctSave 20000 công tác: mục %d (ctId=%q) LỘ giá nhà thầu của b: %s", i, jsval.S(it.Val("ctId")), mustJSON(t, it))
		}
	}
}

// RA8: NCC X có dòng bị ẩn nhưng chưa có kế hoạch lưu -> mhPay không có "_an" cho X (giao diện không khoá được kế hoạch / nút gửi TT).
func TestRA8MhPayAnNccChuaLuu(t *testing.T) {
	hid := map[string]bool{"NCC X": true}
	for _, in := range []any{nil, omap.New(), omap.Of("NCC Y", []any{omap.Of("pct", 100.0, "tien", 5.0)})} {
		out := mhPayCut(in, hid, false)
		m := jsval.AsMap(out)
		an := []any{}
		if m != nil {
			an = jsval.AsArray(m.Val("_an"))
		}
		co := false
		for _, k := range an {
			co = co || jsval.S(k) == "NCC X"
		}
		if !co {
			t.Errorf("mhPay=%v -> %v: thiếu \"NCC X\" trong _an", in, out)
		}
	}
}

// RA8: sản phẩm nguồn đã xoá (spLost, như ctLost): extra.spId không còn trong danh mục -> ẩn, kể cả khi mã còn sản phẩm của chủ
// không bị ẩn hoặc mã không còn sản phẩm / công tác nào; dòng tự nhập (không spId) và spId còn trong danh mục -> như cũ.
func TestRA8DongMatSanPhamPT(t *testing.T) {
	s, _ := owFixSvc(t, owAcc(), `[]`)
	v := owFixView(t, s)
	for _, c := range []struct {
		l    string
		want bool
	}{
		{`{"maSP":"M2","extra":{"spId":"p2"}}`, false},
		{`{"maSP":"M2","extra":{"spId":"p9"}}`, true},
		{`{"maSP":"ZZ9","extra":{"spId":"p9"}}`, true},
		{`{"maSP":"ZZ9","recordId":"p9"}`, true},
		{`{"maSP":"ZZ9"}`, false},
	} {
		if got := v.lineHid(jsval.AsMap(mustDecode(t, c.l))); got != c.want {
			t.Errorf("lineHid(%s) = %v, muốn %v", c.l, got, c.want)
		}
	}
	// không có luật: không ẩn gì
	if (&chuView{byID: map[string]string{}}).lineHid(jsval.AsMap(mustDecode(t, `{"maSP":"ZZ9","extra":{"spId":"p9"}}`))) {
		t.Error("không có luật mà vẫn ẩn")
	}
}

// RA8: danh mục sản phẩm đọc về đủ qscore.LIM dòng (sản phẩm nguồn có thể rơi khỏi bộ đọc) -> như thiếu bộ đọc: dòng lấy từ sản
// phẩm bị ẩn (đóng); LIM - 1 -> như cũ (sản phẩm của c không bị ẩn).
func TestRA8DanhMucChamLIMPT(t *testing.T) {
	for _, n := range []int{qscore.LIM - 1, qscore.LIM} {
		s, _ := owFixSvc(t, owAcc(), `[]`)
		cat := s.catalog.(*stubCatalog)
		for len(cat.products) < n {
			cat.products = append(cat.products, omap.Of("recordId", fmt.Sprintf("z%d", len(cat.products)), "ma", "Z", "nguoiTao", "nv1"))
		}
		v := owFixView(t, s)
		if got := v.lineHid(jsval.AsMap(mustDecode(t, `{"maSP":"M2","extra":{"spId":"p2"}}`))); got != (n >= qscore.LIM) {
			t.Errorf("danh mục %d sản phẩm: lineHid = %v", n, got)
		}
	}
}

// RA8: dòng bóc tách đọc về đủ qscore.LIM dòng (dòng bị ẩn có thể rơi khỏi GetLines) -> mhPay bị cắt hết như có dòng bị ẩn.
func TestRA8DongChamLIM(t *testing.T) {
	for _, n := range []int{qscore.LIM - 1, qscore.LIM} {
		s, _ := owFixSvc(t, owAcc(), `[]`, "mhPay", `{"NCC1":[{"pct":100,"tien":5}]}`)
		ls := make([]any, n)
		for i := range ls {
			ls[i] = omap.Of("lineId", fmt.Sprint(i), "ten", "Tự nhập", "ncc", "NCC1", "soLuong", 1.0, "donGiaBan", 5.0)
		}
		s.lines = &stubLines{lines: ls}
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		g := mustJSON(t, r.Val("mhPay"))
		if an := strings.Contains(g, `"_an":["NCC1"]`); an != (n >= qscore.LIM) {
			t.Errorf("%d dòng: mhPay = %s", n, g)
		}
	}
}
