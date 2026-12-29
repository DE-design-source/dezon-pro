package marketing

import (
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// shootBody: buổi quay hợp lệ do my làm, ghi đè bằng kv.
func shootBody(kv ...any) *omap.Map {
	b := body("title", "Quay Villa A", "type", "quay", "shootTime", "08:30", "shootPlace", "Villa A", "publishDate", "2027-01-02")
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

func shootID(t *testing.T, s *Service, kv ...any) string {
	t.Helper()
	head, ctx := as(uidHead, "head", "admin", "c1")
	x, err := s.CreateTask(ctx, head, shootBody(kv...))
	if err != nil {
		t.Fatal(err)
	}
	return jsval.Str(x.Val("id"))
}

// Tạo buổi quay: giờ, địa điểm, thiết bị lưu đúng; lịch đăng bị bỏ; thiết bị phải là thiết bị quay của công ty.
func TestBuoiQuayTaoVaThietBi(t *testing.T) {
	s, _ := staffSvc()
	head, ctx := as(uidHead, "head", "admin", "c1")
	if _, err := s.AddItem(ctx, head, newMic("2026-12")); err != nil { // mã 1, dùng khi quay
		t.Fatal(err)
	}
	if _, err := s.AddItem(ctx, head, omap.Of("kind", "equipment", "month", "2026-12", "name", "Máy tính", "qty", 1.0, "price", 1e7, "years", 3.0, "shoot", false)); err != nil { // mã 2
		t.Fatal(err)
	}
	for name, kv := range map[string][]any{
		"giờ sai":             {"shootTime", "25:00"},
		"địa điểm dài":        {"shootPlace", strings.Repeat("a", 301)},
		"thiết bị không số":   {"shootEquipment", []any{"1"}},
		"thiết bị không có":   {"shootEquipment", []any{99.0}},
		"thiết bị không quay": {"shootEquipment", []any{2.0}},
	} {
		if _, err := s.CreateTask(ctx, head, shootBody(kv...)); status(err) != 400 {
			t.Errorf("%s: %v, muốn 400", name, err)
		}
	}
	x, err := s.CreateTask(ctx, head, shootBody("shootEquipment", []any{1.0, 1.0}))
	if err != nil {
		t.Fatal(err)
	}
	if got := str(t, x.Val("shoot")); got != `{"time":"08:30","place":"Villa A","equipment":[1]}` {
		t.Errorf("shoot: %s", got)
	}
	if x.Val("publishDate") != "" {
		t.Errorf("buổi quay không có lịch đăng: %v", x.Val("publishDate"))
	}
	d, err := s.GetTask(ctx, head, jsval.Str(x.Val("id")))
	if err != nil {
		t.Fatal(err)
	}
	if got := str(t, d.Val("shoot").(*omap.Map).Val("options")); got != `[{"id":1,"name":"Mic RODE","qty":2}]` {
		t.Errorf("thiết bị chọn được: %s", got)
	}
	if def, err := s.CreateTask(ctx, head, shootBody("shootTime", nil)); err != nil || str(t, def.Val("shoot").(*omap.Map).Val("time")) != `"09:00"` {
		t.Errorf("giờ mặc định: %v %v", def, err)
	}
	if p, err := s.CreateTask(ctx, head, body()); err != nil || p.Has("shoot") {
		t.Errorf("việc thường không có khối shoot: %v %v", p, err)
	}
}

// Đã quay xong, hủy, khôi phục: đúng người, đúng trạng thái; buổi quay không đăng bài, xong rồi thì không nộp video nữa.
func TestBuoiQuayXongHuyKhoiPhuc(t *testing.T) {
	s, repo := staffSvc()
	head, hctx := as(uidHead, "head", "admin", "c1")
	my, mctx := as(uidMy, "my", "staff", "c1")
	qs, qctx := as(uidQS, "qs", "staff", "c1")
	id := shootID(t, s)
	if _, err := s.ShootDone(qctx, qs, id); status(err) != 403 {
		t.Errorf("người ngoài bấm Đã quay xong: %v, muốn 403", err)
	}
	if _, err := s.CancelShoot(mctx, my, id, omap.Of("reason", " ")); status(err) != 400 {
		t.Errorf("hủy không lý do: %v, muốn 400", err)
	}
	x, err := s.CancelShoot(mctx, my, id, omap.Of("reason", "Mưa lớn"))
	if err != nil {
		t.Fatal(err)
	}
	if x.Val("status") != "cancel" || !strings.Contains(str(t, x.Val("cancel")), `"reason":"Mưa lớn"`) {
		t.Errorf("sau khi hủy: %v %s", x.Val("status"), str(t, x.Val("cancel")))
	}
	if _, err := s.ShootDone(mctx, my, id); status(err) != 400 {
		t.Errorf("quay xong khi đã hủy: %v, muốn 400", err)
	}
	if _, err := s.RestoreShoot(mctx, my, id); status(err) != 403 {
		t.Errorf("người làm tự khôi phục: %v, muốn 403", err)
	}
	if x, err = s.RestoreShoot(hctx, head, id); err != nil || x.Val("status") != "todo" || x.Has("cancel") {
		t.Fatalf("khôi phục: %v %v", x, err)
	}
	if _, err = s.StartTask(mctx, my, id); err != nil {
		t.Fatal(err)
	}
	x, err = s.ShootDone(mctx, my, id)
	if err != nil || x.Val("status") != "approved" || x.Val("post") != nil {
		t.Fatalf("đã quay xong: %v %v", x, err)
	}
	if repo.tasks[0].Val("hoan_thanh_luc") == nil {
		t.Error("đã quay xong phải có ngày hoàn thành")
	}
	if x.Val("canSubmit") != false {
		t.Error("buổi quay không nộp duyệt được")
	}
	if _, err := s.PostTask(hctx, head, id, omap.Of("url", "https://fb.com/p")); status(err) != 400 {
		t.Errorf("đăng buổi quay: %v, muốn 400", err)
	}
	if _, err := s.CancelShoot(mctx, my, id, omap.Of("reason", "x")); status(err) != 409 {
		t.Errorf("hủy buổi đã quay xong: %v, muốn 409", err)
	}
	done, _ := repo.CompletedTasks(hctx, "2000-01-01", "2100-01-01")
	waiting, _ := repo.WaitingTasks(hctx)
	if len(done) != 1 || len(waiting) != 0 {
		t.Errorf("Đã quay xong là việc hoàn thành, không phải bài chờ đăng: %d xong, %d chờ", len(done), len(waiting))
	}
	h := str(t, x.Val("history"))
	for _, want := range []string{"hủy buổi quay: Mưa lớn", "khôi phục lịch quay", "bấm Đã quay xong"} {
		if !strings.Contains(h, want) {
			t.Errorf("lịch sử thiếu %q: %s", want, h)
		}
	}
}

// Nộp video: buổi quay sang Chờ duyệt như việc khác, Head trả lại (Cần sửa) hoặc duyệt có chấm sao (Đã quay xong, ngày hoàn thành = ngày nộp);
// đã nộp thì không bấm Đã quay xong; chưa có bản nộp thì Head vẫn chuyển thẳng sang Đã quay xong không chấm sao; buổi đã hủy không đổi được.
func TestBuoiQuayNopVideo(t *testing.T) {
	s, repo := staffSvc()
	head, hctx := as(uidHead, "head", "admin", "c1")
	my, mctx := as(uidMy, "my", "staff", "c1")
	id := shootID(t, s)
	video := func(last float64) *omap.Map {
		return omap.Of("lastVersion", last, "items", []any{omap.Of("kind", "link", "url", "https://drive.google.com/quay")})
	}
	seen := func() string { return jsval.Str(repo.tasks[0].Val("cap_nhat")) }
	if d, err := s.GetTask(mctx, my, id); err != nil || d.Val("canSubmit") != true {
		t.Fatalf("người đi quay nộp được video: %v %v", d, err)
	}
	x, err := s.SubmitTask(mctx, my, id, video(0))
	if err != nil || x.Val("status") != "review" {
		t.Fatalf("nộp video: %v %v", x, err)
	}
	if _, err := s.ShootDone(mctx, my, id); status(err) != 400 {
		t.Errorf("bấm Đã quay xong khi chờ duyệt: %v, muốn 400", err)
	}
	if x, err = s.ReturnTask(hctx, head, id, omap.Of("lastVersion", 1.0, "reason", "Thiếu cảnh toàn")); err != nil || x.Val("status") != "fix" {
		t.Fatalf("trả lại: %v %v", x, err)
	}
	if _, err := s.ShootDone(mctx, my, id); status(err) != 400 {
		t.Errorf("bấm Đã quay xong khi cần sửa: %v, muốn 400", err)
	}
	if _, err = s.SubmitTask(mctx, my, id, video(1)); err != nil {
		t.Fatal(err)
	}
	sent := repo.submissions[len(repo.submissions)-1].Val("ngay_nop")
	if _, err := s.SetTaskStatus(hctx, head, id, omap.Of("status", "approved", "updatedAt", seen())); status(err) != 400 {
		t.Errorf("duyệt bản nộp không chấm sao: %v, muốn 400", err)
	}
	if _, err := s.SetTaskStatus(hctx, head, id, omap.Of("status", "posted", "url", "https://fb.com/p", "updatedAt", seen())); status(err) != 400 {
		t.Errorf("buổi quay sang Đã đăng: %v, muốn 400", err)
	}
	if x, err = s.ApproveTask(hctx, head, id, omap.Of("lastVersion", 2.0, "stars", 4.0)); err != nil || x.Val("status") != "approved" {
		t.Fatalf("duyệt: %v %v", x, err)
	}
	if got := repo.tasks[0].Val("hoan_thanh_luc"); got != sent {
		t.Errorf("ngày hoàn thành %v, muốn ngày nộp %v", got, sent)
	}
	if x.Val("canSubmit") != false {
		t.Error("buổi đã quay xong không nộp thêm được")
	}
	h := str(t, x.Val("history"))
	for _, want := range []string{"gửi duyệt bản v1", "trả lại bản v1: Thiếu cảnh toàn", "duyệt bản v2, 4 sao"} {
		if !strings.Contains(h, want) {
			t.Errorf("lịch sử thiếu %q: %s", want, h)
		}
	}

	plain := shootID(t, s)
	at := func() string { return jsval.Str(repo.tasks[len(repo.tasks)-1].Val("cap_nhat")) }
	if x, err = s.SetTaskStatus(hctx, head, plain, omap.Of("status", "review", "updatedAt", at())); err != nil || x.Val("status") != "review" {
		t.Fatalf("Head chuyển sang Chờ duyệt: %v %v", x, err)
	}
	if x, err = s.SetTaskStatus(hctx, head, plain, omap.Of("status", "approved", "updatedAt", at())); err != nil || x.Val("status") != "approved" {
		t.Fatalf("chưa có bản nộp, Head chuyển sang Đã quay xong: %v %v", x, err)
	}
	if h := str(t, x.Val("history")); !strings.Contains(h, "đổi trạng thái từ Sắp quay thành Chờ duyệt") || !strings.Contains(h, "bấm Đã quay xong") {
		t.Errorf("lịch sử: %s", h)
	}

	gone := shootID(t, s)
	if _, err = s.CancelShoot(hctx, head, gone, omap.Of("reason", "Mưa")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SubmitTask(mctx, my, gone, video(0)); status(err) != 409 {
		t.Errorf("nộp video buổi đã hủy: %v, muốn 409", err)
	}
	if _, err := s.SetTaskStatus(hctx, head, gone, omap.Of("status", "review", "updatedAt", at())); status(err) != 400 {
		t.Errorf("buổi đã hủy sang Chờ duyệt: %v, muốn 400", err)
	}
}

// Thiết bị mang theo: người của việc chọn được, người ngoài thì không; chọn lại đúng như cũ không ghi lịch sử.
func TestBuoiQuayChonThietBi(t *testing.T) {
	s, _ := staffSvc()
	head, hctx := as(uidHead, "head", "admin", "c1")
	if _, err := s.AddItem(hctx, head, newMic("2026-12")); err != nil {
		t.Fatal(err)
	}
	id := shootID(t, s)
	my, mctx := as(uidMy, "my", "staff", "c1")
	qs, qctx := as(uidQS, "qs", "staff", "c1")
	if _, err := s.SetShootEquipment(qctx, qs, id, omap.Of("equipment", []any{1.0})); status(err) != 403 {
		t.Errorf("người ngoài: %v, muốn 403", err)
	}
	if _, err := s.SetShootEquipment(mctx, my, id, omap.Of("equipment", []any{7.0})); status(err) != 400 {
		t.Errorf("thiết bị lạ: %v, muốn 400", err)
	}
	x, err := s.SetShootEquipment(mctx, my, id, omap.Of("equipment", []any{1.0}))
	if err != nil || !slices.Equal(jsval.AsArray(x.Val("shoot").(*omap.Map).Val("equipment")), []any{1.0}) {
		t.Fatalf("chọn thiết bị: %v %v", x, err)
	}
	n := len(x.Val("history").([]any))
	x, err = s.SetShootEquipment(mctx, my, id, omap.Of("equipment", []any{1.0}))
	if err != nil || len(x.Val("history").([]any)) != n {
		t.Errorf("chọn lại đúng như cũ không được ghi lịch sử: %v", err)
	}
}

// Đổi sang hoặc khỏi Buổi quay chỉ khi việc đang Cần làm / Đang làm.
func TestBuoiQuayDoiLoai(t *testing.T) {
	s, repo := staffSvc()
	head, hctx := as(uidHead, "head", "admin", "c1")
	x, err := s.CreateTask(hctx, head, body())
	if err != nil {
		t.Fatal(err)
	}
	edit := func(kv ...any) error {
		t.Helper()
		b := omap.Of("updatedAt", jsval.Str(repo.tasks[0].Val("cap_nhat")))
		for i := 0; i+1 < len(kv); i += 2 {
			b.Set(kv[i].(string), kv[i+1])
		}
		_, err := s.EditTask(hctx, head, jsval.Str(x.Val("id")), b)
		return err
	}
	repo.tasks[0].Set("trang_thai", "review")
	if err := edit("type", "quay"); status(err) != 400 {
		t.Errorf("đổi việc đang chờ duyệt sang buổi quay: %v, muốn 400", err)
	}
	repo.tasks[0].Set("trang_thai", "todo")
	if err := edit("type", "quay", "shootPlace", "Studio"); err != nil {
		t.Fatal(err)
	}
	if repo.tasks[0].Val("gio_quay") != "09:00" || repo.tasks[0].Val("dia_diem_quay") != "Studio" {
		t.Errorf("giờ, địa điểm sau khi đổi sang quay: %v %v", repo.tasks[0].Val("gio_quay"), repo.tasks[0].Val("dia_diem_quay"))
	}
	if err := edit("type", "post"); err != nil {
		t.Fatal(err)
	}
	if repo.tasks[0].Val("gio_quay") != "" || repo.tasks[0].Val("dia_diem_quay") != "" {
		t.Error("đổi về việc thường phải xoá giờ, địa điểm quay")
	}
}
