package companies

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/contracts"
)

type fakeLoai struct{}

func (fakeLoai) NewCompanyPkg(context.Context, string) (contracts.NewCompanyPkg, error) {
	return contracts.NewCompanyPkg{}, nil
}
func (fakeLoai) CustomCompanyType(_ context.Context, k string) (bool, error) {
	return k == "x-dai-ly", nil
}

func TestLoaiHopLeCustom(t *testing.T) {
	ctx := context.Background()
	s := &Service{newCompany: fakeLoai{}}
	for k, want := range map[string]bool{"ncc": true, "x-dai-ly": true, "x-khac": false, "": false} {
		if got, _ := s.loaiHopLe(ctx, k); got != want {
			t.Errorf("%q: muốn %v, gặp %v", k, want, got)
		}
	}
	if err := s.checkPhanLoai(ctx, "x-khac"); err == nil {
		t.Error("hạng mục lạ phải lỗi")
	}
	if got, _ := (&Service{}).loaiHopLe(ctx, "x-dai-ly"); got {
		t.Error("không có settings: chỉ nhận hạng mục có sẵn")
	}
}
