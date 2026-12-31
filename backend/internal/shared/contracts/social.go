package contracts

import (
	"context"
	"errors"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// FriendRelationPort - chủ: chat. Nguồn quan hệ bạn bè DUY NHẤT dùng chung Chat (chat_users / chat_friendships).
// Định danh là users.id UUID; adapter Chat tự ánh xạ sang chat_users.qs_user_id, KHÔNG tạo tài khoản/phiên/token Chat,
// KHÔNG cấp quyền Chat và KHÔNG tự kết bạn hàng loạt. Thiếu danh tính Chat -> ErrFriendUnavailable (không giả thành công).
type FriendRelationPort interface {
	Friends(ctx context.Context, actorID, companyID string) ([]FriendPerson, error)
	FriendRequests(ctx context.Context, actorID, companyID string) (incoming, outgoing []FriendPerson, err error)
	FriendStatus(ctx context.Context, actorID, companyID, targetID string) (string, error)
	SendFriendRequest(ctx context.Context, actorID, companyID, targetID string) (string, error)
	AcceptFriendRequest(ctx context.Context, actorID, companyID, targetID string) error
	RejectFriendRequest(ctx context.Context, actorID, companyID, targetID string) error
	CancelFriendRequest(ctx context.Context, actorID, companyID, targetID string) error
	Unfriend(ctx context.Context, actorID, companyID, targetID string) error
	Blocks(ctx context.Context, actorID, companyID string) ([]FriendPerson, error)
	Block(ctx context.Context, actorID, companyID, targetID string) error
	Unblock(ctx context.Context, actorID, companyID, targetID string) error
}

// FriendPerson: người trong quan hệ bạn bè (chỉ UUID users.id + tên hiển thị an toàn; không email/số điện thoại).
type FriendPerson struct {
	ID   string
	Name string
}

var (
	ErrFriendUnavailable     = errors.New("friend: chat identity unavailable")
	ErrFriendNotFound        = errors.New("friend: account not found")
	ErrFriendBlockedByOther  = errors.New("friend: blocked by other")
	ErrFriendBlockedBySelf   = errors.New("friend: blocked by self")
	ErrFriendRequestNotFound = errors.New("friend: request not found")
)

// ChatGroupLinkPort - chủ: chat. Chỉ xác nhận actor có quyền quản trị nhóm Chat (owner/admin) và nhóm đang hoạt động;
// Newsfeed giữ tham chiếu chat_conversation_id, không sửa thành viên/quyền Chat.
type ChatGroupLinkPort interface {
	ValidateChatGroupManager(ctx context.Context, a *actor.Actor, companyID string, conversationID int64) error
	ListManagedChatGroups(ctx context.Context, a *actor.Actor, companyID string) ([]ChatGroup, error)
}

// ChatGroup chỉ chứa dữ liệu tối thiểu để quản trị viên chọn nhóm có thể liên kết.
type ChatGroup struct {
	ID   string
	Name string
}

var (
	ErrChatGroupUnavailable = errors.New("chat group: unavailable")
	ErrChatGroupNotFound    = errors.New("chat group: not found")
	ErrChatGroupForbidden   = errors.New("chat group: forbidden")
)

// DirectoryPerson: allowlist hiển thị tối thiểu từ users (không email/số điện thoại/quyền/mật khẩu).
type DirectoryPerson struct {
	ID         string
	Name       string
	Username   string
	Department string
}

// DirectoryReader - chủ: users. Chỉ đọc allowlist người đang hoạt động trong một công ty.
type DirectoryReader interface {
	DirectoryPeople(ctx context.Context, companyID string) ([]DirectoryPerson, error)
	DirectoryUser(ctx context.Context, companyID, userID string) (*DirectoryPerson, error)
}

// HRProfileReader - chủ: hr. Chỉ trả chức danh + đơn vị (allowlist) cho người dùng đã gắn hồ sơ nhân sự;
// thiếu mapping -> chuỗi rỗng. Không đọc lương/PII hay kiểm quyền trang HR.
type HRProfileReader interface {
	DirectoryProfile(ctx context.Context, companyID, userID string) (jobTitle, orgUnit string, err error)
}

// NotificationInserter - chủ: notifications. Ghi 1 thông báo idempotent theo khoá dedupe (user_id + dedupe_key).
// Trả lỗi thật khi insert lỗi (khác lỗi trùng dedupe -> coi như đã giao); KHÔNG nuốt lỗi như Notifier.Notify cũ.
type NotificationInserter interface {
	CreateOnce(ctx context.Context, row *omap.Map) error
}

// NotificationGate - chủ: module nghiệp vụ (vd newsfeed). Kiểm tra một dòng notifications còn được người xem thấy không
// theo tenant + ACL hiện tại; false = ẩn khỏi danh sách và số chưa đọc. Lỗi database trả nguyên.
type NotificationGate interface {
	NotificationVisible(ctx context.Context, a *actor.Actor, n *omap.Map) (bool, error)
}
