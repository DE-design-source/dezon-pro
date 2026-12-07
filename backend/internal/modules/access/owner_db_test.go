package access

import (
	"context"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
)

// Trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0078): lưu / đọc / thay luật theo người tạo, jsonb đọc ra đúng dạng,
// ràng buộc người xem khác chủ, OwnerRules qua Postgres (username chủ, bộ đệm request); dữ liệu của công ty khác không bị đụng.
func TestOwnerRepo_DB(t *testing.T) {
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
	us, err := db.Select(bg, "users", database.SelectOpt{Select: "id,username,role,cong_ty_id", Filter: "cong_ty_id=not.is.null&role=neq.super",
		Order: "cong_ty_id.asc,id.asc", NoScope: true})
	if err != nil {
		t.Fatal(err)
	}
	var viewer, owner *omap.Map
	for i := 1; i < len(us) && viewer == nil; i++ {
		if jsval.Str(us[i].Val("cong_ty_id")) == jsval.Str(us[i-1].Val("cong_ty_id")) {
			viewer, owner = us[i-1], us[i]
		}
	}
	if viewer == nil {
		t.Fatal("database thử cần 2 tài khoản cùng công ty")
	}
	ct, vid, oid := jsval.Str(viewer.Val("cong_ty_id")), jsval.Str(viewer.Val("id")), jsval.Str(owner.Val("id"))
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	clean := func() { _, _ = pool.Exec(bg, `delete from access_owner_grants where company_id = $1`, ct) }
	clean()
	t.Cleanup(clean)

	r := NewRepository(db).(*pgRepo)
	if rows, err := r.OwnerGrants(bg, ct, vid); err != nil || len(rows) != 0 {
		t.Fatalf("chưa có dòng: %v %v", rows, err)
	}
	if rows, err := r.OwnerGrants(bg, ct, "khong-phai-uuid"); err != nil || len(rows) != 0 {
		t.Errorf("id sai dạng = không có: %v %v", rows, err)
	}
	den := omap.Of("qs", omap.Of("sanpham", omap.Of("gia_ban_le", []any{"view"})))
	for i := 0; i < 2; i++ { // lưu 2 lần: thay, không nhân dòng
		if err := r.ReplaceOwnerGrants(bg, ct, vid, []*omap.Map{omap.Of("chu_id", oid, "muc_bo", den)}, "zz_test", jsval.NowISO()); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := r.OwnerGrants(bg, ct, vid)
	if err != nil || len(rows) != 1 || jsval.Str(rows[0].Val("chu_id")) != oid {
		t.Fatalf("dòng: %v %v", rows, err)
	}
	if got, _ := omap.MarshalString(rows[0].Val("muc_bo")); got != `{"qs":{"sanpham":{"gia_ban_le":["view"]}}}` {
		t.Errorf("muc_bo = %s", got)
	}
	if u, err := r.UsersByIDs(bg, []string{oid, ""}); err != nil || len(u) != 1 || u[0].Val("username") != owner.Val("username") {
		t.Errorf("UsersByIDs: %v %v", u, err)
	}
	// người xem = chủ: ràng buộc CHECK chặn
	if _, err := pool.Exec(bg, `insert into access_owner_grants (company_id, viewer_user_id, owner_user_id) values ($1, $2, $2)`, ct, vid); err == nil {
		t.Error("người xem = chủ phải bị chặn")
	}

	// OwnerRules qua Postgres: chủ theo username, nhóm giá suy ra; chiều ngược lại không có luật
	s := New(Deps{DB: db})
	ctx := reqcache.With(bg)
	a := &actor.Actor{UID: vid, U: jsval.Str(viewer.Val("username")), R: "staff", CT: ct}
	ru, err := s.OwnerRules(ctx, a, "qs")
	if err != nil || ru == nil {
		t.Fatalf("OwnerRules: %v %v", ru, err)
	}
	on := jsval.Str(owner.Val("username"))
	if !ru.Denied("sanpham", on, "gia_ban_le", "view") || !ru.Denied("sanpham", on, "giaDaiLy", "view") || ru.Denied("sanpham", on, "dvt", "view") {
		t.Error("Denied sai")
	}
	// chiều ngược lại không có luật theo người tạo (ru có thể khác nil vì giới hạn giá theo nhà cung cấp N47 mặc định đóng)
	b := &actor.Actor{UID: oid, U: on, R: "staff", CT: ct}
	if ru, err := s.OwnerRules(ctx, b, "qs"); err != nil || (ru != nil && ru.Has(jsval.Str(viewer.Val("username")))) {
		t.Errorf("chiều ngược lại: %v %v", ru, err)
	}
	// OwnerRuleCount qua Postgres (chặn xoá tài khoản chủ): chủ có 1 người xem, người xem không là chủ của ai, id sai dạng = 0
	for id, want := range map[string]int{oid: 1, vid: 0, "khong-phai-uuid": 0} {
		if n, err := s.OwnerRuleCount(bg, id); err != nil || n != want {
			t.Errorf("OwnerRuleCount(%s) = %d %v, muốn %d", id, n, err, want)
		}
	}

	if err := r.ReplaceOwnerGrants(bg, ct, vid, nil, "zz_test", jsval.NowISO()); err != nil {
		t.Fatal(err)
	}
	if rows, _ := r.OwnerGrants(bg, ct, vid); len(rows) != 0 {
		t.Error("rules rỗng = xoá hết")
	}
}
