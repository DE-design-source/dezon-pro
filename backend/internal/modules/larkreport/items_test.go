package larkreport

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// itemsAccess: quyền giả - can["tab"] cho tab QS, legacy = chưa phân quyền N21, hidden = hạng mục bị ẩn ở Bóc tách.
type itemsAccess struct {
	can    map[string]bool
	legacy bool
	hidden map[string]bool
}

func (f *itemsAccess) Can(_ context.Context, _ *actor.Actor, module, tab, action string) (bool, error) {
	return module == "qs" && action == "view" && f.can[tab], nil
}
func (f *itemsAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) {
	return f.legacy, nil
}
func (f *itemsAccess) CatRules(context.Context, *actor.Actor, string) (contracts.CatRules, error) {
	if f.hidden == nil {
		return nil, nil
	}
	return itemsCats(f.hidden), nil
}

type itemsCats map[string]bool

func (c itemsCats) Can(string, string) bool                    { return true }
func (c itemsCats) Hidden(tab, code string) bool               { return tab == "boc" && c[code] }
func (c itemsCats) Denied(string, string, string, string) bool { return false }

// itemsLines: sản phẩm ghi danh có mã hạng mục.
type itemsLines struct{ contentFakeContent }

func (f *itemsLines) ProjectProducts(context.Context, string, time.Time, time.Time) ([]Item, int, error) {
	return []Item{{Title: "A", cat: "3.1"}, {Title: "B", cat: "4.2"}, {Title: "C"}}, 3, nil
}

func itemsStatus(err error) int {
	var ae *apperr.AppError
	if errors.As(err, &ae) {
		return ae.Status
	}
	return 0
}

func TestItems(t *testing.T) {
	co := tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"})
	a := &actor.Actor{U: "nv", R: "staff"}
	fc := &contentFakeContent{n: 2}
	acc := &itemsAccess{can: map[string]bool{"sanpham": true}}
	s := &Service{content: fc, access: acc}
	from, to := "1764460800", "1764547200" // 2025-11-30 00:00 -> 2025-12-01 00:00 UTC

	for _, c := range []struct{ key, from, to string }{
		{"la", from, to}, {KeySpMoi, "x", to}, {KeySpMoi, to, from}, {KeySpMoi, from, from}, {KeySpMoi, "1764460800", "1767225600"},
	} {
		if _, err := s.Items(co, a, c.key, c.from, c.to); itemsStatus(err) != 400 {
			t.Errorf("%+v: muốn 400, được %v", c, err)
		}
	}
	if _, err := s.Items(context.Background(), a, KeySpMoi, from, to); itemsStatus(err) != 400 || err.Error() != msgItemsCo {
		t.Errorf("không có công ty: %v", err)
	}
	if _, err := s.Items(co, nil, KeySpMoi, from, to); itemsStatus(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	if _, err := s.Items(co, a, KeyDuAnMoi, from, to); itemsStatus(err) != 403 || err.Error() != "Tài khoản không có quyền xem Dự án" {
		t.Errorf("không quyền tab Dự án: %v", err)
	}

	r, err := s.Items(co, a, KeySpMoi, from, to)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := omap.MarshalString(r)
	for _, want := range []string{`"key":"sp_moi"`, `"label":"Sản phẩm mới"`, `"from":"2025-11-30T00:00:00.000Z"`, `"to":"2025-12-01T00:00:00.000Z"`,
		`"cols":["Sản phẩm","Nhà cung ứng","Người tạo","Ngày tạo"]`, `"count":5`, `{"title":"sp_moi0","extra":"","who":"","at":null,"link":""}`} {
		if !strings.Contains(b, want) {
			t.Errorf("thiếu %s trong %s", want, b)
		}
	}
	if c := fc.calls[len(fc.calls)-1]; c.company != "c1" || c.from.Unix() != 1764460800 || c.to.Unix() != 1764547200 {
		t.Errorf("gọi đọc: %+v", c)
	}

	// chưa phân quyền N21 (vào được QS) -> xem được
	acc.legacy = true
	if _, err := s.Items(co, a, KeyDuAnMoi, from, to); err != nil {
		t.Errorf("legacy: %v", err)
	}

	// sản phẩm ghi danh: bỏ dòng của hạng mục bị ẩn ở Bóc tách
	s2 := &Service{content: &itemsLines{}, access: &itemsAccess{can: map[string]bool{"boc": true}, hidden: map[string]bool{"3.1": true}}}
	r, err = s2.Items(co, a, KeySpGhiDanh, from, to)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = omap.MarshalString(r)
	if strings.Contains(b, `"title":"A"`) || !strings.Contains(b, `"title":"B"`) || !strings.Contains(b, `"title":"C"`) || !strings.Contains(b, `"count":2`) {
		t.Errorf("lọc hạng mục: %s", b)
	}
}

// Mục còn dòng chưa hiện + có khoảng -> nút "Xem tất cả N mục" mở /qs?lark=..&from=..&to=.. thay cho dòng "…và N mục khác".
func TestCardSeeAll(t *testing.T) {
	r := contentSampleReport()
	r.appURL = "http://localhost:5173"
	r.Sections[1].From, r.Sections[1].To = contentT("2026-11-27T01:00:00Z"), contentT("2026-11-30T02:00:00Z")
	b, _ := omap.MarshalString(r.Card())
	if !strings.Contains(b, `"content":"Xem tất cả 25 mục"`) ||
		!strings.Contains(b, `"url":"http://localhost:5173/qs?from=1795741200&lark=sp_moi&to=1796004000"`) || strings.Contains(b, "…và 15 mục khác") {
		t.Errorf("nút xem tất cả: %s", b)
	}
}
