package larkreport

import (
	"context"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Trên database thử (TEST_DATABASE_URL): ProjectChanges / ProductChanges lọc đúng công ty, và bỏ dữ liệu / dòng chép khi tạo
// bản nháp theo cùng luật với thẻ (contentCopied) - thẻ ghi "Thêm bản nháp" thì hộp "Nội dung cập nhật" không liệt kê dữ liệu chép.
func TestChangesRepoDB(t *testing.T) {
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
	mkCo := func(ten string) string {
		return jsval.S(ins("cong_ty", omap.Of("ten", ten, "ma", "ZZCH"+strconv.FormatInt(time.Now().UnixNano()%1e9, 36))).Val("id"))
	}
	co, other := mkCo("zz_larkchanges A"), mkCo("zz_larkchanges B")
	t.Cleanup(func() {
		for _, id := range []string{co, other} {
			f := database.Eq("cong_ty_id", id)
			_, _ = db.Remove(bg, "du_an", f, ns) // du_an_data / db_bao_gia xoá dây chuyền
			_, _ = db.Remove(bg, "db_san_pham", f, ns)
			_, _ = db.Remove(bg, "db_san_pham_history", f, ns)
			_, _ = db.Remove(bg, "users", f, ns)
			_, _ = db.Remove(bg, "cong_ty", database.Eq("id", id), ns)
		}
	})

	from, to := contentT("2026-11-20T00:00:00Z"), contentT("2026-11-27T00:00:00Z")
	before, in1 := "2026-11-10T00:00:00Z", "2026-11-21T00:00:00Z"
	draftAt := "2026-11-25T00:00:00Z"
	tag := strconv.FormatInt(time.Now().UnixNano(), 36)
	ma := func(s string) string { return "ZZCH-" + tag + "-" + s }
	ins("du_an", omap.Of("ma_da", ma("o1"), "ten_du_an", "Nhà Z", "ngay_tao", before, "cap_nhat", before, "cong_ty_id", co))
	ins("du_an", omap.Of("ma_da", ma("o2"), "ten_du_an", "nhà  z", "ten_ban_nhap", "Bản 2", "ngay_tao", draftAt,
		"cap_nhat", "2026-11-25T00:00:03Z", "cong_ty_id", co))
	ins("du_an", omap.Of("ma_da", ma("x1"), "ten_du_an", "Nhà Z", "ngay_tao", before, "cap_nhat", in1, "cong_ty_id", other))
	data := func(da, khoa, t string) {
		ins("du_an_data", omap.Of("ma_da", ma(da), "khoa", khoa, "gia_tri", []any{}, "cap_nhat", t))
	}
	data("o2", "phanTho", "2026-11-25T00:00:05Z") // chép khi tạo bản nháp
	data("o2", "bgCfg", "2026-11-25T02:00:00Z")   // sửa thật
	data("o2", "btFmt", "2026-11-25T02:30:00Z")   // chỉ cách hiện bảng: không tính
	data("o1", "nccDezon", in1)
	data("x1", "mkAds", in1) // công ty khác
	line := func(da, nhom, t string) {
		ins("db_bao_gia", omap.Of("ma_du_an", ma(da), "ma_sp", "P", "ten_sp", "Đèn", "so_luong", 1.0, "nhom", nhom, "created_at", t))
	}
	line("o2", "A", "2026-11-25T00:00:08Z") // chép khi tạo bản nháp
	line("o2", "B", "2026-11-25T03:00:00Z")
	line("o2", "B", "2026-11-25T03:00:01Z")
	line("x1", "B", in1)

	r := NewContentRepo(db, nil).(*pgContent)
	items, _, err := r.UpdatedProjects(bg, co, from, to)
	if err != nil {
		t.Fatal(err)
	}
	var card []string
	for _, it := range items {
		if contentNorm(it.Title) == "nhà z" {
			card = it.Changes
		}
	}
	if got := strings.Join(card, "|"); got != "Cài đặt báo giá|Nhà cung cấp của dự án|Bóc tách: thêm 2 dòng|Thêm bản nháp" {
		t.Errorf("thẻ: nội dung cập nhật = %q", got)
	}

	pc, err := r.ProjectChanges(bg, co, ma("o2"), from, to)
	if err != nil || pc == nil {
		t.Fatalf("ProjectChanges: %v %v", pc, err)
	}
	got := map[string]string{}
	for _, c := range pc.Changes {
		got[c.What] = c.Detail
	}
	want := map[string]string{"Thêm bản nháp": "Bản 2", "Cài đặt báo giá": "Bản 2", "Nhà cung cấp của dự án": ma("o1"),
		"Bóc tách": "Thêm 2 dòng ở B (Bản 2)"}
	if len(got) != len(want) || len(pc.Changes) != len(want) {
		t.Errorf("ProjectChanges = %+v, muốn %v", pc.Changes, want)
	}
	for k, v := range want {
		if d, ok := got[k]; !ok || d != v {
			t.Errorf("ProjectChanges[%q] = %q (có: %v), muốn %q", k, d, ok, v)
		}
	}
	if pc.Title != "Nhà Z" {
		t.Errorf("tên dự án: %q", pc.Title)
	}
	if pc, err := r.ProjectChanges(bg, other, ma("o2"), from, to); err != nil || pc != nil {
		t.Errorf("dự án công ty khác phải nil: %+v %v", pc, err)
	}

	id := jsval.S(ins("db_san_pham", omap.Of("ma_sp", ma("SP"), "ten_sp", "Đèn sửa", "ngay_tao", before, "ngay_cap_nhat", in1,
		"nguoi_tao", "zz_ch_"+tag, "cong_ty_id", co)).Val("id"))
	ins("users", omap.Of("username", "zz_ch_"+tag, "ho_ten", "Người Thử", "password_hash", "x", "cong_ty_id", co))
	hist := func(c, field, t string) {
		ins("db_san_pham_history", omap.Of("ma_sp", ma("SP"), "field", field, "old_value", "1", "new_value", "2",
			"changed_by_name", "zz_ch_"+tag, "changed_at", t, "cong_ty_id", c))
	}
	hist(co, "GIÁ BÁN LẺ", in1)
	hist(co, chgDeleteSP, in1)  // sản phẩm khác cùng mã bị xoá: không liệt kê
	hist(co, "MÀU SẮC", before) // trước khoảng
	hist(other, "THƯƠNG HIỆU", in1)
	sc, err := r.ProductChanges(bg, co, id, from, to)
	if err != nil || sc == nil {
		t.Fatalf("ProductChanges: %v %v", sc, err)
	}
	if len(sc.Changes) != 1 || sc.Changes[0].What != "Giá bán lẻ" || sc.Changes[0].Detail != "1 → 2" || sc.Changes[0].Who != "Người Thử" ||
		sc.CompanyID != co || sc.Ma != ma("SP") {
		t.Errorf("ProductChanges = %+v", sc)
	}
	if sc, err := r.ProductChanges(bg, other, id, from, to); err != nil || sc != nil {
		t.Errorf("sản phẩm công ty khác phải nil: %+v %v", sc, err)
	}

	// sản phẩm kho chung Dezon (công ty được dùng): người sửa = tên công ty Dezon, không lộ họ tên nhân viên Dezon
	dz, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id,ten", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(dz) == 0 {
		t.Fatal("database thử cần công ty chính (la_cong_ty_chinh):", err)
	}
	dzID, dzTen := jsval.S(dz[0].Val("id")), jsval.S(dz[0].Val("ten"))
	dzUser, dzMa := "zz_chdz_"+tag, ma("DZ")
	t.Cleanup(func() {
		_, _ = db.Remove(bg, "db_san_pham", contentCo(dzID)+"&"+database.Eq("ma_sp", dzMa), ns)
		_, _ = db.Remove(bg, "db_san_pham_history", contentCo(dzID)+"&"+database.Eq("ma_sp", dzMa), ns)
		_, _ = db.Remove(bg, "users", database.Eq("username", dzUser), ns)
	})
	idDZ := jsval.S(ins("db_san_pham", omap.Of("ma_sp", dzMa, "ten_sp", "Đèn Dezon", "ngay_tao", before, "nguoi_tao", dzUser,
		"cong_ty_id", dzID)).Val("id"))
	ins("users", omap.Of("username", dzUser, "ho_ten", "Nhân Viên Dezon", "password_hash", "x", "cong_ty_id", dzID))
	ins("db_san_pham_history", omap.Of("ma_sp", dzMa, "field", "GIÁ BÁN LẺ", "old_value", "1", "new_value", "2",
		"changed_by_name", dzUser, "changed_at", in1, "cong_ty_id", dzID))
	if _, err := db.Update(bg, "cong_ty", database.Eq("id", co), omap.Of("dung_sp_dezon", true), ns); err != nil {
		t.Fatal(err)
	}
	sc, err = r.ProductChanges(bg, co, idDZ, from, to)
	if err != nil || sc == nil || sc.CompanyID != dzID || len(sc.Changes) != 1 || sc.Changes[0].Who != dzTen {
		t.Errorf("kho chung: người sửa phải là %q: %+v %v", dzTen, sc, err)
	}
	// sản phẩm khác của Dezon cùng mã, khác nhà cung cấp: vào SameKey để xét mức của lịch sử chung
	ins("db_san_pham", omap.Of("ma_sp", dzMa, "ten_sp", "Đèn Dezon B", "thuong_hieu", "ZZ_Hãng", "nha_cung_cap", "ZZ_NCC B", "cong_ty_id", dzID))
	sc, err = r.ProductChanges(bg, co, idDZ, from, to)
	if err != nil || sc == nil || len(sc.SameKey) != 1 || sc.SameKey[0] != (ProductBrand{"ZZ_Hãng", "ZZ_NCC B"}) {
		t.Errorf("SameKey: %+v %v", sc, err)
	}
	if sc != nil && sc.CodeLeft {
		t.Error("CodeLeft: chưa có sản phẩm nào rời mã")
	}
	// có sản phẩm cùng mã bị xoá / đổi mã (kể cả ngoài khoảng), dòng của công ty khác không tính
	roiMa := func(c, field string) {
		ins("db_san_pham_history", omap.Of("ma_sp", dzMa, "field", field, "old_value", "a", "new_value", "", "changed_at", before, "cong_ty_id", c))
	}
	roiMa(co, chgDeleteSP)
	if sc, err := r.ProductChanges(bg, co, idDZ, from, to); err != nil || sc == nil || sc.CodeLeft {
		t.Errorf("CodeLeft theo dòng của công ty khác: %+v %v", sc, err)
	}
	for _, f := range []string{chgDeleteSP, categories.LabelOf("ma_sp")} {
		roiMa(dzID, f)
		if sc, err := r.ProductChanges(bg, co, idDZ, from, to); err != nil || sc == nil || !sc.CodeLeft || len(sc.Changes) != 1 {
			t.Errorf("CodeLeft %s: %+v %v", f, sc, err)
		}
		_, _ = db.Remove(bg, "db_san_pham_history", contentCo(dzID)+"&"+database.Eq("ma_sp", dzMa)+"&"+contentInList("field", []string{f}), ns)
	}
	// người của chính Dezon xem: vẫn thấy họ tên
	if sc, err := r.ProductChanges(bg, dzID, idDZ, from, to); err != nil || sc == nil || len(sc.Changes) != 1 || sc.Changes[0].Who != "Nhân Viên Dezon" {
		t.Errorf("Dezon xem sản phẩm của mình: %+v %v", sc, err)
	}
}

// Trên database thử: ProductOwners (= phần đọc database của materials.anLichSu) - chủ của mọi sản phẩm mang mã, thêm khoá theo
// thương hiệu cũ / mới của dòng đổi thương hiệu; mã có dòng xoá / đổi mã, hoặc không còn sản phẩm -> đóng (chủ = mọi sản phẩm của công ty,
// không xét thương hiệu cũ). Không đọc sản phẩm / lịch sử công ty khác.
func TestProductOwnersDB(t *testing.T) {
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
	mkCo := func(ten string) string {
		return jsval.S(ins("cong_ty", omap.Of("ten", ten, "ma", "ZZPO"+strconv.FormatInt(time.Now().UnixNano()%1e9, 36))).Val("id"))
	}
	co, other := mkCo("zz_larkowners A"), mkCo("zz_larkowners B")
	t.Cleanup(func() {
		for _, id := range []string{co, other} {
			f := database.Eq("cong_ty_id", id)
			_, _ = db.Remove(bg, "db_san_pham", f, ns)
			_, _ = db.Remove(bg, "db_san_pham_history", f, ns)
			_, _ = db.Remove(bg, "cong_ty", database.Eq("id", id), ns)
		}
	})
	tag := strconv.FormatInt(time.Now().UnixNano(), 36)
	ma := func(s string) string { return "ZZPO-" + tag + "-" + s }
	sp := func(c, m, ten, who, th string) {
		ins("db_san_pham", omap.Of("ma_sp", m, "ten_sp", ten, "nguoi_tao", who, "thuong_hieu", th, "nha_cung_cap", "NCC "+th, "cong_ty_id", c))
	}
	hist := func(c, m, field, old, new string) {
		ins("db_san_pham_history", omap.Of("ma_sp", m, "field", field, "old_value", old, "new_value", new, "cong_ty_id", c))
	}
	nccLabel := "THƯƠNG HIỆU"
	sp(co, ma("A"), "Đèn A1", "u1", "N1")
	sp(co, ma("A"), "Đèn A2", "u2", "N2") // biến thể cùng mã, người tạo khác
	hist(co, ma("A"), nccLabel, "N0", "N1")
	sp(other, ma("A"), "Đèn A khác", "u9", "N9")
	hist(other, ma("A"), nccLabel, "N8", "N9")
	sp(co, ma("D"), "Đèn D", "u3", "N3")
	hist(co, ma("D"), chgDeleteSP, "Đèn cũ", "")
	hist(co, ma("D"), nccLabel, "N7", "N3") // đóng: không xét thương hiệu cũ

	r := NewContentRepo(db, nil).(*pgContent)
	key := contracts.OwnerKey
	check := func(m string, wantClosed bool, want []string) {
		t.Helper()
		got, closed, err := r.ProductOwners(bg, co, m)
		if err != nil {
			t.Fatalf("ProductOwners(%s): %v", m, err)
		}
		sort.Strings(want)
		if closed != wantClosed || strings.Join(got, "\x00") != strings.Join(want, "\x00") {
			t.Errorf("ProductOwners(%s) = %q, %v; muốn %q, %v", m, got, closed, want, wantClosed)
		}
	}
	all := []string{key("u1", "N1"), key("u2", "N2"), key("u3", "N3")}
	check(ma("A"), false, []string{key("u1", "N1"), key("u1", "N0"), key("u2", "N2"), key("u2", "N0"), key("u2", "N1")})
	check(ma("D"), true, all)
	check(ma("X"), true, all) // không còn sản phẩm mang mã
}
