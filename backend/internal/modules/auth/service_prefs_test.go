package auth

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type prefsUsers struct{}

func (prefsUsers) GetByID(_ context.Context, id any) (*omap.Map, error) {
	return omap.Of("id", id), nil
}

// rfqCols: nhận mảng rỗng và khoá sp.*, tối đa 60 phần tử.
func TestPrefCotYeuCauBaoGia(t *testing.T) {
	_, repo, _ := newMod()
	s := newPure(testSecret, 1e12)
	s.repo, s.users = repo, prefsUsers{}
	many := func(n int) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = "sp.cri"
		}
		return out
	}
	for name, c := range map[string]struct {
		v  any
		ok bool
	}{
		"rỗng": {[]any{}, true}, "sp.*": {[]any{"image", "sp.trang_thai_vat_ly"}, true}, "bỏ lưu": {nil, true}, "60": {many(60), true},
		"61": {many(61), false}, "không phải mảng": {"image", false}, "không phải chữ": {[]any{1.0}, false}, "quá dài": {[]any{strings.Repeat("a", 40)}, false},
	} {
		r, err := s.SetMyPref(context.Background(), &actor.Actor{UID: "u1"}, "rfqCols", c.v)
		if (err == nil) != c.ok || (err != nil && err.Error() != msgPrefCols) {
			t.Errorf("%s: %v", name, err)
		}
		if err == nil && c.v != nil && js(jsval.AsMap(r.Val("uiPrefs")).Val("rfqCols")) != js(c.v) {
			t.Errorf("%s: lưu %s", name, js(r))
		}
	}
}
