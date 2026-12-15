package specs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func anys(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

func strsOrNull(ss []string) any {
	if ss == nil {
		return nil
	}
	return anys(ss)
}

func byName(t *testing.T, name string) *Spec {
	switch name {
	case "vs":
		return VS
	case "son":
		return SON
	case "ct":
		return CT
	case "dl":
		return DL
	case "gach":
		return GACH
	case "son2":
		return SON2
	case "cua":
		return CUA
	}
	t.Fatalf("spec lạ: %q", name)
	return nil
}

// Ghi lại Data phải ra đúng từng byte của JSON.stringify bên Node: thứ tự khoá không đổi qua nhúng + giải mã.
func TestDataRoundTrip(t *testing.T) {
	for name, raw := range map[string][]byte{"vs": vsJSON, "son": sonJSON, "ct": ctJSON, "dl": dlJSON, "gach": gachJSON, "son2": son2JSON, "cua": cuaJSON} {
		got, err := omap.Marshal(byName(t, name).Data)
		if err != nil {
			t.Fatal(err)
		}
		if want := bytes.TrimRight(raw, "\n"); !bytes.Equal(got, want) {
			t.Errorf("%s: Marshal(Data) khác data/%s.json (%d / %d byte)", name, name, len(got), len(want))
		}
	}
}

func TestDerivedLists(t *testing.T) {
	for _, s := range []*Spec{VS, SON, CT, DL, GACH, SON2, CUA} {
		if !reflect.DeepEqual(s.HangMuc, s.HM.Keys()) {
			t.Errorf("%s: HANG_MUC khác Object.keys(HM)", s.Name)
		}
		if !reflect.DeepEqual(s.All, s.Metric.Keys()) {
			t.Errorf("%s: ALL khác Object.keys(METRIC)", s.Name)
		}
		if !reflect.DeepEqual(s.ChinhAll, s.Gom("chinh")) {
			t.Errorf("%s: CHINH_ALL khác gom('chinh')", s.Name)
		}
		if len(s.HangMuc) == 0 || len(s.Chung) == 0 || len(s.TkAll) == 0 || s.VD == "" {
			t.Errorf("%s: thiếu dữ liệu", s.Name)
		}
	}
	if VS.Muc != "" || SON.Muc == "" || CT.Muc == "" || SON.TenTk == "" || CT.Opt == nil || VS.Opt != nil || DL.Muc != "Điện lạnh" || DL.Opt == nil || GACH.Muc != "Ốp lát" || GACH.Opt == nil ||
		SON2.Muc != "Sơn nước" || "IX. "+SON2.TenTk != SON.TenTk || CUA.Muc != "Cửa nội thất" || CUA.Opt == nil {
		t.Error("MUC / TEN_TK / OPT không đúng spec")
	}
}

// Phát lại testdata/golden.json (sinh bởi scripts/gen-specs.js từ mã Node thật).
func TestGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := omap.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	rows := jsval.AsArray(v)
	if len(rows) < 1000 {
		t.Fatalf("golden quá ít ca: %d", len(rows))
	}
	count := map[string]int{}
	fails := 0
	for i, r := range rows {
		row := jsval.AsArray(r)
		spec, fn, args, want := jsval.AsString(row[0]), jsval.AsString(row[1]), jsval.AsArray(row[2]), row[3]
		arg := func(i int) any {
			if i < len(args) {
				return args[i]
			}
			return jsval.Undefined
		}
		var got any
		switch fn {
		case "boDau":
			got = BoDau(arg(0))
		case "chuanHM":
			got = byName(t, spec).ChuanHM(arg(0))
		case "hmOf":
			s := byName(t, spec)
			h := s.HmOf(arg(0))
			if h != nil {
				name := ""
				for _, hm := range s.HangMuc {
					if s.HMGet(hm) == h {
						name = hm
					}
				}
				got = omap.Of("$hm", name)
			}
		case "labelsOf":
			s := byName(t, spec)
			lbs := s.LabelsOf(arg(0))
			if reflect.DeepEqual(lbs, s.All) {
				got = "$ALL"
			} else {
				got = anys(lbs)
			}
		case "gom":
			got = anys(byName(t, spec).Gom(jsval.AsString(arg(0))))
		case "optsOf":
			got = anys(byName(t, spec).OptsOf(arg(0), arg(1)))
		case "isReq":
			got = byName(t, spec).IsReq(arg(0), arg(1))
		case "metric":
			s, lb := byName(t, spec), jsval.AsString(arg(0))
			if s.Metric.Has(lb) {
				got = []any{s.MetricCol(lb), s.MetricLabel(lb), s.MetricKind(lb), s.MetricHint(lb)}
			} else if s.MetricCol(lb) != "" {
				got = "MetricCol phải rỗng"
			}
		case "hmList":
			got = anys(byName(t, spec).HMList(jsval.AsString(arg(0)), jsval.AsString(arg(1))))
		case "nganhOf":
			got = NganhOf(arg(0), arg(1))
		case "dong":
			rec := jsval.AsMap(arg(1))
			got = strsOrNull(byName(t, spec).Dong(jsval.AsString(arg(0)), func(col string) any { return rec.Val(col) }))
		case "laChung":
			if spec == "gach" {
				got = GachLaChung(arg(0))
			} else {
				got = DLLaChung(arg(0))
			}
		case "doanHM":
			got = DLDoanHM(arg(0), arg(1))
		default:
			t.Fatalf("ca %d: hàm lạ %q", i, fn)
		}
		count[spec+"."+fn]++
		g, _ := omap.MarshalString(got)
		w, _ := omap.MarshalString(want)
		if g != w {
			fails++
			if fails <= 20 {
				a, _ := omap.MarshalString(row[2])
				t.Errorf("ca %d %s.%s(%s)\n  Go:   %s\n  Node: %s", i, spec, fn, a, g, w)
			}
		}
	}
	if fails > 20 {
		t.Errorf("... và %d ca khác nữa", fails-20)
	}
	t.Logf("%d ca: %v", len(rows), count)
}

// File JS nhúng phải đúng bản đã dùng để sinh data/*.json + golden.json: sửa js/*-spec.js mà quên
// chạy lại scripts/gen-specs.js thì test này báo.
func TestSourceMatchesGenerated(t *testing.T) {
	raw, err := os.ReadFile("testdata/sources.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(SourceFiles) {
		t.Fatalf("sources.json có %d file, muốn %d", len(want), len(SourceFiles))
	}
	for _, f := range SourceFiles {
		b := Source(f)
		if len(b) == 0 {
			t.Fatalf("thiếu %s trong binary", f)
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != want[f] {
			t.Errorf("%s đã đổi (sha256 %s, lúc sinh %s): chạy lại node backend/scripts/gen-specs.js", f, got, want[f])
		}
	}
	if Source("khong-co.js") != nil {
		t.Error("file lạ phải trả nil")
	}
}

// Sơn nước (son2, chỉ bản Go): cùng hạng mục với Sơn nước cũ (son), giữ mọi thông số của son (cùng cột DB),
// thêm 11 thông số định mức / độ phủ nối sau khối chính; dung môi bỏ khối định mức nhưng giữ phân khúc, vai trò.
func TestSon2(t *testing.T) {
	if !reflect.DeepEqual(SON2.HangMuc, SON.HangMuc) {
		t.Errorf("hạng mục son2 khác Sơn nước: %v", SON2.HangMuc)
	}
	for _, lb := range SON.All {
		if SON2.MetricCol(lb) != SON.MetricCol(lb) {
			t.Errorf("%s: son2 -> %q, Sơn nước -> %q (nhãn trùng phải cùng cột)", lb, SON2.MetricCol(lb), SON.MetricCol(lb))
		}
	}
	moi := []string{"PHÂN KHÚC", "VAI TRÒ", "ĐỘ PHỦ MIN", "ĐỘ PHỦ MAX", "ĐƠN VỊ ĐỘ PHỦ", "CƠ SỞ ĐỘ PHỦ", "ĐỘ PHỦ DÙNG TÍNH",
		"ĐỊNH MỨC (/M²)", "ĐƠN VỊ ĐỊNH MỨC", "SỐ LỚP MIN", "SỐ LỚP MAX"}
	cot := []string{"phan_khuc_son", "vai_tro", "do_phu_min", "do_phu_max", "dv_do_phu", "co_so_do_phu", "do_phu_tinh",
		"dinh_muc_m2", "dv_dinh_muc", "so_lop_min", "so_lop_max"}
	for i, lb := range moi {
		if SON2.MetricCol(lb) != cot[i] {
			t.Errorf("%s -> %q, muốn %q", lb, SON2.MetricCol(lb), cot[i])
		}
	}
	// thứ tự nhập = khối Key Product Info của file "sơn nước v2.xlsx" (bỏ "@HẠNG MỤC"), "SỐ LỚP" cũ của Sơn nước xếp cuối
	kpi := []string{}
	for _, lb := range Strs(SON2.Data.Val("KPI")) {
		if lb != "@HẠNG MỤC" {
			kpi = append(kpi, lb)
		}
	}
	if got := SON2.HMList("Sơn ngoại thất", "chinh"); !reflect.DeepEqual(got, append(kpi, "SỐ LỚP")) {
		t.Errorf("chinh Sơn ngoại thất: %v", got)
	}
	if got := SON2.HMList("Dung môi & phụ gia", "chinh"); !reflect.DeepEqual(got, []string{"KÍCH THƯỚC", "PHÂN KHÚC", "VAI TRÒ"}) {
		t.Errorf("chinh Dung môi: %v", got)
	}
	if got := SON2.OptsOf("Sơn lót", "VAI TRÒ"); !reflect.DeepEqual(got, []string{"lót", "phủ", "bả", "chống thấm", "dung môi"}) {
		t.Errorf("optsOf VAI TRÒ: %v", got)
	}
	if SON2.MetricLabel("ĐỘ PHỦ") != "Độ phủ gốc (TDS)" || SON.MetricLabel("ĐỘ PHỦ") != "Độ phủ" {
		t.Error("nhãn hiển thị ĐỘ PHỦ: son2 là Độ phủ gốc (TDS), Sơn nước giữ Độ phủ")
	}
}

// Cửa nội thất (cua, chỉ bản Go, file mẫu An Cường): 2 hạng mục; nhãn trùng ngành khác phải cùng cột DB;
// mọi nhãn của chinh / tk / bt / req có trong METRIC, trục biến thể (bt) nằm trong chinh; ALIAS trỏ tới nhãn có thật.
func TestCua(t *testing.T) {
	if !reflect.DeepEqual(CUA.HangMuc, []string{"Cửa nội thất", "Phụ kiện cửa"}) {
		t.Errorf("HANG_MUC = %v", CUA.HangMuc)
	}
	for _, sp := range []*Spec{VS, SON, CT, DL, GACH, SON2} {
		for _, lb := range CUA.All {
			if c := sp.MetricCol(lb); c != "" && c != CUA.MetricCol(lb) {
				t.Errorf("%s: cua -> %q, %s -> %q (nhãn trùng phải cùng cột)", lb, CUA.MetricCol(lb), sp.Name, c)
			}
		}
	}
	for _, hm := range CUA.HangMuc {
		chinh := map[string]bool{}
		for _, lb := range CUA.HMList(hm, "chinh") {
			chinh[lb] = true
		}
		for _, k := range []string{"chinh", "tk", "bt", "req", "dong"} {
			if len(CUA.HMList(hm, k)) == 0 {
				t.Errorf("%s: thiếu %s", hm, k)
			}
			for _, lb := range CUA.HMList(hm, k) {
				if k != "dong" && CUA.MetricCol(lb) == "" {
					t.Errorf("%s.%s: nhãn %q không có trong METRIC", hm, k, lb)
				}
				if k == "bt" && !chinh[lb] {
					t.Errorf("%s: trục biến thể %q phải nằm trong chinh", hm, lb)
				}
			}
		}
		if CUA.ChuanHM(BoDau(hm)) != hm || CUA.HmOf(hm) == nil {
			t.Errorf("chuanHM(%q) sai", hm)
		}
	}
	al := jsval.AsMap(CUA.Data.Val("ALIAS"))
	for _, k := range al.Keys() {
		lb := jsval.AsString(al.Val(k))
		if CUA.MetricCol(lb) == "" && !slices.Contains(CUA.Chung, lb) {
			t.Errorf("ALIAS %q -> %q không phải nhãn của cua", k, lb)
		}
	}
	if VS.ChuanHM("Cửa nội thất") != "" || GACH.ChuanHM("Phụ kiện cửa") != "" || CT.ChuanHM("Phụ kiện cửa") != "" {
		t.Error("tên hạng mục cửa trùng hạng mục ngành khác")
	}
}
