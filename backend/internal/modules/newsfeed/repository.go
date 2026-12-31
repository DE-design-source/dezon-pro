package newsfeed

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho dữ liệu Newsfeed. Mọi lệnh chạy trong công ty đang làm việc (bảng nf_* thuộc TenantTables;
// bảng con lọc công ty qua dòng cha; tên bảng / cột tiếng Việt, db-map.json dịch sang tiếng Anh).
type Repository interface {
	// GetPost: 1 bài viết theo id trong công ty (kể cả đã xoá mềm); nil = không có. lock = khoá dòng tới hết transaction.
	GetPost(ctx context.Context, id float64, lock bool) (*omap.Map, error)
	// ListPosts: bài viết theo filter + sắp xếp, tối đa limit.
	ListPosts(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error)
	InsertPost(ctx context.Context, row *omap.Map) (*omap.Map, error)
	// UpdatePost: chỉ sửa khi id và phien_ban khớp; trả dòng sau khi sửa, nil nếu không khớp.
	UpdatePost(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error)

	GetIdempotency(ctx context.Context, actorID, operation, requestID string) (*omap.Map, error)
	InsertIdempotency(ctx context.Context, row *omap.Map) (*omap.Map, error)
	SetIdempotencyResult(ctx context.Context, id, resultID any) error

	// Nhóm: thành viên đang hoạt động của nhóm đang active.
	ActiveGroupForMember(ctx context.Context, groupID float64, userID string) (bool, error)
	ActiveGroupIDs(ctx context.Context, userID string) ([]string, error)
	GetGroup(ctx context.Context, id float64, lock bool) (*omap.Map, error)
	ListGroups(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error)
	InsertGroup(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateGroup(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error)
	GetMembership(ctx context.Context, groupID float64, userID string, lock bool) (*omap.Map, error)
	ListMemberships(ctx context.Context, groupID float64, order string) ([]*omap.Map, error)
	MembershipsOfUser(ctx context.Context, userID string) ([]*omap.Map, error)
	PendingRequestsOfUser(ctx context.Context, userID string) ([]*omap.Map, error)
	InsertMembership(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateMembership(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error)
	GetJoinRequest(ctx context.Context, id float64, lock bool) (*omap.Map, error)
	FindPendingRequest(ctx context.Context, groupID float64, requesterID string, lock bool) (*omap.Map, error)
	HasRejectedJoinRequest(ctx context.Context, groupID float64, requesterID string) (bool, error)
	ListJoinRequests(ctx context.Context, groupID float64, filter, order string, limit int) ([]*omap.Map, error)
	InsertJoinRequest(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateJoinRequest(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error)

	// Media private: dòng media thuộc công ty; quan hệ gắn bài viết (bảng con).
	InsertMedia(ctx context.Context, row *omap.Map) (*omap.Map, error)
	GetMedia(ctx context.Context, id float64) (*omap.Map, error)
	MediaByIDs(ctx context.Context, ids []float64) ([]*omap.Map, error)
	PostMedia(ctx context.Context, postIDs []float64) ([]*omap.Map, error)
	MediaPostIDs(ctx context.Context, mediaID float64) ([]float64, error)
	MediaCommentIDs(ctx context.Context, mediaID float64) ([]float64, error)
	AttachPostMedia(ctx context.Context, rows []*omap.Map) error
	RemovePostMedia(ctx context.Context, postID float64) error

	// Lưu bài / theo dõi tác giả.
	InsertHide(ctx context.Context, postID float64, userID, now string) error
	RemoveHide(ctx context.Context, postID float64, userID string) error
	HiddenPostIDs(ctx context.Context, userID string) ([]string, error)
	FindOpenPostReport(ctx context.Context, postID float64, reporterID string) (*omap.Map, error)
	FindOpenCommentReport(ctx context.Context, commentID float64, reporterID string) (*omap.Map, error)
	InsertReport(ctx context.Context, row *omap.Map) (*omap.Map, error)
	InsertSave(ctx context.Context, postID float64, userID, now string) error
	RemoveSave(ctx context.Context, postID float64, userID string) error
	SavedPostIDs(ctx context.Context, userID string) ([]string, error)
	InsertOutbox(ctx context.Context, row *omap.Map) error
	PendingOutbox(ctx context.Context, limit int, now string, allTenants bool) ([]*omap.Map, error)
	UpdateOutbox(ctx context.Context, id float64, patch *omap.Map, allTenants bool) error
	InsertFollow(ctx context.Context, followerID, followingID, now string) error
	RemoveFollow(ctx context.Context, followerID, followingID string) error
	FollowingIDs(ctx context.Context, followerID string) ([]string, error)

	// Bình luận và cảm xúc.
	GetComment(ctx context.Context, id float64, lock bool) (*omap.Map, error)
	ListComments(ctx context.Context, filter, order string, limit int) ([]*omap.Map, error)
	CommentCount(ctx context.Context, postID float64) (int, error)
	CommentCounts(ctx context.Context, postIDs []float64) (map[string]int, error)
	InsertComment(ctx context.Context, row *omap.Map) (*omap.Map, error)
	UpdateComment(ctx context.Context, id float64, version int, patch *omap.Map) (*omap.Map, error)
	CommentMedia(ctx context.Context, commentIDs []float64) ([]*omap.Map, error)
	AttachCommentMedia(ctx context.Context, rows []*omap.Map) error
	RemoveCommentMedia(ctx context.Context, commentID float64) error
	PostReactions(ctx context.Context, postIDs []float64) ([]*omap.Map, error)
	CommentReactions(ctx context.Context, commentIDs []float64) ([]*omap.Map, error)
	SetPostReaction(ctx context.Context, postID float64, userID, kind, now string) error
	RemovePostReaction(ctx context.Context, postID float64, userID string) error
	SetCommentReaction(ctx context.Context, commentID float64, userID, kind, now string) error
	RemoveCommentReaction(ctx context.Context, commentID float64, userID string) error
}
