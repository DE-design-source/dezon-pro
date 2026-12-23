package companies

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// N65: chỉ định theo nhà cung cấp + thương hiệu. Kho giả (assignStub): Lyk 26 = Lyk 20 + Dulux 5 + 1 không ghi thương hiệu, Laman 18.

func TestSetSupplierAssignThuongHieu(t *testing.T) {
	moi := func() (*Service, *dkRepo, *assignStub, *catalogStub, *auditStub) {
		s, dk, _, au := newNccSvc()
		dk.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc", "dung_sp_dezon", true)
		br, cat := newAssignStub(), &catalogStub{}
		s.assigner, s.catalog = br, cat
		return s, dk, br, cat, au
	}
	for _, c := range []struct {
		th   []any
		hieu any
		call string
		out  string
		log  string
	}{
		// chỉ thương hiệu Lyk của nhà cung cấp Lyk: 20 chứ không phải 26 (Dulux, sản phẩm không ghi thương hiệu không thuộc phần chỉ định)
		{[]any{"Lyk", "Laman"}, omap.Of("lyk", []any{"lyk"}), "N0|N0-1|Lyk,Laman|false|N0|lyk:lyk",
			`{"nhaCungCap":["Lyk","Laman"],"soChiDinh":38,"congTy":{"nhaCungCap":["Laman","Lyk"],"soChiDinh":38,"dungSpDezon":true,` +
				`"thuongHieuNcc":{"Lyk":["Lyk"]}},"thuongHieuNcc":{"Lyk":["Lyk"]}}`, ": Lyk (Lyk), Laman"},
		{[]any{"Lyk"}, omap.Of("Lyk", []any{"Dulux"}), "N0|N0-1|Lyk|false|N0|Lyk:Dulux",
			`{"nhaCungCap":["Lyk"],"soChiDinh":5,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":5,"dungSpDezon":true,` +
				`"thuongHieuNcc":{"Lyk":["Dulux"]}},"thuongHieuNcc":{"Lyk":["Dulux"]}}`, ": Lyk (Dulux)"},
		// chọn đủ mọi thương hiệu = không giới hạn (assigner không lưu khoá): đếm cả sản phẩm không ghi thương hiệu
		{[]any{"Lyk"}, omap.Of("Lyk", []any{"Lyk", "Dulux"}), "N0|N0-1|Lyk|false|N0|Lyk:Lyk/Dulux",
			`{"nhaCungCap":["Lyk"],"soChiDinh":26,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":26,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`,
			": Lyk"},
		// thiếu, null, {}: không giới hạn, như trước
		{[]any{"Lyk"}, nil, "N0|N0-1|Lyk|false|N0",
			`{"nhaCungCap":["Lyk"],"soChiDinh":26,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":26,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`,
			": Lyk"},
		{[]any{"Lyk"}, omap.Of(), "N0|N0-1|Lyk|false|N0",
			`{"nhaCungCap":["Lyk"],"soChiDinh":26,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":26,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`,
			": Lyk"},
	} {
		s, _, br, cat, au := moi()
		data := omap.Of("nhaCungCap", c.th)
		if c.hieu != nil {
			data.Set("thuongHieuNcc", c.hieu)
		}
		out, err := s.SetSupplierAssign(context.Background(), super, "N0", "N0-1", data)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(br.calls, " ") != c.call || js(t, out) != c.out || cat.n != 1 {
			t.Errorf("%v %v: gọi %v, kết quả %s", c.th, c.hieu, br.calls, js(t, out))
		}
		if len(au.calls) != 1 || !strings.HasSuffix(jsval.S(jsval.AsMap(au.calls[0]).Val("detail")), "(nhà cung cấp LYK)"+c.log) {
			t.Errorf("%v %v: nhật ký %s", c.th, c.hieu, js(t, au.calls))
		}
	}
	for _, c := range []struct {
		hieu any
		msg  string
	}{
		{"Lyk", msgChiDinhHieu}, {[]any{"Lyk"}, msgChiDinhHieu}, {omap.Of("Lyk", "Lyk"), msgChiDinhHieu},
		{omap.Of("Lyk", []any{"Lyk", 1.0}), msgChiDinhHieu}, {omap.Of("Lyk", nil), msgChiDinhHieu},
		{omap.Of("Laman", []any{"Laman"}), msgHieuNgoai}, // khoá không phải nhà cung cấp được chỉ định
		{omap.Of("Lyk", []any{}), ""},                    // danh sách rỗng, thương hiệu lạ: assigner trả 400
		{omap.Of("Lyk", []any{"Laman"}), ""},
	} {
		s, dk, br, cat, au := moi()
		_, err := s.SetSupplierAssign(context.Background(), super, "N0", "N0-1", omap.Of("nhaCungCap", []any{"Lyk"}, "thuongHieuNcc", c.hieu))
		if statusOf(err) != 400 || (c.msg != "" && err.Error() != c.msg) {
			t.Errorf("%v: muốn 400 %q, được %v", c.hieu, c.msg, err)
		}
		if c.msg != "" && len(br.calls) != 0 {
			t.Errorf("%v: sai dạng mà vẫn gọi assigner %v", c.hieu, br.calls)
		}
		if dk.patched != nil || len(br.own) != 0 || cat.n != 0 || len(au.calls) != 0 {
			t.Errorf("%v: bị từ chối mà vẫn ghi", c.hieu)
		}
	}
}

// Hai tài khoản cùng công ty: cấp công ty hợp thương hiệu; có tài khoản không giới hạn thì không giới hạn; bản chép trừ theo thương hiệu.
func TestSetSupplierAssignThuongHieuHop(t *testing.T) {
	s, dk, _, _ := newNccSvc()
	dk.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc", "dung_sp_dezon", true)
	repo := &assignRepo{dkRepo: dk, chep: []*omap.Map{omap.Of("cong_ty_id", "N0", "nha_cung_cap", "Lyk", "thuong_hieu", " lyk"),
		omap.Of("cong_ty_id", "N0", "nha_cung_cap", "Lyk", "thuong_hieu", nil)}}
	br := newAssignStub()
	s.repo, s.assigner = repo, br
	for i, c := range []struct {
		uid  string
		hieu any
		out  string
	}{
		{"N0-1", omap.Of("Lyk", []any{"Lyk"}),
			`{"nhaCungCap":["Lyk"],"soChiDinh":19,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":19,"dungSpDezon":true,"thuongHieuNcc":{"Lyk":["Lyk"]}},` +
				`"thuongHieuNcc":{"Lyk":["Lyk"]}}`},
		{"N0-2", omap.Of("Lyk", []any{"Dulux"}),
			`{"nhaCungCap":["Lyk"],"soChiDinh":5,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":24,"dungSpDezon":true,"thuongHieuNcc":{"Lyk":["Dulux","Lyk"]}},` +
				`"thuongHieuNcc":{"Lyk":["Dulux"]}}`},
		{"N0-2", nil,
			`{"nhaCungCap":["Lyk"],"soChiDinh":24,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":24,"dungSpDezon":true,"thuongHieuNcc":{}},"thuongHieuNcc":{}}`},
	} {
		data := omap.Of("nhaCungCap", []any{"Lyk"})
		if c.hieu != nil {
			data.Set("thuongHieuNcc", c.hieu)
		}
		out, err := s.SetSupplierAssign(context.Background(), super, "N0", c.uid, data)
		if err != nil {
			t.Fatal(err)
		}
		if js(t, out) != c.out {
			t.Errorf("bước %d: %s", i, js(t, out))
		}
	}
	if js(t, br.hieu["N0"]) != `{"N0-1":{"Lyk":["Lyk"]}}` {
		t.Errorf("còn lại %s", js(t, br.hieu))
	}
}

func TestCreateSupplierAccountThuongHieu(t *testing.T) {
	s, repo, _, au := newNccSvc()
	br, cat := newAssignStub(), &catalogStub{}
	s.assigner, s.catalog = br, cat
	out, err := s.CreateSupplierAccount(context.Background(), super, nccBody("nhaCungCap", []any{"Lyk"}, "thuongHieuNcc", omap.Of("Lyk", []any{"Lyk"})))
	if err != nil {
		t.Fatal(err)
	}
	if repo.inserted.Val("dung_sp_dezon") != true || strings.Join(br.calls, " ") != "CT-NEW|U-NEW|Lyk|true|CT-NEW|Lyk:Lyk" || cat.n != 1 {
		t.Errorf("chỉ định %v", br.calls)
	}
	keys := out.Keys()
	if out.Val("soChiDinh") != 20.0 || js(t, out.Val("thuongHieuNcc")) != `{"Lyk":["Lyk"]}` || keys[len(keys)-1] != "thuongHieuNcc" {
		t.Errorf("kết quả %s", js(t, out))
	}
	if len(au.calls) != 2 || !strings.HasSuffix(jsval.S(jsval.AsMap(au.calls[1]).Val("detail")), ": Lyk (Lyk)") {
		t.Errorf("nhật ký %s", js(t, au.calls))
	}
	// không chỉ định: thuongHieuNcc rỗng
	s, _, _, _ = newNccSvc()
	if out, err := s.CreateSupplierAccount(context.Background(), super, nccBody()); err != nil || js(t, out.Val("thuongHieuNcc")) != `{}` {
		t.Errorf("không chỉ định: %v %v", err, out)
	}
	// sai dạng, thương hiệu không thuộc nhà cung cấp được chỉ định: 400, không tạo gì
	for _, b := range []*omap.Map{
		nccBody("nhaCungCap", []any{"Lyk"}, "thuongHieuNcc", []any{"Lyk"}),
		nccBody("nhaCungCap", []any{"Lyk"}, "thuongHieuNcc", omap.Of("Lyk", "Lyk")),
		nccBody("thuongHieuNcc", omap.Of("Lyk", []any{"Lyk"})),
		nccBody("nhaCungCap", []any{"Laman"}, "thuongHieuNcc", omap.Of("Lyk", []any{"Lyk"})),
	} {
		s, repo, cr, au := newNccSvc()
		br := newAssignStub()
		s.assigner = br
		if _, err := s.CreateSupplierAccount(context.Background(), super, b); statusOf(err) != 400 || repo.inserted != nil || len(cr.calls) != 0 ||
			len(br.calls) != 0 || len(au.calls) != 0 {
			t.Errorf("%s: %v", js(t, b), err)
		}
	}
}

func TestListSupplierAccountsThuongHieu(t *testing.T) {
	repo := &nccRepo{dkRepo: newDkRepo(),
		cts: []*omap.Map{omap.Of("id", "A", "ten", "Hãng A", "ma", "a"), omap.Of("id", "B", "ten", "Hãng B", "ma", "b")},
		us: []*omap.Map{
			omap.Of("id", "2", "cong_ty_id", "A", "username", "chu.a", "role", "admin"),
			omap.Of("id", "4", "cong_ty_id", "A", "username", "nv.a", "role", "staff"),
			omap.Of("id", "5", "cong_ty_id", "B", "username", "chu.b", "role", "admin"),
		},
		chep: []*omap.Map{omap.Of("cong_ty_id", "A", "nha_cung_cap", "Lyk", "thuong_hieu", "Lyk")}}
	br := newAssignStub()
	br.own["A"] = map[string][]string{"2": {"Laman", "Lyk"}, "4": {"Lyk"}}
	br.hieu["A"] = map[string]map[string][]string{"2": {"Lyk": {"Lyk"}}, "4": {"Lyk": {"Dulux"}}}
	br.own["B"] = map[string][]string{"5": {"Lyk"}}
	s := &Service{repo: repo, assigner: br}
	out, err := s.ListSupplierAccounts(context.Background(), super)
	if err != nil {
		t.Fatal(err)
	}
	pick := func(x any) string {
		m := jsval.AsMap(x)
		return js(t, omap.Of("nhaCungCap", m.Val("nhaCungCap"), "soChiDinh", m.Val("soChiDinh"), "thuongHieuNcc", m.Val("thuongHieuNcc")))
	}
	got := []string{}
	for _, x := range jsval.AsArray(out.Val("suppliers")) {
		got = append(got, pick(x))
		for _, u := range jsval.AsArray(jsval.AsMap(x).Val("taiKhoan")) {
			got = append(got, pick(u))
		}
	}
	want := []string{
		// công ty A: Laman 18 + Lyk (Dulux 5 + Lyk 20) - bản chép Lyk 1
		`{"nhaCungCap":["Laman","Lyk"],"soChiDinh":42,"thuongHieuNcc":{"Lyk":["Dulux","Lyk"]}}`,
		`{"nhaCungCap":["Laman","Lyk"],"soChiDinh":37,"thuongHieuNcc":{"Lyk":["Lyk"]}}`,
		`{"nhaCungCap":["Lyk"],"soChiDinh":5,"thuongHieuNcc":{"Lyk":["Dulux"]}}`,
		// công ty B: không giới hạn, như trước
		`{"nhaCungCap":["Lyk"],"soChiDinh":26,"thuongHieuNcc":{}}`,
		`{"nhaCungCap":["Lyk"],"soChiDinh":26,"thuongHieuNcc":{}}`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("danh sách\n Go:\n%s\n cần:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if br.reads != 1 || br.hieuReads != 1 {
		t.Errorf("đọc chỉ định %d lần, thương hiệu %d lần: phải đọc gộp một lần", br.reads, br.hieuReads)
	}
	// một tài khoản không giới hạn Lyk -> cấp công ty không giới hạn
	delete(br.hieu["A"], "4")
	out, _ = s.ListSupplierAccounts(context.Background(), super)
	if got := pick(jsval.AsArray(out.Val("suppliers"))[0]); got != `{"nhaCungCap":["Laman","Lyk"],"soChiDinh":43,"thuongHieuNcc":{}}` {
		t.Errorf("hợp công ty: %s", got)
	}
}

func TestSupplierAssignThuongHieuHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, dk, _, _ := newNccSvc()
	dk.ct["N0"] = omap.Of("id", "N0", "ten", "LYK", "phan_loai", "ncc")
	br := newAssignStub()
	s.assigner = br
	call := func(body string) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, &actor.Actor{UID: "u1", U: "sa", R: "super", CT: "C1"}) }, middleware.JSONBody(1<<20))
		s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest("PUT", "/api/v1/supplier-accounts/N0/accounts/N0-1/suppliers", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		e.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	if code, out := call(`{"nhaCungCap":["Lyk"],"thuongHieuNcc":{"Lyk":["Lyk"]}}`); code != 200 || out != `{"ok":true,"result":{"nhaCungCap":["Lyk"],`+
		`"soChiDinh":20,"congTy":{"nhaCungCap":["Lyk"],"soChiDinh":20,"dungSpDezon":true,"thuongHieuNcc":{"Lyk":["Lyk"]}},"thuongHieuNcc":{"Lyk":["Lyk"]}}}` {
		t.Errorf("chỉ định = %d %s", code, out)
	}
	if code, out := call(`{"nhaCungCap":["Lyk"],"thuongHieuNcc":{"Lyk":"Lyk"}}`); code != 400 || out != `{"error":"`+msgChiDinhHieu+`"}` {
		t.Errorf("sai dạng = %d %s", code, out)
	}
	if code, _ := call(`{"nhaCungCap":["Lyk"],"thuongHieuNcc":null}`); code != 200 {
		t.Errorf("null = %d", code)
	}
}
