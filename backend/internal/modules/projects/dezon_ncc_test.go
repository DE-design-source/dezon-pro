package projects

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type nccShare struct {
	sh  *contracts.DezonShare
	err error
	n   int
}

func (f *nccShare) ShareOf(context.Context) (*contracts.DezonShare, error) {
	f.n++
	return f.sh, f.err
}

// nccRepo: kho giả có thêm dzNccRepo; dung = cờ dung_sp_dezon theo công ty, dz = cài đặt của công ty chính.
type nccRepo struct {
	*fakeRepo
	dung    map[string]bool
	dz      []*omap.Map
	dzMain  any
	dzCalls int
}

func (r *nccRepo) CompanyDungSpDezon(_ context.Context, id any) (bool, error) {
	return r.dung[jsval.ToString(id)], nil
}

func (r *nccRepo) MainCompanyNccSettings(_ context.Context, mainID any, _ []string) ([]*omap.Map, error) {
	r.dzCalls++
	r.dzMain = mainID
	out := make([]*omap.Map, len(r.dz))
	for i, x := range r.dz {
		out[i] = jsval.AsMap(omap.DeepClone(x))
	}
	return out, nil
}

func nccFixture(t *testing.T, dung bool) *nccRepo {
	t.Helper()
	own, err := omap.DecodeString(`{"ListCompanySettings":[{"khoa":"btFmt","gia_tri":{"x":1}},` +
		`{"khoa":"nccLogo","gia_tri":{"TOTO":"own.png"}},{"khoa":"nccInfo","gia_tri":{"Toto":{"gioiThieu":"của mình"}}}]}`)
	if err != nil {
		t.Fatal(err)
	}
	dz, err := omap.DecodeString(`{"a":[{"khoa":"nccLogo","gia_tri":{"toto":"dz.png","Inax":"inax.png","Hid":"h.png","Caesar":"c.png"}},` +
		`{"khoa":"nccInfo","gia_tri":{"  TOTO ":{"gioiThieu":"Dezon"},"Hid":{"taoTay":true},"Moi":{"taoTay":true,"gioiThieu":"tạo tay"}}}]}`)
	if err != nil {
		t.Fatal(err)
	}
	var rows []*omap.Map
	for _, x := range jsval.AsArray(dz.(*omap.Map).Val("a")) {
		rows = append(rows, jsval.AsMap(x))
	}
	return &nccRepo{fakeRepo: &fakeRepo{ret: own.(*omap.Map)}, dung: map[string]bool{"c1": dung}, dz: rows}
}

var nccSh = &contracts.DezonShare{MainID: "dz", Projects: "none", BrandDefault: "price",
	BrandLevels: map[string]string{"hid": "hidden", "INAX": "view"}}

func njs(v any) string {
	s, _ := omap.MarshalString(v)
	return s
}

func nccCtx(ct string) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{UID: "u1", Role: "admin", CongTyID: ct})
}

// Công ty dùng kho chung: ghép logo / hồ sơ của công ty chính; mục của công ty thắng, thương hiệu hidden bị bỏ (kể cả thẻ tạo
// tay), view / price được thấy.
func TestNccDezonGhep(t *testing.T) {
	r := nccFixture(t, true)
	svc := New(Deps{Repo: r, Share: &nccShare{sh: nccSh}})
	out, err := svc.GetProjData(nccCtx("c1"), "__cty")
	if err != nil {
		t.Fatal(err)
	}
	if got := njs(out.Val("nccLogo")); got != `{"TOTO":"own.png","Inax":"inax.png","Caesar":"c.png"}` {
		t.Errorf("nccLogo: %s", got)
	}
	if got := njs(out.Val("nccInfo")); got != `{"Toto":{"gioiThieu":"của mình"},"Moi":{"taoTay":true,"gioiThieu":"tạo tay"}}` {
		t.Errorf("nccInfo: %s", got)
	}
	if jsval.ToString(r.dzMain) != "dz" || njs(out.Val("btFmt")) != `{"x":1}` {
		t.Errorf("đọc sai công ty chính hoặc mất khoá khác: %v %s", r.dzMain, njs(out))
	}
	// công ty chưa có khoá: tạo từ bản Dezon
	r.ret = omap.Of("ListCompanySettings", []any{})
	out, err = svc.GetProjData(nccCtx("c1"), "__cty")
	if err != nil || njs(out.Val("nccLogo")) != `{"toto":"dz.png","Inax":"inax.png","Caesar":"c.png"}` {
		t.Errorf("chưa có khoá: %v %s", err, njs(out))
	}
}

// Cách ly: công ty không dùng kho chung, công ty chính, super chưa chọn công ty, dữ liệu dự án thường -> không ghép, không đọc
// cài đặt của công ty chính. Bộ đọc chia sẻ lỗi -> báo lỗi.
func TestNccDezonCachLy(t *testing.T) {
	const ownLogo = `{"TOTO":"own.png"}`
	r := nccFixture(t, false)
	svc := New(Deps{Repo: r, Share: &nccShare{sh: nccSh}})
	out, err := svc.GetProjData(nccCtx("c1"), "__cty")
	if err != nil || njs(out.Val("nccLogo")) != ownLogo || r.dzCalls != 0 {
		t.Errorf("không dùng kho chung: %v %s %d", err, njs(out), r.dzCalls)
	}
	r = nccFixture(t, true)
	sh := &nccShare{} // ShareOf nil: công ty chính / không có công ty chính
	svc = New(Deps{Repo: r, Share: sh})
	if out, err := svc.GetProjData(nccCtx("dz"), "__cty"); err != nil || njs(out.Val("nccLogo")) != ownLogo || r.dzCalls != 0 {
		t.Errorf("công ty chính: %v %s", err, njs(out))
	}
	svc = New(Deps{Repo: r, Share: &nccShare{sh: nccSh}})
	if out, err := svc.GetProjData(context.Background(), "__cty"); err != nil || njs(out.Val("nccLogo")) != ownLogo || r.dzCalls != 0 {
		t.Errorf("chưa chọn công ty: %v %s", err, njs(out))
	}
	sh = &nccShare{sh: nccSh}
	svc = New(Deps{Repo: r, Share: sh})
	if out, err := svc.GetProjData(nccCtx("c1"), "DA-1"); err != nil || njs(out.Val("nccLogo")) != ownLogo || sh.n != 0 || r.dzCalls != 0 {
		t.Errorf("dự án thường: %v %s", err, njs(out))
	}
	svc = New(Deps{Repo: r}) // chưa nối bộ đọc chia sẻ
	if out, err := svc.GetProjData(nccCtx("c1"), "__cty"); err != nil || njs(out.Val("nccLogo")) != ownLogo {
		t.Errorf("không có Share: %v %s", err, njs(out))
	}
	loi := errors.New("đọc chia sẻ lỗi")
	svc = New(Deps{Repo: r, Share: &nccShare{err: loi}})
	if _, err := svc.GetProjData(nccCtx("c1"), "__cty"); !errors.Is(err, loi) {
		t.Errorf("lỗi bộ đọc: %v", err)
	}
}

// Lưu nccLogo / nccInfo của công ty ('__cty') từ bản đã ghép: mục chép nguyên từ công ty chính không được lưu thành của công ty
// (nếu không, đặt thương hiệu về "hidden" sau đó vẫn còn thấy); mục đã sửa và mục của công ty giữ nguyên.
func TestNccDezonKhongLuuBanGhep(t *testing.T) {
	r := nccFixture(t, true)
	r.ret.Set("ListCompanySettingKeys", []any{omap.Of("khoa", "nccLogo", "gia_tri", omap.Of("TOTO", "own.png"))})
	svc := New(Deps{Repo: r, Share: &nccShare{sh: nccSh}})
	ctx := nccCtx("c1")
	out, err := svc.GetProjData(ctx, "__cty")
	if err != nil {
		t.Fatal(err)
	}
	luu := jsval.AsMap(omap.DeepClone(out.Val("nccLogo")))
	luu.Set("Caesar", "c2.png").Set("Moi", "m.png")
	r.log = nil
	if _, err := svc.SetProjDataFor(ctx, nil, "__cty", "nccLogo", luu); err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, x := range r.log {
		if m := jsval.AsMap(x); jsval.S(m.Val("m")) == "InsertCompanySetting" || jsval.S(m.Val("m")) == "UpdateCompanySetting" {
			a := jsval.AsArray(m.Val("a"))
			row := jsval.AsMap(a[0])
			if row == nil {
				row = jsval.AsMap(a[1])
			}
			got = njs(row.Val("gia_tri"))
		}
	}
	if got != `{"TOTO":"own.png","Caesar":"c2.png","Moi":"m.png"}` {
		t.Fatalf("đã lưu: %s", got)
	}
	// công ty không dùng kho chung: lưu nguyên
	r2 := nccFixture(t, false)
	svc2 := New(Deps{Repo: r2, Share: &nccShare{sh: nccSh}})
	if _, err := svc2.SetProjDataFor(ctx, nil, "__cty", "nccLogo", omap.Of("Inax", "inax.png")); err != nil {
		t.Fatal(err)
	}
	for _, x := range r2.log {
		if m := jsval.AsMap(x); jsval.S(m.Val("m")) == "InsertCompanySetting" {
			if g := njs(jsval.AsMap(jsval.AsArray(m.Val("a"))[0]).Val("gia_tri")); g != `{"Inax":"inax.png"}` {
				t.Fatalf("không dùng kho chung: %s", g)
			}
		}
	}
}

// Ảnh + khu vực KTS / studio của công ty chính: chỉ gửi tên + ảnh + khu vực, không gửi liên hệ; ntkInfo của công ty không bị trộn. Công ty không dùng
// kho chung thì không có khoá này.
func TestNtkAnhDezon(t *testing.T) {
	const info = `{"khoa":"ntkInfo","gia_tri":[{"loai":"studio","ten":" Decox ","anh":"/files/a.png","khuVuc":"Hà Nội, Huế","dienThoai":"0900"},` +
		`{"loai":"kts","ten":"An","anh":"/files/b.png","email":"a@b"},{"loai":"kts","ten":"Không ảnh"},{"loai":"la","ten":"X","anh":"x"}]}`
	row, err := omap.DecodeString(info)
	if err != nil {
		t.Fatal(err)
	}
	for _, dung := range []bool{true, false} {
		r := nccFixture(t, dung)
		r.dz = append(r.dz, jsval.AsMap(row))
		out, err := New(Deps{Repo: r, Share: &nccShare{sh: nccSh}}).GetProjData(nccCtx("c1"), "__cty")
		if err != nil {
			t.Fatal(err)
		}
		if _, co := out.Get("ntkInfo"); co {
			t.Error("lộ hồ sơ ntkInfo của công ty chính")
		}
		got, co := out.Get("ntkAnh")
		if co != dung || (dung && njs(got) != `{"studio":{"Decox":"/files/a.png"},"kts":{"An":"/files/b.png"}}`) {
			t.Errorf("dung=%v: %s", dung, njs(got))
		}
		kv, co := out.Get("ntkKhuVuc")
		if co != dung || (dung && njs(kv) != `{"studio":{"Decox":"Hà Nội, Huế"},"kts":{}}`) {
			t.Errorf("khu vực, dung=%v: %s", dung, njs(kv))
		}
	}
}
