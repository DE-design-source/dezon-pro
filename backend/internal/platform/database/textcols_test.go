package database

import (
	"strings"
	"testing"
)

func TestOutListTextCols(t *testing.T) {
	tb := &table{
		vi:  "thu",
		en:  "thu",
		v2e: map[string]string{"id": "id", "ten": "name"},
	}
	got := outList("GET", tb, "id,ten", "_t", "id")
	want := `_t."id"::text as "id", _t."name" as "ten"`
	if got != want {
		t.Fatalf("outList = %q, muốn %q", got, want)
	}
	if strings.Contains(outList("GET", tb, "id,ten", "_t"), "::text") {
		t.Fatal("mặc định không được ép text")
	}
}
