package contracts

import "testing"

func TestProductScopeLimited(t *testing.T) {
	cases := []struct {
		p    ProductScope
		want bool
	}{
		{ProductScope{Mode: "all", Dezon: true}, false},
		{ProductScope{Mode: "", Dezon: true}, false},
		{ProductScope{Mode: "all", Dezon: false}, true},
		{ProductScope{Mode: "own", Dezon: true}, true},
		{ProductScope{Mode: "none", Dezon: true}, true},
		{ProductScope{}, true},
	}
	for _, c := range cases {
		if got := c.p.Limited(); got != c.want {
			t.Errorf("%+v.Limited() = %v, muốn %v", c.p, got, c.want)
		}
	}
}
