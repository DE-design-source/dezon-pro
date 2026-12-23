package access

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// cmodsFake: kho giả có đọc lô công ty + dòng trần; order = thứ tự công ty trả về; calls đếm số lần đọc (không N+1).
type cmodsFake struct {
	*fakeRepo
	order  []string
	extra  []*omap.Map // dòng trần của công ty không có trong danh sách
	err    error
	nCts   int
	nCeils int
}

func (f *cmodsFake) AllCompanies(_ context.Context) ([]*omap.Map, error) {
	f.nCts++
	if f.err != nil {
		return nil, f.err
	}
	out := []*omap.Map{}
	for _, id := range f.order {
		out = append(out, f.companies[id])
	}
	return out, nil
}

func (f *cmodsFake) CompanyCeilingRows(_ context.Context) ([]*omap.Map, error) {
	f.nCeils++
	out := append([]*omap.Map{}, f.extra...)
	for _, id := range f.order {
		if r := f.grants[id+"|"]; r != nil {
			out = append(out, omap.Of("cong_ty_id", id, "quyen", r.Val("quyen")))
		}
	}
	return out, nil
}

// cmodsWorld: c1 chưa có trần, tính năng rỗng (= mọi phân hệ); c2 chưa có trần, tính năng "boc,muahang"; c3 trần riêng:
// QS chỉ xem Bóc tách, Kinh doanh chỉ sửa (không xem), HR tắt hết tab, Chat xem; c4 trần riêng rỗng.
func cmodsWorld() *cmodsFake {
	f := &cmodsFake{fakeRepo: newFake(), order: []string{"c1", "c2", "c3", "c4"}}
	f.company("c1", "").company("c2", "boc,muahang").company("c3", "boc").company("c4", "")
	f.grant("c3", "", g("qs.boc:view;kinhdoanh.pipeline:edit;chat.main:view").Set("hr", omap.New()), "")
	f.grant("c4", "", omap.New(), "")
	f.extra = []*omap.Map{omap.Of("cong_ty_id", "zz", "quyen", g("qs.boc:view"))}
	return f
}

func allModKeys(skip ...string) string {
	no := map[string]bool{}
	for _, k := range skip {
		no[k] = true
	}
	keys := []string{}
	for _, m := range cat.Modules {
		if !no[m.Key] {
			keys = append(keys, `"`+m.Key+`"`)
		}
	}
	return "[" + strings.Join(keys, ",") + "]"
}

func TestCompanyModules(t *testing.T) {
	f := cmodsWorld()
	s := newSvc(f.fakeRepo)
	s.cmods = f
	r, err := s.CompanyModules(context.Background(), superA)
	if err != nil {
		t.Fatal(err)
	}
	if f.nCts != 1 || f.nCeils != 1 {
		t.Fatalf("đọc lô: %d lần công ty, %d lần trần", f.nCts, f.nCeils)
	}
	mods, _ := r.Val("modules").([]any)
	if len(mods) != len(cat.Modules) || js(t, mods[0]) != `{"key":"newsfeed","label":"Newsfeed"}` {
		t.Fatalf("modules = %s", js(t, mods))
	}
	want := `[{"id":"c1","modules":` + allModKeys() + `,"custom":false},` +
		`{"id":"c2","modules":` + allModKeys("kinhdoanh", "thietke", "thicong", "hr") + `,"custom":false},` +
		`{"id":"c3","modules":["chat","qs"],"custom":true},` +
		`{"id":"c4","modules":[],"custom":true}]`
	if got := js(t, r.Val("companies")); got != want {
		t.Fatalf("companies =\n%s\nmuốn\n%s", got, want)
	}
	// cùng nguồn với trần đang quyết định quyền (companyCeiling)
	for _, id := range f.order {
		ceil, _, err := s.companyCeiling(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range r.Val("companies").([]any) {
			co := c.(*omap.Map)
			if co.Val("id") != id {
				continue
			}
			got := map[string]bool{}
			for _, k := range co.Val("modules").([]any) {
				got[k.(string)] = true
			}
			for _, m := range cat.Modules {
				if ceil.any(m.Key, actionBit["view"]) != got[m.Key] {
					t.Errorf("%s/%s lệch trần hiệu lực", id, m.Key)
				}
			}
		}
	}
}

func TestCompanyModulesDenied(t *testing.T) {
	f := cmodsWorld()
	s := newSvc(f.fakeRepo)
	s.cmods = f
	for _, a := range []*actor.Actor{adminA, staffA, nil} {
		if _, err := s.CompanyModules(context.Background(), a); status(err) != 403 {
			t.Errorf("%v = %v", a, err)
		}
	}
	if f.nCts != 0 {
		t.Fatal("bị chặn mà vẫn đọc")
	}
	// lỗi đọc -> trả lỗi, không trả danh sách rỗng
	f.err = errors.New("hỏng")
	if r, err := s.CompanyModules(context.Background(), superA); err == nil || r != nil {
		t.Fatalf("lỗi đọc = %v %v", r, err)
	}
	// không có kho đọc lô -> 503
	s2 := newSvc(newFake())
	if _, err := s2.CompanyModules(context.Background(), superA); status(err) != 503 {
		t.Fatalf("không có kho = %v", err)
	}
}

// Repo cài CompanyModulesRepository -> New tự dùng.
func TestCompanyModulesRepoFromDeps(t *testing.T) {
	f := cmodsWorld()
	s := New(Deps{Repo: f})
	if s.cmods != f {
		t.Fatal("không dùng kho đọc lô của Repo")
	}
}

// HTTP: chỉ super (admin / nhân viên 403 "Chỉ quản trị hệ thống"), trả {"ok":true,"result":{"modules":[...],"companies":[...]}}.
func TestCompanyModulesHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := cmodsWorld()
	s := New(Deps{Repo: f})
	call := func(a *actor.Actor) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, a) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/access/company-modules", nil))
		return w.Code, w.Body.String()
	}
	for _, a := range []*actor.Actor{adminA, staffA} {
		if code, out := call(a); code != 403 || out != `{"error":"Chỉ quản trị hệ thống"}` {
			t.Errorf("%s = %d %s", a.R, code, out)
		}
	}
	if f.nCts != 0 {
		t.Fatal("bị chặn mà vẫn đọc")
	}
	code, out := call(superA)
	if code != 200 || !strings.HasPrefix(out, `{"ok":true,"result":{"modules":[{"key":"newsfeed","label":"Newsfeed"},`) ||
		!strings.Contains(out, `{"id":"c3","modules":["chat","qs"],"custom":true}`) {
		t.Errorf("super = %d %s", code, out)
	}
}

// Đọc lô chạm trần cmodsMax: báo lỗi, không cắt im lặng (phân hệ của công ty bị cắt sẽ bị đếm sai).
func TestCmodsFullBaoLoiKhiChamTran(t *testing.T) {
	full := make([]*omap.Map, cmodsMax)
	if _, err := cmodsFull(full, nil); err == nil || err.Error() != msgCmodsMax {
		t.Fatalf("chạm trần phải báo lỗi: %v", err)
	}
	if rows, err := cmodsFull(full[:cmodsMax-1], nil); err != nil || len(rows) != cmodsMax-1 {
		t.Fatalf("dưới trần giữ nguyên: %d %v", len(rows), err)
	}
}
