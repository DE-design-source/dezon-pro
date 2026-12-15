package quotations

import (
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Khối tổng tờ bìa như bản xem trước: cùng các dòng ở Mẫu 1 và Mẫu 2; có / không chiết khấu; client cũ không gửi tong.
func TestExportBiaKhoiTong(t *testing.T) {
	const dau, cuoi = "TỔNG CHI PHÍ DỰ KIẾN (VNĐ)", "TỔNG CHI PHÍ DỰ KIẾN (GỒM VAT)"
	for _, mau := range []struct {
		ma       string
		cot, pct int // chỉ số cột CHI PHÍ, TỶ TRỌNG
	}{{"m1", 3, 4}, {"m2", 2, 3}} {
		for _, c := range []struct {
			ten, vatBia string
			nhan        []string
			so          []float64 // sau dòng tổng đầu
			congVat     float64   // > 0: dòng cuối = tổng tờ bìa + số này
		}{
			{"không chiết khấu", `{"nhan":"8%","vat":800,"ck":0,"ckNhan":"0%","sau":10000,"tong":10800}`,
				[]string{dau, "VAT 8%", cuoi}, []float64{800, 10800}, 0},
			{"chiết khấu %", `{"nhan":"8%","vat":720,"ck":1000,"ckNhan":"10%","sau":9000,"tong":9720}`,
				[]string{dau, "CHIẾT KHẤU 10%", "SAU CHIẾT KHẤU", "VAT 8%", cuoi}, []float64{-1000, 9000, 720, 9720}, 0},
			{"chiết khấu số tiền", `{"nhan":"8%","vat":720,"ck":1000,"ckNhan":"","sau":9000,"tong":9720}`,
				[]string{dau, "CHIẾT KHẤU", "SAU CHIẾT KHẤU", "VAT 8%", cuoi}, []float64{-1000, 9000, 720, 9720}, 0},
			{"opts cũ", `{"nhan":"5% · 8%","vat":1000}`, []string{dau, "VAT 5% · 8%", cuoi}, []float64{1000}, 1000},
			{"không vatBia", `null`, []string{dau}, nil, 0},
		} {
			ten := mau.ma + " " + c.ten
			f, _, _ := exportWithOpts(t, nil, nil, nil, mustDecode(t, `{"coverMau":"`+mau.ma+`","vatBia":`+c.vatBia+`}`))
			rows, err := f.GetRows("Tờ bìa", excelize.Options{RawCellValue: true})
			if err != nil {
				t.Fatal(err)
			}
			var nhan []string
			var so []float64
			for _, row := range rows {
				if len(nhan) == 0 && (len(row) == 0 || row[0] != dau) {
					continue
				}
				n, err := strconv.ParseFloat(row[mau.cot], 64)
				if err != nil {
					t.Fatalf("%s: %v: %v", ten, row, err)
				}
				if len(nhan) == 0 && (len(row) <= mau.pct || row[mau.pct] != "1") {
					t.Errorf("%s: dòng tổng phải có tỷ trọng 100%%: %v", ten, row)
				}
				nhan, so = append(nhan, row[0]), append(so, n)
			}
			if strings.Join(nhan, "|") != strings.Join(c.nhan, "|") {
				t.Errorf("%s: các dòng %q, cần %q", ten, nhan, c.nhan)
				continue
			}
			want := append([]float64{so[0]}, c.so...)
			if c.congVat > 0 {
				want = append(want, so[0]+c.congVat)
			}
			for i := range want {
				if so[i] != want[i] {
					t.Errorf("%s: %s = %v, cần %v", ten, nhan[i], so[i], want[i])
				}
			}
		}
	}
}

// Dòng mã báo giá lấy opts.ma; tỷ trọng 2 số lẻ khi có opts, 1 số lẻ khi không có.
func TestExportBiaMaVaTyTrong(t *testing.T) {
	const ma = "BG-ZZ1 · v2 (đã chốt) · Ngày 15/10/2026"
	for _, c := range []struct {
		ten, opts string
		cot, le   int
		coMa      bool
	}{{"m1", `{"coverMau":"m1","ma":"` + ma + `"}`, 4, 2, true}, {"m2", `{"coverMau":"m2","ma":"` + ma + `"}`, 3, 2, true},
		{"opts không ma", `{}`, 3, 2, false}, {"không opts", `null`, 3, 1, false}} {
		f, _, _ := exportWithOpts(t, nil, nil, nil, mustDecode(t, c.opts))
		if got := hasText(sheetText(t, f, "Tờ bìa"), "=Mã báo giá số : "+ma); got != c.coMa {
			t.Errorf("%s: có dòng mã của opts = %v, cần %v", c.ten, got, c.coMa)
		}
		rows, _ := f.GetRows("Tờ bìa")
		bang, dem := false, 0
		for _, row := range rows {
			if len(row) > 0 && row[0] == "NO" {
				bang = true
				continue
			}
			if len(row) > 0 && strings.HasPrefix(row[0], "TỔNG CHI PHÍ") {
				break
			}
			if !bang || len(row) <= c.cot || row[c.cot] == "" {
				continue
			}
			dem++
			if _, le, _ := strings.Cut(strings.TrimSuffix(row[c.cot], "%"), "."); len(le) != c.le {
				t.Errorf("%s: tỷ trọng %q, cần %d số lẻ", c.ten, row[c.cot], c.le)
			}
		}
		if dem == 0 {
			t.Errorf("%s: không đọc được ô tỷ trọng nào", c.ten)
		}
	}
}
