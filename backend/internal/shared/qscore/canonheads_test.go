package qscore

import (
	"reflect"
	"testing"

	"qspro-backend/internal/shared/specs"
)

// File mẫu CB & tủ điện (chỉ bản Go): tiêu đề "Mã SKU", "Số cực (Biến thể 1)"... đổi về nhãn ct-spec; file không có tiêu đề ALIAS giữ nguyên.
func TestCanonHeads(t *testing.T) {
	h := []string{"Mã SKU", "Tên sản phẩm", "Hạng mục", "Số cực (Biến thể 1)", "Dòng định mức (Biến thể 2)", "Cấp bảo vệ", "Link Catalogue", "Cột lạ"}
	canonHeads(specs.CT, h)
	want := []string{"MÃ SẢN PHẨM", "TÊN SẢN PHẨM", "HẠNG MỤC", "SỐ CỰC", "DÒNG ĐIỆN ĐỊNH MỨC (A)", "CHỈ SỐ IP", "LINK DATASHEET", "Cột lạ"}
	if !reflect.DeepEqual(h, want) {
		t.Errorf("canonHeads = %q", h)
	}
	cu := []string{"Tên sản phẩm", "Hạng mục", "Bảo hành"}
	canonHeads(specs.CT, cu)
	if !reflect.DeepEqual(cu, []string{"Tên sản phẩm", "Hạng mục", "Bảo hành"}) {
		t.Errorf("file kiểu cũ bị đổi tiêu đề: %q", cu)
	}
	if !laDongGoiY("VD: MCB Schneider", "") || laDongGoiY("MCB", "A9F74116") {
		t.Error("laDongGoiY sai")
	}
}
