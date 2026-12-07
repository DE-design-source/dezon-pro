package takeoff

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"qspro-backend/internal/modules/materials"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// ra8SpRepo: kho materials giả cho db_san_pham, áp Order ten_sp.asc + Limit như database thật; bảng khác rỗng.
type ra8SpRepo struct{ sp []*omap.Map }

func (r *ra8SpRepo) Select(_ context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	if table != "db_san_pham" {
		return nil, nil
	}
	out := append([]*omap.Map(nil), r.sp...)
	sort.SliceStable(out, func(i, j int) bool { return jsval.S(out[i].Val("ten_sp")) < jsval.S(out[j].Val("ten_sp")) })
	if len(opt) > 0 && opt[0].Limit > 0 && len(out) > opt[0].Limit {
		out = out[:opt[0].Limit]
	}
	return out, nil
}
func (r *ra8SpRepo) Insert(context.Context, string, []*omap.Map, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}
func (r *ra8SpRepo) InsertOne(context.Context, string, *omap.Map, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}
func (r *ra8SpRepo) Update(context.Context, string, string, *omap.Map, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}
func (r *ra8SpRepo) Remove(context.Context, string, string, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}

// RA8: dòng M1 lấy từ sản phẩm "Đèn" của Binh, an bị bỏ xem Giá bán lẻ của Binh. an nhập n sản phẩm tên đứng trước
// ("A-...") vào danh mục (importCommit / saveDbProduct). Danh mục (GetProducts: ten_sp.asc, Limit qscore.LIM) chạm giới hạn
// -> sản phẩm của Binh rơi khỏi bộ đọc -> takeoff "không tìm được nguồn" -> dòng hết ẩn, lộ giá vốn / CK / giá bán của Binh.
func TestRA8DanhMucChamLIM(t *testing.T) {
	acc := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	for _, n := range []int{qscore.LIM - 1, qscore.LIM} {
		rows := []*omap.Map{omap.Of("id", 2.0, "ma_sp", "M1", "ten_sp", "Đèn", "gia_ban_le", 2000.0, "ck_dai_ly_pct", 40.0, "nguoi_tao", "Binh")}
		for i := 0; i < n; i++ {
			rows = append(rows, omap.Of("id", float64(10+i), "ma_sp", fmt.Sprintf("A-%05d", i), "ten_sp", fmt.Sprintf("A-%05d", i),
				"gia_ban_le", 1.0, "nguoi_tao", "an"))
		}
		mat := materials.New(materials.Deps{Repo: &ra8SpRepo{sp: rows}})
		v, err := omap.DecodeString(lineRow)
		if err != nil {
			t.Fatal(err)
		}
		f := &fakeRepo{ret: omap.Of("FindLine", v, "ListLines", v)}
		s := New(Deps{Repo: f, Perms: stubPerms{}, Saver: mat, Access: acc, WorkItems: ownerWorks()})
		ls, err := s.GetLinesFor(context.Background(), scopeActor(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		l := jsval.AsMap(ls[0])
		if !l.Has("_an") || qscore.N(l.Val("donGiaVon")) != 0 || qscore.N(l.Val("donGiaBan")) != 0 {
			t.Errorf("an tạo %d sản phẩm: LỘ giá của Binh: %s _an=%v", n, vals(l, "donGiaVon", "chietKhau", "donGiaBan", "thanhTienBan"), l.Has("_an"))
		}
	}
}

// RA8: dòng có extra.spId = sản phẩm M1 của Binh (id 2). Sản phẩm bị xoá (Binh / admin xoá, hoặc yêu cầu xoá được duyệt) ->
// creators không thấy id, hợp theo mã chỉ còn sản phẩm của chi (hoặc không còn gì) -> dòng hết ẩn, lộ giá đại lý / giá bán của
// Binh đã chép vào dòng. (Công tác đã có ctLost; sản phẩm đã xoá chưa đóng.)
func TestRA8DongMatSanPham(t *testing.T) {
	row := `[{"id":7,"ma_du_an":"DA","sort_no":3,"stt":"3","nhom":"3.2","ma_sp":"M1","ten_sp":"Đèn","so_luong":2,"gia_ban_le":2000,` +
		`"ck_dai_ly_pct":40,"loi_nhuan_pct":0,"gia_dai_ly":1200,"gia_ban":1200,"don_gia":1200,"thanh_tien":2400,"extra":{"spId":"2"}}]`
	acc := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	doc := func(giu func(m *omap.Map) bool) *omap.Map {
		s, f := ownerSvc(t, acc, row)
		cs := s.saver.(*catSaver)
		out := []any{}
		for _, p := range cs.products {
			if giu(p.(*omap.Map)) {
				out = append(out, p)
			}
		}
		cs.products = out
		ls, err := s.VisibleLines(context.Background(), scopeActor(), []any{lineToObj(jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]))})
		if err != nil {
			t.Fatal(err)
		}
		return jsval.AsMap(ls[0])
	}
	if l := doc(func(*omap.Map) bool { return true }); !l.Has("_an") {
		t.Fatalf("sản phẩm còn: phải ẩn: %s", vals(l, "donGiaVon", "donGiaBan"))
	}
	for _, c := range []struct {
		ten string
		giu func(*omap.Map) bool
	}{
		{"SP 2 của Binh đã xoá, mã M1 còn SP của chi", func(m *omap.Map) bool { return jsval.S(m.Val("nguoiTao")) != "Binh" }},
		{"SP 2 của Binh đã xoá, mã M1 không còn SP", func(*omap.Map) bool { return false }},
	} {
		l := doc(c.giu)
		t.Logf("%s: %s _an=%v", c.ten, vals(l, "donGiaVon", "donGiaBan"), l.Has("_an"))
		if !l.Has("_an") {
			t.Errorf("LỖ %s: dòng hết ẩn, lộ giá của Binh %s", c.ten, vals(l, "donGiaVon", "donGiaBan"))
		}
	}
}

// RA8: thư viện công tác đọc về đủ qscore.LIM dòng (an tự ctSave hàng loạt đẩy công tác nguồn ra khỏi bộ đọc) -> như thiếu bộ đọc:
// dòng lấy từ công tác (kể cả công tác của chủ không bị ẩn) bị ẩn hết (đóng); LIM - 1 dòng -> như cũ.
func TestRA8ThuVienChamLIMBoc(t *testing.T) {
	row := strings.Replace(lineRow, `"ma_sp":"M1"`, `"ma_sp":""`, 1)
	row = strings.Replace(row, `"extra":{"nganh":"DL"`, `"extra":{"ctId":"c1","nganh":"DL"`, 1)
	acc := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	for _, n := range []int{qscore.LIM - 1, qscore.LIM} {
		s, f := ownerSvc(t, acc, row)
		w := ownerWorks()
		for len(w.list) < n {
			w.list = append(w.list, omap.Of("id", fmt.Sprintf("z%d", len(w.list)), "ten", "Z", "dvt", "m2", "nguoiTao", "an"))
		}
		s.works = w
		ls, err := s.VisibleLines(context.Background(), scopeActor(), []any{lineToObj(jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]))})
		if err != nil {
			t.Fatal(err)
		}
		if l := jsval.AsMap(ls[0]); l.Has("_an") != (n >= qscore.LIM) {
			t.Errorf("thư viện %d công tác: _an=%v (%s)", n, l.Has("_an"), vals(l, "donGiaVon", "donGiaBan"))
		}
	}
}

// RA8: catTrunc - phần của công ty hoặc phần kho chung đủ LIM dòng thì coi như bị cắt.
func TestRA8CatTrunc(t *testing.T) {
	mk := func(rieng, chung int) []any {
		out := make([]any, 0, rieng+chung)
		for i := 0; i < rieng; i++ {
			out = append(out, omap.Of("ma", "R"))
		}
		for i := 0; i < chung; i++ {
			out = append(out, omap.Of("ma", "C", "spChung", true))
		}
		return out
	}
	for _, c := range []struct {
		rieng, chung int
		want         bool
	}{{qscore.LIM - 1, qscore.LIM - 1, false}, {qscore.LIM, 0, true}, {0, qscore.LIM, true}, {0, 0, false}} {
		if got := catTrunc(mk(c.rieng, c.chung)); got != c.want {
			t.Errorf("catTrunc(%d riêng, %d kho chung) = %v, muốn %v", c.rieng, c.chung, got, c.want)
		}
	}
}
