package companies

import (
	"context"
	"testing"
	"time"

	"qspro-backend/internal/shared/omap"
)

type catalogStub struct{ n int }

func (c *catalogStub) ClearCatalogCache() { c.n++ }

// upRepo: fakeRepo + ghi công ty (trả dòng đã ghi).
type upRepo struct{ *fakeRepo }

func (r upRepo) UpdateCongTy(_ context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", id, "ten", "A")}, nil
}

// Bật / tắt "dùng kho SP Dezon" thì danh mục đệm (materials, 5 phút) phải bỏ ngay; đổi trường khác thì không.
func TestDungSpDezonXoaDanhMucDem(t *testing.T) {
	cat := &catalogStub{}
	s := &Service{repo: upRepo{&fakeRepo{}}, now: time.Now, auditor: &auditStub{}, creator: &creatorStub{}, catalog: cat}
	if _, err := s.UpdateCongTy(context.Background(), super, "ID-1", omap.Of("dungSpDezon", true)); err != nil {
		t.Fatal(err)
	}
	if cat.n != 1 {
		t.Fatalf("bật dung_sp_dezon: muốn xoá danh mục đệm 1 lần, được %d", cat.n)
	}
	if _, err := s.UpdateCongTy(context.Background(), super, "ID-1", omap.Of("email", "a@b.vn")); err != nil {
		t.Fatal(err)
	}
	if cat.n != 1 {
		t.Fatalf("đổi email không được xoá danh mục đệm, đã xoá %d lần", cat.n)
	}
}
