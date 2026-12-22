package larkreport

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestProjInfoDetail(t *testing.T) {
	long := strings.Repeat("a", 200)
	for _, c := range []struct{ f, o, n, want string }{
		{"Tên dự án", "Nhà A", "Nhà B", "Nhà A → Nhà B"},
		{"Địa điểm", "", "Hà Nội", "(trống) → Hà Nội"},
		{"Ghi chú", "x", "  ", "x → (trống)"},
		{"Hạng mục tự tạo", "A|B", "A| B |C|", "A, B → A, B, C"},
		{"Nhiếp ảnh gia", "Ông A", "Ông B", "Ông A → Ông B"},
		{"Ghi chú", long, "b", strings.Repeat("a", chgCut) + "… → b"},
	} {
		if got := projInfoDetail(c.f, c.o, c.n); got != c.want {
			t.Errorf("%s %q→%q: %q, cần %q", c.f, c.o, c.n, got, c.want)
		}
	}
}

func TestProjInfoNoTable(t *testing.T) {
	if !projInfoNoTable(&database.Error{Code: "PGRST205"}) || !projInfoNoTable(&database.Error{Code: "42P01"}) ||
		projInfoNoTable(&database.Error{Code: "42703"}) {
		t.Error("projInfoNoTable sai")
	}
}

// Trên database thử (TEST_DATABASE_URL, cần migration 0080): đọc đúng công ty, đúng mã, đúng khoảng; Who = họ tên.
func TestProjectInfoChangesDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "test") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử")
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	bg := context.Background()
	ns := database.Opt{NoScope: true}
	ins := func(tbl string, row *omap.Map) *omap.Map {
		t.Helper()
		rows, err := db.InsertOne(bg, tbl, row, ns)
		if err != nil {
			t.Fatalf("thêm %s: %v", tbl, err)
		}
		return rows[0]
	}
	tag := strconv.FormatInt(time.Now().UnixNano(), 36)
	mkCo := func(ten string) string {
		return jsval.S(ins("cong_ty", omap.Of("ten", ten, "ma", "ZZPI"+strconv.FormatInt(time.Now().UnixNano()%1e9, 36))).Val("id"))
	}
	co, other := mkCo("zz_projinfo A"), mkCo("zz_projinfo B")
	t.Cleanup(func() {
		for _, id := range []string{co, other} {
			f := database.Eq("cong_ty_id", id)
			_, _ = db.Remove(bg, "du_an_history", f, ns)
			_, _ = db.Remove(bg, "users", f, ns)
			_, _ = db.Remove(bg, "cong_ty", database.Eq("id", id), ns)
		}
	})
	user := "zz_pi_" + tag
	ins("users", omap.Of("username", user, "ho_ten", "Người Thử", "password_hash", "x", "cong_ty_id", co))
	ma := func(s string) string { return "ZZPI-" + tag + "-" + s }
	hist := func(cty, da, field, o, n, by, at string) {
		ins("du_an_history", omap.Of("cong_ty_id", cty, "ma_da", ma(da), "field", field, "old_value", o, "new_value", n,
			"changed_by_name", by, "changed_at", at))
	}
	hist(co, "a", "Trạng thái", "Bản nháp", "Hoàn thành", user, "2026-11-22T00:00:00Z")
	hist(co, "a", "Tên dự án", "Nhà A", "Nhà A2", user, "2026-11-21T00:00:00Z")
	hist(co, "b", "Địa điểm", "", "Hà Nội", "", "2026-11-23T00:00:00Z")
	hist(co, "a", "Ghi chú", "x", "y", user, "2026-11-10T00:00:00Z")    // ngoài khoảng
	hist(co, "c", "Ghi chú", "x", "y", user, "2026-11-22T00:00:00Z")    // mã khác
	hist(other, "a", "Ghi chú", "x", "y", user, "2026-11-22T00:00:00Z") // công ty khác

	r := NewContentRepo(db, nil).(*pgContent)
	from, to := contentT("2026-11-20T00:00:00Z"), contentT("2026-11-27T00:00:00Z")
	cs, err := r.projectInfoChanges(bg, co, []string{ma("a"), ma("b")}, from, to)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cs {
		got = append(got, c.At.UTC().Format("01-02")+"|"+c.Who+"|"+c.What+"|"+c.Detail+"|"+strings.TrimPrefix(c.ma, "ZZPI-"+tag+"-"))
	}
	want := []string{
		"11-21|Người Thử|Tên dự án|Nhà A → Nhà A2|a",
		"11-22|Người Thử|Trạng thái|Bản nháp → Hoàn thành|a",
		"11-23||Địa điểm|(trống) → Hà Nội|b",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("lịch sử:\n%s\ncần:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if cs, err := r.projectInfoChanges(bg, co, nil, from, to); err != nil || cs != nil {
		t.Errorf("không mã: %v %v", cs, err)
	}
}
