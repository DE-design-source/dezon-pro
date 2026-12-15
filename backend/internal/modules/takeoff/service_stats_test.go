package takeoff

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// ListAllLines: như pgRepo trên ret["ListAllLines"] (theo id tăng dần).
func (f *fakeRepo) ListAllLines(_ context.Context, afterID any, limit int) ([]*omap.Map, error) {
	rows, err := f.call("ListAllLines", []any{str(afterID), limit}, nil)
	out := []*omap.Map{}
	for _, r := range rows {
		if (afterID == nil || jsval.ToNumber(r.Val("id")) > jsval.ToNumber(afterID)) && len(out) < limit {
			out = append(out, r)
		}
	}
	return out, err
}

// Nhiều dòng hơn 1 trang: đọc tới hết (kể cả khi số dòng chia hết cho trang), không sót / lặp; thứ tự như ListLines.
func TestStatLinesPhanTrang(t *testing.T) {
	const rows = `[{"id":1,"ma_du_an":"A","sort_no":3},{"id":2,"ma_du_an":"B","sort_no":1},{"id":3,"ma_du_an":"A","sort_no":null},` +
		`{"id":4,"ma_du_an":"A","sort_no":1},{"id":5,"ma_du_an":"A","sort_no":1},{"id":6,"ma_du_an":"B","sort_no":0}]`
	v, err := omap.DecodeString(rows)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ page, calls int }{{1, 7}, {2, 4}, {4, 2}, {6, 2}, {100, 1}} {
		f := &fakeRepo{ret: omap.Of("ListAllLines", v)}
		r, err := New(Deps{Repo: f}).statLines(context.Background(), nil, c.page)
		if err != nil {
			t.Fatal(err)
		}
		ids := func(ma string) string {
			var out []string
			for _, l := range r[ma] {
				out = append(out, jsval.S(jsval.Get(l, "lineId")))
			}
			return strings.Join(out, ",")
		}
		if ids("A") != "4,5,1,3" || ids("B") != "6,2" || len(r) != 2 {
			t.Errorf("trang %d: A = %s, B = %s", c.page, ids("A"), ids("B"))
		}
		if n := nCalls(f, "ListAllLines"); n != c.calls {
			t.Errorf("trang %d: đọc %d lần, muốn %d", c.page, n, c.calls)
		}
	}
}

// Trên qspro_gotest: đọc theo trang nhỏ = GetLines từng dự án.
func TestStatLinesDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	don := func() {
		_, _ = pool.Exec(bg, `delete from projects where project_code like 'ZZ\_STATL\_%'`)
		_, _ = pool.Exec(bg, `delete from companies where name = 'ZZ_STATL'`)
	}
	don()
	t.Cleanup(don)
	var ct string
	if err := pool.QueryRow(bg, `insert into companies (name) values ('ZZ_STATL') returning id::text`).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	ctx := tenant.With(bg, tenant.Ctx{UID: "68cb6934-c871-4681-8cfe-def02ba28b0c", Role: "admin", CongTyID: ct})
	mas := []string{"ZZ_STATL_1", "ZZ_STATL_2"}
	for i, ma := range mas {
		if _, err := db.InsertOne(ctx, "du_an", omap.Of("ma_da", ma, "ten_du_an", ma)); err != nil {
			t.Fatal(err)
		}
		var rows []*omap.Map
		for j := range 5 {
			rows = append(rows, omap.Of("ma_du_an", ma, "sort_no", float64((j*3+i)%4), "ten_sp", "ZZ", "nhom", "3.2", "so_luong", float64(j+1)))
		}
		if _, err := db.Insert(ctx, "db_bao_gia", rows); err != nil {
			t.Fatal(err)
		}
	}
	s := New(Deps{DB: db})
	r, err := s.statLines(ctx, nil, 3)
	if err != nil || len(r) != 2 {
		t.Fatalf("%d dự án, %v", len(r), err)
	}
	for _, ma := range mas {
		want, err := s.GetLines(ctx, ma)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range want {
			want[i] = statLine(jsval.AsMap(l))
		}
		if g, w := mustJSON(t, r[ma]), mustJSON(t, want); g != w {
			t.Errorf("%s:\n %s\n %s", ma, g, w)
		}
	}
}
