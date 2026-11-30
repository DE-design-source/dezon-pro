package projects

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeLeadScoper: phạm vi khách giả (N25). vis nil = không giới hạn.
type fakeLeadScoper struct {
	vis   map[int64]bool
	err   error
	calls int
	last  *actor.Actor
}

func (f *fakeLeadScoper) VisibleLeads(_ context.Context, a *actor.Actor) (map[int64]bool, error) {
	f.calls++
	f.last = a
	if f.err != nil {
		return nil, f.err
	}
	if f.vis == nil {
		return nil, nil
	}
	out := map[int64]bool{}
	for k, v := range f.vis {
		out[k] = v
	}
	return out, nil
}

const kdStored = `{"source":["Facebook","Zalo"],"geo":{"1":{"tinh":"HN"},"2":{"tinh":"HCM"},"x":"lạ"},` +
	`"rating":{"2":5},"careOrder":{"1":0,"2":1,"3":2},"appt":{"1":[{"id":"a"}],"3":[{"id":"b"}]},"verified":{"2":{"by":"bob"}},` +
	`"projName":{"1":"Nhà A","2":"Nhà B"},"manager":["Lan"]}`

func kdRepo(t *testing.T, stored string) *fakeRepo {
	t.Helper()
	ret, err := omap.DecodeString(`{"ListCompanySettings":[{"khoa":"btFmt","gia_tri":{"x":1}},{"khoa":"kdOptions","gia_tri":` + stored + `}],` +
		`"ListProjDataKV":[],"FindCompanySetting":[{"khoa":"kdOptions"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	return &fakeRepo{ret: jsval.AsMap(ret)}
}

func kdCtx() context.Context {
	return ctxOf(omap.Of("uid", "u1", "role", "staff", "congTyId", "c1"))
}

func kdStaff() *actor.Actor { return &actor.Actor{UID: "u1", U: "nv1", R: "staff"} }

func TestKdGetUnrestrictedByteIdentical(t *testing.T) {
	plain, err := New(Deps{Repo: kdRepo(t, kdStored)}).GetProjData(kdCtx(), "__cty")
	if err != nil {
		t.Fatal(err)
	}
	want := mustJSON(t, plain)
	for _, ls := range []*fakeLeadScoper{nil, {}} {
		d := Deps{Repo: kdRepo(t, kdStored)}
		if ls != nil {
			d.LeadScope = ls
		}
		got, err := New(d).GetProjDataFor(kdCtx(), kdStaff(), "__cty")
		if err != nil {
			t.Fatal(err)
		}
		if s := mustJSON(t, got); s != want {
			t.Errorf("không giới hạn phải giữ nguyên:\n%s\n%s", s, want)
		}
	}
}

func TestKdGetRestrictedFilters(t *testing.T) {
	ls := &fakeLeadScoper{vis: map[int64]bool{1: true, 3: true}}
	svc := New(Deps{Repo: kdRepo(t, kdStored), LeadScope: ls})
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	a := kdStaff()
	res, err := reg.Call(kdCtx(), "getProjData", a, "__cty")
	if err != nil {
		t.Fatal(err)
	}
	if ls.last != a {
		t.Errorf("rpc getProjData phải chuyển actor cho LeadScoper")
	}
	got := mustJSON(t, jsval.AsMap(res).Val("kdOptions"))
	want := `{"source":["Facebook","Zalo"],"geo":{"1":{"tinh":"HN"}},"rating":{},"careOrder":{"1":0,"3":2},` +
		`"appt":{"1":[{"id":"a"}],"3":[{"id":"b"}]},"verified":{},"projName":{"1":"Nhà A"},"manager":["Lan"]}`
	if got != want {
		t.Errorf("kdOptions lọc sai:\n%s\n%s", got, want)
	}
	if s := mustJSON(t, jsval.AsMap(res).Val("btFmt")); s != `{"x":1}` {
		t.Errorf("khoá khác bị đổi: %s", s)
	}
	// mảng id (careOrder dạng mảng)
	f := kdFilter(jsval.AsMap(mustDecode(t, `{"careOrder":[3,"2",1,"01",2]}`)), map[int64]bool{1: true, 3: true})
	if s := mustJSON(t, f); s != `{"careOrder":[3,1]}` {
		t.Errorf("careOrder mảng lọc sai: %s", s)
	}
}

func TestKdGetSkipsScoperWithoutKdOptions(t *testing.T) {
	ls := &fakeLeadScoper{vis: map[int64]bool{}}
	f := &fakeRepo{}
	if _, err := New(Deps{Repo: f, LeadScope: ls}).GetProjDataFor(kdCtx(), kdStaff(), "DA-1"); err != nil {
		t.Fatal(err)
	}
	if ls.calls != 0 {
		t.Errorf("không có kdOptions thì không cần hỏi phạm vi, đã gọi %d lần", ls.calls)
	}
	ls.err = errors.New("db hỏng")
	if _, err := New(Deps{Repo: kdRepo(t, kdStored), LeadScope: ls}).GetProjDataFor(kdCtx(), kdStaff(), "__cty"); err == nil || err.Error() != "db hỏng" {
		t.Errorf("lỗi phạm vi phải trả ra, có %v", err)
	}
}

func mustDecode(t *testing.T, s string) any {
	t.Helper()
	v, err := omap.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func lastWrite(t *testing.T, f *fakeRepo, m string) *omap.Map {
	t.Helper()
	for i := len(f.log) - 1; i >= 0; i-- {
		e := jsval.AsMap(f.log[i])
		if e.Val("m") == m {
			return jsval.AsMap(jsval.AsArray(e.Val("a"))[1])
		}
	}
	t.Fatalf("không có lệnh %s: %s", m, mustJSON(t, f.log))
	return nil
}

func TestKdSetRestrictedMerges(t *testing.T) {
	ls := &fakeLeadScoper{vis: map[int64]bool{1: true, 3: true}}
	f := kdRepo(t, kdStored)
	svc := New(Deps{Repo: f, LeadScope: ls})
	// người bị giới hạn gửi bản đã lọc + sửa: geo 1 đổi, cố ghi geo 2 (ngoài phạm vi), thêm geo 3; bỏ rating / verified;
	// careOrder đổi thứ tự trong phạm vi; source thay cả danh sách
	in := mustDecode(t, `{"source":["Zalo"],"geo":{"1":{"tinh":"HP"},"2":{"tinh":"HACK"},"3":{"tinh":"ĐN"}},`+
		`"careOrder":{"1":5,"3":4,"2":0},"appt":{"1":[]},"projName":{"1":"Nhà A2"},"manager":["Lan"]}`)
	if _, err := svc.SetProjData(kdCtx(), kdStaff(), "__cty", "kdOptions", in); err != nil {
		t.Fatal(err)
	}
	row := lastWrite(t, f, "UpdateCompanySetting")
	got := mustJSON(t, row.Val("gia_tri"))
	want := `{"source":["Zalo"],"geo":{"1":{"tinh":"HP"},"2":{"tinh":"HCM"},"3":{"tinh":"ĐN"},"x":"lạ"},` +
		`"careOrder":{"1":5,"2":1,"3":4},"appt":{"1":[]},"projName":{"1":"Nhà A2","2":"Nhà B"},"manager":["Lan"],` +
		`"rating":{"2":5},"verified":{"2":{"by":"bob"}}}`
	if got != want {
		t.Errorf("gộp sai:\n%s\n%s", got, want)
	}
	if s := mustJSON(t, in); s == got {
		t.Errorf("không được sửa giá trị gửi lên")
	}
	// mảng id: id ngoài phạm vi giữ vị trí, chỗ của id thấy được nhận thứ tự mới, id thừa nối cuối, id ngoài phạm vi gửi lên bị bỏ
	m := kdMerge(mustDecode(t, `{"careOrder":[1,2,3,4]}`), mustDecode(t, `{"careOrder":[3,9,1,5]}`), map[int64]bool{1: true, 3: true, 5: true})
	if s := mustJSON(t, m); s != `{"careOrder":[3,2,1,4,5]}` {
		t.Errorf("careOrder mảng gộp sai: %s", s)
	}
	m = kdMerge(mustDecode(t, `{"careOrder":[1,2]}`), nil, map[int64]bool{1: true})
	if s := mustJSON(t, m); s != `{"careOrder":[2]}` {
		t.Errorf("gửi null vẫn phải giữ mục ngoài phạm vi: %s", s)
	}
}

func TestKdSetProjectLevelAndUnrestricted(t *testing.T) {
	in := `{"geo":{"1":"a","2":"b"}}`
	// không giới hạn: ghi nguyên văn, không đọc thêm
	for _, ls := range []*fakeLeadScoper{nil, {}} {
		f := kdRepo(t, kdStored)
		d := Deps{Repo: f}
		if ls != nil {
			d.LeadScope = ls
		}
		if _, err := New(d).SetProjData(kdCtx(), kdStaff(), "__cty", "kdOptions", mustDecode(t, in)); err != nil {
			t.Fatal(err)
		}
		if s := mustJSON(t, lastWrite(t, f, "UpdateCompanySetting").Val("gia_tri")); s != in {
			t.Errorf("không giới hạn phải ghi nguyên văn: %s", s)
		}
		for _, e := range f.log {
			if jsval.AsMap(e).Val("m") == "ListCompanySettings" {
				t.Errorf("không giới hạn không được đọc thêm cài đặt công ty")
			}
		}
	}
	// dữ liệu dự án (không phải __cty): gộp với bản đang lưu của dự án
	ret := mustDecode(t, `{"ListProjDataKV":[{"khoa":"kdOptions","gia_tri":{"geo":{"2":"cũ"}}}]}`)
	f := &fakeRepo{ret: jsval.AsMap(ret)}
	svc := New(Deps{Repo: f, LeadScope: &fakeLeadScoper{vis: map[int64]bool{1: true}}})
	if _, err := svc.SetProjData(kdCtx(), kdStaff(), "DA-1", "kdOptions", mustDecode(t, in)); err != nil {
		t.Fatal(err)
	}
	var row *omap.Map
	for _, e := range f.log {
		if jsval.AsMap(e).Val("m") == "InsertProjData" {
			row = jsval.AsMap(jsval.AsArray(jsval.AsMap(e).Val("a"))[0])
		}
	}
	if row == nil {
		t.Fatalf("không ghi dữ liệu dự án: %s", mustJSON(t, f.log))
	}
	if s := mustJSON(t, row.Val("gia_tri")); s != `{"geo":{"1":"a","2":"cũ"}}` {
		t.Errorf("gộp dữ liệu dự án sai: %s", s)
	}
	// lỗi phạm vi -> không ghi
	f = kdRepo(t, kdStored)
	_, err := New(Deps{Repo: f, LeadScope: &fakeLeadScoper{err: errors.New("db hỏng")}}).
		SetProjData(kdCtx(), kdStaff(), "__cty", "kdOptions", mustDecode(t, in))
	if err == nil || len(f.log) != 0 {
		t.Errorf("lỗi phạm vi phải dừng trước khi ghi: err=%v log=%s", err, mustJSON(t, f.log))
	}
}
