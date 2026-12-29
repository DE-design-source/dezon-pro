package marketing

import (
	"context"
	"math"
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
// Đã hủy, hủy / khôi phục / quay xong, buổi quay xong vào việc hoàn thành chứ không vào bài chờ đăng. Công ty và tài khoản ZZ_ tự tạo, tự xoá.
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
	const ct, ctB, uidB = "aaaaaaaa-0000-0000-0000-00000000a001", "aaaaaaaa-0000-0000-0000-00000000b001", "aaaaaaaa-0000-0000-0000-00000000b0b1"
	clean := func() {
		for _, c := range []string{ct, ctB} {
			_, _ = pool.Exec(bg, `delete from marketing_items where company_id = $1`, c)
			_, _ = pool.Exec(bg, `delete from marketing_tasks where company_id = $1`, c)
			_, _ = pool.Exec(bg, `delete from marketing_pages where company_id = $1`, c)
			_, _ = pool.Exec(bg, `delete from users where company_id = $1`, c)
			_, _ = pool.Exec(bg, `delete from companies where id = $1`, c)
		}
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
		`insert into companies (id, name) values ('` + ctB + `', 'ZZ_shoot_b')`,
		`insert into users (id, username, password_hash, role, company_id, department, full_name) values
		   ('` + uidB + `', 'zz_head_b', 'x', 'admin', '` + ctB + `', 'Marketing', 'ZZ Head B')`,
		`insert into marketing_pages (company_id, page_key, page_name, team_key, page_code, created_at) values ('` + ctB + `', 'zz', 'ZZ Page B', 'BRANDS', 'ZB', now())`,
	} {
		if _, err := pool.Exec(bg, q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	at := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)
	s := New(Deps{DB: db, Access: fakeAccess{uidHead: {"view", "create"}, uidMy: {"view"}, uidB: {"view", "create"}}, Now: func() time.Time { at = at.Add(time.Second); return at }})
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
	// Đã quay xong là việc hoàn thành, không phải bài chờ đăng
	done, err := s.repo.CompletedTasks(hctx, "2000-01-01T00:00:00.000Z", "2100-01-01T00:00:00.000Z")
	if err != nil || len(done) != 1 {
		t.Errorf("buổi quay xong phải vào việc hoàn thành: %v %v", done, err)
	}
	if waiting, err := s.repo.WaitingTasks(hctx); err != nil || len(waiting) != 0 {
		t.Errorf("buổi quay không phải bài chờ đăng: %v %v", waiting, err)
	}
	// công ty B có 1 buổi quay xong, cùng mã page: Hiệu suất của A không thấy
	headB, bctx := &actor.Actor{UID: uidB, R: "admin", CT: ctB}, tenant.With(bg, tenant.Ctx{UID: uidB, Role: "admin", CongTyID: ctB})
	if _, err := s.AddItem(bctx, headB, omap.Of("kind", "equipment", "month", "2026-12", "name", "Mic B", "qty", 1.0, "price", 6e6, "years", 3.0, "shoot", true)); err != nil {
		t.Fatal(err)
	}
	itemsB, err := s.repo.Items(bctx)
	if err != nil || len(itemsB) != 1 {
		t.Fatalf("thiết bị B: %v %v", itemsB, err)
	}
	xb, err := s.CreateTask(bctx, headB, omap.Of("title", "Quay B", "page", "zz", "type", "quay", "assignees", []any{uidB}, "deadline", "2026-12-29",
		"shootEquipment", []any{itemsB[0].Val("id")}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ShootDone(bctx, headB, jsval.Str(xb.Val("id"))); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		who  *actor.Actor
		ctx  context.Context
		name string
	}{{head, hctx, "ZZ My"}, {headB, bctx, "ZZ Head B"}} {
		r, err := s.Performance(c.ctx, c.who, "2026-12-01", "2026-12-31")
		if err != nil {
			t.Fatal(err)
		}
		if o := r.Val("overview").(*omap.Map); o.Val("shoots") != 1.0 || o.Val("done") != 1.0 || o.Val("shootsCancelled") != 0.0 {
			got, _ := omap.MarshalString(o)
			t.Errorf("%s: tổng quan lẫn công ty: %s", c.name, got)
		}
		for _, x := range r.Val("staff").([]any) {
			if row := x.(*omap.Map); row.Val("shoot") != 0.0 && row.Val("name") != c.name {
				t.Errorf("%s: dòng %v có buổi quay của công ty khác", c.name, row.Val("name"))
			}
		}
		if due, err := s.repo.ShootsDue(c.ctx, "2026-12-01", "2026-12-31"); err != nil || len(due) != 1 {
			t.Errorf("%s: ShootsDue %d buổi, %v", c.name, len(due), err)
		}
		// Chi phí: thiết bị quay của mỗi công ty chỉ chia cho buổi quay của chính nó (khấu hao tháng làm tròn: A 3 triệu / 36, B 6 triệu / 36)
		cost, err := s.CostReport(c.ctx, c.who, "2026-12-01", "2026-12-31")
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]float64{"ZZ My": 83333, "ZZ Head B": 166667}[c.name]
		row := jsval.AsMap(jsval.AsArray(cost.Val("rows"))[0])
		if row.Val("id") != "zz" || math.Abs(jsval.ToNumber(row.Val("equipment"))-want) > 0.01 ||
			jsval.ToNumber(jsval.AsMap(cost.Val("unallocated")).Val("equipment")) != 0 {
			got, _ := omap.MarshalString(cost)
			t.Errorf("%s: chi phí thiết bị quay lẫn công ty: %s", c.name, got)
		}
	}
	// thiết bị đã chọn bị xoá khỏi danh sách quay: mã lạ bị từ chối
	if _, err := s.SetShootEquipment(mctx, my, id, omap.Of("equipment", []any{mic + 99})); status(err) != 400 {
		t.Errorf("thiết bị lạ: %v", err)
	}
}
