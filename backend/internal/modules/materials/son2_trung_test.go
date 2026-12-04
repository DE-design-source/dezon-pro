package materials

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Khoá trùng có ngành (migration 0074): lưu SP son2 cùng mã + biến thể + hãng + NCC với SP son phải tạo dòng son2 mới,
// không đè dòng son. Dòng cũ chưa ghi ngành vẫn khớp như trước; dòng gửi lên không có ngành giữ cách khớp cũ.
func TestSaveDbProductKhacNganh(t *testing.T) {
	a := &actor.Actor{U: "adm"}
	sp := func(id float64, ng any) *omap.Map {
		return omap.Of("id", id, "da_duyet", false, "thuong_hieu", "Dulux", "nha_cung_cap", "", "nganh", ng)
	}
	cases := []struct {
		name, ng, th string
		rows         []*omap.Map
		wantUpd      string // "" = tạo mới
	}{
		{"son2 gặp dòng son -> tạo mới", "son2", "Dulux", []*omap.Map{sp(1, "son")}, ""},
		{"son2 không thương hiệu gặp dòng son -> tạo mới", "son2", "", []*omap.Map{sp(1, "son")}, ""},
		{"son gặp dòng son -> cập nhật", "son", "Dulux", []*omap.Map{sp(1, "son")}, "id=eq.1"},
		{"son2 gặp son và son2 -> cập nhật dòng son2", "son2", "Dulux", []*omap.Map{sp(1, "son"), sp(2, "son2")}, "id=eq.2"},
		{"son2 gặp dòng chưa ghi ngành -> cập nhật như cũ", "son2", "Dulux", []*omap.Map{sp(1, nil)}, "id=eq.1"},
		{"son2 gặp dòng rỗng ngành và dòng son2 -> ưu tiên son2", "son2", "", []*omap.Map{sp(1, ""), sp(2, "son2")}, "id=eq.2"},
		{"không gửi ngành -> khớp như cũ", "", "Dulux", []*omap.Map{sp(1, "son")}, "id=eq.1"},
	}
	for _, c := range cases {
		repo := &brandRepo{rows: c.rows}
		s, _ := newSvc(repo, &fakeUploader{})
		data := omap.Of("TÊN SẢN PHẨM", "Sơn ngoại thất Weathershield", "MÃ SẢN PHẨM", "WS-RS", "THƯƠNG HIỆU", c.th, "KÍCH THƯỚC", "18L")
		if c.ng != "" {
			data.Set("NGÀNH HÀNG", c.ng)
		}
		r, err := s.SaveDbProduct(context.Background(), a, data, omap.Of("noAudit", true))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if c.wantUpd == "" {
			if len(repo.inserted) != 1 || len(repo.updated) != 0 || r.Val("created") != true {
				t.Fatalf("%s: phải tạo mới, gặp insert=%d update=%v", c.name, len(repo.inserted), repo.updated)
			}
			if g := repo.inserted[0].Val("nganh"); g != c.ng {
				t.Errorf("%s: dòng mới ngành %v, muốn %s", c.name, g, c.ng)
			}
		} else if len(repo.updated) != 1 || repo.updated[0] != c.wantUpd || len(repo.inserted) != 0 {
			t.Errorf("%s: phải cập nhật %s, gặp insert=%d update=%v", c.name, c.wantUpd, len(repo.inserted), repo.updated)
		}
	}
}

// Nhập hàng loạt ngành son2 (đóng dấu ngành qua _nganh) không cập nhật SP son cùng mã.
func TestImportSon2KhongDeSon(t *testing.T) {
	repo := &brandRepo{rows: []*omap.Map{omap.Of("id", 1.0, "da_duyet", true, "thuong_hieu", "Dulux", "nha_cung_cap", "", "nganh", "son")}}
	s, _ := newSvc(repo, &fakeUploader{})
	raw := omap.Of("HẠNG MỤC", "Sơn ngoại thất", "TÊN SẢN PHẨM", "Sơn ngoại thất Weathershield", "MÃ SẢN PHẨM", "WS-RS",
		"THƯƠNG HIỆU", "Dulux", "MÀU SẮC", "Màu trắng", "ĐỘ PHỦ", "11 - 13 m2/lít/lớp", "KÍCH THƯỚC", "18L", "GIÁ BÁN LẺ", 2890000.0)
	out, err := s.ImportCommit(context.Background(), &actor.Actor{U: "adm", R: "admin"}, []any{omap.Of("_nganh", "son2", "_raw", raw)})
	if err != nil {
		t.Fatal(err)
	}
	if jsval.ToNumber(out.Val("inserted")) != 1 || jsval.ToNumber(out.Val("updated")) != 0 || len(repo.updated) != 0 {
		t.Fatalf("phải thêm 1 SP son2, không cập nhật SP son: %s, update=%v", js(out), repo.updated)
	}
	if g := repo.inserted[0].Val("nganh"); g != "son2" {
		t.Errorf("ngành dòng mới %v", g)
	}
}

// dongTrung (quyền mục nhỏ so với dòng sẽ bị ghi) và trungBienThe (sao chép kho chung) cũng xét ngành.
func TestDongTrungKhacNganh(t *testing.T) {
	son := omap.Of("id", 1.0, "ma_sp", "WS-RS", "thuong_hieu", "Dulux", "nganh", "son", "kich_thuoc", "18L")
	repo := &brandRepo{rows: []*omap.Map{son}}
	s, _ := newSvc(repo, &fakeUploader{})
	ctx := context.Background()
	data := omap.Of("TÊN SẢN PHẨM", "Sơn", "MÃ SẢN PHẨM", "WS-RS", "THƯƠNG HIỆU", "Dulux", "KÍCH THƯỚC", "18L", "NGÀNH HÀNG", "son2")
	if cur, err := s.dongTrung(ctx, data); err != nil || cur != nil {
		t.Errorf("son2: dòng son không phải dòng sẽ bị ghi, gặp %v %v", cur, err)
	}
	data.Set("NGÀNH HÀNG", "son")
	if cur, err := s.dongTrung(ctx, data); err != nil || cur == nil || cur.Val("id") != 1.0 {
		t.Errorf("son: phải nhận dòng son, gặp %v %v", cur, err)
	}
	row := omap.Of("ma_sp", "WS-RS", "nganh", "son2", "kich_thuoc", "18L")
	if trung, err := s.trungBienThe(ctx, "WS-RS", row); err != nil || trung {
		t.Errorf("sao chép son2: dòng son không tính trùng, gặp %v %v", trung, err)
	}
	son.Set("nganh", nil)
	if trung, err := s.trungBienThe(ctx, "WS-RS", row); err != nil || !trung {
		t.Errorf("sao chép son2: dòng chưa ghi ngành vẫn tính trùng, gặp %v %v", trung, err)
	}
}
