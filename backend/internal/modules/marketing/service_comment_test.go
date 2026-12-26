package marketing

import (
	"context"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Ai được gọi, đoạn nào tô đậm: tên đăng nhập, họ tên, tên gọi; tên dài nhất trước; email, tên trùng cùng loại thì không gọi.
func TestTimNguoiDuocGoi(t *testing.T) {
	mk := func(id, username, name string) *omap.Map {
		return omap.Of("id", id, "username", username, "ho_ten", name)
	}
	called := []*omap.Map{mk("1", "my.tran", "Trần My"), mk("2", "linh", "Lê  Hà Linh"), mk("3", "linh2", "Phạm Linh"), mk("4", "vu", "Trần My Vũ"),
		mk("5", "an1", "Đỗ An"), mk("6", "an2", "Đỗ An"), mk("7", "kho", ""), mk("8", "hoa", "Bùi Hoa"), mk("9", "h9", "Hoa"), mk("10", "bao", "Vũ Bảo")}
	// cùng công ty nhưng không gọi được (đã khoá, không xem được tab)
	all := append([]*omap.Map{mk("20", "bao.nguyen", "Nguyễn Khoá"), mk("21", "k21", "Trần My Hoàng"), mk("22", "bảo", "Lý Ngoài")}, called...)
	for _, c := range []struct{ msg, ids, labels, missed string }{
		{"@My xem lại logo", "1", "@My", ""},
		{"nhờ @trần my, @LINH2 và @vu.", "1,3,4", "@trần my|@LINH2|@vu", ""},
		{"@Trần My Vũ xem", "4", "@Trần My Vũ", ""},
		{"@Lê Hà Linh @Phạm Linh", "2,3", "@Lê Hà Linh|@Phạm Linh", ""},
		{"@Lê  Hà\u00a0Linh ơi", "2", "@Lê  Hà\u00a0Linh", ""},
		{"@linh xem", "2", "@linh", ""}, // tên đăng nhập của 2 đứng trước tên gọi của 3
		{"@hoa xem", "8", "@hoa", ""},
		{"@Đỗ An, @An xem", "", "", "@Đỗ An|@An"},
		{"@an1 xem", "5", "@an1", ""},
		{"mail my@my.tran và a@My", "", "", ""},
		{"@Myx @Mỹ @ My @", "", "", ""},
		{"(@My) @My\n@my.tran", "1", "@My|@my.tran", ""},
		{"@My@Vũ", "1", "@My", ""},
		{"@kho", "7", "@kho", ""},
		{"@bao.nguyen xem", "", "", "@bao.nguyen"},       // người đã khoá: không rút xuống "bao"
		{"@Trần My Hoàng xem", "", "", "@Trần My Hoàng"}, // như trên với họ tên
		{"@bao. Nhờ xem", "10", "@bao", ""},
		{"@bảo xem", "10", "@bảo", ""}, // tên đăng nhập của người không gọi được không chặn tên gọi của người gọi được
		{"@bao-le @bao.x", "", "", ""},
		{"không gọi ai", "", "", ""},
	} {
		ids, labels, missed := mentions(c.msg, all, called)
		join := func(list []any) string {
			v := make([]string, len(list))
			for i, l := range list {
				v[i] = jsval.Str(l)
			}
			return strings.Join(v, "|")
		}
		if strings.Join(ids, ",") != c.ids || join(labels) != c.labels || join(missed) != c.missed {
			t.Errorf("%q: %v %v %v, muốn %s, %s, %s", c.msg, ids, labels, missed, c.ids, c.labels, c.missed)
		}
	}
}

func say(v any) *omap.Map { return omap.Of("text", v) }

// Người ngoài việc gửi được ở mọi trạng thái; chỉ người được gọi nhận thông báo; updatedAt không đổi nên người đang sửa việc không bị báo cũ.
func TestTraoDoi(t *testing.T) {
	s, repo, _ := workSvc(t)
	s.access = fakeAccess{uidHead: {"view", "create"}, uidMy: {"view"}, uidVu: {"view"}, uidQS: {"view"}}
	n := noted(s)
	qs, ctx := as(uidQS, "qs", "staff", "c1")
	head, ctxL := as(uidHead, "head", "staff", "c1")
	repo.tasks[0].Set("trang_thai", "posted")
	seen := repo.tasks[0].Val("cap_nhat")
	r, err := s.CommentTask(ctx, qs, "1", say(" @my xem\nlại logo <b>x</b> "))
	if err != nil {
		t.Fatal(err)
	}
	if got := str(t, r.Val("comments")); !strings.Contains(got, `"text":"@my xem\nlại logo <b>x</b>","mentions":["@my"]`) &&
		!strings.Contains(got, `"text":"@my xem\nlại logo \u003cb\u003ex\u003c/b\u003e","mentions":["@my"]`) {
		t.Errorf("trao đổi: %s", got)
	}
	if r.Val("updatedAt") != seen || r.Val("status") != "posted" {
		t.Errorf("việc bị đổi: %s", str(t, r))
	}
	sent := n.got()
	if len(sent) != 1 || !strings.HasPrefix(sent[0], uidMy+"|mk_mention|") || !strings.HasSuffix(sent[0], ` nhắc bạn ở "Bài Tết": @my xem lại logo <b>x</b>|1`) {
		t.Errorf("thông báo: %v", sent)
	}
	if _, err := s.CommentTask(ctxL, head, "1", say("xong rồi nhé, @Head")); err != nil {
		t.Fatal(err)
	}
	sameNotes(t, "không gọi ai, tự gọi mình", n.got(), nil)
	if _, err := s.EditTask(ctxL, head, "1", omap.Of("updatedAt", seen, "title", "Tên mới")); err != nil {
		t.Errorf("sửa việc sau khi có trao đổi: %v", err)
	}
	// người không xem được tab thì gọi không trúng
	s.access = fakeAccess{uidHead: {"view", "create"}}
	if r, err = s.CommentTask(ctxL, head, "1", say("@my ơi")); err != nil || !strings.Contains(str(t, r.Val("comments")), `"text":"@my ơi","mentions":[]`) {
		t.Errorf("gọi người không xem được tab: %v %s", err, str(t, r))
	}
	sameNotes(t, "không xem được tab", n.got(), nil)
	// tài khoản đã xoá: giữ tên lúc gửi
	repo.comments[0].Set("nguoi_gui", nil)
	if r, _ = s.GetTask(ctxL, head, "1"); !strings.Contains(str(t, r.Val("comments")), `[{"id":1,"by":{"id":null,"username":"","name":"`+jsval.Str(repo.comments[0].Val("ten_nguoi_gui"))+`"}`) {
		t.Errorf("tài khoản đã xoá: %s", str(t, r.Val("comments")))
	}
}

func TestTraoDoiBiTuChoi(t *testing.T) {
	s, repo, _ := workSvc(t)
	n := noted(s)
	my, ctx := as(uidMy, "my", "staff", "c1")
	for name, b := range map[string]*omap.Map{"rỗng": nil, "trống": say(" \n "), "không phải chữ": say(5.0), "quá dài": say(strings.Repeat("ố", 2001))} {
		if _, err := s.CommentTask(ctx, my, "1", b); status(err) != 400 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := s.CommentTask(ctx, my, "99", say("x")); status(err) != 404 {
		t.Errorf("việc không có: %v", err)
	}
	if _, err := s.CommentTask(context.Background(), nil, "1", say("x")); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	s.access = fakeAccess{}
	if _, err := s.CommentTask(ctx, my, "1", say("@Head x")); status(err) != 403 {
		t.Errorf("không xem được tab: %v", err)
	}
	if len(repo.comments) != 0 || len(n.sent) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v %v", repo.comments, n.sent)
	}
	s.access = fakeAccess{uidMy: {"view"}}
	if _, err := s.CommentTask(ctx, my, "1", say(strings.Repeat("ố", 2000))); err != nil {
		t.Errorf("đúng 2000 ký tự: %v", err)
	}
	r, err := s.CommentTask(ctx, my, "1", say(norm.NFD.String(strings.Repeat("ố", 2000)))) // dấu tách rời: đếm sau khi gộp
	if err != nil || jsval.AsMap(r.Val("comments").([]any)[1]).Val("text") != strings.Repeat("ố", 2000) {
		t.Errorf("chữ tách dấu: %v", err)
	}
}

// Trả lại: lý do ở cả bản nộp và khung trao đổi; người của việc chỉ nhận thông báo trả lại, người ngoài việc được gọi thì nhận nhắc tên.
func TestTraLaiGhiTraoDoi(t *testing.T) {
	s, repo, _ := workSvc(t)
	repo.users = append(repo.users, omap.Of("id", "u-ngoai", "username", "ngoai", "ho_ten", "Hồ Ngoài", "phong_ban", "Marketing", "role", "staff", "active", true))
	acc := s.access.(fakeAccess)
	acc["u-ngoai"] = []string{"view"}
	my, ctxM := as(uidMy, "my", "staff", "c1")
	head, ctxL := as(uidHead, "head", "staff", "c1")
	if _, err := s.SubmitTask(ctxM, my, "1", sub(0)); err != nil {
		t.Fatal(err)
	}
	n := noted(s)
	r, err := s.ReturnTask(ctxL, head, "1", giveBack(1.0, "@my sửa logo, hỏi @ngoai"))
	if err != nil {
		t.Fatal(err)
	}
	if got := str(t, r); !strings.Contains(got, `"reason":"@my sửa logo, hỏi @ngoai"`) || !strings.Contains(got, `"text":"@my sửa logo, hỏi @ngoai","mentions":["@my","@ngoai"]`) {
		t.Errorf("trả lại: %s", got)
	}
	got := n.got()
	kinds := []string{}
	for _, x := range got {
		p := strings.Split(x, "|")
		kinds = append(kinds, p[0]+"|"+p[1])
	}
	want := []string{uidMy + "|mk_return", uidVu + "|mk_return", "u-ngoai|mk_mention"}
	slices.Sort(want)
	if !slices.Equal(kinds, want) {
		t.Errorf("người nhận: %v, muốn %v", kinds, want)
	}
}

// Chi tiết việc chỉ kèm 500 trao đổi mới nhất, cũ trước.
func TestTraoDoiMoiNhat(t *testing.T) {
	s, repo, _ := workSvc(t)
	for i := 1; i <= 502; i++ {
		repo.comments = append(repo.comments, omap.Of("id", float64(i), "cong_viec_id", 1.0, "ten_nguoi_gui", "A", "noi_dung", "x", "goi_ten", []any{}, "ngay_gui", "2026-12-25"))
	}
	my, ctx := as(uidMy, "my", "staff", "c1")
	r, err := s.GetTask(ctx, my, "1")
	if err != nil {
		t.Fatal(err)
	}
	c := r.Val("comments").([]any)
	if len(c) != 500 || jsval.AsMap(c[0]).Val("id") != 3.0 || jsval.AsMap(c[499]).Val("id") != 502.0 {
		t.Errorf("%d dòng, đầu %v, cuối %v", len(c), jsval.AsMap(c[0]).Val("id"), jsval.AsMap(c[len(c)-1]).Val("id"))
	}
}
