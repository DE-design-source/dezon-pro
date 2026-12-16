package purchasing

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeSupplierAcc: AccessChecker + SupplierAccountReader giả: tài khoản "ncc" mở nhà cung cấp "Anfaco", "nv" là nhân viên thường.
type fakeSupplierAcc struct{}

func (fakeSupplierAcc) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return true, nil
}
func (fakeSupplierAcc) LegacyAny(context.Context, *actor.Actor, string) (bool, error) {
	return true, nil
}
func (fakeSupplierAcc) SupplierAccountOf(_ context.Context, a *actor.Actor) (bool, bool, []string, error) {
	if a.U == "ncc" {
		return true, false, []string{" anfaco "}, nil
	}
	return false, true, nil, nil
}

// Quản lý đơn hàng trên database thử: tài khoản NCC chỉ thấy đơn của mình, đổi trạng thái, ghi / xoá thanh toán, công nợ;
// nhân viên thường bị 403; công ty khác không thấy đơn.
func TestSupplierOrdersDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	const pre = "ZZ_SO_"
	no := database.Opt{NoScope: true}
	clean := func() {
		for _, x := range [][2]string{{tblThanhToan, "ma_don"}, {tblDonCT, "ma_don"}, {tblDon, "ma_don"}, {"cong_ty", "ma"}} {
			if _, err := db.Remove(bg, x[0], x[1]+"=like."+pre+"*", no); err != nil {
				t.Errorf("dọn %s: %v", x[0], err)
			}
		}
	}
	clean()
	t.Cleanup(clean)

	taoCT := func(ten string) context.Context {
		t.Helper()
		rows, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", pre+ten, "ma", pre+ten), no)
		if err != nil || len(rows) != 1 {
			t.Fatalf("tạo công ty: %v", err)
		}
		return tenant.With(bg, tenant.Ctx{UID: 0, Role: "staff", CongTyID: rows[0].Val("id")})
	}
	ctxA, ctxB := taoCT("A"), taoCT("B")
	them := func(ctx context.Context, ma, ncc string, tong float64) {
		t.Helper()
		if _, err := db.InsertOne(ctx, tblDon, omap.Of("ma_don", ma, "ma_du_an", "DA1", "ten_du_an", "Villa", "nha_cung_cap", ncc,
			"so_sp", 1.0, "tong_truoc_vat", tong, "vat", 0.0, "tong_cong", tong, "trang_thai", ttChoDuyet)); err != nil {
			t.Fatal(err)
		}
		if _, err := db.InsertOne(ctx, tblDonCT, omap.Of("ma_don", ma, "ten_sp", "Đèn", "so_luong", 1.0, "don_gia", tong, "thanh_tien", tong,
			"sort_no", 0.0)); err != nil {
			t.Fatal(err)
		}
	}
	them(ctxA, pre+"A1", "Anfaco", 1000)
	them(ctxA, pre+"A2", "Lyk", 500)
	them(ctxB, pre+"B1", "Anfaco", 700)

	s := New(Deps{DB: db, Access: fakeSupplierAcc{}})
	ncc := &actor.Actor{U: "ncc", R: "staff"}
	nv := &actor.Actor{U: "nv", R: "staff"}
	adm := &actor.Actor{U: "ad", R: "admin"}

	if _, err := s.SupplierOrders(ctxA, nv); st(err) != 403 {
		t.Fatalf("nhân viên thường phải 403, được %v", err)
	}
	mine := func(ctx context.Context, a *actor.Actor) []string {
		t.Helper()
		r, err := s.SupplierOrders(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, o := range r.Val("orders").([]any) {
			if m := o.(*omap.Map); len(m.Val("maDon").(string)) > len(pre) && m.Val("maDon").(string)[:len(pre)] == pre {
				out = append(out, m.Val("maDon").(string))
			}
		}
		return out
	}
	if g := mine(ctxA, ncc); len(g) != 1 || g[0] != pre+"A1" {
		t.Fatalf("NCC chỉ thấy đơn Anfaco của công ty mình: %v", g)
	}
	if g := mine(ctxA, adm); len(g) != 2 {
		t.Fatalf("admin thấy mọi đơn của công ty: %v", g)
	}
	if _, err := s.SupplierOrder(ctxA, ncc, pre+"A2"); st(err) != 404 {
		t.Fatalf("đơn NCC khác phải 404: %v", err)
	}
	if _, err := s.SupplierOrder(ctxA, ncc, pre+"B1"); st(err) != 404 {
		t.Fatalf("đơn công ty khác phải 404: %v", err)
	}

	d, err := s.SetSupplierOrderStatus(ctxA, ncc, pre+"A1", "Đang giao")
	if err != nil || d.Val("trangThai") != "Đang giao" || d.Val("nguoiCapNhat") != "ncc" {
		t.Fatalf("đổi trạng thái: %v %v", d, err)
	}
	if _, err := s.SetSupplierOrderStatus(ctxA, ncc, pre+"A1", "Lạ"); st(err) != 400 {
		t.Fatalf("trạng thái lạ phải 400: %v", err)
	}
	if _, err := s.AddSupplierPayment(ctxA, ncc, pre+"A1", omap.Of("amount", "1.200")); st(err) != 400 {
		t.Fatalf("vượt công nợ phải 400: %v", err)
	}
	d, err = s.AddSupplierPayment(ctxA, ncc, pre+"A1", omap.Of("amount", 400.0, "date", "2026-12-01", "note", "CK"))
	if err != nil || d.Val("daTra") != 400.0 || d.Val("conNo") != 600.0 || d.Val("thanhToan") != "Trả một phần" {
		t.Fatalf("thanh toán 1 phần: %v %v", d, err)
	}
	ps := d.Val("payments").([]any)
	if len(ps) != 1 || ps[0].(*omap.Map).Val("ngay") != "2026-12-01" {
		t.Fatalf("payments: %v", ps)
	}
	d, err = s.AddSupplierPayment(ctxA, adm, pre+"A1", omap.Of("amount", 600.0))
	if err != nil || d.Val("conNo") != 0.0 || d.Val("thanhToan") != "Đã thanh toán" {
		t.Fatalf("trả hết: %v %v", d, err)
	}
	r, err := s.SupplierOrders(ctxA, ncc)
	if err != nil {
		t.Fatal(err)
	}
	if sm := r.Val("summary").(*omap.Map); sm.Val("daThu").(float64) < 1000 {
		t.Fatalf("tổng hợp: %v", sm)
	}
	pid := ps[0].(*omap.Map).Val("id")
	if _, err := s.DeleteSupplierPayment(ctxA, nv, pre+"A1", "1"); st(err) != 403 {
		t.Fatalf("nhân viên xoá thanh toán phải 403: %v", err)
	}
	d, err = s.DeleteSupplierPayment(ctxA, ncc, pre+"A1", jsval.Str(pid))
	if err != nil || d.Val("conNo") != 400.0 {
		t.Fatalf("xoá thanh toán: %v %v", d, err)
	}
	if _, err := s.SetSupplierOrderStatus(ctxA, ncc, pre+"A1", "Huỷ"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddSupplierPayment(ctxA, ncc, pre+"A1", omap.Of("amount", 1.0)); st(err) != 400 {
		t.Fatalf("đơn huỷ không nhận thanh toán: %v", err)
	}
}

func st(err error) int {
	n, _ := apperr.Status(err)
	return n
}
