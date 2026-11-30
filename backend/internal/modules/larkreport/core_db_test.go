package larkreport

import (
	"context"
	"os"
	"regexp"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0059): ghi / đọc kênh (text[] + jsonb + timestamptz đọc ra đúng),
// lọc theo công ty, ClaimSlot chỉ giành được 1 lần / buổi, SaveSendResult, ràng buộc contents, xoá.
func TestCoreRepo_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id,ten", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	c1, c2 := jsval.Str(cts[0].Val("id")), jsval.Str(cts[1].Val("id"))
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	clean := func() {
		_, _ = pool.Exec(bg, `delete from lark_report_channels where company_id in ($1, $2) and created_by = 'zz_core_test'`, c1, c2)
	}
	clean()
	t.Cleanup(clean)

	r := NewRepository(db)
	if name, err := r.CompanyName(bg, c1); err != nil || name != jsval.Str(cts[0].Val("ten")) {
		t.Errorf("CompanyName = %q, %v", name, err)
	}
	if name, err := r.CompanyName(bg, "not-a-uuid"); err != nil || name != "" {
		t.Errorf("CompanyName id sai = %q, %v", name, err)
	}
	in := &Channel{CompanyID: c1, Name: "Kênh thử", WebhookURL: coreHook, Contents: []string{KeyDuAnMoi, KeyBaoGiaTuan},
		Schedule: []Slot{{Dow: 1, Time: "09:00"}, {Dow: 5, Time: "16:30"}}, Active: true, CreatedBy: "zz_core_test"}
	ch, err := r.InsertChannel(bg, in)
	if err != nil || ch == nil {
		t.Fatalf("InsertChannel: %v", err)
	}
	if ch.ID <= 0 || ch.CompanyID != c1 || ch.WebhookURL != coreHook || len(ch.Contents) != 2 || ch.Contents[1] != KeyBaoGiaTuan ||
		len(ch.Schedule) != 2 || ch.Schedule[1] != (Slot{Dow: 5, Time: "16:30"}) || !ch.Active || ch.LastSentAt != nil ||
		ch.CreatedAt.IsZero() || time.Since(ch.CreatedAt) > time.Minute {
		t.Errorf("dòng mới: %+v", ch)
	}
	// công ty khác không thấy; super đang "xem như" c2 vẫn thấy kênh của c1 khi chọn c1 (NoScope + lọc tường minh)
	if l, _ := r.ListChannels(bg, c2); coreHasID(l, ch.ID) {
		t.Error("ListChannels công ty khác thấy kênh")
	}
	viewC2 := tenant.With(bg, tenant.Ctx{Role: "super", ViewAs: c2})
	if l, err := r.ListChannels(viewC2, c1); err != nil || !coreHasID(l, ch.ID) {
		t.Errorf("ListChannels c1 khi xem như c2: %v", err)
	}
	if l, err := r.ListChannels(bg, "bad"); err != nil || len(l) != 0 {
		t.Errorf("ListChannels id sai: %v %v", l, err)
	}

	up, err := r.UpdateChannel(bg, ch.ID, omap.Of("ten", "Kênh 2", "noi_dung", []any{KeyNccMoi}, "lich",
		[]any{omap.Of("dow", 7, "time", "08:00")}, "active", false))
	if err != nil || up == nil || up.Name != "Kênh 2" || len(up.Contents) != 1 || up.Contents[0] != KeyNccMoi ||
		len(up.Schedule) != 1 || up.Schedule[0].Dow != 7 || up.Active {
		t.Errorf("UpdateChannel: %+v %v", up, err)
	}
	if _, err := r.UpdateChannel(bg, ch.ID, omap.Of("noi_dung", []any{"abc"})); err == nil {
		t.Error("ràng buộc ck_lark_report_channels_contents phải chặn khoá lạ")
	}
	if l, _ := r.ListActiveChannels(bg); coreHasID(l, ch.ID) {
		t.Error("kênh tắt không được vào ListActiveChannels")
	}
	if _, err := r.UpdateChannel(bg, ch.ID, omap.Of("active", true)); err != nil {
		t.Fatal(err)
	}
	if l, _ := r.ListActiveChannels(bg); !coreHasID(l, ch.ID) {
		t.Error("kênh bật phải có trong ListActiveChannels")
	}

	for i, want := range []bool{true, false} {
		got, err := r.ClaimSlot(bg, ch.ID, "2026-11-30 09:00")
		if err != nil || got != want {
			t.Errorf("ClaimSlot lần %d = %v %v, cần %v", i+1, got, err, want)
		}
	}
	if got, _ := r.ClaimSlot(bg, ch.ID, "2026-12-04 16:30"); !got {
		t.Error("ClaimSlot buổi mới phải giành được")
	}

	at := time.Date(2026, 11, 30, 2, 0, 0, 123000000, time.UTC)
	if err := r.SaveSendResult(bg, ch.ID, true, at, ""); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveSendResult(bg, ch.ID, false, at.Add(time.Hour), "Lark trả HTTP 500"); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetChannel(bg, ch.ID)
	if err != nil || got == nil || got.LastSentAt == nil || !got.LastSentAt.Equal(at) || got.LastStatus != "error" ||
		got.LastError != "Lark trả HTTP 500" || got.LastSlot != "2026-12-04 16:30" {
		t.Errorf("sau gửi: %+v %v", got, err)
	}

	if err := r.DeleteChannel(bg, ch.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := r.GetChannel(bg, ch.ID); err != nil || got != nil {
		t.Errorf("sau xoá: %+v %v", got, err)
	}
}

func coreHasID(l []*Channel, id int64) bool {
	for _, c := range l {
		if c.ID == id {
			return true
		}
	}
	return false
}
