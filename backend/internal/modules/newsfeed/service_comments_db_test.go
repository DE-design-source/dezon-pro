package newsfeed

import (
	"context"
	"fmt"
	"image/color"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func commentCreateBody(marker string, parentID any, extra ...any) *omap.Map {
	b := omap.Of("body", marker, "mediaIds", []any{}, "clientRequestId", marker+"-req")
	if parentID != nil {
		b.Set("parentId", parentID)
	}
	for i := 0; i+1 < len(extra); i += 2 {
		b.Set(extra[i].(string), extra[i+1])
	}
	return b
}

func TestCommentsTreeTombstonePostDeleteAndACLDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	postRes, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" post comments"))
	if err != nil {
		t.Fatal(err)
	}
	postID := jsval.ToNumber(postOf(t, postRes).Val("id"))
	// hai bình luận gốc + reply 2 cấp
	root1, err := svc.CreateComment(e.ctxA1, e.actA1, postID, commentCreateBody(e.tag+" root1", nil))
	if err != nil {
		t.Fatal(err)
	}
	root1ID := jsval.ToNumber(root1.Val("comment").(*omap.Map).Val("id"))
	root2, err := svc.CreateComment(e.ctxA2, e.actA2, postID, commentCreateBody(e.tag+" root2", nil))
	if err != nil {
		t.Fatal(err)
	}
	root2ID := jsval.ToNumber(root2.Val("comment").(*omap.Map).Val("id"))
	reply1, err := svc.CreateComment(e.ctxA2, e.actA2, postID, commentCreateBody(e.tag+" reply1", jsval.Str(root1ID)))
	if err != nil {
		t.Fatal(err)
	}
	reply1ID := jsval.ToNumber(reply1.Val("comment").(*omap.Map).Val("id"))
	reply2, err := svc.CreateComment(e.ctxA1, e.actA1, postID, commentCreateBody(e.tag+" reply2", jsval.Str(reply1ID)))
	if err != nil {
		t.Fatal(err)
	}
	reply2ID := jsval.ToNumber(reply2.Val("comment").(*omap.Map).Val("id"))
	if reply1.Val("comment").(*omap.Map).Val("parentId") != jsval.Str(root1ID) ||
		reply2.Val("comment").(*omap.Map).Val("parentId") != jsval.Str(reply1ID) {
		t.Errorf("parentId reply: %v / %v", reply1, reply2)
	}
	// người khác sửa/xoá bình luận -> 403; người khác công ty -> 404
	if _, err := svc.UpdateComment(e.ctxA2, e.actA2, root1ID, omap.Of("version", 1.0, "body", "hack")); statusOf(err) != 403 {
		t.Errorf("A2 sửa bình luận A1 phải 403: %v", err)
	}
	if _, err := svc.DeleteComment(e.ctxA2, e.actA2, root1ID); statusOf(err) != 403 {
		t.Errorf("A2 xoá bình luận A1 phải 403: %v", err)
	}
	if _, err := svc.ListComments(e.ctxB1, e.actB1, postID, "", ""); statusOf(err) != 404 {
		t.Errorf("B xem bình luận bài A phải 404: %v", err)
	}
	if _, err := svc.CreateComment(e.ctxB1, e.actB1, postID, commentCreateBody(e.tag+" cross", nil)); statusOf(err) != 404 {
		t.Errorf("B bình luận bài A phải 404: %v", err)
	}
	// thiếu quyền module -> 403
	noPerm := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "x", NewsfeedTenants: []string{e.coA}}, Access: fakeAccess{e.a2: {}}})
	if _, err := noPerm.ListComments(e.ctxA2, e.actA2, postID, "", ""); statusOf(err) != 403 {
		t.Errorf("thiếu quyền xem phải 403: %v", err)
	}
	// parent sai bài -> 400
	post2Res, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" post2"))
	if err != nil {
		t.Fatal(err)
	}
	post2ID := jsval.ToNumber(postOf(t, post2Res).Val("id"))
	if _, err := svc.CreateComment(e.ctxA1, e.actA1, post2ID, commentCreateBody(e.tag+" bad parent", jsval.Str(root1ID))); statusOf(err) != 400 {
		t.Errorf("parent khác bài phải 400: %v", err)
	}
	// xoá cha giữ cây + tombstone, không lộ body cũ; trả lời cha đã xoá bị từ chối
	if _, err := svc.DeleteComment(e.ctxA1, e.actA1, root1ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteComment(e.ctxA1, e.actA1, root1ID); err != nil {
		t.Errorf("xoá lặp idempotent: %v", err)
	}
	if _, err := svc.CreateComment(e.ctxA1, e.actA1, postID, commentCreateBody(e.tag+" reply tombstone", jsval.Str(root1ID))); statusOf(err) != 400 {
		t.Errorf("trả lời bình luận đã xoá phải 400: %v", err)
	}
	lc, err := svc.ListComments(e.ctxA2, e.actA2, postID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(lc.Val("comments").([]any)) != 4 || lc.Val("total") != 3.0 {
		t.Errorf("cây bình luận phải còn 4 node (1 tombstone), total active 3: %v", lc)
	}
	var tomb, child1, child2 *omap.Map
	for _, x := range lc.Val("comments").([]any) {
		c := x.(*omap.Map)
		id := jsval.ToNumber(c.Val("id"))
		switch id {
		case root1ID:
			tomb = c
		case reply1ID:
			child1 = c
		case reply2ID:
			child2 = c
		}
	}
	if tomb == nil || tomb.Val("deleted") != true || tomb.Val("body") != "" || len(tomb.Val("media").([]any)) != 0 || tomb.Val("canEdit") != false {
		t.Errorf("tombstone sai: %v", tomb)
	}
	if child1 == nil || child1.Val("body") != e.tag+" reply1" || child1.Val("parentId") != jsval.Str(root1ID) ||
		child2 == nil || child2.Val("parentId") != jsval.Str(reply1ID) {
		t.Errorf("con của tombstone bị mất: %v %v", child1, child2)
	}
	// sửa bình luận còn sống + version conflict
	up, err := svc.UpdateComment(e.ctxA1, e.actA1, reply2ID, omap.Of("version", 1.0, "body", e.tag+" reply2 edited"))
	if err != nil || up.Val("comment").(*omap.Map).Val("version") != 2.0 || up.Val("comment").(*omap.Map).Val("edited") != true {
		t.Errorf("sửa bình luận: %v %v", up, err)
	}
	if _, err := svc.UpdateComment(e.ctxA1, e.actA1, reply2ID, omap.Of("version", 1.0, "body", "stale")); statusOf(err) != 409 || codeOf(err) != CodeStale {
		t.Errorf("version cũ phải 409: %v %s", err, codeOf(err))
	}
	// xoá mềm bài: ẩn cả cây với người xem thường nhưng DB còn đủ comment
	if _, err := svc.DeletePost(e.ctxA1, e.actA1, postID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListComments(e.ctxA2, e.actA2, postID, "", ""); statusOf(err) != 404 {
		t.Errorf("bài xoá phải ẩn bình luận 404: %v", err)
	}
	if _, err := svc.CreateComment(e.ctxA2, e.actA2, postID, commentCreateBody(e.tag+" after delete", nil)); statusOf(err) != 404 {
		t.Errorf("bài xoá không nhận bình luận: %v", err)
	}
	var nComments int
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_comments where post_id = $1`, int64(postID)).Scan(&nComments); err != nil {
		t.Fatal(err)
	}
	if nComments != 4 {
		t.Errorf("xoá mềm bài không cascade bình luận: còn %d, muốn 4", nComments)
	}
	// parent khác công ty (B tạo bài, A dùng parent của B) -> 404/400 không rò
	postBRes, err := svc.CreatePost(e.ctxB1, e.actB1, postBody(e.tag+" postB"))
	if err != nil {
		t.Fatal(err)
	}
	postBID := jsval.ToNumber(postOf(t, postBRes).Val("id"))
	cB, err := svc.CreateComment(e.ctxB1, e.actB1, postBID, commentCreateBody(e.tag+" rootB", nil))
	if err != nil {
		t.Fatal(err)
	}
	cbID := jsval.ToNumber(cB.Val("comment").(*omap.Map).Val("id"))
	if _, err := svc.CreateComment(e.ctxA1, e.actA1, post2ID, commentCreateBody(e.tag+" cross parent", jsval.Str(cbID))); statusOf(err) != 400 {
		t.Errorf("parent công ty khác phải bị từ chối: %v", err)
	}
	_ = root2ID
}

func TestCommentsIdempotencyConcurrencyPaginationAnswerDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	qpost, err := svc.CreatePost(e.ctxA1, e.actA1, omap.Of("kind", "question", "body", e.tag+" hỏi đáp",
		"audience", omap.Of("type", "company"), "clientRequestId", e.tag+"-q"))
	if err != nil {
		t.Fatal(err)
	}
	postID := jsval.ToNumber(postOf(t, qpost).Val("id"))
	// tạo comment đồng thời cùng key -> 1 dòng, cùng kết quả
	body := commentCreateBody(e.tag+" concurrent", nil)
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]*omap.Map, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = svc.CreateComment(e.ctxA1, e.actA1, postID, body)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if errs[i] != nil {
			t.Fatalf("comment song song %d: %v", i, errs[i])
		}
	}
	cid0 := jsval.Str(results[0].Val("comment").(*omap.Map).Val("id"))
	cid1 := jsval.Str(results[1].Val("comment").(*omap.Map).Val("id"))
	if cid0 != cid1 {
		t.Fatalf("cùng clientRequestId phải cùng comment: %s vs %s", cid0, cid1)
	}
	diff := commentCreateBody(e.tag+" khác", nil)
	diff.Set("clientRequestId", e.tag+" concurrent-req")
	if _, err := svc.CreateComment(e.ctxA1, e.actA1, postID, diff); statusOf(err) != 409 || codeOf(err) != CodeIdem {
		t.Errorf("cùng key khác payload phải 409: %v %s", err, codeOf(err))
	}
	var n int
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_comments where post_id=$1 and body=$2`, int64(postID), e.tag+" concurrent").Scan(&n); err != nil || n != 1 {
		t.Errorf("phải đúng 1 comment, có %d (%v)", n, err)
	}
	// sửa comment đồng thời cùng version -> 1 thắng 1 409
	cID := jsval.ToNumber(results[0].Val("comment").(*omap.Map).Val("id"))
	var wg2 sync.WaitGroup
	start2 := make(chan struct{})
	uerr := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg2.Add(1)
		go func(i int) {
			defer wg2.Done()
			<-start2
			_, uerr[i] = svc.UpdateComment(e.ctxA1, e.actA1, cID, omap.Of("version", 1.0, "body", fmt.Sprintf("%s sửa %d", e.tag, i)))
		}(i)
	}
	close(start2)
	wg2.Wait()
	ok, conflict := 0, 0
	for _, err := range uerr {
		if err == nil {
			ok++
		} else if statusOf(err) == 409 && codeOf(err) == CodeStale {
			conflict++
		} else {
			t.Errorf("lỗi sửa comment song song: %v", err)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Errorf("sửa comment song song: ok=%d conflict=%d", ok, conflict)
	}
	// chọn đáp án: chỉ tác giả, đúng bài, active
	if _, err := svc.SetPostAnswer(e.ctxA2, e.actA2, postID, cID); statusOf(err) != 403 {
		t.Errorf("A2 chọn đáp án bài A1 phải 403: %v", err)
	}
	ans, err := svc.SetPostAnswer(e.ctxA1, e.actA1, postID, cID)
	if err != nil || ans.Val("post").(*omap.Map).Val("answerId") != jsval.Str(cID) {
		t.Errorf("chọn đáp án: %v %v", ans, err)
	}
	// xoá comment được chọn -> answer cleared
	if _, err := svc.DeleteComment(e.ctxA1, e.actA1, cID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetPost(e.ctxA1, e.actA1, postID)
	if err != nil || got.Val("post").(*omap.Map).Val("answerId") != nil {
		t.Errorf("xoá comment được chọn phải bỏ answer: %v %v", got, err)
	}
	// phân trang comment gốc
	base := time.Now().Add(2 * time.Second)
	for i := 0; i < 3; i++ {
		b := commentCreateBody(fmt.Sprintf("%s page %d", e.tag, i), nil)
		if _, err := svc.CreateComment(e.ctxA1, e.actA1, postID, b); err != nil {
			t.Fatal(err)
		}
	}
	_ = base
	seen := map[string]bool{}
	cursor := ""
	pages := 0
	for {
		res, err := svc.ListComments(e.ctxA2, e.actA2, postID, cursor, "2")
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range res.Val("comments").([]any) {
			id := jsval.Str(x.(*omap.Map).Val("id"))
			if seen[id] {
				t.Fatalf("trùng comment %s", id)
			}
			seen[id] = true
		}
		pages++
		nc := res.Val("nextCursor")
		if nc == nil {
			break
		}
		cursor = jsval.Str(nc)
		if pages > 10 {
			t.Fatal("lặp cursor comment")
		}
	}
	if len(seen) != 4 || pages != 2 {
		t.Errorf("phân trang comment: %d node, %d trang", len(seen), pages)
	}
	if _, err := svc.ListComments(e.ctxA2, e.actA2, postID, "bad.cursor", ""); statusOf(err) != 400 {
		t.Errorf("cursor hỏng phải 400: %v", err)
	}
}

func TestReactionsAndCommentMediaDB(t *testing.T) {
	e := setupDB(t)
	svc, _ := newPhase2Svc(t, e)
	postRes, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" reaction post"))
	if err != nil {
		t.Fatal(err)
	}
	postID := jsval.ToNumber(postOf(t, postRes).Val("id"))
	// reaction bài: thả, đổi, thả lại idempotent, bỏ idempotent, đồng thời 1 dòng
	r1, err := svc.SetPostReaction(e.ctxA2, e.actA2, postID, "like")
	if err != nil || r1.Val("reactions").(*omap.Map).Val("total") != 1.0 ||
		r1.Val("reactions").(*omap.Map).Val("mine") != "like" {
		t.Fatalf("reaction like: %v %v", r1, err)
	}
	if _, err := svc.SetPostReaction(e.ctxA2, e.actA2, postID, "love"); err != nil {
		t.Fatal(err)
	}
	sum, err := svc.SetPostReaction(e.ctxA1, e.actA1, postID, "like")
	if err != nil {
		t.Fatal(err)
	}
	rs := sum.Val("reactions").(*omap.Map)
	if rs.Val("total") != 2.0 || rs.Val("counts").(*omap.Map).Val("love") != 1.0 || rs.Val("counts").(*omap.Map).Val("like") != 1.0 {
		t.Errorf("tổng hợp cảm xúc: %v", rs)
	}
	// concurrent cùng user đổi cảm xúc -> 1 dòng
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, k := range []string{"haha", "wow", "sad"} {
		wg.Add(1)
		go func(k string) {
			defer wg.Done()
			<-start
			_, _ = svc.SetPostReaction(e.ctxB1, e.actB1, postID, k)
		}(k)
	}
	// B1 ở công ty khác -> phải 404, không tạo dòng
	close(start)
	wg.Wait()
	var n int
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_post_reactions where post_id=$1 and user_id=$2::uuid`, int64(postID), e.b1).Scan(&n); err != nil || n != 0 {
		t.Errorf("B không được reaction bài A: %d %v", n, err)
	}
	var wg3 sync.WaitGroup
	start3 := make(chan struct{})
	for _, k := range []string{"haha", "wow", "sad"} {
		wg3.Add(1)
		go func(k string) {
			defer wg3.Done()
			<-start3
			_, _ = svc.SetPostReaction(e.ctxA2, e.actA2, postID, k)
		}(k)
	}
	close(start3)
	wg3.Wait()
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_post_reactions where post_id=$1 and user_id=$2::uuid`, int64(postID), e.a2).Scan(&n); err != nil || n != 1 {
		t.Errorf("concurrent reaction phải 1 dòng: %d %v", n, err)
	}
	// xoá reaction idempotent
	rem, err := svc.RemovePostReaction(e.ctxA2, e.actA2, postID)
	if err != nil || rem.Val("reactions").(*omap.Map).Val("mine") != nil {
		t.Errorf("bỏ reaction: %v %v", rem, err)
	}
	if _, err := svc.RemovePostReaction(e.ctxA2, e.actA2, postID); err != nil {
		t.Errorf("bỏ reaction lặp idempotent: %v", err)
	}
	// comment + ảnh đính kèm
	img := mustUpload(t, svc, e.ctxA1, e.actA1, "image", testPNG(t, color.RGBA{R: 1, G: 2, B: 3, A: 255}), "c.png")
	imgID := jsval.Str(img.Val("id"))
	cres, err := svc.CreateComment(e.ctxA1, e.actA1, postID, commentCreateBody(e.tag+" comment ảnh", nil, "mediaIds", []any{imgID}))
	if err != nil {
		t.Fatal(err)
	}
	c := cres.Val("comment").(*omap.Map)
	cID := jsval.ToNumber(c.Val("id"))
	if len(c.Val("media").([]any)) != 1 || c.Val("media").([]any)[0].(*omap.Map).Val("id") != imgID {
		t.Errorf("ảnh bình luận: %v", c)
	}
	// A2 xem ảnh qua bài; reaction comment; đổi; bỏ; comment xoá -> A2 không xem ảnh
	if _, _, _, f, err := svc.OpenMedia(e.ctxA2, e.actA2, jsval.ToNumber(img.Val("id")), false); err != nil {
		t.Errorf("A2 xem ảnh comment: %v", err)
	} else {
		f.Close()
	}
	cr, err := svc.SetCommentReaction(e.ctxA2, e.actA2, cID, "love")
	if err != nil || cr.Val("reactions").(*omap.Map).Val("total") != 1.0 {
		t.Errorf("reaction comment: %v %v", cr, err)
	}
	if _, err := svc.SetCommentReaction(e.ctxB1, e.actB1, cID, "like"); statusOf(err) != 404 {
		t.Errorf("B reaction comment A phải 404: %v", err)
	}
	if _, err := svc.DeleteComment(e.ctxA1, e.actA1, cID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetCommentReaction(e.ctxA2, e.actA2, cID, "like"); statusOf(err) != 404 {
		t.Errorf("reaction comment đã xoá phải 404: %v", err)
	}
	if _, _, _, f, err := svc.OpenMedia(e.ctxA2, e.actA2, jsval.ToNumber(img.Val("id")), false); statusOf(err) != 404 {
		t.Errorf("ảnh comment đã xoá phải 404 với A2: %v", err)
	} else if f != nil {
		f.Close()
	}
	// xoá bài -> reaction/comment ẩn
	if _, err := svc.DeletePost(e.ctxA1, e.actA1, postID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetPostReaction(e.ctxA2, e.actA2, postID, "like"); statusOf(err) != 404 {
		t.Errorf("reaction bài đã xoá phải 404: %v", err)
	}
	// cập nhật/xoá thiếu quyền
	noPerm := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "x", NewsfeedTenants: []string{e.coA}}, Access: fakeAccess{e.a2: {"view"}}})
	if _, err := noPerm.SetPostReaction(e.ctxA2, e.actA2, postID, "like"); statusOf(err) != 404 {
		t.Errorf("bài đã xoá phải 404 kể cả no edit: %v", err)
	}
}
