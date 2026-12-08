package integration

import (
	"context"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// tokSessions: mỗi token một người đăng nhập (test nhiều tài khoản trên cùng server).
type tokSessions map[string]*actor.Actor

func (s tokSessions) SessionActor(_ context.Context, tok string) (*actor.Actor, error) {
	return s[tok], nil
}

// Lịch hẹn Kinh doanh hiện trong Lịch (N53), trên database THỬ qspro_gotest (đã migrate 0081): người đặt (A1) tạo lịch hẹn qua
// POST /api/v1/sales/leads/:id/appointments với người tham gia là tên hiển thị của A2 -> GET /api/v1/calendar/events trả lịch hẹn đó
// (source "sales", id "sales-<id>") cho A1 và A2; A3 cùng công ty (không đặt, không tham gia) và B (công ty khác, trùng tên A2)
// không thấy; ngoài khoảng ngày không ra; lịch hẹn đã huỷ không ra nữa.
func TestLichHenKinhDoanhTrongLich_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	dir := t.TempDir()
	cfg := &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "it"}
	srv := server.New(&server.Deps{Cfg: cfg})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	bg := context.Background()
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	sfx := strconv.FormatInt(time.Now().UnixNano(), 36)

	newCompany := func(name, key string) string {
		var id string
		if err := pool.QueryRow(bg, `insert into companies (name, code) values ($1, $2) returning id::text`, name, "zz_cal_"+key+"_"+sfx).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from companies where id = $1`, id) })
		return id
	}
	newUser := func(company, key, fullName string) *actor.Actor {
		var id string
		user := "zz_cal_" + key + "_" + sfx
		if err := pool.QueryRow(bg, `insert into users (username, full_name, password_hash, role, company_id) values ($1, $2, 'x', 'admin', $3) returning id::text`,
			user, fullName, company).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from users where id = $1`, id) })
		return &actor.Actor{UID: id, U: user, R: "admin", CT: company}
	}
	ctA := newCompany("ZZ_A lich", "a")
	ctB := newCompany("ZZ_B lich", "b")
	memberName := "ZZ Thanh vien lich " + sfx
	a1 := newUser(ctA, "a1", "ZZ Nguoi dat lich "+sfx)
	a2 := newUser(ctA, "a2", memberName)
	a3 := newUser(ctA, "a3", "ZZ Nguoi ngoai lich "+sfx)
	b1 := newUser(ctB, "b1", memberName)
	d.Sessions.Set(tokSessions{"a1": a1, "a2": a2, "a3": a3, "b1": b1})

	var leadID int64
	if err := pool.QueryRow(bg, `insert into sales_leads (company_id, customer_name) values ($1, 'ZZ_Khach lich') returning id`, ctA).Scan(&leadID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from sales_leads where id = $1`, leadID) })

	call := func(method, path, tok, body string) (int, *omap.Map, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		srv.Engine().ServeHTTP(w, r)
		v, _ := omap.Decode(w.Body.Bytes())
		return w.Code, jsval.AsMap(v), w.Body.String()
	}

	code, out, raw := call("POST", "/api/v1/sales/leads/"+strconv.FormatInt(leadID, 10)+"/appointments", "a1",
		`{"date":"2026-12-10","start":"09:00","end":"10:00","title":"ZZ Hen khao sat","mode":"Tại công trình","place":"ZZ cong trinh","goal":"ZZ chot thiet ke","members":["`+memberName+`"]}`)
	if code != 200 {
		t.Fatalf("tạo lịch hẹn: %d %s", code, raw)
	}
	apptID := jsval.Str(jsval.AsMap(out.Val("result")).Val("id"))
	if apptID == "" {
		t.Fatalf("lịch hẹn không có id: %s", raw)
	}
	wantID := "sales-" + apptID

	// sales: tìm lịch hẹn vừa tạo trong kết quả ListEvents của tok (nil = không có)
	find := func(tok, from, to string) *omap.Map {
		t.Helper()
		code, out, raw := call("GET", "/api/v1/calendar/events?from="+from+"&to="+to, tok, "")
		if code != 200 {
			t.Fatalf("%s: GET /calendar/events: %d %s", tok, code, raw)
		}
		for _, e := range jsval.AsArray(jsval.AsMap(out.Val("result")).Val("events")) {
			if m := jsval.AsMap(e); m != nil && jsval.Str(m.Val("id")) == wantID {
				return m
			}
		}
		return nil
	}

	for _, tok := range []string{"a1", "a2"} {
		ev := find(tok, "2026-12-06", "2026-12-12")
		if ev == nil {
			t.Fatalf("%s không thấy lịch hẹn Kinh doanh trong Lịch", tok)
		}
		checks := map[string]string{
			"source": "sales", "calendar": "sales", "date": "2026-12-10", "start": "09:00", "end": "10:00", "title": "ZZ Hen khao sat",
			"leadId": strconv.FormatInt(leadID, 10), "leadName": "ZZ_Khach lich", "place": "ZZ cong trinh", "description": "ZZ chot thiet ke",
		}
		for k, want := range checks {
			if got := jsval.Str(ev.Val(k)); got != want {
				t.Errorf("%s: %s = %q, muốn %q", tok, k, got, want)
			}
		}
		if jsval.Truthy(ev.Val("canEdit")) {
			t.Errorf("%s: lịch hẹn Kinh doanh không được sửa trong Lịch", tok)
		}
	}
	if ev := find("a3", "2026-12-06", "2026-12-12"); ev != nil {
		t.Errorf("a3 (không đặt, không tham gia) thấy lịch hẹn: %v", ev)
	}
	if ev := find("b1", "2026-12-06", "2026-12-12"); ev != nil {
		t.Errorf("công ty khác (trùng tên người tham gia) thấy lịch hẹn: %v", ev)
	}
	if ev := find("a1", "2026-12-11", "2026-12-20"); ev != nil {
		t.Errorf("lịch hẹn ngoài khoảng ngày vẫn ra: %v", ev)
	}

	if code, _, raw := call("PATCH", "/api/v1/sales/appointments/"+apptID, "a1", `{"status":"cancelled"}`); code != 200 {
		t.Fatalf("huỷ lịch hẹn: %d %s", code, raw)
	}
	if ev := find("a2", "2026-12-06", "2026-12-12"); ev != nil {
		t.Errorf("lịch hẹn đã huỷ vẫn hiện trong Lịch: %v", ev)
	}
}
