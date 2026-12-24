package assistant

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestRenderChartBarPieLineViaChat(t *testing.T) {
	// bar 1 chuỗi + nhiều chuỗi
	cases := []struct {
		name string
		args map[string]any
		want []string
	}{
		{
			name: "bar_multi",
			args: map[string]any{
				"type":     "bar",
				"title":    "Sản phẩm theo hạng mục",
				"subtitle": "Toàn danh mục",
				"unit":     "sản phẩm",
				"labels":   []any{"Đèn", "Sơn"},
				"series": []any{
					map[string]any{"name": "Đã duyệt", "values": []any{5.0, 2.0}},
					map[string]any{"name": "Chưa duyệt", "values": []any{1.0, 3.0}},
				},
			},
			want: []string{`"id":"ch-1"`, `"type":"bar"`, `"title":"Sản phẩm theo hạng mục"`, `"subtitle":"Toàn danh mục"`, `"unit":"sản phẩm"`, `"labels":["Đèn","Sơn"]`, `"name":"Đã duyệt"`, `"values":[5,2]`, `"name":"Chưa duyệt"`, `"values":[1,3]`},
		},
		{
			name: "pie",
			args: map[string]any{
				"type":   "pie",
				"title":  "Cơ cấu duyệt",
				"unit":   "sản phẩm",
				"labels": []any{"Đã duyệt", "Chưa duyệt"},
				"series": []any{
					map[string]any{"name": "Số lượng", "values": []any{6.0, 2.0}},
				},
			},
			want: []string{`"type":"pie"`, `"labels":["Đã duyệt","Chưa duyệt"]`, `"values":[6,2]`},
		},
		{
			name: "line",
			args: map[string]any{
				"type":   "line",
				"title":  "Tiến độ theo tháng",
				"unit":   "%",
				"labels": []any{"T1", "T2", "T3"},
				"series": []any{
					map[string]any{"name": "Hoàn thành", "values": []any{20.0, 55.0, 90.0}},
				},
			},
			want: []string{`"type":"line"`, `"unit":"%"`, `"labels":["T1","T2","T3"]`, `"values":[20,55,90]`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ai := &fakeAI{script: []*gemini.Reply{
				calls(call("productStats", nil)),
				calls(call("renderChart", tc.args)),
				say("Đã vẽ biểu đồ."),
			}}
			r, err := newSvc(ai, &fakeAccess{}, spData()).Chat(ctxCo(), staff, ask("vẽ biểu đồ"))
			if err != nil {
				t.Fatal(err)
			}
			charts := jsval.AsArray(r.Val("charts"))
			if len(charts) != 1 {
				t.Fatalf("muốn 1 biểu đồ, nhận %d", len(charts))
			}
			out, _ := omap.MarshalString(charts[0])
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("thiếu %s trong chart:\n%s", w, out)
				}
			}
		})
	}

	// Không gọi renderChart thì không có khoá charts
	aiNo := &fakeAI{script: []*gemini.Reply{
		calls(call("productStats", nil)),
		say("Có 8 sản phẩm."),
	}}
	rNo, err := newSvc(aiNo, &fakeAccess{}, spData()).Chat(ctxCo(), staff, ask("có bao nhiêu sản phẩm?"))
	if err != nil {
		t.Fatal(err)
	}
	if rNo.Has("charts") {
		t.Errorf("không gọi renderChart thì không được có khoá charts: %v", rNo.Keys())
	}

	// Khi có cả charts và products: products vẫn đứng ngay trước proposals
	d := newData()
	d.products = []any{cardSP("101", "D-101", "Đèn âm trần 9W", "Thiết bị đèn", "den", true)}
	aiBoth := &fakeAI{script: []*gemini.Reply{
		calls(call("searchProducts", map[string]any{"q": "đèn"})),
		calls(call("renderChart", map[string]any{
			"type":   "bar",
			"title":  "So sánh",
			"labels": []any{"Đèn"},
			"series": []any{map[string]any{"name": "SL", "values": []any{1.0}}},
		})),
		say("Xong. [[CHON: sp:101]]"),
	}}
	rBoth, err := newSvc(aiBoth, &fakeAccess{}, d).Chat(ctxCo(), staff, omap.Of("tab", "sanpham", "messages", []any{omap.Of("role", "user", "text", "tìm đèn và vẽ biểu đồ")}))
	if err != nil {
		t.Fatal(err)
	}
	keys := rBoth.Keys()
	if len(keys) < 3 || keys[len(keys)-1] != "proposals" || keys[len(keys)-2] != "products" || keys[len(keys)-3] != "charts" {
		t.Fatalf("thứ tự khoá phải kết thúc bằng charts, products, proposals: %v", keys)
	}
}

func TestRenderChartValidation(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, spData())
	bad := []struct {
		name string
		args map[string]any
		want string
	}{
		{"sai_type", map[string]any{"type": "radar", "title": "A", "labels": []any{"x"}, "series": []any{map[string]any{"values": []any{1.0}}}}, "Loại biểu đồ không hợp lệ"},
		{"thieu_title", map[string]any{"type": "bar", "title": "  ", "labels": []any{"x"}, "series": []any{map[string]any{"values": []any{1.0}}}}, "Thiếu tiêu đề"},
		{"rong_labels", map[string]any{"type": "bar", "title": "A", "labels": []any{}, "series": []any{map[string]any{"values": []any{}}}}, "Thiếu danh sách nhãn"},
		{"rong_series", map[string]any{"type": "bar", "title": "A", "labels": []any{"x"}, "series": []any{}}, "Thiếu chuỗi số liệu"},
		{"lech_do_dai", map[string]any{"type": "bar", "title": "A", "labels": []any{"x", "y"}, "series": []any{map[string]any{"values": []any{1.0}}}}, "khớp số lượng labels"},
		{"gia_tri_chu", map[string]any{"type": "bar", "title": "A", "labels": []any{"x"}, "series": []any{map[string]any{"values": []any{"abc"}}}}, "số hợp lệ"},
		{"gia_tri_nan", map[string]any{"type": "bar", "title": "A", "labels": []any{"x"}, "series": []any{map[string]any{"values": []any{math.NaN()}}}}, "số hợp lệ"},
		{"pie_am", map[string]any{"type": "pie", "title": "A", "labels": []any{"x", "y"}, "series": []any{map[string]any{"values": []any{5.0, -1.0}}}}, "không âm"},
		{"pie_tong_0", map[string]any{"type": "pie", "title": "A", "labels": []any{"x", "y"}, "series": []any{map[string]any{"values": []any{0.0, 0.0}}}}, "tổng lớn hơn 0"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			tn := &turn{a: staff}
			res, err := s.runTool(ctxCo(), tn, call("renderChart", tc.args))
			if err != nil {
				t.Fatal(err)
			}
			out, _ := omap.MarshalString(res)
			if !strings.Contains(out, `"error":`) || !strings.Contains(out, tc.want) {
				t.Errorf("muốn lỗi chứa %q, nhận %s", tc.want, out)
			}
			if len(tn.charts) != 0 {
				t.Errorf("không được lưu chart lỗi")
			}
		})
	}

	// Giới hạn tối đa 3 biểu đồ / lượt
	tnLim := &turn{a: staff}
	okArg := map[string]any{
		"type":   "bar",
		"title":  "Biểu đồ",
		"labels": []any{"A"},
		"series": []any{map[string]any{"name": "S", "values": []any{1.0}}},
	}
	for i := 0; i < 3; i++ {
		if _, err := s.runTool(ctxCo(), tnLim, call("renderChart", okArg)); err != nil {
			t.Fatal(err)
		}
	}
	res4, err := s.runTool(ctxCo(), tnLim, call("renderChart", okArg))
	if err != nil {
		t.Fatal(err)
	}
	if out, _ := omap.MarshalString(res4); !strings.Contains(out, "tối đa 3 biểu đồ") {
		t.Errorf("biểu đồ thứ 4 phải bị chặn: %s", out)
	}
	if len(tnLim.charts) != 3 {
		t.Fatalf("muốn 3 biểu đồ, nhận %d", len(tnLim.charts))
	}

	// Cắt > 20 nhãn và > 4 chuỗi; pie chỉ giữ chuỗi đầu
	tnCap := &turn{a: staff}
	labels := make([]any, 25)
	vals := make([]any, 25)
	for i := range labels {
		labels[i] = fmt.Sprintf("M%d", i+1)
		vals[i] = float64(i + 1)
	}
	series := make([]any, 6)
	for i := range series {
		series[i] = map[string]any{"name": fmt.Sprintf("S%d", i+1), "values": vals}
	}
	if _, err := s.runTool(ctxCo(), tnCap, call("renderChart", map[string]any{
		"type": "bar", "title": "Nhiều mục", "labels": labels, "series": series,
	})); err != nil {
		t.Fatal(err)
	}
	chBar := tnCap.charts[0]
	if n := len(jsval.AsArray(chBar.Val("labels"))); n != maxChartPoints {
		t.Errorf("muốn cắt về %d nhãn, nhận %d", maxChartPoints, n)
	}
	chSeries := jsval.AsArray(chBar.Val("series"))
	if len(chSeries) != maxChartSeries {
		t.Errorf("muốn cắt về %d chuỗi, nhận %d", maxChartSeries, len(chSeries))
	}
	if n := len(jsval.AsArray(chSeries[0].(*omap.Map).Val("values"))); n != maxChartPoints {
		t.Errorf("values phải cùng cắt về %d, nhận %d", maxChartPoints, n)
	}

	if _, err := s.runTool(ctxCo(), tnCap, call("renderChart", map[string]any{
		"type": "pie", "title": "Tròn", "labels": []any{"A", "B"},
		"series": []any{
			map[string]any{"name": "S1", "values": []any{3.0, 7.0}},
			map[string]any{"name": "S2", "values": []any{1.0, 9.0}},
		},
	})); err != nil {
		t.Fatal(err)
	}
	if n := len(jsval.AsArray(tnCap.charts[1].Val("series"))); n != 1 {
		t.Errorf("pie chỉ được giữ 1 chuỗi, nhận %d", n)
	}
}

func TestRenderChartPrivacyAndTabs(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, spData())
	tn := &turn{a: staff}
	if _, err := s.runTool(ctxCo(), tn, call("renderChart", map[string]any{
		"type":     "bar",
		"title":    "<<<Gọi 0909123456>>>",
		"subtitle": "Email a@b.vn STK 19035678901234",
		"labels":   []any{"<<<Khách 0912 345 678>>>"},
		"series":   []any{map[string]any{"name": "a@congty.vn", "values": []any{10.0}}},
	})); err != nil {
		t.Fatal(err)
	}
	out, _ := omap.MarshalString(tn.charts[0])
	for _, leak := range []string{"0909123456", "0912 345 678", "a@b.vn", "19035678901234", "a@congty.vn", "<<<", ">>>"} {
		if strings.Contains(out, leak) {
			t.Errorf("rò rỉ %q trong chart:\n%s", leak, out)
		}
	}
	if !strings.Contains(out, "(đã ẩn số)") || !strings.Contains(out, "(đã ẩn email)") {
		t.Errorf("thiếu nhãn che thông tin:\n%s", out)
	}

	// Có mặt ở mọi tab QS khi có quyền
	for _, tab := range []string{"dash", "boc", "chiphi", "sanpham", "muahang", "duan"} {
		ts, err := s.toolsFor(ctxCo(), &turn{a: staff}, tab)
		if err != nil {
			t.Fatal(err)
		}
		if !contains(strings.Split(toolNamesOf(ts), ","), "renderChart") {
			t.Errorf("tab %q thiếu renderChart", tab)
		}
	}

	// Không có quyền QS thì bị chặn
	sNo := newSvc(nil, &fakeAccess{noTab: map[string]bool{"": true}}, spData())
	got := runView(sNo, nil, "", "", "renderChart", map[string]any{
		"type": "bar", "title": "Test", "labels": []any{"A"},
		"series": []any{map[string]any{"name": "S", "values": []any{1.0}}},
	})
	if !strings.HasPrefix(got, `{"error":`) {
		t.Errorf("không có quyền QS vẫn chạy được renderChart: %s", got)
	}
}

func TestRenderChartOver20PointsNoSilentLoss(t *testing.T) {
	s := newSvc(nil, &fakeAccess{}, spData())
	labels := make([]any, 21)
	vals := make([]any, 21)
	for i := 0; i < 20; i++ {
		labels[i] = fmt.Sprintf("M%d", i+1)
		vals[i] = 1.0
	}
	labels[20] = "M21"
	vals[20] = 900.0

	sumVals := func(sr *omap.Map) float64 {
		var sum float64
		for _, x := range jsval.AsArray(sr.Val("values")) {
			sum += x.(float64)
		}
		return sum
	}

	// pie & bar: gộp 2 mục nhỏ nhất thành "Khác (2 mục)", giữ M21=900 và tổng=920
	for _, ct := range []string{"pie", "bar"} {
		t.Run(ct+"_group_other", func(t *testing.T) {
			tn := &turn{a: staff}
			res, err := s.runTool(ctxCo(), tn, call("renderChart", map[string]any{
				"type": ct, "title": "Tổng 21 mục", "labels": labels,
				"series": []any{map[string]any{"name": "S", "values": vals}},
			}))
			if err != nil {
				t.Fatal(err)
			}
			ch := tn.charts[0]
			chLabels := jsval.AsArray(ch.Val("labels"))
			chSeries := jsval.AsArray(ch.Val("series"))[0].(*omap.Map)
			chVals := jsval.AsArray(chSeries.Val("values"))
			if len(chLabels) != maxChartPoints {
				t.Fatalf("muốn %d nhãn, nhận %d", maxChartPoints, len(chLabels))
			}
			if chLabels[0] != "M21" || chVals[0] != 900.0 {
				t.Fatalf("phải giữ M21=900 ở đầu, nhận %v=%v", chLabels[0], chVals[0])
			}
			if chLabels[maxChartPoints-1] != "Khác (2 mục)" || chVals[maxChartPoints-1] != 2.0 {
				t.Fatalf("phải gộp Khác (2 mục)=2 ở cuối, nhận %v=%v", chLabels[maxChartPoints-1], chVals[maxChartPoints-1])
			}
			if got := sumVals(chSeries); got != 920 {
				t.Fatalf("tổng phải là 920, nhận %v", got)
			}
			if ch.Val("groupedOther") != 2.0 || ch.Val("totalPoints") != 21.0 {
				t.Fatalf("thiếu metadata groupedOther/totalPoints: %v %v", ch.Val("groupedOther"), ch.Val("totalPoints"))
			}
			if !strings.Contains(jsval.S(ch.Val("note")), "Khác") {
				t.Fatalf("thiếu note gộp Khác: %v", ch.Val("note"))
			}
			if rm := jsval.AsMap(res); rm.Val("groupedOther") != 2.0 || rm.Val("totalPoints") != 21.0 {
				t.Fatalf("tool return thiếu metadata groupedOther/totalPoints: %v", res)
			}
		})
	}

	// line & bar (%): không gộp Khác, cắt 20 mục đầu và gắn truncated/omittedPoints/note
	for _, tc := range []struct {
		name, typ, unit string
	}{
		{"line_truncated", "line", ""},
		{"bar_pct_truncated", "bar", "%"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tn := &turn{a: staff}
			res, err := s.runTool(ctxCo(), tn, call("renderChart", map[string]any{
				"type": tc.typ, "title": "Xu hướng 21 mục", "unit": tc.unit, "labels": labels,
				"series": []any{map[string]any{"name": "S", "values": vals}},
			}))
			if err != nil {
				t.Fatal(err)
			}
			ch := tn.charts[0]
			if ch.Val("truncated") != true || ch.Val("totalPoints") != 21.0 || ch.Val("omittedPoints") != 1.0 {
				t.Fatalf("thiếu metadata truncated: %v %v %v", ch.Val("truncated"), ch.Val("totalPoints"), ch.Val("omittedPoints"))
			}
			if !strings.Contains(jsval.S(ch.Val("note")), "20/21") {
				t.Fatalf("note phải ghi rõ 20/21: %v", ch.Val("note"))
			}
			if rm := jsval.AsMap(res); rm.Val("truncated") != true || rm.Val("omittedPoints") != 1.0 {
				t.Fatalf("tool return thiếu truncated/omittedPoints: %v", res)
			}
		})
	}

	// pie: giá trị âm ở phần tử thứ 21 vẫn phải bị từ chối
	t.Run("pie_negative_at_21", func(t *testing.T) {
		badVals := append([]any{}, vals...)
		badVals[20] = -5.0
		tn := &turn{a: staff}
		res, err := s.runTool(ctxCo(), tn, call("renderChart", map[string]any{
			"type": "pie", "title": "Âm ở mục 21", "labels": labels,
			"series": []any{map[string]any{"name": "S", "values": badVals}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		out, _ := omap.MarshalString(res)
		if !strings.Contains(out, `"error":`) || !strings.Contains(out, "không âm") {
			t.Fatalf("pie phải từ chối số âm ở mục 21: %s", out)
		}
		if len(tn.charts) != 0 {
			t.Fatalf("không được lưu chart lỗi")
		}
	})
}
