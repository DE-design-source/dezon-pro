package delivery

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// poRepo: kho giả trả dòng theo id (như database), service phải tự xếp theo dự án / giai đoạn / công việc.
type poRepo struct {
	Repository
	asked []any
}

func (r *poRepo) ListProjects(ctx context.Context, kind string) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", 2.0, "loai", kind, "ten", "Hai"), omap.Of("id", 1.0, "loai", kind, "ten", "Một")}, nil
}

func (r *poRepo) PurchaseTasks(ctx context.Context, ids []any) ([]*omap.Map, error) {
	r.asked = ids
	row := func(id, project, phase, order float64) *omap.Map {
		return omap.Of("id", id, "du_an_id", project, "giai_doan_id", phase, "ten", "V"+jsval.Str(id), "thu_tu", order,
			"don_mua", []any{omap.Of("id", "x")}, "quy_trinh_mua", nil)
	}
	return []*omap.Map{row(1, 1, 10, 0), row(2, 2, 20, 0), row(3, 2, 21, 5), row(4, 2, 21, 1), row(5, 2, 21, 1)}, nil
}

func (r *poRepo) PhaseOrders(ctx context.Context, ids []any) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", 10.0, "thu_tu", 0.0), omap.Of("id", 20.0, "thu_tu", 3.0), omap.Of("id", 21.0, "thu_tu", 1.0)}, nil
}

func poHTTP(s *Service, a *actor.Actor, kind string) (int, string) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(func(c *gin.Context) {
		if a != nil {
			actor.Set(c, a)
			c.Request = c.Request.WithContext(tenant.With(c.Request.Context(), tenant.Ctx{UID: "u", Role: a.R, CongTyID: a.CT}))
		}
	})
	s.RegisterRoutes(e.Group("/api/v1"))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/delivery/purchase-items?kind="+kind, nil))
	return w.Code, w.Body.String()
}

func TestDonMuaGopHTTP(t *testing.T) {
	user := func(ct any) *actor.Actor { return &actor.Actor{UID: "u", U: "an", R: "user", CT: ct} }
	for _, c := range []struct {
		name  string
		a     *actor.Actor
		perms string
		kind  string
		want  int
	}{
		{"chưa đăng nhập", nil, "", "design", 401},
		{"có thietke", user("ct"), "thietke", "design", 200},
		{"có thietke, hỏi thi công", user("ct"), "thietke", "construction", 403},
		{"không có quyền", user("ct"), "boc", "design", 403},
		{"loại lạ", user("ct"), "thietke", "xyz", 400},
		{"thiếu loại", user("ct"), "thietke", "", 400},
		{"chưa gắn công ty", user(nil), "thietke", "design", 403},
		{"super chưa xem như công ty", &actor.Actor{UID: "u", R: "super"}, "", "design", 400},
	} {
		r := &poRepo{}
		code, out := poHTTP(New(Deps{Repo: r, Access: legacyAccess{perms: c.perms}}), c.a, c.kind)
		if code != c.want {
			t.Errorf("%s: %d %s, muốn %d", c.name, code, out, c.want)
		}
		if c.want != 200 {
			if r.asked != nil || strings.Contains(out, "purchaseItems") {
				t.Errorf("%s: bị từ chối mà vẫn đọc đơn mua", c.name)
			}
			continue
		}
		if !strings.Contains(out, `{"projects":2,"tasks":[{"projectId":2,"project":"Hai","taskId":4,"task":"V4","purchaseFlow":null,"purchaseItems":[{"id":"x"}]}`) {
			t.Errorf("%s: %s", c.name, out)
		}
		got := fmt.Sprint(regexp.MustCompile(`"taskId":\d+`).FindAllString(out, -1))
		if got != `["taskId":4 "taskId":5 "taskId":3 "taskId":2 "taskId":1]` {
			t.Errorf("%s: thứ tự %s", c.name, got)
		}
	}
}

func TestDocHetTheoTrang(t *testing.T) {
	for _, total := range []int{0, 2, 3, 6, 7} {
		calls := 0
		rows, err := readAll(3, func(after string, limit int) ([]*omap.Map, error) {
			calls++
			from := 0
			if after != "" {
				if _, err := fmt.Sscanf(after, "&id=gt.%d", &from); err != nil {
					return nil, err
				}
			}
			out := []*omap.Map{}
			for id := from + 1; id <= total && len(out) < limit; id++ {
				out = append(out, omap.Of("id", float64(id)))
			}
			return out, nil
		})
		if err != nil || len(rows) != total || calls != total/3+1 {
			t.Errorf("%d dòng: đọc được %d sau %d lần (%v)", total, len(rows), calls, err)
		}
	}
}

// countRepo: kho thật, đếm số lệnh đọc mà PurchaseItems dùng.
type countRepo struct {
	Repository
	n int
}

func (r *countRepo) ListProjects(ctx context.Context, kind string) ([]*omap.Map, error) {
	r.n++
	return r.Repository.ListProjects(ctx, kind)
}
func (r *countRepo) PurchaseTasks(ctx context.Context, ids []any) ([]*omap.Map, error) {
	r.n++
	return r.Repository.PurchaseTasks(ctx, ids)
}
func (r *countRepo) PhaseOrders(ctx context.Context, ids []any) ([]*omap.Map, error) {
	r.n++
	return r.Repository.PhaseOrders(ctx, ids)
}

// Trên qspro_gotest: kết quả gộp giống hệt ghép từ ListProjects + GetProject từng dự án, số lệnh đọc không tăng theo số dự án, tách công ty.
func TestDonMuaGopDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	clean := func() {
		if pool, err := db.Pool(); err == nil {
			_, _ = pool.Exec(bg, `delete from delivery_projects where name like 'ZZ\_dm%'`)
		}
	}
	clean()
	t.Cleanup(clean)
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	repo := &countRepo{Repository: newPgRepo(db)}
	s := New(Deps{DB: db, Repo: repo, Projects: noProjects{}, Access: legacyAccess{}})
	as := func(ct any) (context.Context, *actor.Actor) {
		return tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct}), &actor.Actor{U: "an", R: "admin", CT: ct}
	}
	must := func(v any, err error) *omap.Map {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v.(*omap.Map)
	}
	list := func(m *omap.Map, k string) []any { return m.Val(k).([]any) }
	// seed: 1 dự án, 2 giai đoạn tạo ngược thứ tự, mỗi giai đoạn 2 việc có đơn (thứ tự ngược) + 1 việc không có đơn
	seed := func(ctx context.Context, a *actor.Actor, kind, name string) float64 {
		id := must(s.CreateProject(ctx, a, omap.Of("kind", kind, "name", name))).Val("id").(float64)
		for _, order := range []int{9, 8} {
			ph := must(s.AddPhase(ctx, a, id, omap.Of("name", fmt.Sprint("ZZ GĐ ", order), "sortOrder", order))).Val("id")
			for _, n := range []int{3, 2, 1} {
				b := omap.Of("name", fmt.Sprintf("%s %d.%d", name, order, n), "phaseId", ph, "start", "2026-11-01", "end", "2026-11-02", "sortOrder", n)
				if n != 2 {
					b.Set("purchaseItems", []any{omap.Of("id", "x", "item", "Thép", "value", 756, "buyer", []any{"Ý", "Tân"})})
				}
				if n == 1 {
					b.Set("purchaseFlow", []any{omap.Of("key", "s1", "label", "Báo giá")})
				}
				must(s.AddTask(ctx, a, id, b))
			}
		}
		return id
	}
	old := func(ctx context.Context, a *actor.Actor, kind string) string {
		ps, tasks := list(must(s.ListProjects(ctx, a, kind)), "projects"), []any{}
		for _, x := range ps {
			p := x.(*omap.Map)
			for _, ph := range list(must(s.GetProject(ctx, a, p.Val("id").(float64))), "phases") {
				for _, y := range list(ph.(*omap.Map), "tasks") {
					if k := y.(*omap.Map); len(list(k, "purchaseItems")) > 0 {
						tasks = append(tasks, omap.Of("projectId", p.Val("id"), "project", p.Val("name"), "taskId", k.Val("id"), "task", k.Val("name"),
							"purchaseFlow", k.Val("purchaseFlow"), "purchaseItems", k.Val("purchaseItems")))
					}
				}
			}
		}
		out, err := omap.MarshalString(omap.Of("projects", len(ps), "tasks", tasks))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	read := func(ctx context.Context, a *actor.Actor, kind string) (string, int) {
		repo.n = 0
		m := must(s.PurchaseItems(ctx, a, kind))
		n := repo.n
		out, err := omap.MarshalString(m)
		if err != nil {
			t.Fatal(err)
		}
		return out, n
	}

	ctxA, aA := as(cts[0].Val("id"))
	ctxB, aB := as(cts[1].Val("id"))
	seed(ctxA, aA, "design", "ZZ_dm A1")
	_, before := read(ctxA, aA, "design")
	for i := 2; i <= 5; i++ {
		seed(ctxA, aA, "design", fmt.Sprint("ZZ_dm A", i))
	}
	seed(ctxA, aA, "construction", "ZZ_dm TC")
	hidden := seed(ctxA, aA, "design", "ZZ_dm ẩn")
	if _, err := db.Update(ctxA, "tk_du_an", database.Eq("id", hidden), omap.Of("tach_khach_hang", true)); err != nil {
		t.Fatal(err)
	}
	seed(ctxB, aB, "design", "ZZ_dm B")

	got, after := read(ctxA, aA, "design")
	if before != 3 || after != 3 {
		t.Errorf("số lệnh đọc phải cố định 3: %d rồi %d", before, after)
	}
	if n := strings.Count(got, `"project":"ZZ_dm A`); n != 20 {
		t.Errorf("muốn 20 công việc có đơn của 5 dự án, có %d", n)
	}
	for _, bad := range []string{"ZZ_dm B", "ZZ_dm TC", "ZZ_dm ẩn", `8.2"`, `"purchaseItems":[]`} {
		if strings.Contains(got, bad) {
			t.Errorf("danh sách thiết kế của A lẫn %s", bad)
		}
	}
	for _, c := range []struct {
		name string
		ctx  context.Context
		a    *actor.Actor
		kind string
	}{{"A thiết kế", ctxA, aA, "design"}, {"A thi công", ctxA, aA, "construction"}, {"B thiết kế", ctxB, aB, "design"}} {
		got, _ := read(c.ctx, c.a, c.kind)
		if want := old(c.ctx, c.a, c.kind); got != want {
			t.Errorf("%s: khác ghép từng dự án\ngộp: %s\n cũ : %s", c.name, got, want)
		}
	}
	if got, _ := read(ctxB, aB, "design"); !strings.Contains(got, "ZZ_dm B 8.1") || strings.Contains(got, "ZZ_dm A") {
		t.Errorf("B phải chỉ thấy đơn của B: %s", got)
	}
}
