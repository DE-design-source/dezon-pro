package quotations

import (
	"bytes"
	"context"
	"encoding/base64"
	"math"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// opts.chiPhiBia: người chỉ có quyền Xuất không lưu tờ bìa, gửi chi phí mục lá tự tính kèm lệnh xuất.

// chiXuatAccess: chỉ có thao tác Xem / Xuất.
type chiXuatAccess struct{ itemAccess }

func (chiXuatAccess) Can(_ context.Context, _ *actor.Actor, _, _, action string) (bool, error) {
	return action == "view" || action == "export", nil
}

// docRepo: tờ bìa đã lưu; gọi hàm ghi là lỗi test.
type docRepo struct {
	fakeRepo
	t *testing.T
}

func (r *docRepo) InsertCover(context.Context, []*omap.Map) error {
	r.t.Error("xuất báo giá không được ghi tờ bìa")
	return nil
}

func (r *docRepo) RemoveCover(context.Context, string) error {
	r.t.Error("xuất báo giá không được xoá tờ bìa")
	return nil
}

func chiPhiRepo(t *testing.T) *docRepo {
	r := &docRepo{t: t}
	for i, x := range [][2]any{{"1", 0.0}, {"1.1", 1000.0}, {"1.2", 2000.0}, {"2", 4000.0}} {
		r.rows = append(r.rows, omap.Of("id", float64(i+1), "ma_da", "ZZ_CP", "stt", x[0], "hang_muc", "Mục "+x[0].(string),
			"mo_ta", "", "chi_phi", x[1], "sort_no", float64(i)))
	}
	return r
}

// xuatChiPhi: xuất qua rpc với opts, trả {tên mục: ô chi phí} của sheet Tờ bìa.
func xuatChiPhi(t *testing.T, acc contracts.AccessChecker, repo Repository, opts string) map[string]string {
	t.Helper()
	cs := loadCases(t)
	st := newStubs(cs)
	svc := newTestService(st, nil, repo)
	svc.access = acc
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	st.project = jsval.AsMap(jsval.GetPath(cs.spec.Val("projects"), "A"))
	res, err := reg.Call(context.Background(), "exportBaoGia", catActor(), "ZZ_CP", nil, "xlsx", nil, nil, nil, nil, "ZZ", mustDecode(t, opts))
	if err != nil {
		t.Fatal(err)
	}
	buf, _ := base64.StdEncoding.DecodeString(res.(*ExportFile).Base64)
	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := f.GetRows("Tờ bìa", excelize.Options{RawCellValue: true})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, r := range rows {
		if len(r) > 2 {
			if i := strings.Index(r[1], "Mục "); i >= 0 {
				out[strings.TrimSpace(r[1][i:])] = r[2]
			}
		}
	}
	return out
}

func soChiPhi(m map[string]string) string {
	return m["Mục 1"] + " " + m["Mục 1.1"] + " " + m["Mục 1.2"] + " " + m["Mục 2"]
}

func TestXuatChiPhiBia(t *testing.T) {
	for _, c := range []struct{ name, opts, want string }{
		{"không gửi: số đang lưu", `{}`, "3000 1000 2000 4000"},
		{"áp mục lá, mục cha cộng lại, bỏ mục cha / mục lạ", `{"chiPhiBia":{"1":9,"1.1":5000,"2":0,"7.7":8}}`, "7000 5000 2000 0"},
		{"số âm / chữ / null bị bỏ", `{"chiPhiBia":{"1.1":-5,"1.2":"9000","2":null}}`, "3000 1000 2000 4000"},
		{"sai kiểu", `{"chiPhiBia":[1,2]}`, "3000 1000 2000 4000"},
	} {
		repo := chiPhiRepo(t)
		if got := soChiPhi(xuatChiPhi(t, chiXuatAccess{}, repo, c.opts)); got != c.want {
			t.Errorf("%s: %s, muốn %s", c.name, got, c.want)
		}
		if v := repo.rows[1].Val("chi_phi"); v != 1000.0 {
			t.Errorf("%s: dòng đang lưu bị đổi thành %v", c.name, v)
		}
	}
}

// Chỉ có quyền Xuất: saveCover bị 403, exportBaoGia thì được (test trên).
func TestChiXuatKhongLuuToBia(t *testing.T) {
	svc := newTestService(newStubs(loadCases(t)), nil, chiPhiRepo(t))
	svc.access = chiXuatAccess{}
	reg := rpc.NewRegistry()
	svc.RegisterRPC(reg)
	if _, err := reg.Call(context.Background(), "saveCover", catActor(), "ZZ_CP", []any{}); err == nil || !strings.Contains(err.Error(), "không có quyền sửa") {
		t.Errorf("saveCover: %v", err)
	}
}

// Có luật theo hạng mục / người tạo: số của client không lấn cách tính theo quyền.
func TestXuatChiPhiBiaTheoQuyen(t *testing.T) {
	const gui = `{"chiPhiBia":{"1.1":5000,"1.2":6000,"2":7000}}`
	for name, acc := range map[string]contracts.AccessChecker{"hạng mục": catAccess{hide: "2"}, "người tạo": ownerAccess{}} {
		goc := soChiPhi(xuatChiPhi(t, acc, chiPhiRepo(t), `{}`))
		if got := soChiPhi(xuatChiPhi(t, acc, chiPhiRepo(t), gui)); got != goc {
			t.Errorf("%s: %s, muốn %s", name, got, goc)
		}
	}
}

func TestCoverChiPhiBia(t *testing.T) {
	rows := []any{
		omap.Of("stt", "1", "chiPhi", 0.0, "_an", []any{"chiPhi"}),
		omap.Of("stt", "2", "chiPhi", 10.0),
	}
	out := coverChiPhiBia(rows, map[string]float64{"1": 99, "2": 20})
	if v := prop(out[0], "chiPhi"); v != 0.0 {
		t.Errorf("mục bị ẩn chi phí bị áp số: %v", v)
	}
	if v := prop(out[1], "chiPhi"); v != 20.0 {
		t.Errorf("mục 2: %v", v)
	}
	if v := prop(rows[1], "chiPhi"); v != 10.0 {
		t.Errorf("sửa mất bản gốc: %v", v)
	}
	if m := optChiPhiBia(omap.Of("1", math.Inf(1), "2", math.NaN(), "3", 5.0)); len(m) != 1 || m["3"] != 5 {
		t.Errorf("số không hữu hạn: %v", m)
	}
}
