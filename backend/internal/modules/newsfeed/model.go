// Package newsfeed: mạng xã hội nội bộ đa công ty (bảng tin, bài viết, bình luận, cảm xúc, nhóm, media).
// Chỉ bản Go: REST /api/v1/newsfeed/... Bảng nf_* (migration 0125_newsfeed, 0126_newsfeed_post_fields), khai trong
// TenantTables và db-map.json. Quyền: module newsfeed, tab tintuc (contracts.AccessChecker): view / create / edit / delete.
// Feature flag theo công ty: NEWSFEED_TENANTS (rỗng = tắt toàn bộ, "*" = mọi công ty).
package newsfeed

import (
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Module / Tab: khoá phân quyền của Newsfeed (backend/internal/modules/access/catalog.json).
const (
	Module = "newsfeed"
	Tab    = "tintuc"
)

const (
	tblPost         = "nf_bai_viet"          // social_posts (thuộc công ty)
	tblIdempot      = "nf_idempotency"       // social_idempotency (thuộc công ty)
	tblMedia        = "nf_media"             // social_media (thuộc công ty)
	tblPostMedia    = "nf_bai_viet_media"    // social_post_media (bảng con, công ty qua bài viết)
	tblGroup        = "nf_nhom"              // social_groups (thuộc công ty)
	tblMember       = "nf_thanh_vien_nhom"   // social_group_members (bảng con, công ty qua nhóm)
	tblJoinRequest  = "nf_yeu_cau_nhom"      // social_group_join_requests (bảng con, công ty qua nhóm)
	tblSave         = "nf_luu_bai"           // social_post_saves (bảng con, công ty qua bài viết)
	tblFollow       = "nf_theo_doi"          // social_follows (thuộc công ty)
	tblComment      = "nf_binh_luan"         // social_comments (thuộc công ty)
	tblCommentMedia = "nf_binh_luan_media"   // social_comment_media (bảng con, công ty qua bình luận)
	tblReactPost    = "nf_cam_xuc_bai"       // social_post_reactions (bảng con, công ty qua bài viết)
	tblReactComment = "nf_cam_xuc_binh_luan" // social_comment_reactions (bảng con, công ty qua bình luận)

	opPostCreate    = "post.create"
	opCommentCreate = "comment.create"
	maxCommentBody  = 2000 // UTF-16 code units, giống maxLength của NewsCommentForm.jsx
	maxCommentDepth = 10
	maxCommentMedia = 4

	maxPostBody          = 5000 // UTF-16 code units, giống maxLength của NewsComposer.jsx
	maxPostTitle         = 300
	maxBackground        = 40
	backgroundMax        = 125 // giới hạn chữ của bài có nền (newsBackgrounds.js: backgroundLimit)
	maxLocation          = 120
	maxFeeling           = 60
	maxRequestID         = 200
	maxCursorLen         = 4096
	defaultLimit         = 20
	maxLimit             = 50
	maxMediaPost         = 10
	maxFileName          = 255
	maxSearchLen         = 100
	mediaMaxImageDefault = 25 << 20
	mediaMaxVideoDefault = 100 << 20
	mediaTokenDefaultMin = 10
)

const (
	CodeDisabled = "NEWSFEED_DISABLED"
	CodeStale    = "STALE_VERSION"
	CodeIdem     = "IDEMPOTENCY_CONFLICT"
	CodeNoAuth   = "MEDIA_NOAUTH"
)

var postKinds = map[string]bool{
	"post":       true,
	"question":   true,
	"comparison": true,
	"story":      true,
	"video":      true,
}

var reactionKinds = []string{"like", "dislike", "love", "haha", "yay", "wow", "sad", "angry"}
var reactionKindSet = map[string]bool{
	"like": true, "dislike": true, "love": true, "haha": true, "yay": true, "wow": true, "sad": true, "angry": true,
}

var actionLabel = map[string]string{"view": "xem", "create": "đăng", "edit": "sửa", "delete": "xoá"}

func displayName(u *omap.Map) string {
	if u == nil {
		return ""
	}
	if n := jsval.Trim(jsval.Str(u.Val("ho_ten"))); n != "" {
		return n
	}
	return jsval.Str(u.Val("username"))
}

func actorName(a *actor.Actor) string {
	if a == nil {
		return ""
	}
	return a.U
}

func normalizeISO(v any) string {
	s := jsval.Str(v)
	if s == "" {
		return ""
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999Z07:00", "2006-01-02T15:04:05.999999999Z07:00"} {
		if t, err := time.Parse(layout, s); err == nil {
			return jsval.ToISOString(t)
		}
	}
	return s
}

func nullableID(v any) any {
	s := jsval.Str(v)
	if s == "" || s == "0" {
		return nil
	}
	return s
}

func mediaKind(mime string) string {
	if len(mime) >= 6 && mime[:6] == "image/" {
		return "image"
	}
	if len(mime) >= 6 && mime[:6] == "video/" {
		return "video"
	}
	return "file"
}
