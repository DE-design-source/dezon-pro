package estimates

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"

	apperr "qspro-backend/internal/shared/errors"
)

const msgRA7 = "Bạn chưa được cấp quyền xem đủ công tác do Binh tạo nên không xoá / đổi tên được"

func coGoi(r *fakeRepo, c string) bool {
	return strings.Contains(","+strings.Join(r.calls, ",")+",", ","+c+",")
}

// RA7: người bị bỏ xem giá (ptDgnt) trên công tác do Binh tạo vẫn xoá / đổi tên / đổi mã / đổi đơn vị công tác đó được.
// Dòng bóc tách / Phần thô lấy từ công tác (theo ctId, mã hoặc tên + đơn vị, loại + hạng mục) mất nguồn -> hết bị ẩn, lộ giá
// đã chép vào dòng. (materials chặn tương ứng bằng chanXoaChu / chanDinhDanh.)
func TestRA7CtXoaDoiDinhDanh(t *testing.T) {
	ctx := context.Background()
	rules := chuAccess{rules: chuBo("ptDgnt/view")}
	s, r, _ := chuSvc(rules)
	r.remove = func(any) ([]*omap.Map, error) { return chuRows()[:1], nil }
	out, err := s.CtDeleteGated(ctx, testActor, []any{"c1"})
	if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != msgRA7 || coGoi(r, "remove") {
		t.Errorf("LỖ: xoá công tác của Binh dù bị bỏ xem giá: %v %v calls=%v", mustJSON(t, out), err, r.calls)
	}
	// xoá hàng loạt: một công tác bị chặn -> không xoá công tác nào
	s, r, _ = chuSvc(rules)
	r.get = func(id any) (*omap.Map, error) {
		if id == "c2" {
			return chuRows()[1], nil
		}
		return chuRows()[0], nil
	}
	r.remove = func(any) ([]*omap.Map, error) { return chuRows()[:1], nil }
	if _, err = s.CtDeleteGated(ctx, testActor, []any{"c2", "c1"}); err == nil || coGoi(r, "remove") {
		t.Errorf("LỖ: xoá hàng loạt có công tác của Binh: %v calls=%v", err, r.calls)
	}
	for _, p := range []*omap.Map{omap.Of("ten", "Tên khác"), omap.Of("ten", "Giàn ép cọc\ndòng 2"), omap.Of("maSP", "ZZ"),
		omap.Of("dvt", "cái"), omap.Of("loai", "kt_sobo"), omap.Of("hangMuc", "MEP"), omap.Of("maSP", "")} {
		s, r, ghi := chuSvc(rules)
		_, err := s.CtUpdateGated(ctx, testActor, "c1", p)
		if st, _ := apperr.Status(err); err == nil || st != 403 || err.Error() != msgRA7 || coGoi(r, "update") {
			t.Errorf("LỖ: đổi định danh công tác của Binh %s: err=%v ghi=%s", mustJSON(t, p), err, mustJSON(t, ghi))
		}
	}
	// gửi lại đúng giá trị đang lưu (form gửi đủ ô, khác hoa / thường, khoảng trắng hai đầu) -> được
	s, _, ghi := chuSvc(rules)
	p := omap.Of("loai", "", "hangMuc", "", "ten", " giàn ép cọc ", "dvt", "Bộ", "maSP", "KSHT-01", "gc", "mới")
	if _, err = s.CtUpdateGated(ctx, testActor, "c1", p); err != nil || ghi.Val("ghi_chu") != "mới" {
		t.Errorf("gửi lại định danh cũ phải được: %v %s", err, mustJSON(t, ghi))
	}
	// không có luật / luật với chủ khác / chỉ bỏ sửa: như cũ
	for _, acc := range []chuAccess{{}, {rules: fakeChu{"chi": tap("ptDgnt/view")}}, {rules: chuBo("ptDg/edit")}} {
		s, r, ghi := chuSvc(acc)
		r.remove = func(any) ([]*omap.Map, error) { return chuRows()[:1], nil }
		if o, err := s.CtDeleteGated(ctx, testActor, []any{"c1"}); err != nil || o.Val("ok") != 1.0 {
			t.Errorf("xoá phải như cũ: %v %v", err, mustJSON(t, o))
		}
		if _, err := s.CtUpdateGated(ctx, testActor, "c1", omap.Of("ten", "Tên khác", "dvt", "cái")); err != nil || ghi.Val("ten") != "Tên khác" {
			t.Errorf("sửa tên phải như cũ: %v %s", err, mustJSON(t, ghi))
		}
	}
	// lỗi đọc quyền: không xoá
	s, r, _ = chuSvc(chuAccess{err: apperr.New("db")})
	r.remove = func(any) ([]*omap.Map, error) { return chuRows()[:1], nil }
	if _, err = s.CtDeleteGated(ctx, testActor, []any{"c1"}); err == nil || coGoi(r, "remove") {
		t.Errorf("lỗi đọc quyền phải từ chối xoá: %v %v", err, r.calls)
	}
}

// RA7: đường đọc báo trường bị khoá sửa ("_khoa", sau "_an") để giao diện khoá ô.
func TestRA7CtKhoa(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		rules fakeChu
		want  string
	}{
		{chuBo("ptDgnt/view"), `["loai","hangMuc","ten","dvt","maSP"]`},
		{chuBo("ma_sp/view", "dvt/view"), `["loai","hangMuc","ten"]`},
		{chuBo("ptDgnt/edit", "ghi_chu/edit"), `["dgnt","gc","giaNCC","ckNT","mkPct"]`},
		{chuBo("ptDg/view", "ghi_chu/edit"), `["loai","hangMuc","ten","dvt","maSP","gc"]`},
	} {
		s, _, _ := chuSvc(chuAccess{rules: c.rules})
		r, err := s.CtListFor(ctx, testActor)
		if err != nil {
			t.Fatal(err)
		}
		m := jsval.AsMap(r[0])
		ks := m.Keys()
		if g := mustJSON(t, m.Val("_khoa")); g != c.want || ks[len(ks)-1] != "_khoa" {
			t.Errorf("%v: _khoa %s, muốn %s (khoá %v)", c.rules, g, c.want, ks)
		}
		if jsval.AsMap(r[1]).Has("_khoa") {
			t.Errorf("công tác của chủ khác bị khoá: %s", mustJSON(t, r[1]))
		}
	}
	s, _, _ := chuSvc(chuAccess{})
	r, _ := s.CtListFor(ctx, testActor)
	if jsval.AsMap(r[0]).Has("_khoa") {
		t.Errorf("không có luật mà có _khoa")
	}
}
