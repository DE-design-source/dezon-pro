package larkreport

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Trên database thử (TEST_DATABASE_URL): dòng sản phẩm / nhà cung ứng / ghi danh mang người tạo của sản phẩm nguồn
// (quyền theo người tạo ở "Xem tất cả"); dòng ghi danh lấy chủ theo sản phẩm nguồn khớp được trong công ty. Chủ là khoá
// contracts.OwnerKey (người tạo + thương hiệu, bỏ khoảng trắng hai đầu) để áp cả mức theo thương hiệu; nhà cung cấp không tính.
func TestContentOwnersDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "test") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	bg := context.Background()
	ns := database.Opt{NoScope: true}
	ins := func(tbl string, row *omap.Map) *omap.Map {
		t.Helper()
		rows, err := db.InsertOne(bg, tbl, row, ns)
		if err != nil {
			t.Fatalf("thêm %s: %v", tbl, err)
		}
		return rows[0]
	}
	tag := strconv.FormatInt(time.Now().UnixNano()%1e9, 36)
	co := jsval.S(ins("cong_ty", omap.Of("ten", "zz_larkowner", "ma", "ZZLO"+tag)).Val("id"))
	defer func() {
		f := database.Eq("cong_ty_id", co)
		_, _ = db.Remove(bg, "du_an", f, ns) // db_bao_gia xoá dây chuyền
		_, _ = db.Remove(bg, "db_san_pham", f, ns)
		_, _ = db.Remove(bg, "cong_ty", database.Eq("id", co), ns)
	}()
	from, to := contentT("2026-11-20T00:00:00Z"), contentT("2026-11-27T00:00:00Z")
	before, in1, in2 := "2026-11-10T00:00:00Z", "2026-11-21T00:00:00Z", "2026-11-25T00:00:00Z"
	ma := func(s string) string { return "ZZLO-" + tag + "-" + s }
	sp := func(m, hieu, tao, sua, nguoiTao, ncc string) {
		ins("db_san_pham", omap.Of("ma_sp", ma(m), "ten_sp", "Đèn "+m, "thuong_hieu", hieu, "ngay_tao", tao, "ngay_cap_nhat", sua,
			"nguoi_tao", nguoiTao, "nha_cung_cap", ncc, "nguoi_sua", "zz_sua", "cong_ty_id", co))
	}
	sp("1", " Hãng Một ", in1, in1, "zz_b", "NCC Một")
	sp("2", "hãng một", in2, in2, "zz_c", "")
	sp("3", "Hãng Cũ", before, in2, "zz_b", "NCC Ba")
	ins("du_an", omap.Of("ma_da", ma("da"), "ten_du_an", "Nhà Chủ", "ngay_tao", before, "cong_ty_id", co))
	line := func(maSp, ten string) {
		ins("db_bao_gia", omap.Of("ma_du_an", ma("da"), "ma_sp", maSp, "ten_sp", ten, "dvt", "cái", "so_luong", 1.0, "created_at", in1))
	}
	line(ma("1"), "")                 // tên dòng trống: tiêu đề là tên sản phẩm nguồn
	line(ma("2"), "Đèn 2")            // có tên: chủ vẫn theo sản phẩm nguồn (link mang mã)
	line("ZZLO-"+tag+"-khong-co", "") // không có sản phẩm trong công ty -> không tính

	r := NewContentRepo(db, nil)
	got := func(items []Item, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, it := range items {
			ows := []string{} // khoá chủ = người tạo + thương hiệu (contracts.OwnerKey) -> "người/thương hiệu"
			for _, o := range it.owners {
				th, _ := contracts.OwnerBrand(o)
				ows = append(ows, contracts.OwnerUser(o)+"/"+th)
			}
			out = append(out, it.Title+"|"+strings.TrimPrefix(it.ma, "ZZLO-"+tag+"-")+"|"+strings.Join(ows, ","))
		}
		return strings.Join(out, ";")
	}
	items, _, err := r.NewProducts(bg, co, from, to)
	if g := got(items, err); g != "Đèn 2|2|zz_c/hãng một;Đèn 1|1|zz_b/Hãng Một" {
		t.Errorf("NewProducts = %q", g)
	}
	items, _, err = r.UpdatedProducts(bg, co, from, to)
	if g := got(items, err); g != "Đèn 3|3|zz_b/Hãng Cũ" {
		t.Errorf("UpdatedProducts = %q", g)
	}
	items, _, err = r.NewSuppliers(bg, co, from, to)
	if g := got(items, err); g != "Hãng Một||zz_c/hãng một,zz_b/Hãng Một" {
		t.Errorf("NewSuppliers = %q", g)
	}
	items, _, err = r.ProjectProducts(bg, co, from, to)
	g := got(items, err)
	for _, w := range []string{"Đèn 1|1|zz_b/Hãng Một", "Đèn 2|2|zz_c/hãng một"} {
		if !strings.Contains(";"+g+";", ";"+w+";") {
			t.Errorf("ProjectProducts = %q, thiếu %q", g, w)
		}
	}
	if strings.Contains(g, "khong-co") || len(items) != 2 {
		t.Errorf("ProjectProducts tính cả dòng không có sản phẩm: %q", g)
	}
}
