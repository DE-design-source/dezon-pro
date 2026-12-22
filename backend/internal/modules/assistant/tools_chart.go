package assistant

// Công cụ renderChart: đóng gói số liệu thống kê (đã đọc từ các công cụ đọc dữ liệu theo quyền) thành cấu trúc biểu đồ
// gửi giao diện vẽ SVG (cột, tròn, đường) ngay trên khung chat Dezbot. Không đọc database, không gửi dữ liệu thô ra ngoài.

import (
	"context"
	"math"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	maxCharts      = 3   // số biểu đồ tối đa mỗi lượt trả lời
	maxChartPoints = 20  // số nhãn trục X / lát tròn tối đa
	maxChartSeries = 4   // số chuỗi số liệu tối đa mỗi biểu đồ
	maxChartTitle  = 120 // ký tự tiêu đề
	maxChartLabel  = 80  // ký tự mỗi nhãn / tên chuỗi
	maxChartUnit   = 32  // ký tự đơn vị
)

var chartTabs = []string{
	"dash", "boc", "chiphi", "export", "muahang",
	"duan", "dsduan", "sanpham", "import", "dsncc", "dsntk",
}

func init() {
	register(toolSpec{
		Name: "renderChart",
		Tabs: chartTabs,
		Desc: "Hiển thị biểu đồ thống kê (cột, tròn, đường) ngay trên giao diện chat từ số liệu đã đọc bằng các công cụ khác. " +
			"Chỉ gọi sau khi đã có số liệu thật theo quyền của người hỏi; không tự bịa số. Tối đa 3 biểu đồ mỗi lượt.",
		Params: obj([]string{"type", "title", "labels", "series"}, map[string]*gemini.Schema{
			"type": {
				Type:        gemini.TypeString,
				Format:      "enum",
				Enum:        []string{"bar", "pie", "line"},
				Description: "Loại biểu đồ: bar (cột — mặc định so sánh/xếp hạng), pie (tròn — tỷ trọng, không âm, tổng > 0), line (đường — xu hướng).",
			},
			"title":    str("Tiêu đề ngắn gọn tiếng Việt của biểu đồ"),
			"subtitle": str("Phạm vi thống kê, tuỳ chọn (vd: Toàn danh mục · chưa VAT)"),
			"unit":     str("Đơn vị số liệu, tuỳ chọn (vd: đ, triệu đ, sản phẩm, dự án, %)"),
			"labels": {
				Type:        gemini.TypeArray,
				Description: "Nhãn trục X hoặc các phần của biểu đồ tròn (1–20 mục)",
				Items:       &gemini.Schema{Type: gemini.TypeString},
			},
			"series": {
				Type:        gemini.TypeArray,
				Description: "1–4 chuỗi số liệu (biểu đồ tròn chỉ dùng 1 chuỗi); mỗi values khớp độ dài labels",
				Items: &gemini.Schema{
					Type: gemini.TypeObject,
					Properties: map[string]*gemini.Schema{
						"name": str("Tên chuỗi số liệu (vd: Đã duyệt, Chưa duyệt, Doanh thu)"),
						"values": {
							Type:        gemini.TypeArray,
							Description: "Mảng số tương ứng theo thứ tự labels",
							Items:       &gemini.Schema{Type: gemini.TypeNumber},
						},
					},
					Required: []string{"values"},
				},
			},
		}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolRenderChart(ctx, t, args)
		},
	})
}

type chartSeriesItem struct {
	name   string
	values []float64
}

func chartClean(s string, maxLen int) string {
	return redactFree(clean(s, maxLen))
}

// chartArgMap: FunctionCall.Args giải mã JSON thành map[string]any; hỗ trợ cả *omap.Map khi gọi từ test.
func chartArgMap(v any) map[string]any {
	switch m := v.(type) {
	case map[string]any:
		return m
	case *omap.Map:
		if m == nil {
			return nil
		}
		out := make(map[string]any, m.Len())
		m.Each(func(k string, val any) { out[k] = val })
		return out
	}
	return nil
}

func chartArgLabels(v any) ([]string, bool) {
	switch arr := v.(type) {
	case []any:
		out := make([]string, 0, len(arr))
		for i, x := range arr {
			lb := chartClean(jsval.S(x), maxChartLabel)
			if lb == "" {
				lb = "Mục " + jsval.ToString(i+1)
			}
			out = append(out, lb)
		}
		return out, true
	case []string:
		out := make([]string, 0, len(arr))
		for i, x := range arr {
			lb := chartClean(x, maxChartLabel)
			if lb == "" {
				lb = "Mục " + jsval.ToString(i+1)
			}
			out = append(out, lb)
		}
		return out, true
	}
	return nil, false
}

func chartArgNums(v any) ([]float64, bool) {
	switch arr := v.(type) {
	case []any:
		out := make([]float64, len(arr))
		for i, x := range arr {
			f, ok := num(x)
			if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
				return nil, false
			}
			out[i] = f
		}
		return out, true
	case []float64:
		out := make([]float64, len(arr))
		for i, f := range arr {
			if math.IsNaN(f) || math.IsInf(f, 0) {
				return nil, false
			}
			out[i] = f
		}
		return out, true
	case []int:
		out := make([]float64, len(arr))
		for i, n := range arr {
			out[i] = float64(n)
		}
		return out, true
	}
	return nil, false
}

func chartArgSlice(v any) ([]any, bool) {
	if arr, ok := v.([]any); ok {
		return arr, true
	}
	if arr, ok := v.([]map[string]any); ok {
		out := make([]any, len(arr))
		for i, x := range arr {
			out[i] = x
		}
		return out, true
	}
	return nil, false
}

func (s *Service) toolRenderChart(_ context.Context, t *turn, args map[string]any) (any, error) {
	if len(t.charts) >= maxCharts {
		return errRes("Mỗi lượt chỉ tạo tối đa 3 biểu đồ"), nil
	}
	chartType := strings.ToLower(strings.TrimSpace(argStr(args, "type")))
	if chartType != "bar" && chartType != "pie" && chartType != "line" {
		return errRes("Loại biểu đồ không hợp lệ (chỉ hỗ trợ bar, pie, line)"), nil
	}
	title := chartClean(argStr(args, "title"), maxChartTitle)
	if title == "" {
		return errRes("Thiếu tiêu đề biểu đồ"), nil
	}
	subtitle := chartClean(argStr(args, "subtitle"), maxChartTitle)
	unit := chartClean(argStr(args, "unit"), maxChartUnit)

	labels, ok := chartArgLabels(args["labels"])
	if !ok || len(labels) == 0 {
		return errRes("Thiếu danh sách nhãn (labels)"), nil
	}
	rawLen := len(labels)

	rawSeries, ok := chartArgSlice(args["series"])
	if !ok || len(rawSeries) == 0 {
		return errRes("Thiếu chuỗi số liệu (series)"), nil
	}
	series := make([]chartSeriesItem, 0, len(rawSeries))
	for i, item := range rawSeries {
		m := chartArgMap(item)
		if m == nil {
			return errRes("Chuỗi số liệu (series) không hợp lệ"), nil
		}
		vals, ok := chartArgNums(m["values"])
		if !ok {
			return errRes("Giá trị trong values phải là số hợp lệ"), nil
		}
		if len(vals) != rawLen {
			return errRes("Số phần tử values phải khớp số lượng labels"), nil
		}
		name := chartClean(jsval.S(m["name"]), maxChartLabel)
		if name == "" {
			if len(rawSeries) > 1 {
				name = "Chuỗi " + jsval.ToString(i+1)
			} else {
				name = "Giá trị"
			}
		}
		series = append(series, chartSeriesItem{name: name, values: vals})
	}

	if len(labels) > maxChartPoints {
		labels = labels[:maxChartPoints]
		for i := range series {
			series[i].values = series[i].values[:maxChartPoints]
		}
	}
	if len(series) > maxChartSeries {
		series = series[:maxChartSeries]
	}
	if chartType == "pie" {
		series = series[:1]
		var sum float64
		for _, v := range series[0].values {
			if v < 0 {
				return errRes("Biểu đồ tròn cần các giá trị không âm và có tổng lớn hơn 0"), nil
			}
			sum += v
		}
		if sum <= 0 {
			return errRes("Biểu đồ tròn cần các giá trị không âm và có tổng lớn hơn 0"), nil
		}
	}

	id := "ch-" + jsval.ToString(len(t.charts)+1)
	labelOut := make([]any, len(labels))
	for i, lb := range labels {
		labelOut[i] = lb
	}
	seriesOut := make([]any, len(series))
	for i, sr := range series {
		valsOut := make([]any, len(sr.values))
		for j, v := range sr.values {
			valsOut[j] = v
		}
		seriesOut[i] = omap.Of("name", sr.name, "values", valsOut)
	}
	card := omap.Of("id", id, "type", chartType, "title", title)
	if subtitle != "" {
		card.Set("subtitle", subtitle)
	}
	if unit != "" {
		card.Set("unit", unit)
	}
	card.Set("labels", labelOut)
	card.Set("series", seriesOut)
	t.charts = append(t.charts, card)

	return omap.Of(
		"ok", true,
		"id", id,
		"type", chartType,
		"points", float64(len(labels)),
		"series", float64(len(series)),
	), nil
}

// chartCards: danh sách biểu đồ thống kê trả giao diện (CHỈ trả về trình duyệt, đặt trước products / proposals).
func (t *turn) chartCards() []any {
	if len(t.charts) == 0 {
		return nil
	}
	out := make([]any, len(t.charts))
	for i, c := range t.charts {
		out[i] = c
	}
	return out
}
