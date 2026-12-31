package newsfeed

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

const tag = "Newsfeed"

func postBodyFields() []rpc.GoField {
	return []rpc.GoField{
		{Name: "kind", In: "body", Desc: "post / question / comparison / story / video (mặc định post)"},
		{Name: "title", In: "body", Desc: "Tiêu đề (tối đa 300 ký tự)"},
		{Name: "body", In: "body", Desc: "Nội dung (tối đa 5000 UTF-16 code units)"},
		{Name: "background", In: "body", Desc: "Nền bài chữ: sky / lilac / peach / green / dusk (tối đa 125 ký tự chữ)"},
		{Name: "location", In: "body", Desc: "Địa điểm (tối đa 120 ký tự)"},
		{Name: "feeling", In: "body", Desc: "Cảm xúc (tối đa 60 ký tự)"},
		{Name: "audience", In: "body", Desc: "Phạm vi: {type:'company'} hoặc {type:'group', id}; bỏ trống được khi status=draft"},
		{Name: "mediaIds", In: "body", Type: "array", Desc: "Mã tệp đã upload (tối đa 10); ảnh trước–sau dùng 1 ảnh trước"},
		{Name: "afterMediaId", In: "body", Desc: "Mã ảnh sau cho kind=comparison"},
		{Name: "status", In: "body", Desc: "published (mặc định) / draft"},
		{Name: "clientRequestId", In: "body", Desc: "Bắt buộc khi tạo; cùng mã khác nội dung -> 409"},
	}
}

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn). Quyền newsfeed/tintuc kiểm trong service.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfCreatePost", Method: "POST", Path: "/newsfeed/posts", Perm: rpc.Login, Tag: tag,
		Summary: "Tạo bài viết company/group hoặc nháp; clientRequestId idempotent -> {post}", Fields: postBodyFields()})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfListPosts", Method: "GET", Path: "/newsfeed/posts", Perm: rpc.Login, Tag: tag,
		Summary: "Bảng tin theo scope company/group/saved/following, lọc q -> {posts: [...], nextCursor}",
		Fields: []rpc.GoField{
			{Name: "scope", In: "query", Desc: "company (mặc định) / group / saved / following"},
			{Name: "groupId", In: "query", Desc: "Mã nhóm khi scope=group"},
			{Name: "q", In: "query", Desc: "Từ khoá tìm kiếm trong tiêu đề/nội dung"},
			{Name: "cursor", In: "query", Desc: "Cursor opaque từ nextCursor"},
			{Name: "limit", In: "query", Desc: "Số bài mỗi trang (mặc định 20, tối đa 50)"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSearchPosts", Method: "GET", Path: "/newsfeed/search", Perm: rpc.Login, Tag: tag,
		Summary: "Tìm bài company + nhóm đang tham gia, ACL trước khi trả -> {posts, nextCursor}",
		Fields: []rpc.GoField{
			{Name: "q", In: "query", Required: true, Desc: "Từ khoá (tối đa 100 ký tự)"},
			{Name: "cursor", In: "query", Desc: "Cursor opaque"},
			{Name: "limit", In: "query", Desc: "Số bài mỗi trang"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfHighlights", Method: "GET", Path: "/newsfeed/highlights", Perm: rpc.Login, Tag: tag,
		Summary: "Bài ghim / tiêu điểm người gọi được xem -> {posts: [...]}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfDrafts", Method: "GET", Path: "/newsfeed/drafts", Perm: rpc.Login, Tag: tag,
		Summary: "Bài nháp cá nhân của người gọi -> {posts: [...], nextCursor}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfGetPost", Method: "GET", Path: "/newsfeed/posts/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Chi tiết 1 bài viết được xem -> {post} (không thấy -> 404)",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUpdatePost", Method: "PATCH", Path: "/newsfeed/posts/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả sửa bài / đăng nháp, bắt buộc version khớp; lệch -> 409 -> {post}",
		Fields: append([]rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"},
			{Name: "version", In: "body", Type: "number", Required: true, Desc: "Phiên bản đang thấy; lệch -> 409"}}, postBodyFields()[1:]...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfDeletePost", Method: "DELETE", Path: "/newsfeed/posts/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả xoá mềm bài viết (giữ dữ liệu, xoá lặp idempotent) -> {ok: true}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfPinPost", Method: "PUT", Path: "/newsfeed/posts/:id/pin", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả ghim / bỏ ghim bài đã đăng -> {post}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}, {Name: "pinned", In: "body", Type: "boolean", Required: true, Desc: "true = ghim"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnpinPost", Method: "DELETE", Path: "/newsfeed/posts/:id/pin", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ ghim bài viết -> {post}", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfFeaturePost", Method: "PUT", Path: "/newsfeed/posts/:id/feature", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả chọn / bỏ tiêu điểm bài đã đăng -> {post}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}, {Name: "featured", In: "body", Type: "boolean", Required: true, Desc: "true = tiêu điểm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnfeaturePost", Method: "DELETE", Path: "/newsfeed/posts/:id/feature", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ tiêu điểm bài viết -> {post}", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSavePost", Method: "PUT", Path: "/newsfeed/posts/:id/save", Perm: rpc.Login, Tag: tag,
		Summary: "Lưu bài viết (idempotent) -> {saved: true}", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnsavePost", Method: "DELETE", Path: "/newsfeed/posts/:id/save", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ lưu bài viết (idempotent) -> {saved: false}", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfFollowUser", Method: "PUT", Path: "/newsfeed/users/:id/follow", Perm: rpc.Login, Tag: tag,
		Summary: "Theo dõi tác giả cùng công ty (idempotent) -> {following: true}", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tài khoản"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnfollowUser", Method: "DELETE", Path: "/newsfeed/users/:id/follow", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ theo dõi tác giả -> {following: false}", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tài khoản"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfFollowing", Method: "GET", Path: "/newsfeed/following", Perm: rpc.Login, Tag: tag,
		Summary: "Danh sách tài khoản người gọi đang theo dõi -> {userIds: [...]}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUploadMedia", Method: "POST", Path: "/newsfeed/media/uploads", Perm: rpc.Login, Tag: tag,
		Summary: "Upload multipart tệp private (image/video), server dò loại thật, chưa gắn bài -> {media}",
		Fields: []rpc.GoField{{Name: "file", In: "body", Required: true, Desc: "Tệp multipart (trường file)"},
			{Name: "kind", In: "body", Desc: "image / video (bỏ trống = tự dò)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfGetMedia", Method: "GET", Path: "/newsfeed/media/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Metadata tệp private người gọi được xem -> {media}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tệp"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfMediaAccess", Method: "POST", Path: "/newsfeed/media/:id/access", Perm: rpc.Login, Tag: tag,
		Summary: "Cấp URL gateway ngắn hạn (token riêng, không phải Bearer) cho ảnh/video -> {url, thumbnailUrl, expiresAt}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tệp"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfMediaContent", Method: "GET", Path: "/newsfeed/media/:id/content", Perm: rpc.SelfAuth, Tag: tag,
		Summary: "Gateway nội dung tệp private: Bearer hoặc ?mt=token; kiểm ACL mỗi request; hỗ trợ Range/HEAD -> bytes",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tệp"}, {Name: "mt", In: "query", Desc: "Token media ngắn hạn"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfMediaThumb", Method: "GET", Path: "/newsfeed/media/:id/thumbnail", Perm: rpc.SelfAuth, Tag: tag,
		Summary: "Gateway ảnh thu nhỏ private (ảnh gốc cho ảnh); cùng ACL/token với content",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tệp"}, {Name: "mt", In: "query", Desc: "Token media ngắn hạn"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfListComments", Method: "GET", Path: "/newsfeed/posts/:id/comments", Perm: rpc.Login, Tag: tag,
		Summary: "Bình luận của bài (kể cả tombstone), cũ trước, cursor + tổng số active -> {comments, nextCursor, total}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"},
			{Name: "cursor", In: "query", Desc: "Cursor opaque"}, {Name: "limit", In: "query", Desc: "Mặc định 100, tối đa 200"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfCreateComment", Method: "POST", Path: "/newsfeed/posts/:id/comments", Perm: rpc.Login, Tag: tag,
		Summary: "Gửi bình luận / phản hồi nhiều cấp; clientRequestId idempotent -> {comment}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"},
			{Name: "parentId", In: "body", Desc: "Mã bình luận cha cùng bài; bỏ trống = bình luận gốc"},
			{Name: "body", In: "body", Desc: "Nội dung (tối đa 2000 UTF-16 code units)"},
			{Name: "mediaIds", In: "body", Type: "array", Desc: "Tối đa 4 ảnh đã upload"},
			{Name: "clientRequestId", In: "body", Required: true, Desc: "Mã yêu cầu idempotent"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUpdateComment", Method: "PATCH", Path: "/newsfeed/comments/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả sửa bình luận, bắt buộc version khớp; lệch -> 409 -> {comment}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bình luận"},
			{Name: "version", In: "body", Type: "number", Required: true, Desc: "Phiên bản đang thấy"},
			{Name: "body", In: "body", Desc: "Nội dung mới (tối đa 2000 UTF-16 code units)"},
			{Name: "mediaIds", In: "body", Type: "array", Desc: "Thay toàn bộ ảnh đính kèm (tối đa 4)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfDeleteComment", Method: "DELETE", Path: "/newsfeed/comments/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả xoá mềm bình luận, giữ cây phản hồi và tombstone; xoá lặp idempotent -> {ok: true}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bình luận"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSetPostReaction", Method: "PUT", Path: "/newsfeed/posts/:id/reaction", Perm: rpc.Login, Tag: tag,
		Summary: "Thả / đổi cảm xúc trên bài (1 dòng/người/bài) -> {reactions: {total, counts, mine}}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}, {Name: "kind", In: "body", Required: true, Desc: "like/dislike/love/haha/yay/wow/sad/angry"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfRemovePostReaction", Method: "DELETE", Path: "/newsfeed/posts/:id/reaction", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ cảm xúc trên bài (idempotent) -> {reactions}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSetCommentReaction", Method: "PUT", Path: "/newsfeed/comments/:id/reaction", Perm: rpc.Login, Tag: tag,
		Summary: "Thả / đổi cảm xúc trên bình luận (1 dòng/người/bình luận) -> {reactions}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bình luận"}, {Name: "kind", In: "body", Required: true, Desc: "like/dislike/love/haha/yay/wow/sad/angry"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfRemoveCommentReaction", Method: "DELETE", Path: "/newsfeed/comments/:id/reaction", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ cảm xúc trên bình luận (idempotent) -> {reactions}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bình luận"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSetPostAnswer", Method: "PUT", Path: "/newsfeed/posts/:id/answer", Perm: rpc.Login, Tag: tag,
		Summary: "Tác giả bài hỏi đáp chọn bình luận làm câu trả lời -> {post}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}, {Name: "commentId", In: "body", Required: true, Desc: "Mã bình luận cùng bài"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfClearPostAnswer", Method: "DELETE", Path: "/newsfeed/posts/:id/answer", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ chọn câu trả lời của bài hỏi đáp -> {post}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfListGroups", Method: "GET", Path: "/newsfeed/groups", Perm: rpc.Login, Tag: tag,
		Summary: "Danh sách nhóm active trong công ty + trạng thái của người gọi -> {groups}",
		Fields:  []rpc.GoField{{Name: "view", In: "query", Desc: "mine / discover / all"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfCreateGroup", Method: "POST", Path: "/newsfeed/groups", Perm: rpc.Login, Tag: tag,
		Summary: "Người có quyền đăng bài tạo nhóm (D6); nhóm + owner atomic, clientRequestId idempotent -> {group}",
		Fields: []rpc.GoField{
			{Name: "name", In: "body", Required: true, Desc: "Tên nhóm (tối đa 200 ký tự)"},
			{Name: "description", In: "body", Desc: "Giới thiệu nhóm (tối đa 5000 ký tự)"},
			{Name: "joinPolicy", In: "body", Desc: "open (mặc định) / approval"},
			{Name: "clientRequestId", In: "body", Required: true, Desc: "Mã yêu cầu idempotent"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfGetGroup", Method: "GET", Path: "/newsfeed/groups/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Metadata nhóm + trạng thái thành viên/yêu cầu của người gọi -> {group}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUpdateGroup", Method: "PATCH", Path: "/newsfeed/groups/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Chủ nhóm / quản trị nhóm sửa tên, giới thiệu, chế độ tham gia; bắt buộc version -> {group}",
		Fields: []rpc.GoField{
			{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"},
			{Name: "version", In: "body", Type: "number", Required: true, Desc: "Phiên bản đang thấy"},
			{Name: "name", In: "body", Desc: "Tên nhóm mới"},
			{Name: "description", In: "body", Desc: "Giới thiệu nhóm mới"},
			{Name: "joinPolicy", In: "body", Desc: "open / approval"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfGroupPosts", Method: "GET", Path: "/newsfeed/groups/:id/posts", Perm: rpc.Login, Tag: tag,
		Summary: "Bài viết trong nhóm; chỉ thành viên active hiện tại (D3/D7), ngoài nhóm -> 404 -> {posts, nextCursor}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"},
			{Name: "cursor", In: "query", Desc: "Cursor opaque"}, {Name: "limit", In: "query", Desc: "Số bài mỗi trang"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfJoinGroup", Method: "POST", Path: "/newsfeed/groups/:id/membership", Perm: rpc.Login, Tag: tag,
		Summary: "Tham gia nhóm open hoặc gửi yêu cầu pending (nhóm approval); idempotent -> {group}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfLeaveGroup", Method: "DELETE", Path: "/newsfeed/groups/:id/membership", Perm: rpc.Login, Tag: tag,
		Summary: "Rời nhóm (bảo vệ owner cuối) hoặc hủy yêu cầu pending của mình; idempotent -> {group}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfListGroupRequests", Method: "GET", Path: "/newsfeed/groups/:id/requests", Perm: rpc.Login, Tag: tag,
		Summary: "Chủ nhóm / quản trị nhóm xem yêu cầu tham gia -> {requests}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"},
			{Name: "status", In: "query", Desc: "pending / approved / rejected / cancelled (bỏ trống = tất cả)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfCreateGroupRequest", Method: "POST", Path: "/newsfeed/groups/:id/requests", Perm: rpc.Login, Tag: tag,
		Summary: "Gửi yêu cầu tham gia nhóm approval; idempotent -> {group}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfResolveGroupRequest", Method: "POST", Path: "/newsfeed/groups/:id/requests/:requestId/resolve", Perm: rpc.Login, Tag: tag,
		Summary: "Chủ nhóm / quản trị nhóm duyệt hoặc từ chối yêu cầu tham gia -> {request}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"},
			{Name: "requestId", In: "path", Required: true, Desc: "Mã yêu cầu"},
			{Name: "action", In: "body", Required: true, Desc: "approve / reject"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfCancelGroupRequest", Method: "DELETE", Path: "/newsfeed/groups/:id/requests/:requestId", Perm: rpc.Login, Tag: tag,
		Summary: "Người gửi hủy yêu cầu tham gia đang pending -> {request}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}, {Name: "requestId", In: "path", Required: true, Desc: "Mã yêu cầu"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfListGroupMembers", Method: "GET", Path: "/newsfeed/groups/:id/members", Perm: rpc.Login, Tag: tag,
		Summary: "Thành viên active của nhóm (chỉ thành viên nhóm) -> {members}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUpdateGroupMember", Method: "PATCH", Path: "/newsfeed/groups/:id/members/:userId", Perm: rpc.Login, Tag: tag,
		Summary: "Chủ nhóm đổi vai trò thành viên (bảo vệ owner cuối) -> {member}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"},
			{Name: "userId", In: "path", Required: true, Desc: "Mã tài khoản thành viên"},
			{Name: "role", In: "body", Required: true, Desc: "owner / admin / member"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfRemoveGroupMember", Method: "DELETE", Path: "/newsfeed/groups/:id/members/:userId", Perm: rpc.Login, Tag: tag,
		Summary: "Chủ nhóm / quản trị nhóm xóa thành viên (không xóa owner; không tự xóa) -> {ok: true}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm"}, {Name: "userId", In: "path", Required: true, Desc: "Mã tài khoản thành viên"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfDirectory", Method: "GET", Path: "/newsfeed/directory", Perm: rpc.Login, Tag: tag,
		Summary: "Danh bạ tối thiểu tài khoản đang hoạt động cùng công ty (id, tên, username, phòng ban) -> {people}",
		Fields:  []rpc.GoField{{Name: "q", In: "query", Desc: "Từ khoá lọc theo tên/username/phòng ban"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfProfile", Method: "GET", Path: "/newsfeed/users/:id/profile", Perm: rpc.Login, Tag: tag,
		Summary: "Hồ sơ tối thiểu: users allowlist + HR optional (chức danh/đơn vị) + trạng thái bạn bè -> {profile}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tài khoản (users.id)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfFriendStatus", Method: "GET", Path: "/newsfeed/users/:id/friend-status", Perm: rpc.Login, Tag: tag,
		Summary: "Trạng thái bạn bè với tài khoản (none/incoming/outgoing/friends/blocked-by-self/blocked-by-other/unavailable/self) -> {status}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã tài khoản (users.id)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfFriends", Method: "GET", Path: "/newsfeed/friends", Perm: rpc.Login, Tag: tag,
		Summary: "Bạn bè từ nguồn Chat cùng công ty đang hoạt động -> {friends: [{id, name}]}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfFriendRequests", Method: "GET", Path: "/newsfeed/friend-requests", Perm: rpc.Login, Tag: tag,
		Summary: "Lời mời kết bạn tới tôi / tôi đã gửi -> {incoming, outgoing}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSendFriendRequest", Method: "POST", Path: "/newsfeed/friend-requests", Perm: rpc.Login, Tag: tag,
		Summary: "Gửi lời mời kết bạn qua nguồn Chat (không tạo danh tính/token Chat) -> {status}",
		Fields:  []rpc.GoField{{Name: "userId", In: "body", Required: true, Desc: "users.id của người nhận"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfAcceptFriendRequest", Method: "POST", Path: "/newsfeed/friend-requests/:id/accept", Perm: rpc.Login, Tag: tag,
		Summary: "Chấp nhận lời mời kết bạn -> {status: 'friends'}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "users.id người gửi lời mời"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfRejectFriendRequest", Method: "POST", Path: "/newsfeed/friend-requests/:id/reject", Perm: rpc.Login, Tag: tag,
		Summary: "Từ chối lời mời kết bạn -> {status: 'none'}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "users.id người gửi lời mời"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfCancelFriendRequest", Method: "DELETE", Path: "/newsfeed/friend-requests/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Rút lời mời kết bạn đã gửi -> {status: 'none'}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "users.id người nhận"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnfriend", Method: "DELETE", Path: "/newsfeed/friends/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Hủy kết bạn -> {status: 'none'}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "users.id bạn bè"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfBlocks", Method: "GET", Path: "/newsfeed/blocks", Perm: rpc.Login, Tag: tag,
		Summary: "Danh sách tài khoản tôi đã chặn -> {blocks}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfBlockUser", Method: "POST", Path: "/newsfeed/blocks", Perm: rpc.Login, Tag: tag,
		Summary: "Chặn tài khoản -> {status: 'blocked-by-self'}",
		Fields:  []rpc.GoField{{Name: "userId", In: "body", Required: true, Desc: "users.id"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnblockUser", Method: "DELETE", Path: "/newsfeed/blocks/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ chặn tài khoản -> {status: 'none'}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "users.id"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfSetGroupChatLink", Method: "PUT", Path: "/newsfeed/groups/:id/chat-link", Perm: rpc.Login, Tag: tag,
		Summary: "Liên kết nhóm Newsfeed với nhóm Chat khi actor quản trị cả hai phía -> {group}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm Newsfeed"}, {Name: "conversationId", In: "body", Required: true, Desc: "Mã nhóm Chat (conversation_id)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfGroupChatOptions", Method: "GET", Path: "/newsfeed/groups/:id/chat-options", Perm: rpc.Login, Tag: tag,
		Summary: "Danh sách nhóm Chat actor được quản trị để liên kết", Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm Newsfeed"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfClearGroupChatLink", Method: "DELETE", Path: "/newsfeed/groups/:id/chat-link", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ liên kết nhóm Chat (không đổi thành viên/quyền Chat) -> {group}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã nhóm Newsfeed"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfHidePost", Method: "PUT", Path: "/newsfeed/posts/:id/hide", Perm: rpc.Login, Tag: tag,
		Summary: "Ẩn bài viết với riêng người gọi -> {hidden: true}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfUnhidePost", Method: "DELETE", Path: "/newsfeed/posts/:id/hide", Perm: rpc.Login, Tag: tag,
		Summary: "Bỏ ẩn bài viết với riêng người gọi -> {hidden: false}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfReportPost", Method: "POST", Path: "/newsfeed/posts/:id/reports", Perm: rpc.Login, Tag: tag,
		Summary: "Gửi báo cáo bài viết (không tự xoá/ẩn; báo cáo mở trùng trả bản cũ) -> {report}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bài viết"},
			{Name: "reason", In: "body", Required: true, Desc: "Lý do (tối đa 200 ký tự)"},
			{Name: "detail", In: "body", Desc: "Chi tiết (tối đa 2000 ký tự)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "nfReportComment", Method: "POST", Path: "/newsfeed/comments/:id/reports", Perm: rpc.Login, Tag: tag,
		Summary: "Gửi báo cáo bình luận -> {report}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "Mã bình luận"},
			{Name: "reason", In: "body", Required: true, Desc: "Lý do (tối đa 200 ký tự)"},
			{Name: "detail", In: "body", Desc: "Chi tiết (tối đa 2000 ký tự)"}}})
}

func boolBody(b *omap.Map, key string) (bool, error) {
	if b == nil {
		return false, apperr.BadRequest("Thiếu " + key)
	}
	v, ok := b.Val(key).(bool)
	if !ok {
		return false, apperr.BadRequest(key + " phải là true/false")
	}
	return v, nil
}

func (s *Service) mediaGateway(thumb bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		id, err := validator.ParamNum(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		a := actor.FromGin(c)
		ctx := c.Request.Context()
		if a == nil {
			tok := c.Query("mt")
			if tok == "" {
				response.Error(c, errMediaNoAuth)
				return
			}
			a, ctx, err = s.ActorFromMediaToken(ctx, tok, id)
			if err != nil {
				response.Error(c, err)
				return
			}
		}
		mimeType, name, mod, f, err := s.OpenMedia(ctx, a, id, thumb)
		if err != nil {
			response.Error(c, err)
			return
		}
		defer f.Close()
		h := c.Writer.Header()
		h.Set("Content-Type", mimeType)
		if name != "" {
			if disp := mime.FormatMediaType("inline", map[string]string{"filename": name}); disp != "" {
				h.Set("Content-Disposition", disp)
			}
		}
		http.ServeContent(c.Writer, c.Request, name, mod, f)
	}
}

// RegisterRoutes: REST /api/v1/newsfeed, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/newsfeed", middleware.RequireLogin())
	postID := func(c *gin.Context) (float64, bool) {
		id, err := validator.ParamNum(c, "id")
		if err != nil {
			response.Error(c, err)
			return 0, false
		}
		return id, true
	}
	g.POST("/posts", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreatePost(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/posts", func(c *gin.Context) {
		r, err := s.ListPostsQuery(c.Request.Context(), actor.FromGin(c), FeedQuery{
			Cursor: c.Query("cursor"), Limit: c.Query("limit"), Scope: c.Query("scope"), GroupID: c.Query("groupId"), Q: c.Query("q"),
		})
		response.Result(c, r, err)
	})
	g.GET("/search", func(c *gin.Context) {
		r, err := s.SearchPosts(c.Request.Context(), actor.FromGin(c), c.Query("q"), c.Query("cursor"), c.Query("limit"))
		response.Result(c, r, err)
	})
	g.GET("/highlights", func(c *gin.Context) {
		r, err := s.Highlights(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/drafts", func(c *gin.Context) {
		r, err := s.ListPostsQuery(c.Request.Context(), actor.FromGin(c), FeedQuery{Cursor: c.Query("cursor"), Limit: c.Query("limit"), Scope: "drafts"})
		response.Result(c, r, err)
	})
	g.GET("/posts/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.GetPost(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PATCH("/posts/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.UpdatePost(c.Request.Context(), actor.FromGin(c), id, b)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.DeletePost(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PUT("/posts/:id/pin", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		v, err := boolBody(b, "pinned")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetPostFlag(c.Request.Context(), actor.FromGin(c), id, "ghim", v)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id/pin", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostFlag(c.Request.Context(), actor.FromGin(c), id, "ghim", false)
		response.Result(c, r, err)
	})
	g.PUT("/posts/:id/feature", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		v, err := boolBody(b, "featured")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetPostFlag(c.Request.Context(), actor.FromGin(c), id, "tieu_diem", v)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id/feature", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostFlag(c.Request.Context(), actor.FromGin(c), id, "tieu_diem", false)
		response.Result(c, r, err)
	})
	g.PUT("/posts/:id/save", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostSave(c.Request.Context(), actor.FromGin(c), id, true)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id/save", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostSave(c.Request.Context(), actor.FromGin(c), id, false)
		response.Result(c, r, err)
	})
	g.PUT("/users/:id/follow", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetFollow(c.Request.Context(), actor.FromGin(c), id, true)
		response.Result(c, r, err)
	})
	g.DELETE("/users/:id/follow", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetFollow(c.Request.Context(), actor.FromGin(c), id, false)
		response.Result(c, r, err)
	})
	g.GET("/following", func(c *gin.Context) {
		r, err := s.Following(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/media/uploads", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 201<<20)
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			response.Error(c, apperr.BadRequest("Thiếu tệp (trường file)"))
			return
		}
		defer file.Close()
		kind := c.PostForm("kind")
		r, err := s.UploadMedia(c.Request.Context(), actor.FromGin(c), kind, file, header.Filename)
		response.Result(c, r, err)
	})
	g.GET("/media/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.GetMedia(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.POST("/media/:id/access", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.IssueMediaAccess(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/posts/:id/comments", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.ListComments(c.Request.Context(), actor.FromGin(c), id, c.Query("cursor"), c.Query("limit"))
		response.Result(c, r, err)
	})
	g.POST("/posts/:id/comments", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateComment(c.Request.Context(), actor.FromGin(c), id, b)
		response.Result(c, r, err)
	})
	g.PATCH("/comments/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.UpdateComment(c.Request.Context(), actor.FromGin(c), id, b)
		response.Result(c, r, err)
	})
	g.DELETE("/comments/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.DeleteComment(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PUT("/posts/:id/reaction", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		kind, err := parseReactionKind(b)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetPostReaction(c.Request.Context(), actor.FromGin(c), id, kind)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id/reaction", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.RemovePostReaction(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PUT("/comments/:id/reaction", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		kind, err := parseReactionKind(b)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetCommentReaction(c.Request.Context(), actor.FromGin(c), id, kind)
		response.Result(c, r, err)
	})
	g.DELETE("/comments/:id/reaction", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.RemoveCommentReaction(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PUT("/posts/:id/answer", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		cid, err := parseIDNumber(b.Val("commentId"))
		if err != nil || cid <= 0 {
			response.Error(c, apperr.BadRequest("Thiếu hoặc sai commentId"))
			return
		}
		r, err := s.SetPostAnswer(c.Request.Context(), actor.FromGin(c), id, cid)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id/answer", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostAnswer(c.Request.Context(), actor.FromGin(c), id, 0)
		response.Result(c, r, err)
	})
	g.GET("/groups", func(c *gin.Context) {
		r, err := s.ListGroups(c.Request.Context(), actor.FromGin(c), c.Query("view"))
		response.Result(c, r, err)
	})
	g.POST("/groups", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateGroup(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/groups/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.GetGroup(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PATCH("/groups/:id", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.UpdateGroup(c.Request.Context(), actor.FromGin(c), id, b)
		response.Result(c, r, err)
	})
	g.GET("/groups/:id/posts", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.GroupPosts(c.Request.Context(), actor.FromGin(c), id, c.Query("cursor"), c.Query("limit"))
		response.Result(c, r, err)
	})
	g.POST("/groups/:id/membership", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.JoinGroup(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.DELETE("/groups/:id/membership", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.LeaveGroup(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/groups/:id/requests", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.ListJoinRequests(c.Request.Context(), actor.FromGin(c), id, c.Query("status"))
		response.Result(c, r, err)
	})
	g.POST("/groups/:id/requests", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.CreateJoinRequest(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.POST("/groups/:id/requests/:requestId/resolve", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		reqID, err := validator.ParamNum(c, "requestId")
		if err != nil {
			response.Error(c, err)
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		action, err := parseResolveAction(b)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.ResolveJoinRequest(c.Request.Context(), actor.FromGin(c), id, reqID, action)
		response.Result(c, r, err)
	})
	g.DELETE("/groups/:id/requests/:requestId", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		reqID, err := validator.ParamNum(c, "requestId")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CancelJoinRequest(c.Request.Context(), actor.FromGin(c), id, reqID)
		response.Result(c, r, err)
	})
	g.GET("/groups/:id/members", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.ListMembers(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PATCH("/groups/:id/members/:userId", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		userId, err := validator.Param(c, "userId")
		if err != nil {
			response.Error(c, err)
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		role, err := parseGroupRole(b)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.UpdateMemberRole(c.Request.Context(), actor.FromGin(c), id, userId, role)
		response.Result(c, r, err)
	})
	g.DELETE("/groups/:id/members/:userId", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		userId, err := validator.Param(c, "userId")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.RemoveMember(c.Request.Context(), actor.FromGin(c), id, userId)
		response.Result(c, r, err)
	})
	g.GET("/directory", func(c *gin.Context) {
		r, err := s.Directory(c.Request.Context(), actor.FromGin(c), c.Query("q"))
		response.Result(c, r, err)
	})
	g.GET("/users/:id/profile", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.Profile(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/users/:id/friend-status", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.FriendStatus(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/friends", func(c *gin.Context) {
		r, err := s.Friends(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.DELETE("/friends/:id", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.Unfriend(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/friend-requests", func(c *gin.Context) {
		r, err := s.FriendRequests(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/friend-requests", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SendFriendRequest(c.Request.Context(), actor.FromGin(c), jsval.Str(b.Val("userId")))
		response.Result(c, r, err)
	})
	g.POST("/friend-requests/:id/accept", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.AcceptFriendRequest(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.POST("/friend-requests/:id/reject", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.RejectFriendRequest(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.DELETE("/friend-requests/:id", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CancelFriendRequest(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/blocks", func(c *gin.Context) {
		r, err := s.Blocks(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/blocks", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.BlockUser(c.Request.Context(), actor.FromGin(c), jsval.Str(b.Val("userId")))
		response.Result(c, r, err)
	})
	g.DELETE("/blocks/:id", func(c *gin.Context) {
		id, err := validator.Param(c, "id")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.UnblockUser(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.GET("/groups/:id/chat-options", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.GroupChatOptions(c.Request.Context(), actor.FromGin(c), id)
		response.Result(c, r, err)
	})
	g.PUT("/groups/:id/chat-link", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		conv, err := parseIDNumber(b.Val("conversationId"))
		if err != nil || conv <= 0 {
			response.Error(c, apperr.BadRequest("Thiếu hoặc sai conversationId"))
			return
		}
		r, err := s.SetGroupChatLink(c.Request.Context(), actor.FromGin(c), id, conv, false)
		response.Result(c, r, err)
	})
	g.DELETE("/groups/:id/chat-link", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetGroupChatLink(c.Request.Context(), actor.FromGin(c), id, 0, true)
		response.Result(c, r, err)
	})
	g.PUT("/posts/:id/hide", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostHide(c.Request.Context(), actor.FromGin(c), id, true)
		response.Result(c, r, err)
	})
	g.DELETE("/posts/:id/hide", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		r, err := s.SetPostHide(c.Request.Context(), actor.FromGin(c), id, false)
		response.Result(c, r, err)
	})
	g.POST("/posts/:id/reports", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.ReportPost(c.Request.Context(), actor.FromGin(c), id, b)
		response.Result(c, r, err)
	})
	g.POST("/comments/:id/reports", func(c *gin.Context) {
		id, ok := postID(c)
		if !ok {
			return
		}
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.ReportComment(c.Request.Context(), actor.FromGin(c), id, b)
		response.Result(c, r, err)
	})
	// Gateway SelfAuth: token query hoặc Bearer; đặt ngoài nhóm RequireLogin.
	v1.GET("/newsfeed/media/:id/content", s.mediaGateway(false))
	v1.GET("/newsfeed/media/:id/thumbnail", s.mediaGateway(true))
}
