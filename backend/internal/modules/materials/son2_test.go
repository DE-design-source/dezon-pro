package materials

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Sơn nước (son2, chỉ bản Go): ngành đã đóng dấu thì giữ, đề mục "Sơn nước", THÔNG TIN CHÍNH theo file "sơn nước v2.xlsx"
// kèm khối định mức; cùng hạng mục nhưng chưa đóng dấu vẫn đoán là son (cùng đề mục).
func TestProdToObjSon2(t *testing.T) {
	p := prodToObj(omap.Of("ma_sp", "WS-RS", "ten_sp", "Sơn ngoại thất Weathershield Royal Shine", "nganh", "son2",
		"hang_muc", "Sơn ngoại thất", "mau_sac", "Màu trắng", "do_phu", "11 - 13 m2/lít/lớp", "kich_thuoc", "18L",
		"phan_khuc_son", "Siêu cao cấp", "vai_tro", "phủ", "do_phu_min", "11", "do_phu_max", "13", "dv_do_phu", "m2/L",
		"co_so_do_phu", "Mỗi lớp", "do_phu_tinh", "11", "dinh_muc_m2", "0.182", "dv_dinh_muc", "L/m2", "so_lop_min", "2", "so_lop_max", "2",
		"be_mat", "Bề mặt bóng", "thoi_gian_kho", "30 phút", "mui", "Đặc tính"))
	if p.Val("nganh") != "son2" || p.Val("muc") != "Sơn nước" {
		t.Errorf("nganh %v, muc %v", p.Val("nganh"), p.Val("muc"))
	}
	// Theo đúng file "sơn nước v2.xlsx": Thông tin chính 5 dòng, Thông số kỹ thuật có đơn vị sau độ phủ / định mức
	if got, want := jsval.ToString(p.Val("moTa")), "Phân khúc: Siêu cao cấp\nHạng mục: Sơn ngoại thất\nKích thước: 18L\nVai trò: phủ\nBề mặt hoàn thiện: Bề mặt bóng"; got != want {
		t.Errorf("moTa:\n%s\nmuốn:\n%s", got, want)
	}
	want := "Độ phủ min: 11 m2/L\nĐộ phủ max: 13 m2/L\nĐịnh mức (/m²): 0.182 L/m2\nĐộ phủ gốc (TDS): 11 - 13 m2/lít/lớp\n" +
		"Số lớp min: 2\nSố lớp max: 2\nThời gian khô: 30 phút\nMùi: Đặc tính"
	if got := jsval.ToString(p.Val("kichThuoc")); got != want {
		t.Errorf("kichThuoc (Thông số kỹ thuật):\n%s\nmuốn:\n%s", got, want)
	}
	son := prodToObj(omap.Of("ma_sp", "X", "ten_sp", "X", "hang_muc", "Sơn ngoại thất", "do_phu", "13"))
	if son.Val("nganh") != "son" || son.Val("muc") != "Sơn nước" || !strings.Contains(jsval.ToString(son.Val("moTa")), "Độ phủ: 13") {
		t.Errorf("son đổi: %s", js(son))
	}
}

// Trên qspro_gotest (đã chạy migration 0073): nhập hàng loạt 1 SP ngành son2 -> đóng dấu nganh = son2, 11 cột mới vào
// product_paint_specs (đọc lại qua view product_catalog); thông số ngoài hạng mục (Dung môi) bị bỏ. Dọn sạch ở cuối.
func TestImportSon2DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	root := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	ns := database.Opt{NoScope: true}
	const ma, maDM, maCT = "ZZ_GOTEST_SON2", "ZZ_GOTEST_SON2_DM", "zz-gotest-son2"
	var ctID any
	don := func() {
		for _, m := range []string{ma, maDM} {
			_, _ = db.Remove(root, "db_san_pham", database.Eq("ma_sp", m), ns)
			_, _ = db.Remove(root, "db_san_pham_history", database.Eq("ma_sp", m), ns)
		}
		if ctID != nil {
			_, _ = db.Remove(root, "audit_log", database.Eq("cong_ty_id", ctID), ns)
		}
		_, _ = db.Remove(root, "cong_ty", database.Eq("ma", maCT), ns)
	}
	don()
	t.Cleanup(don)
	ct, err := db.InsertOne(root, "cong_ty", omap.Of("ten", "ZZ_GOTEST_SON2", "ma", maCT), ns)
	if err != nil {
		t.Fatal(err)
	}
	ctID = ct[0].Val("id")
	deps := stubDeps{repo: db}
	s := New(Deps{DB: db, Auditor: deps, Users: deps, UserFmt: deps, Notifier: deps, Admins: deps, Uploader: &fakeUploader{}})
	a := &actor.Actor{U: "zz_son2_admin", R: "admin"}
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ctID})

	raw := omap.Of("HẠNG MỤC", "son ngoai that", "TÊN SẢN PHẨM", "ZZ sơn ngoại thất son2", "MÃ SẢN PHẨM", ma, "MÀU SẮC", "Màu trắng",
		"ĐỘ PHỦ", "11 - 13 m2/lít/lớp", "KÍCH THƯỚC", "18L", "GIÁ BÁN LẺ", 2890000.0,
		"PHÂN KHÚC", "Siêu cao cấp", "VAI TRÒ", "phủ", "ĐỘ PHỦ MIN", "11", "ĐỘ PHỦ MAX", "13", "ĐƠN VỊ ĐỘ PHỦ", "m2/L",
		"CƠ SỞ ĐỘ PHỦ", "Mỗi lớp", "ĐỘ PHỦ DÙNG TÍNH", "11", "ĐỊNH MỨC (/M²)", "0.182", "ĐƠN VỊ ĐỊNH MỨC", "L/m2",
		"SỐ LỚP MIN", "2", "SỐ LỚP MAX", "2")
	rawDM := omap.Of("HẠNG MỤC", "Dung môi & phụ gia", "TÊN SẢN PHẨM", "ZZ dung môi son2", "MÃ SẢN PHẨM", maDM, "KÍCH THƯỚC", "5L",
		"GIÁ BÁN LẺ", 450000.0, "VAI TRÒ", "dung môi", "ĐỊNH MỨC (/M²)", "0.5")
	out, err := s.ImportCommit(ctx, a, []any{omap.Of("_nganh", "son2", "_raw", raw), omap.Of("_nganh", "son2", "_raw", rawDM)})
	if err != nil || jsval.ToNumber(out.Val("inserted")) != 2 {
		t.Fatalf("nhập: %v %s", err, js(out))
	}
	doc := func(m string) *omap.Map {
		rows, err := db.Select(root, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("ma_sp", m), Limit: 1, NoScope: true})
		if err != nil || len(rows) != 1 {
			t.Fatalf("đọc %s: %v %d", m, err, len(rows))
		}
		return rows[0]
	}
	r := doc(ma)
	want := map[string]string{"nganh": "son2", "hang_muc": "Sơn ngoại thất", "do_phu": "11 - 13 m2/lít/lớp", "kich_thuoc": "18L",
		"phan_khuc_son": "Siêu cao cấp", "vai_tro": "phủ", "do_phu_min": "11", "do_phu_max": "13", "dv_do_phu": "m2/L",
		"co_so_do_phu": "Mỗi lớp", "do_phu_tinh": "11", "dinh_muc_m2": "0.182", "dv_dinh_muc": "L/m2", "so_lop_min": "2", "so_lop_max": "2"}
	for c, w := range want {
		if g := jsval.ToString(r.Val(c)); g != w {
			t.Errorf("%s = %q, muốn %q", c, g, w)
		}
	}
	if jsval.ToString(r.Val("cong_ty_id")) != jsval.ToString(ctID) {
		t.Errorf("cong_ty_id %v, muốn %v", r.Val("cong_ty_id"), ctID)
	}
	dm := doc(maDM)
	if dm.Val("nganh") != "son2" || dm.Val("vai_tro") != "dung môi" || jsval.Truthy(dm.Val("dinh_muc_m2")) {
		t.Errorf("Dung môi: nganh %v, vai_tro %v, dinh_muc_m2 %v (phải bị bỏ)", dm.Val("nganh"), dm.Val("vai_tro"), dm.Val("dinh_muc_m2"))
	}
}
