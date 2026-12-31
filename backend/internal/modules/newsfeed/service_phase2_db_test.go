package newsfeed

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/config"
	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type testUserReader map[string]*omap.Map

func (u testUserReader) GetByID(_ context.Context, id any) (*omap.Map, error) {
	return u[jsval.Str(id)], nil
}

func testPNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, c)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func fakeMP4() []byte {
	return append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}, bytes.Repeat([]byte{1}, 32)...)
}

func newPhase2Svc(t *testing.T, e *dbEnv) (*Service, *LocalMediaStore) {
	t.Helper()
	store := NewLocalMediaStore(t.TempDir())
	acc := fakeAccess{
		e.a1: {"view", "create", "edit", "delete"},
		e.a2: {"view", "create", "edit", "delete"},
		e.b1: {"view", "create", "edit", "delete"},
	}
	users := testUserReader{
		e.a1: omap.Of("id", e.a1, "username", e.tag+"-a1", "ho_ten", "ZZ A1", "role", "staff", "active", true, "cong_ty_id", e.coA),
		e.a2: omap.Of("id", e.a2, "username", e.tag+"-a2", "ho_ten", "ZZ A2", "role", "staff", "active", true, "cong_ty_id", e.coA),
		e.b1: omap.Of("id", e.b1, "username", e.tag+"-b1", "ho_ten", "ZZ B1", "role", "staff", "active", true, "cong_ty_id", e.coB),
	}
	svc := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA, e.coB},
		NewsfeedMediaMaxImageMB: 1, NewsfeedMediaMaxVideoMB: 1, NewsfeedMediaTokenMin: 10}, Access: acc, Users: users,
		Sessions: testMediaSessions{e.a1: testSidA1, e.a2: testSidA2, e.b1: testSidB1}, Media: store})
	return svc, store
}

func mustUpload(t *testing.T, svc *Service, ctx context.Context, a *actor.Actor, kind string, data []byte, name string) *omap.Map {
	t.Helper()
	res, err := svc.UploadMedia(ctx, a, kind, bytes.NewReader(data), name)
	if err != nil {
		t.Fatalf("upload %s: %v", name, err)
	}
	m, _ := res.Val("media").(*omap.Map)
	if m == nil || jsval.Str(m.Val("id")) == "" {
		t.Fatalf("upload thiếu media: %v", res)
	}
	return m
}

func TestPostsPhase2FieldsMediaGroupDraftFlagsSaveFollowSearchDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	img := testPNG(t, color.RGBA{R: 200, G: 30, B: 40, A: 255})
	media := mustUpload(t, svc, e.ctxA1, e.actA1, "image", img, "  ảnh đại diện.png  ")
	imgID := jsval.Str(media.Val("id"))
	if media.Val("mime") != "image/png" || media.Val("kind") != "image" || media.Val("width") != 2.0 || media.Val("height") != 2.0 ||
		media.Val("fileName") != "ảnh đại diện.png" {
		t.Fatalf("media DTO: %v", media)
	}
	// tệp chưa gắn: chỉ chủ xem được; công ty khác/người khác 404
	if _, err := svc.GetMedia(e.ctxA2, e.actA2, jsval.ToNumber(media.Val("id"))); statusOf(err) != 404 {
		t.Errorf("A2 xem media chưa gắn phải 404: %v", err)
	}
	if _, err := svc.GetMedia(e.ctxB1, e.actB1, jsval.ToNumber(media.Val("id"))); statusOf(err) != 404 {
		t.Errorf("B xem media chưa gắn phải 404: %v", err)
	}
	// video nhận diện theo nội dung; ảnh giả video -> 415
	vid := mustUpload(t, svc, e.ctxA1, e.actA1, "video", fakeMP4(), "clip.mp4")
	if vid.Val("kind") != "video" || vid.Val("mime") != "video/mp4" {
		t.Fatalf("video DTO: %v", vid)
	}
	if _, err := svc.UploadMedia(e.ctxA1, e.actA1, "video", bytes.NewReader(img), "fake.mp4"); statusOf(err) != 415 {
		t.Errorf("ảnh gửi kiểu video phải 415: %v", err)
	}
	// bài có nền + địa điểm + cảm xúc + unicode
	postText := omap.Of("kind", "post", "title", "Tiêu đề 😀", "body", "Nội dung tiếng Việt có dấu và emoji 🥰",
		"background", "sky", "location", "Quận 7", "feeling", "Vui vẻ", "audience", omap.Of("type", "company"),
		"clientRequestId", e.tag+"-bg")
	res, err := svc.CreatePost(e.ctxA1, e.actA1, postText)
	if err != nil {
		t.Fatal(err)
	}
	bgPost := postOf(t, res)
	if bgPost.Val("background") != "sky" || bgPost.Val("location") != "Quận 7" || bgPost.Val("feeling") != "Vui vẻ" ||
		bgPost.Val("title") != "Tiêu đề 😀" || !strings.Contains(bgPost.Val("body").(string), "🥰") {
		t.Fatalf("bài nền: %v", bgPost)
	}
	bgID := jsval.ToNumber(bgPost.Val("id"))
	// gắn ảnh vào bài
	withMedia := omap.Of("kind", "post", "body", "Bài có ảnh", "audience", omap.Of("type", "company"),
		"mediaIds", []any{imgID}, "clientRequestId", e.tag+"-img")
	res, err = svc.CreatePost(e.ctxA1, e.actA1, withMedia)
	if err != nil {
		t.Fatal(err)
	}
	imgPost := postOf(t, res)
	ms, _ := imgPost.Val("media").([]any)
	if len(ms) != 1 || jsval.Str(ms[0].(*omap.Map).Val("id")) != imgID || ms[0].(*omap.Map).Val("role") != "attachment" {
		t.Fatalf("media bài viết: %v", imgPost)
	}
	// A2 xem được ảnh đã gắn vào bài công ty; B không
	mID := jsval.ToNumber(media.Val("id"))
	if _, err := svc.GetMedia(e.ctxA2, e.actA2, mID); err != nil {
		t.Errorf("A2 xem media gắn bài công ty: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(e.ctxA2, e.actA2, mID, false); err != nil {
		t.Errorf("A2 mở media gắn bài công ty: %v", err)
	} else {
		f.Close()
	}
	if _, _, _, f2, err := svc.OpenMedia(e.ctxB1, e.actB1, mID, false); statusOf(err) != 404 {
		t.Errorf("B mở media công ty A phải 404: %v", err)
	} else if f2 != nil {
		f2.Close()
	}
	// sửa bài: bỏ media, đổi nội dung, tăng version; ảnh bị gỡ không còn cho A2 xem
	upd, err := svc.UpdatePost(e.ctxA1, e.actA1, jsval.ToNumber(imgPost.Val("id")),
		omap.Of("version", 1.0, "body", "Đã sửa nội dung", "mediaIds", []any{}))
	if err != nil {
		t.Fatal(err)
	}
	if upd.Val("post").(*omap.Map).Val("version") != 2.0 || len(upd.Val("post").(*omap.Map).Val("media").([]any)) != 0 {
		t.Errorf("sửa bỏ media: %v", upd)
	}
	if _, _, _, f3, err := svc.OpenMedia(e.ctxA2, e.actA2, mID, false); statusOf(err) != 404 {
		t.Errorf("media đã gỡ khỏi bài phải 404 với A2: %v", err)
	} else if f3 != nil {
		f3.Close()
	}
	if _, _, _, f4, err := svc.OpenMedia(e.ctxA1, e.actA1, mID, false); err != nil {
		t.Errorf("chủ vẫn mở được media chưa gắn: %v", err)
	} else if f4 != nil {
		f4.Close()
	}
	// ảnh trước-sau
	img2 := mustUpload(t, svc, e.ctxA1, e.actA1, "image", testPNG(t, color.RGBA{R: 10, G: 120, B: 200, A: 255}), "after.png")
	comp, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("kind", "comparison", "body", "Trước sau",
		"audience", omap.Of("type", "company"), "mediaIds", []any{imgID}, "afterMediaId", img2.Val("id"),
		"clientRequestId", e.tag+"-comp"))
	if err != nil {
		t.Fatal(err)
	}
	cms := comp.Val("post").(*omap.Map).Val("media").([]any)
	if len(cms) != 2 || cms[0].(*omap.Map).Val("role") != "before" || cms[1].(*omap.Map).Val("role") != "after" {
		t.Errorf("media trước-sau: %v", comp)
	}
	if _, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("kind", "comparison", "body", "Thiếu sau",
		"audience", omap.Of("type", "company"), "mediaIds", []any{imgID}, "clientRequestId", e.tag+"-comp-bad")); statusOf(err) != 400 {
		t.Errorf("comparison thiếu ảnh sau phải 400: %v", err)
	}
	// nháp cá nhân -> đăng
	draft, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("status", "draft", "body", "nháp riêng",
		"audience", omap.Of("type", "company"),
		"clientRequestId", e.tag+"-draft"))
	if err != nil {
		t.Fatal(err)
	}
	dID := jsval.ToNumber(draft.Val("post").(*omap.Map).Val("id"))
	if _, err := svc.GetPost(e.ctxA2, e.actA2, dID); statusOf(err) != 404 {
		t.Errorf("người khác không thấy nháp: %v", err)
	}
	dl, err := svc.ListPostsQuery(e.ctxA1, e.actA1, FeedQuery{Scope: "drafts"})
	if err != nil || len(dl.Val("posts").([]any)) != 1 {
		t.Errorf("danh sách nháp A1: %v %v", dl, err)
	}
	pub, err := svc.UpdatePost(e.ctxA1, e.actA1, dID, omap.Of("version", 1.0, "status", "published",
		"audience", omap.Of("type", "company"), "body", "đã đăng"))
	if err != nil {
		t.Fatal(err)
	}
	if pub.Val("post").(*omap.Map).Val("status") != "published" || pub.Val("post").(*omap.Map).Val("version") != 2.0 {
		t.Errorf("đăng nháp: %v", pub)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, dID); err != nil {
		t.Errorf("bài đã đăng A2 phải xem được: %v", err)
	}
	// tìm kiếm
	sr, err := svc.SearchPosts(e.ctxA2, e.actA2, "Tiêu đề 😀", "", "")
	if err != nil || len(sr.Val("posts").([]any)) != 1 {
		t.Errorf("tìm kiếm A2: %v %v", sr, err)
	}
	srB, err := svc.SearchPosts(e.ctxB1, e.actB1, "Tiêu đề", "", "")
	if err != nil || len(srB.Val("posts").([]any)) != 0 {
		t.Errorf("tìm kiếm B phải rỗng: %v %v", srB, err)
	}
	// nhóm: A1 owner active; A2 chưa là thành viên
	bg := context.Background()
	var groupID int64
	if err := e.pool.QueryRow(bg, `insert into social_groups(company_id, name, join_policy) values ($1::uuid, 'ZZ nhóm A', 'open') returning id`, e.coA).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(bg, `insert into social_group_members(group_id, user_id, role, status) values ($1, $2::uuid, 'owner', 'active')`, groupID, e.a1); err != nil {
		t.Fatal(err)
	}
	imgGroup := mustUpload(t, svc, e.ctxA1, e.actA1, "image", testPNG(t, color.RGBA{R: 90, G: 20, B: 200, A: 255}), "group.png")
	gMediaID := jsval.Str(imgGroup.Val("id"))
	gpostRes, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("body", "Bài trong nhóm bí mật",
		"audience", omap.Of("type", "group", "id", jsval.Str(float64(groupID))), "mediaIds", []any{gMediaID},
		"clientRequestId", e.tag+"-group"))
	if err != nil {
		t.Fatal(err)
	}
	gpost := postOf(t, gpostRes)
	gpID := jsval.ToNumber(gpost.Val("id"))
	if gpost.Val("audience").(*omap.Map).Val("type") != "group" {
		t.Errorf("audience nhóm: %v", gpost)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, gpID); statusOf(err) != 404 {
		t.Errorf("A2 ngoài nhóm xem bài nhóm phải 404: %v", err)
	}
	// D7: super trong công ty nhưng không phải thành viên vẫn không xem được nội dung nhóm
	superA := &actor.Actor{UID: e.a2, U: "root", R: "super", CT: e.coA}
	if _, err := svc.GetPost(e.ctxA2, superA, gpID); statusOf(err) != 404 {
		t.Errorf("super ngoài nhóm xem bài nhóm phải 404: %v", err)
	}
	if _, err := svc.CreatePost(e.ctxA2, e.actA2, omap.Of("body", "A2 đăng vào nhóm chưa tham gia",
		"audience", omap.Of("type", "group", "id", jsval.Str(float64(groupID))), "clientRequestId", e.tag+"-g-forbidden")); statusOf(err) != 404 {
		t.Errorf("người ngoài nhóm đăng bài nhóm phải 404: %v", err)
	}
	if _, err := svc.ListPostsQuery(e.ctxA2, e.actA2, FeedQuery{Scope: "group", GroupID: jsval.Str(float64(groupID))}); statusOf(err) != 404 {
		t.Errorf("A2 list nhóm chưa tham gia phải 404: %v", err)
	}
	if _, err := svc.SearchPosts(e.ctxA2, e.actA2, "nhóm bí mật", "", ""); err != nil {
		t.Fatalf("search A2: %v", err)
	} else if len(sr.Val("posts").([]any)) == 0 {
		// kết quả phải không chứa bài nhóm; kiểm tra riêng bên dưới
	}
	if sr2, err := svc.SearchPosts(e.ctxA2, e.actA2, "nhóm bí mật", "", ""); err != nil || len(sr2.Val("posts").([]any)) != 0 {
		t.Errorf("A2 ngoài nhóm không được thấy bài nhóm qua search: %v %v", sr2, err)
	}
	gmID := jsval.ToNumber(imgGroup.Val("id"))
	if _, _, _, f5, err := svc.OpenMedia(e.ctxA2, e.actA2, gmID, false); statusOf(err) != 404 {
		t.Errorf("A2 ngoài nhóm mở media bài nhóm phải 404: %v", err)
	} else if f5 != nil {
		f5.Close()
	}
	// thêm A2 active -> thấy bài + media; rời nhóm -> mất quyền, token cũ bị kiểm lại 404
	if _, err := e.pool.Exec(bg, `insert into social_group_members(group_id, user_id, role, status) values ($1, $2::uuid, 'member', 'active')`, groupID, e.a2); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, gpID); err != nil {
		t.Errorf("A2 thành viên xem bài nhóm: %v", err)
	}
	access, err := svc.IssueMediaAccess(e.ctxA2, e.actA2, gmID)
	if err != nil {
		t.Fatalf("cấp token media: %v", err)
	}
	mt := strings.SplitN(jsval.Str(access.Val("url")), "mt=", 2)
	if len(mt) != 2 {
		t.Fatalf("url media: %v", access)
	}
	tok, _ := url.QueryUnescape(mt[1])
	if _, err := e.pool.Exec(bg, `update social_group_members set status='left', left_at=now() where group_id=$1 and user_id=$2::uuid`, groupID, e.a2); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPost(e.ctxA2, e.actA2, gpID); statusOf(err) != 404 {
		t.Errorf("A2 đã rời nhóm phải 404: %v", err)
	}
	tokActor, tokCtx, err := svc.ActorFromMediaToken(bg, tok, gmID)
	if err != nil {
		t.Fatalf("token media còn hiệu lực phải giải mã được: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(tokCtx, tokActor, gmID, false); statusOf(err) != 404 {
		t.Errorf("token media sau khi rời nhóm phải bị từ chối 404: %v", err)
	} else if f != nil {
		f.Close()
	}
	// ghim / tiêu điểm
	if _, err := svc.SetPostFlag(e.ctxA2, e.actA2, bgID, "ghim", true); statusOf(err) != 403 {
		t.Errorf("A2 ghim bài A1 phải 403: %v", err)
	}
	if _, err := svc.SetPostFlag(e.ctxA1, e.actA1, bgID, "ghim", true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetPostFlag(e.ctxA1, e.actA1, bgID, "tieu_diem", true); err != nil {
		t.Fatal(err)
	}
	hl, err := svc.Highlights(e.ctxA2, e.actA2)
	if err != nil || len(hl.Val("posts").([]any)) != 1 || hl.Val("posts").([]any)[0].(*omap.Map).Val("pinned") != true {
		t.Errorf("highlights A2: %v %v", hl, err)
	}
	hlB, err := svc.Highlights(e.ctxB1, e.actB1)
	if err != nil || len(hlB.Val("posts").([]any)) != 0 {
		t.Errorf("highlights B phải rỗng: %v %v", hlB, err)
	}
	// lưu bài / theo dõi
	if _, err := svc.SetPostSave(e.ctxA2, e.actA2, bgID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetPostSave(e.ctxA2, e.actA2, bgID, true); err != nil {
		t.Errorf("lưu lặp phải idempotent: %v", err)
	}
	saved, err := svc.ListPostsQuery(e.ctxA2, e.actA2, FeedQuery{Scope: "saved"})
	if err != nil || len(saved.Val("posts").([]any)) != 1 {
		t.Errorf("danh sách đã lưu: %v %v", saved, err)
	}
	if _, err := svc.SetFollow(e.ctxA2, e.actA2, e.a2, true); statusOf(err) != 400 {
		t.Errorf("tự theo dõi phải 400: %v", err)
	}
	if _, err := svc.SetFollow(e.ctxA2, e.actA2, e.b1, true); statusOf(err) != 404 {
		t.Errorf("theo dõi tài khoản công ty khác phải 404: %v", err)
	}
	if _, err := svc.SetFollow(e.ctxA2, e.actA2, e.a1, true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetFollow(e.ctxA2, e.actA2, e.a1, true); err != nil {
		t.Errorf("theo dõi lặp phải idempotent: %v", err)
	}
	fol, err := svc.ListPostsQuery(e.ctxA2, e.actA2, FeedQuery{Scope: "following"})
	if err != nil || len(fol.Val("posts").([]any)) == 0 {
		t.Errorf("bảng tin theo dõi: %v %v", fol, err)
	}
	ids, err := svc.Following(e.ctxA2, e.actA2)
	if err != nil || len(ids.Val("userIds").([]any)) != 1 || ids.Val("userIds").([]any)[0] != e.a1 {
		t.Errorf("following: %v %v", ids, err)
	}
	if _, err := svc.SetPostSave(e.ctxA2, e.actA2, bgID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetFollow(e.ctxA2, e.actA2, e.a1, false); err != nil {
		t.Fatal(err)
	}
}

func TestMediaHTTPGatewayRangeHeadTokenDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	img := testPNG(t, color.RGBA{R: 20, G: 200, B: 90, A: 255})
	media := mustUpload(t, svc, e.ctxA1, e.actA1, "image", img, "gateway.png")
	mid := jsval.ToNumber(media.Val("id"))
	// gắn vào bài công ty để A2 xem được
	_, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("body", "Bài ảnh gateway", "audience", omap.Of("type", "company"),
		"mediaIds", []any{jsval.Str(mid)}, "clientRequestId", e.tag+"-gw"))
	if err != nil {
		t.Fatal(err)
	}
	access, err := svc.IssueMediaAccess(e.ctxA2, e.actA2, mid)
	if err != nil {
		t.Fatal(err)
	}
	contentPath := jsval.Str(access.Val("url"))
	if !strings.HasPrefix(contentPath, "/api/v1/newsfeed/media/") {
		t.Fatalf("url gateway: %s", contentPath)
	}
	thumbPath := jsval.Str(access.Val("thumbnailUrl"))

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.JSONBody(1 << 20))
	sessions := testSessions{"a1": e.actA1, "a2": e.actA2, "b1": e.actB1}
	v1 := r.Group("/api/v1", middleware.Auth(sessions), middleware.Tenant())
	svc.RegisterRoutes(v1)
	// server thật chuyển HEAD -> GET ở noRoute; test đăng ký thêm HEAD cùng handler để kiểm byte/header.
	r.HEAD("/api/v1/newsfeed/media/:id/content", svc.mediaGateway(false))
	do := func(method, path, tok string, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	w := do("GET", contentPath, "", nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), img) || w.Header().Get("Content-Type") != "image/png" ||
		w.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("GET token: %d %q cc=%q len=%d", w.Code, w.Header().Get("Content-Type"), w.Header().Get("Cache-Control"), w.Body.Len())
	}
	w = do("GET", contentPath, "", map[string]string{"Range": "bytes=0-3"})
	if w.Code != 206 || w.Body.Len() != 4 || !bytes.Equal(w.Body.Bytes(), img[:4]) || w.Header().Get("Content-Range") == "" {
		t.Errorf("Range: %d len=%d cr=%q", w.Code, w.Body.Len(), w.Header().Get("Content-Range"))
	}
	w = do("HEAD", contentPath, "", map[string]string{"Range": "bytes=0-3"})
	if w.Code != 206 || w.Body.Len() != 0 || w.Header().Get("Content-Length") != "4" {
		t.Errorf("HEAD range: %d len=%d cl=%q", w.Code, w.Body.Len(), w.Header().Get("Content-Length"))
	}
	w = do("GET", thumbPath, "", nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), img) {
		t.Errorf("thumbnail: %d len=%d", w.Code, w.Body.Len())
	}
	w = do("GET", contentPath, "", nil)
	if w.Code != 200 {
		t.Fatalf("content lần 2: %d", w.Code)
	}
	if w = do("GET", "/api/v1/newsfeed/media/"+jsval.Str(mid)+"/content", "", nil); w.Code != 401 || !strings.Contains(w.Body.String(), CodeNoAuth) {
		t.Errorf("thiếu token: %d %s", w.Code, w.Body.String())
	}
	if w = do("GET", contentPath+"x", "", nil); w.Code != 401 {
		t.Errorf("token hỏng: %d", w.Code)
	}
	// Bearer hợp lệ vẫn xem được (fetch có auth)
	if w = do("GET", "/api/v1/newsfeed/media/"+jsval.Str(mid)+"/content", "a2", nil); w.Code != 200 {
		t.Errorf("Bearer content: %d %s", w.Code, w.Body.String())
	}
	// công ty khác với Bearer -> 404
	if w = do("GET", "/api/v1/newsfeed/media/"+jsval.Str(mid)+"/content", "b1", nil); w.Code != 404 {
		t.Errorf("B xem media A qua gateway phải 404: %d %s", w.Code, w.Body.String())
	}
	// token công ty khác (B) -> 404
	// upload multipart qua HTTP
	var mb bytes.Buffer
	mw := multipart.NewWriter(&mb)
	fw, _ := mw.CreateFormFile("file", "http.png")
	_, _ = fw.Write(img)
	_ = mw.WriteField("kind", "image")
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/v1/newsfeed/media/uploads", &mb)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer a1")
	wr := httptest.NewRecorder()
	r.ServeHTTP(wr, req)
	if wr.Code != 200 {
		t.Fatalf("upload HTTP: %d %s", wr.Code, wr.Body.String())
	}
	var env struct {
		OK     bool `json:"ok"`
		Result struct {
			Media struct {
				ID   string `json:"id"`
				Mime string `json:"mime"`
			} `json:"media"`
		} `json:"result"`
	}
	if err := json.Unmarshal(wr.Body.Bytes(), &env); err != nil || !env.OK || env.Result.Media.ID == "" || env.Result.Media.Mime != "image/png" {
		t.Fatalf("upload HTTP body: %s", wr.Body.String())
	}
}
