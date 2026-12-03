package materials

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// brandRepo: kho giả cho phiếu IT #15 / #19. Select trả các dòng cùng mã; ghi lại lệnh ghi.
type brandRepo struct {
	rows      []*omap.Map
	updErr    error
	updated   []string
	inserted  []*omap.Map
	lastPatch *omap.Map
}

func (r *brandRepo) Select(_ context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	if table != "db_san_pham" {
		return nil, nil
	}
	if strings.HasPrefix(opt[0].Filter, "id=eq.") {
		return r.rows[:1], nil
	}
	if opt[0].Limit == 1 && len(r.rows) > 0 {
		return r.rows[:1], nil
	}
	return r.rows, nil
}
func (r *brandRepo) Insert(context.Context, string, []*omap.Map, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}
func (r *brandRepo) InsertOne(_ context.Context, table string, row *omap.Map, _ ...database.Opt) ([]*omap.Map, error) {
	if table == "db_san_pham" {
		r.inserted = append(r.inserted, row)
	}
	return []*omap.Map{omap.Of("id", 99.0)}, nil
}
func (r *brandRepo) Update(_ context.Context, _, filter string, patch *omap.Map, _ ...database.Opt) ([]*omap.Map, error) {
	r.updated = append(r.updated, filter)
	r.lastPatch = patch
	return nil, r.updErr
}
func (r *brandRepo) Remove(context.Context, string, string, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}

func TestSaveDbProductKhacThuongHieu(t *testing.T) {
	a := &actor.Actor{U: "adm"}
	sp := func(id float64, th, ncc string) *omap.Map {
		return omap.Of("id", id, "da_duyet", false, "thuong_hieu", th, "nha_cung_cap", ncc)
	}
	cases := []struct {
		name, th, ncc string
		rows          []*omap.Map
		wantUpd       string // "" = tạo mới
	}{
		{"khác thương hiệu -> tạo mới", "Ades", "", []*omap.Map{sp(1, "Aura Lighting", "Aura")}, ""},
		{"cùng thương hiệu (hoa thường) -> cập nhật", "aura lighting ", "", []*omap.Map{sp(1, "Aura Lighting", "Aura")}, "id=eq.1"},
		{"khác NCC -> tạo mới", "Aura Lighting", "NCC B", []*omap.Map{sp(1, "Aura Lighting", "NCC A")}, ""},
		{"dòng cũ trống thương hiệu -> cập nhật", "Ades", "", []*omap.Map{sp(1, "", "")}, "id=eq.1"},
		{"chọn đúng dòng cùng hãng", "Ades", "", []*omap.Map{sp(1, "Aura Lighting", ""), sp(2, "Ades", "")}, "id=eq.2"},
		{"không gửi thương hiệu -> như cũ", "", "", []*omap.Map{sp(1, "Aura Lighting", "")}, "id=eq.1"},
	}
	for _, c := range cases {
		repo := &brandRepo{rows: c.rows}
		s, _ := newSvc(repo, &fakeUploader{})
		data := omap.Of("TÊN SẢN PHẨM", "Profile nhôm", "MÃ SẢN PHẨM", "T2408", "THƯƠNG HIỆU", c.th, "NHÀ CUNG CẤP", c.ncc)
		if _, err := s.SaveDbProduct(context.Background(), a, data, omap.Of("noAudit", true)); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if c.wantUpd == "" {
			if len(repo.inserted) != 1 || len(repo.updated) != 0 {
				t.Errorf("%s: phải tạo mới, gặp insert=%d update=%v", c.name, len(repo.inserted), repo.updated)
			}
		} else if len(repo.updated) != 1 || repo.updated[0] != c.wantUpd || len(repo.inserted) != 0 {
			t.Errorf("%s: phải cập nhật %s, gặp insert=%d update=%v", c.name, c.wantUpd, len(repo.inserted), repo.updated)
		}
	}
}

func TestUpdateDbProductTrackedKhongMa(t *testing.T) {
	a := &actor.Actor{U: "adm"}
	repo := &brandRepo{rows: []*omap.Map{omap.Of("id", 5.0, "ma_sp", nil, "ten_sp", "Box", "ghi_chu", "a", "da_duyet", false)}}
	s, _ := newSvc(repo, &fakeUploader{})
	if _, err := s.UpdateDbProductTracked(context.Background(), a, "5", omap.Of("MÃ SẢN PHẨM", "", "GHI CHÚ", "b"), nil); err != nil {
		t.Fatal(err)
	}
	if repo.lastPatch == nil || repo.lastPatch.Has("ma_sp") {
		t.Errorf("SP không mã: không được ghi ma_sp rỗng, patch=%v", repo.lastPatch)
	}
	repo.updErr = &database.Error{Msg: "duplicate key value violates unique constraint", Code: "23505", Status: 409}
	_, err := s.UpdateDbProductTracked(context.Background(), a, "5", omap.Of("GHI CHÚ", "c"), nil)
	if err == nil || !strings.HasPrefix(err.Error(), "Trùng sản phẩm khác") {
		t.Errorf("23505 phải báo lỗi tiếng Việt, gặp %v", err)
	}
}
