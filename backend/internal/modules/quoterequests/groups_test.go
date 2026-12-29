package quoterequests

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type fakeAuditor struct{ details []string }

func (f *fakeAuditor) Audit(_ context.Context, _ *actor.Actor, _, detail string, _ any) {
	f.details = append(f.details, detail)
}

// sendXY: X nhận dòng 13, 11; Y nhận dòng 12, 13 (dòng 13 gửi cả hai).
const sendXY = `{"projectCode":"DA-1","groups":[{"supplierId":"co-x","lineIds":["13","11","11"]},{"supplierId":"co-y","lineIds":["12","13"]}],"message":"Báo sớm"`

// sendGroups: a1 gửi body -> thẻ của từng yêu cầu.
func (e *env) sendGroups(body string) []*omap.Map {
	e.t.Helper()
	out := []*omap.Map{}
	for _, r := range jsval.AsArray(e.ok(e.create("a1", body)).Val("requests")) {
		out = append(out, jsval.AsMap(r))
	}
	return out
}

// col: khoá key của mọi dòng hàng trong chi tiết d, nối bằng "|".
func col(d *omap.Map, key string) string {
	out := []string{}
	for _, x := range jsval.AsArray(d.Val("items")) {
		out = append(out, jsval.Str(jsval.Get(x, key)))
	}
	return strings.Join(out, "|")
}

func TestGuiMoiNhaCungCapMotDanhSach(t *testing.T) {
	e := newEnv(t)
	cards := e.sendGroups(sendXY + "}")
	if len(cards) != 2 {
		t.Fatalf("số yêu cầu: %d", len(cards))
	}
	x, y := cards[0], cards[1]
	if x.Val("supplierId") != coX || y.Val("supplierId") != coY || x.Val("batchId") != y.Val("batchId") || x.Val("itemCount") != 2.0 || y.Val("itemCount") != 2.0 ||
		y.Val("message") != "Báo sớm" {
		t.Errorf("thẻ: %s %s", js(t, x), js(t, y))
	}
	idX, idY := jsval.Str(x.Val("id")), jsval.Str(y.Val("id"))
	for id, want := range map[string]string{idX: "11|13", idY: "12|13"} { // theo thứ tự trong dự án
		d := e.get("a1", id)
		if got := col(d, "lineId"); got != want {
			t.Errorf("yêu cầu %s: dòng %s, muốn %s", id, got, want)
		}
		if k := item(d, 0).Keys(); k[len(k)-1] != "lineId" {
			t.Errorf("lineId không đứng cuối: %v", k)
		}
	}
	for _, uid := range []string{"x1", "y1"} {
		id, want, other := idX, "Bồn cầu|Vòi", "Lavabo"
		if uid == "y1" {
			id, want, other = idY, "Lavabo|Vòi", "Bồn cầu"
		}
		d := e.supplierGet(uid, id)
		if raw := js(t, d); col(d, "productName") != want || strings.Contains(raw, other) || strings.Contains(raw, "lineId") {
			t.Errorf("%s nhận: %s", uid, raw)
		}
	}
	ctx, a := as("x1")
	_, err := e.s.SupplierGet(ctx, a, idY)
	e.code(err, 404)

	order := map[string][]any{}
	for _, it := range e.r.items {
		k := jsval.Str(it.Val("yeu_cau_id"))
		order[k] = append(order[k], it.Val("thu_tu"))
	}
	if !slices.Equal(order[idX], []any{1.0, 2.0}) || !slices.Equal(order[idY], []any{1.0, 2.0}) {
		t.Errorf("thứ tự lưu: %v", order)
	}
	if len(e.n.sent) != 3 || e.n.sent[0].ref != idX || e.n.sent[2].to != "y1" || e.n.sent[2].ref != idY {
		t.Errorf("thông báo: %+v", e.n.sent)
	}
}

// Số dòng ở thẻ và nhật ký là của từng nhà cung cấp, không phải của cả lần gửi.
func TestGuiNhomDemDungSoDong(t *testing.T) {
	e := newEnv(t)
	aud := &fakeAuditor{}
	e.s.auditor = aud
	cards := e.sendGroups(`{"projectCode":"DA-1","groups":[{"supplierId":"co-y","lineIds":[11,12,13]},{"supplierId":"co-x","lineIds":["12"]}]}`)
	if cards[0].Val("itemCount") != 3.0 || cards[1].Val("itemCount") != 1.0 {
		t.Errorf("số dòng: %v, %v", cards[0].Val("itemCount"), cards[1].Val("itemCount"))
	}
	if want := []string{"Nhà phố Q7: 3 dòng cho NCC Y", "Nhà phố Q7: 1 dòng cho NCC X"}; !slices.Equal(aud.details, want) {
		t.Errorf("nhật ký: %q", aud.details)
	}
}

func TestGuiNhomDauVaoSai(t *testing.T) {
	e := newEnv(t)
	many := make([]string, maxSuppliers+1)
	for i := range many {
		many[i] = fmt.Sprintf(`{"supplierId":"s%d","lineIds":["11"]}`, i)
	}
	ids := func(from, to int) string {
		out := []string{}
		for i := from; i < to; i++ {
			out = append(out, fmt.Sprint(i))
		}
		return strings.Join(out, ",")
	}
	for name, c := range map[string][2]string{
		"rỗng":                     {`"groups":[]`, "ít nhất 1 nhà cung cấp"},
		"không phải mảng":          {`"groups":{"supplierId":"co-x"}`, "groups không hợp lệ"},
		"phần tử là chữ":           {`"groups":["co-x"]`, "groups không hợp lệ"},
		"thiếu nhà cung cấp":       {`"groups":[{"lineIds":["11"]}]`, "thứ 1 chưa chọn nhà cung cấp"},
		"nhà cung cấp trống":       {`"groups":[{"supplierId":"  ","lineIds":["11"]}]`, "chưa chọn nhà cung cấp"},
		"nhà cung cấp sai kiểu":    {`"groups":[{"supplierId":["co-x"],"lineIds":["11"]}]`, "Mã nhà cung cấp"},
		"trùng nhà cung cấp":       {`"groups":[{"supplierId":"co-x","lineIds":["11"]},{"supplierId":" co-x ","lineIds":["12"]}]`, "lặp"},
		"không dòng":               {`"groups":[{"supplierId":"co-x","lineIds":["11"]},{"supplierId":"co-y","lineIds":[]}]`, "thứ 2 chưa có dòng"},
		"thiếu lineIds":            {`"groups":[{"supplierId":"co-x"}]`, "chưa có dòng"},
		"lineIds là chữ":           {`"groups":[{"supplierId":"co-x","lineIds":"11"}]`, "lineIds không hợp lệ"},
		"mã dòng sai kiểu":         {`"groups":[{"supplierId":"co-x","lineIds":[{"id":"11"}]}]`, "lineIds không hợp lệ"},
		"kèm lineIds":              {`"groups":[{"supplierId":"co-x","lineIds":["11"]}],"lineIds":["11"]`, "không gửi cả hai"},
		"kèm supplierIds":          {`"groups":[{"supplierId":"co-x","lineIds":["11"]}],"supplierIds":[]`, "không gửi cả hai"},
		"quá nhiều nhà cung cấp":   {`"groups":[` + strings.Join(many, ",") + `]`, "tối đa 50 nhà cung cấp"},
		"quá nhiều dòng khác nhau": {`"groups":[{"supplierId":"co-x","lineIds":[` + ids(0, 600) + `]},{"supplierId":"co-y","lineIds":[` + ids(500, 1001) + `]}]`, "1000 dòng khác nhau"},
		"dòng lạ ở một phần":       {`"groups":[{"supplierId":"co-x","lineIds":["11"]},{"supplierId":"co-y","lineIds":["99"]}]`, "không còn trong dự án"},
		"dòng chưa có số lượng":    {`"groups":[{"supplierId":"co-x","lineIds":["11"]},{"supplierId":"co-y","lineIds":["14"]}]`, "chưa có số lượng"},
		"lời nhắn sai kiểu":        {`"groups":[{"supplierId":"co-x","lineIds":["11"]},{"supplierId":"co-y","lineIds":["12"],"message":5}]`, "Lời nhắn cho nhà cung cấp thứ 2 phải là chữ"},
		"lời nhắn quá dài":         {`"groups":[{"supplierId":"co-x","lineIds":["11"],"message":"` + strings.Repeat("a", maxMessage+1) + `"}]`, "Lời nhắn cho nhà cung cấp thứ 1 tối đa 2000 ký tự"},
		"lời nhắn chung sai kiểu":  {`"groups":[{"supplierId":"co-x","lineIds":["11"],"message":"ổn"}],"message":[]`, "Lời nhắn phải là chữ"},
		"nhà cung cấp không nhận":  {`"groups":[{"supplierId":"co-x","lineIds":["11"]},{"supplierId":"co-b","lineIds":["12"]}]`, "không còn hoạt động"},
	} {
		_, err := e.create("a1", `{"projectCode":"DA-1",`+c[0]+`}`)
		if err == nil {
			t.Errorf("%s: vẫn gửi được", name)
			continue
		}
		if code, _ := apperr.Status(err); code != 400 || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: %d %v, muốn 400 %q", name, code, err, c[1])
		}
	}
	for _, uid := range []string{"xem", "khong", "x1"} {
		_, err := e.create(uid, sendXY+"}")
		e.code(err, 403)
	}
	if len(e.r.reqs)+len(e.r.items)+len(e.n.sent) != 0 {
		t.Error("bị từ chối mà vẫn ghi")
	}
	// dòng chung chỉ tính một lần vào mức tối đa
	g, all, err := groupsIn(obj(t, `{"groups":[{"supplierId":"co-x","lineIds":[`+ids(0, 1000)+`]},{"supplierId":"co-y","lineIds":[`+ids(0, 1000)+`]}]}`))
	if err != nil || len(g) != 2 || len(all) != maxLines {
		t.Errorf("1000 dòng chung: %d phần, %d dòng, %v", len(g), len(all), err)
	}
}

// Lời nhắn riêng thay lời chung, "" = không nhắn, không gửi / null = lời chung; nhà cung cấp chỉ thấy lời của mình.
func TestGuiNhomLoiNhanRieng(t *testing.T) {
	const root = `,"message":"LỜI CHUNG"`
	for name, c := range map[string]struct{ x, y, root, wantX, wantY string }{
		"hai lời riêng":          {`,"message":" Lời cho X\n"`, `,"message":"Lời cho Y"`, root, "Lời cho X", "Lời cho Y"},
		"một bên dùng lời chung": {`,"message":"Lời cho X"`, ``, root, "Lời cho X", "LỜI CHUNG"},
		"null dùng lời chung":    {`,"message":null`, `,"message":"Lời cho Y"`, root, "LỜI CHUNG", "Lời cho Y"},
		"rỗng ghi đè lời chung":  {`,"message":""`, `,"message":"  "`, root, "", ""},
		"không có lời chung":     {``, `,"message":"Lời cho Y"`, ``, "", "Lời cho Y"},
		"đủ 2000 ký tự có dấu":   {`,"message":"` + strings.Repeat("ộ", maxMessage) + `"`, ``, root, strings.Repeat("ộ", maxMessage), "LỜI CHUNG"},
	} {
		e := newEnv(t)
		cards := e.sendGroups(`{"projectCode":"DA-1","groups":[{"supplierId":"co-x","lineIds":["11"]` + c.x + `},{"supplierId":"co-y","lineIds":["12"]` + c.y + `}]` + c.root + `}`)
		for i, want := range []string{c.wantX, c.wantY} {
			uid, other, id := []string{"x1", "y1"}[i], []string{c.wantY, c.wantX}[i], jsval.Str(cards[i].Val("id"))
			ctx, a := as(uid)
			list := e.ok(e.s.SupplierList(ctx, a))
			rows, detail := jsval.AsArray(list.Val("requests")), e.supplierGet(uid, id)
			if len(rows) != 1 {
				t.Fatalf("%s: %s thấy %d yêu cầu", name, uid, len(rows))
			}
			for where, got := range map[string]any{"thẻ gửi": cards[i].Val("message"), "bên gửi": e.get("a1", id).Val("message"),
				"danh sách": jsval.Get(rows[0], "message"), "chi tiết": detail.Val("message")} {
				if got != want {
					t.Errorf("%s: %s của %s: %q, muốn %q", name, where, uid, got, want)
				}
			}
			if raw := js(t, list) + js(t, detail); other != "" && other != want && strings.Contains(raw, other) {
				t.Errorf("%s: %s thấy lời nhắn của bên kia: %s", name, uid, raw)
			}
		}
	}
}

// Mỗi dòng giữ đúng thông số của nó ở mọi nhà cung cấp; danh mục chỉ đọc một lần; ô bị ẩn theo hạng mục vẫn trống.
func TestGuiNhomCotThongSo(t *testing.T) {
	e := newEnv(t)
	f := &fakeProducts{by: map[string][]any{"a1": {product("p1", "SP-11", omap.Of("kieu_lap_dat", "Treo")), product("p2", "SP-12", omap.Of("kieu_lap_dat", "Âm")),
		product("p3", "SP-13", omap.Of("kieu_lap_dat", "Sàn"))}}}
	e.s.products = f
	specs := func(uid string, card *omap.Map) string {
		out := []string{}
		for _, x := range jsval.AsArray(e.supplierGet(uid, jsval.Str(card.Val("id"))).Val("items")) {
			out = append(out, jsval.Str(jsval.Get(jsval.Get(x, "specs"), "sp.kieu_lap_dat")))
		}
		return strings.Join(out, "|")
	}
	cards := e.sendGroups(sendXY + `,"columns":["sp.kieu_lap_dat"]}`)
	if x, y := specs("x1", cards[0]), specs("y1", cards[1]); x != "Treo|Sàn" || y != "Âm|Sàn" || f.reads != 1 {
		t.Errorf("X %q, Y %q, đọc danh mục %d lần", x, y, f.reads)
	}
	e.s.scope = &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"a1": {"SP-13": {Blank: []string{"maSP"}}}}}
	cards = e.sendGroups(sendXY + `,"columns":["sp.kieu_lap_dat"]}`)
	if x, y := specs("x1", cards[0]), specs("y1", cards[1]); x != "Treo|" || y != "Âm|" {
		t.Errorf("dòng bị ẩn mã: X %q, Y %q", x, y)
	}
}

// Dạng cũ: mọi nhà cung cấp chung danh sách, câu lỗi giữ nguyên; groups null = không gửi.
func TestGuiChungDanhSach(t *testing.T) {
	e := newEnv(t)
	cards := e.sendGroups(`{"projectCode":"DA-1","groups":null,"lineIds":["12","11"],"supplierIds":["co-y","co-x"],"message":"Báo sớm"}`)
	for _, c := range cards {
		if got := col(e.get("a1", jsval.Str(c.Val("id"))), "lineId"); got != "11|12" || c.Val("itemCount") != 2.0 || c.Val("message") != "Báo sớm" {
			t.Errorf("%v: %s", c.Val("supplierName"), got)
		}
	}
	if len(cards) != 2 || cards[0].Val("supplierId") != coY {
		t.Errorf("thứ tự nhà cung cấp: %d", len(cards))
	}
	for body, want := range map[string]string{
		`{"projectCode":"DA-1","supplierIds":["co-x"]}`:                    "Chọn ít nhất 1 dòng để gửi báo giá",
		`{"projectCode":"DA-1","lineIds":["11"]}`:                          "Chọn ít nhất 1 nhà cung cấp",
		`{"projectCode":"DA-1","lineIds":[true],"supplierIds":["co-x"]}`:   "Danh sách lineIds không hợp lệ",
		`{"projectCode":"DA-1","lineIds":["11"],"supplierIds":[["co-x"]]}`: "Danh sách supplierIds không hợp lệ",
	} {
		if _, err := e.create("a1", body); err == nil || err.Error() != want {
			t.Errorf("%s: %v, muốn %q", body, err, want)
		}
	}
}

// Dòng gửi cho cả hai đứng ở vị trí khác nhau: mỗi yêu cầu đánh số riêng từ 1, không ghi đè lên nhau.
func TestGuiNhomDanhSoRieng(t *testing.T) {
	e := newEnv(t)
	e.sendGroups(`{"projectCode":"DA-1","groups":[{"supplierId":"co-x","lineIds":["11","13"]},{"supplierId":"co-y","lineIds":["13"]}]}`)
	got := []string{}
	for _, it := range e.r.items {
		got = append(got, fmt.Sprintf("%v/%v", it.Val("thu_tu"), it.Val("dong_id")))
	}
	if s := strings.Join(got, " "); s != "1/11 2/13 1/13" {
		t.Errorf("thứ tự / dòng: %s", s)
	}
}
