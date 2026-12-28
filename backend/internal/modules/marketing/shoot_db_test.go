package marketing

import (
	"context"
	"os"
	"regexp"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0125): buổi quay đi qua Postgres thật - jsonb thiết bị đọc ra đúng dạng, ràng buộc trạng thái
// Đã hủy, hủy / khôi phục / quay xong, buổi quay không vào số liệu hiệu suất. Công ty và tài khoản ZZ_ tự tạo, tự xoá.
func TestBuoiQuay_DB(t *testing.T) {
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
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	const ct = "aaaaaaaa-0000-0000-0000-00000000a001"
	clean := func() {
		_, _ = pool.Exec(bg, `delete from marketing_items where company_id = $1`, ct)
		_, _ = pool.Exec(bg, `delete from marketing_tasks where company_id = $1`, ct)
		_, _ = pool.Exec(bg, `delete from marketing_pages where company_id = $1`, ct)
		_, _ = pool.Exec(bg, `delete from users where company_id = $1`, ct)
		_, _ = pool.Exec(bg, `delete from companies where id = $1`, ct)
	}
	clean()
	t.Cleanup(clean)
	for _, q := range []string{
		`insert into companies (id, name) values ('` + ct + `', 'ZZ_shoot')`,
		`insert into users (id, username, password_hash, role, company_id, department, full_name) values
		   ('` + uidHead + `', 'zz_head', 'x', 'admin', '` + ct + `', 'Marketing', 'ZZ Head'),
		   ('` + uidMy + `', 'zz_my', 'x', 'staff', '` + ct + `', 'Marketing', 'ZZ My'),
		   ('` + uidQS + `', 'zz_qs', 'x', 'staff', '` + ct + `', 'QS', 'ZZ QS')`,
		`insert into marketing_pages (company_id, page_key, page_name, team_key, page_code, created_at) values ('` + ct + `', 'zz', 'ZZ Page', 'BRANDS', 'ZZ', now())`,
	} {
		if _, err := pool.Exec(bg, q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	at := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)
	s := New(Deps{DB: db, Access: fakeAccess{uidHead: {"view", "create"}, uidMy: {"view"}}, Now: func() time.Time { at = at.Add(time.Second); return at }})
	ctxOf := func(uid, role string) (*actor.Actor, context.Context) {
		return &actor.Actor{UID: uid, R: role, CT: ct}, tenant.With(bg, tenant.Ctx{UID: uid, Role: role, CongTyID: ct})
	}
	head, hctx := ctxOf(uidHead, "admin")
	my, mctx := ctxOf(uidMy, "staff")

	if _, err := s.AddItem(hctx, head, omap.Of("kind", "equipment", "month", "2026-12", "name", "Mic ZZ", "qty", 1.0, "price", 3e6, "years", 3.0, "shoot", true)); err != nil {
		t.Fatal(err)
	}
	items, err := s.repo.Items(hctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("thiết bị: %v %v", items, err)
	}
	mic := jsval.ToNumber(items[0].Val("id"))
	x, err := s.CreateTask(hctx, head, omap.Of("title", "Quay ZZ", "page", "zz", "type", "quay", "assignees", []any{uidMy}, "deadline", "2026-12-30",
		"shootTime", "08:30", "shootPlace", "Villa ZZ", "shootEquipment", []any{mic}))
	if err != nil {
		t.Fatal(err)
	}
	id := jsval.Str(x.Val("id"))
	d, err := s.GetTask(mctx, my, id)
	if err != nil {
		t.Fatal(err)
	}
	sh := d.Val("shoot").(*omap.Map)
	if got, _ := omap.MarshalString(sh); got != `{"time":"08:30","place":"Villa ZZ","equipment":[`+jsval.Str(mic)+`],"options":[{"id":`+jsval.Str(mic)+`,"name":"Mic ZZ","qty":1}]}` {
		t.Errorf("shoot: %s", got)
	}
	if _, err := s.CancelShoot(mctx, my, id, omap.Of("reason", "Mưa")); err != nil {
		t.Fatal(err)
	}
	if d, err = s.GetTask(mctx, my, id); err != nil || d.Val("status") != "cancel" || !d.Has("cancel") {
		t.Fatalf("sau khi hủy: %v %v", d, err)
	}
	if _, err := s.RestoreShoot(hctx, head, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ShootDone(mctx, my, id); err != nil {
		t.Fatal(err)
	}
	if d, err = s.GetTask(mctx, my, id); err != nil || d.Val("status") != "approved" || d.Has("cancel") {
		t.Fatalf("sau khi quay xong: %v %v", d, err)
	}
	// ràng buộc: Đã hủy mà thiếu lý do bị chặn ở database
	if _, err := pool.Exec(bg, `update marketing_tasks set status = 'cancel' where company_id = $1`, ct); err == nil {
		t.Error("trạng thái cancel không có lý do phải bị chặn")
	}
	// hiệu suất bỏ buổi quay
	done, err := s.repo.CompletedTasks(hctx, "2000-01-01T00:00:00.000Z", "2100-01-01T00:00:00.000Z")
	if err != nil || len(done) != 0 {
		t.Errorf("buổi quay không tính vào hiệu suất: %v %v", done, err)
	}
	// thiết bị đã chọn bị xoá khỏi danh sách quay: mã lạ bị từ chối
	if _, err := s.SetShootEquipment(mctx, my, id, omap.Of("equipment", []any{mic + 99})); status(err) != 400 {
		t.Errorf("thiết bị lạ: %v", err)
	}
}
