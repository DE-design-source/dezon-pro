package purchasing

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// Mức theo thương hiệu: chủ sản phẩm là khoá người tạo + thương hiệu (contracts.OwnerKey) nên mức theo thương hiệu
// của fake ("NCC Ẩn") áp lên đơn / phiếu như luật theo người tạo; sản phẩm do chính người xem tạo vẫn thấy giá.
var nccCatalog = fakeCatalog{
	omap.Of("recordId", "1", "ma", "N-1", "ten", "Gạch", "thuongHieu", " NCC ẩn ", "nguoiTao", "a"),
	omap.Of("recordId", "2", "ma", "N-2", "ten", "Gạch của tôi", "thuongHieu", "NCC Ẩn", "nguoiTao", "AN"),
	omap.Of("recordId", "3", "ma", "N-3", "ten", "Đá", "thuongHieu", "NCC Mở", "nguoiTao", "a"),
	omap.Of("recordId", "4", "ma", "", "ten", "Sơn không mã", "thuongHieu", "ncc ẩn", "nguoiTao", ""),
}

func TestGiaTheoNcc(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}

	_, _, reg := ownerSvc(nccCatalog, ownerAccess{}, dongHang("N-1", "Gạch"), dongHang("N-3", "Đá"))
	r, err := reg.Call(ctx, "getPurchaseOrder", a, "MH-1")
	if err != nil {
		t.Fatal(err)
	}
	m := r.(*omap.Map)
	items := m.Val("items").([]any)
	if got := jsonOf(t, items[0]); !strings.Contains(got, `"donGia":0,"thanhTien":0`) || !strings.Contains(got, `"_an":`) {
		t.Errorf("dòng N-1 (NCC bị ẩn) phải ẩn giá: %s", got)
	}
	if got := jsonOf(t, items[1]); !strings.Contains(got, `"donGia":100,"thanhTien":200`) {
		t.Errorf("dòng N-3 (NCC được mở) phải giữ giá: %s", got)
	}
	if m.Val("total") != 0.0 || jsonOf(t, m.Val("an")) != `["chu"]` {
		t.Errorf("tổng đơn phải ẩn: %s", jsonOf(t, m))
	}
	for _, fn := range []string{"listPurchaseRequests", "listDeXuat"} {
		r, err := reg.Call(ctx, fn, a, nil)
		if err != nil {
			t.Fatal(fn, err)
		}
		if h := r.([]any)[0].(*omap.Map); h.Val("total") != 0.0 {
			t.Errorf("%s phải ẩn tổng: %s", fn, jsonOf(t, h))
		}
		if got := jsonOf(t, r); strings.Contains(got, "\x1f") || strings.Contains(got, `\u001f`) {
			t.Errorf("%s lọt ký tự phân cách khoá chủ: %s", fn, got)
		}
	}

	// sản phẩm NCC bị ẩn nhưng do chính người xem tạo (so chữ thường): thấy giá
	_, _, reg = ownerSvc(nccCatalog, ownerAccess{}, dongHang("N-2", "Gạch của tôi"), dongHang("N-3", "Đá"))
	if r, _ = reg.Call(ctx, "getPurchaseOrder", a, "MH-1"); r.(*omap.Map).Val("total") == 0.0 {
		t.Errorf("sản phẩm của chính mình phải thấy giá: %s", jsonOf(t, r))
	}

	// gửi đơn / phiếu có sản phẩm NCC bị ẩn: 403 như N46, câu lỗi không lọt khoá chủ, không ghi gì
	s, repo, _ := ownerSvc(nccCatalog, ownerAccess{})
	don := omap.Of("orders", []any{omap.Of("supplier", "NCC Ẩn", "items", []any{omap.Of("ma", "n-1", "ten", "Gạch", "sl", 1.0, "donGia", 100.0)})})
	_, err = s.SendPurchaseRequestGated(ctx, a, don)
	if st, _ := apperr.Status(err); st != 403 || !strings.Contains(err.Error(), "n-1") || strings.Contains(err.Error(), "\x1f") {
		t.Errorf("gửi đơn có sản phẩm NCC bị ẩn: %v", err)
	}
	dx := omap.Of("loai", "ck", "items", []any{omap.Of("ma", "N-1", "ten", "Gạch", "sl", 1.0, "donGiaGoc", 120.0, "donGia", 100.0)})
	if _, err := s.SendDeXuatGated(ctx, a, dx); err == nil {
		t.Error("gửi đề xuất có sản phẩm NCC bị ẩn phải bị từ chối")
	} else if st, _ := apperr.Status(err); st != 403 {
		t.Errorf("gửi đề xuất có sản phẩm NCC bị ẩn: %v", err)
	}
	if len(repo.ins) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", repo.calls)
	}
	// dòng không mã, nguồn theo spId (bản đồ byID cũng mang khoá chủ có nhà cung cấp; người tạo trống vẫn áp luật NCC)
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ten", "Sơn không mã", "extra", omap.Of("spId", "4"))}); err == nil {
		t.Error("dòng theo spId của sản phẩm NCC bị ẩn phải bị từ chối")
	} else if strings.Contains(err.Error(), "\x1f") {
		t.Errorf("câu lỗi lọt ký tự phân cách: %v", err)
	}
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "N-2", "ten", "Gạch của tôi"), omap.Of("ma", "N-3", "ten", "Đá"),
		omap.Of("ten", "Đá", "extra", omap.Of("spId", "3"))}); err != nil {
		t.Errorf("sản phẩm của mình / NCC được mở: %v", err)
	}
}
