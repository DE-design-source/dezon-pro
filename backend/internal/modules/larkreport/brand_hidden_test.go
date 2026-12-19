package larkreport

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// hiddenBrandRules: luật giả có HidesRow - thương hiệu trong hide (chữ thường) ở mức "Ẩn", trừ sản phẩm do người xem (nv) tạo.
type hiddenBrandRules map[string]bool

func (r hiddenBrandRules) Denied(string, string, string, string) bool { return false }
func (r hiddenBrandRules) Has(string) bool                            { return false }
func (r hiddenBrandRules) HidesRow(owner string) bool {
	b, _ := contracts.OwnerBrand(owner)
	return r[strings.ToLower(b)] && contracts.OwnerUser(owner) != "nv"
}

type hiddenBrandAccess struct {
	*itemsAccess
	rules contracts.OwnerRules
}

func (f *hiddenBrandAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return f.rules, nil
}

// hiddenBrandContent: sản phẩm / nhà cung ứng / ghi danh của thương hiệu Uten (bị Ẩn) và Anfaco.
type hiddenBrandContent struct{ contentFakeContent }

func hbOw(u, brand string) string { return contracts.OwnerKey(u, brand) }

func (f *hiddenBrandContent) NewProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "Uten 1", Extra: "Uten", owners: []string{hbOw("b", "Uten")}},
		{Title: "Anfaco 1", Extra: "Anfaco", owners: []string{hbOw("b", "Anfaco")}},
		{Title: "Uten của tôi", Extra: "Uten", owners: []string{hbOw("nv", "Uten")}},
	}, 3, nil
}
func (f *hiddenBrandContent) UpdatedProducts(ctx context.Context, co string, a, b time.Time) ([]Item, int, error) {
	return f.NewProducts(ctx, co, a, b)
}
func (f *hiddenBrandContent) NewSuppliers(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "Uten", Extra: "2 sản phẩm", owners: []string{hbOw("b", "Uten"), hbOw("c", "Uten")}},
		{Title: "Uten mix", Extra: "2 sản phẩm", owners: []string{hbOw("b", "Uten"), hbOw("nv", "Uten")}},
		{Title: "Anfaco", Extra: "1 sản phẩm", owners: []string{hbOw("b", "Anfaco")}},
	}, 3, nil
}
func (f *hiddenBrandContent) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{
		{Title: "Uten 1", Extra: "Nhà A", owners: []string{hbOw("b", "Uten")}},
		{Title: "Anfaco 1", Extra: "Nhà A", owners: []string{hbOw("b", "Anfaco")}},
	}, 2, nil
}

// Mức "Ẩn" theo thương hiệu: "Xem tất cả" của báo cáo Lark bỏ cả dòng sản phẩm của thương hiệu đó (trừ sản phẩm do người xem
// tạo), nhà cung ứng mới bỏ khi mọi sản phẩm đều bị Ẩn; count giảm theo.
func TestItemsBrandHidden(t *testing.T) {
	co := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	acc := &hiddenBrandAccess{itemsAccess: &itemsAccess{can: map[string]bool{"sanpham": true, "boc": true}},
		rules: hiddenBrandRules{"uten": true}}
	s := &Service{content: &hiddenBrandContent{}, access: acc}
	cases := map[string]string{
		KeySpMoi:     "Anfaco 1;Uten của tôi|2",
		KeySpCapNhat: "Anfaco 1;Uten của tôi|2",
		KeyNccMoi:    "Uten mix;Anfaco|2",
		KeySpGhiDanh: "Anfaco 1|1",
	}
	for key, want := range cases {
		r, err := s.Items(co, a, key, "1764460800", "1764547200")
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		titles := []string{}
		for _, x := range r.Val("items").([]any) {
			titles = append(titles, x.(*omap.Map).Val("title").(string))
		}
		got := strings.Join(titles, ";") + "|" + fmt.Sprint(r.Val("count"))
		if got != want {
			t.Errorf("%s = %q, muốn %q", key, got, want)
		}
	}
}

// Mức "Ẩn": lịch sử thay đổi của sản phẩm thuộc thương hiệu bị Ẩn -> 404 như không có sản phẩm; thương hiệu khác vẫn đọc được.
func TestChangesBrandHidden(t *testing.T) {
	a := &actor.Actor{U: "nv", R: "staff"}
	f := chgProduct()
	pc := f.prod["c1"]["7"]
	b, _ := contracts.OwnerBrand(pc.Owner)
	s := chgSvc(f, &chgAccess{can: map[string]bool{"sanpham": true}, owner: hiddenBrandRules{strings.ToLower(b): true}})
	if _, err := s.Changes(chgCtx("c1"), a, "", "7", "", ""); chgStatus(err) != 404 || err.Error() != msgChgNoSP {
		t.Fatalf("sản phẩm bị Ẩn: %v", err)
	}
	s = chgSvc(chgProduct(), &chgAccess{can: map[string]bool{"sanpham": true}, owner: hiddenBrandRules{"thương hiệu khác": true}})
	if _, err := s.Changes(chgCtx("c1"), a, "", "7", "", ""); err != nil {
		t.Fatalf("thương hiệu khác: %v", err)
	}
}
