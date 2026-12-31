package newsfeed

import (
	"context"
	"sync"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/tenant"
)

// Deps: do internal/server/routes.go truyền vào.
type Deps struct {
	DB          *database.DB                   // chỉ cho NewRepository và transaction
	Repo        Repository                     // test truyền repo giả; nil -> NewRepository(DB)
	Cfg         *config.Config                 // NewsfeedTenants (feature flag theo công ty) + giới hạn media
	Access      contracts.AccessChecker        // Can(ctx, a, "newsfeed", "tintuc", action); nil = chỉ super
	Users       contracts.UserReader           // tên hiển thị tác giả / kiểm tài khoản media token; nil = dùng actor
	Sessions    contracts.SessionChecker       // kiểm phiên đăng nhập (sid) của token media; nil = từ chối token
	Directory   contracts.DirectoryReader      // allowlist người dùng cùng công ty (bạn bè, hồ sơ)
	HRDirectory contracts.HRProfileReader      // chức danh/đơn vị tối thiểu nếu có hồ sơ HR
	Friends     contracts.FriendRelationPort   // nguồn quan hệ bạn bè duy nhất của Chat
	ChatGroups  contracts.ChatGroupLinkPort    // kiểm quyền quản trị nhóm Chat khi link/unlink
	Notifier    contracts.NotificationInserter // ghi thông báo idempotent từ outbox
	Media       MediaStore                     // kho tệp riêng; nil -> LocalMediaStore(UPLOAD_DIR/.newsfeed-private)
	Now         func() time.Time               // nil -> time.Now
}

// Service: nghiệp vụ Newsfeed.
type Service struct {
	repo          Repository
	db            *database.DB
	cfg           *config.Config
	access        contracts.AccessChecker
	users         contracts.UserReader
	sessions      contracts.SessionChecker
	directory     contracts.DirectoryReader
	hrDirectory   contracts.HRProfileReader
	friends       contracts.FriendRelationPort
	chatGroups    contracts.ChatGroupLinkPort
	notifier      contracts.NotificationInserter
	outboxMu      sync.Mutex
	mediaStore    MediaStore
	mediaMaxImage int64
	mediaMaxVideo int64
	mediaTokenTTL time.Duration
	now           func() time.Time
}

// New tạo service.
func New(d Deps) *Service {
	repo := d.Repo
	if repo == nil {
		repo = NewRepository(d.DB)
	}
	now := d.Now
	if now == nil {
		now = time.Now
	}
	store := d.Media
	if store == nil {
		dir := ""
		if d.Cfg != nil {
			dir = d.Cfg.UploadDir
		}
		store = NewLocalMediaStore(dir)
	}
	maxImg, maxVid := int64(mediaMaxImageDefault), int64(mediaMaxVideoDefault)
	ttlMin := float64(mediaTokenDefaultMin)
	if d.Cfg != nil {
		if d.Cfg.NewsfeedMediaMaxImageMB > 0 {
			maxImg = int64(d.Cfg.NewsfeedMediaMaxImageMB * (1 << 20))
		}
		if d.Cfg.NewsfeedMediaMaxVideoMB > 0 {
			maxVid = int64(d.Cfg.NewsfeedMediaMaxVideoMB * (1 << 20))
		}
		if d.Cfg.NewsfeedMediaTokenMin > 0 {
			ttlMin = d.Cfg.NewsfeedMediaTokenMin
		}
	}
	return &Service{repo: repo, db: d.DB, cfg: d.Cfg, access: d.Access, users: d.Users, sessions: d.Sessions, directory: d.Directory,
		hrDirectory: d.HRDirectory, friends: d.Friends, chatGroups: d.ChatGroups, notifier: d.Notifier, mediaStore: store,
		mediaMaxImage: maxImg, mediaMaxVideo: maxVid, mediaTokenTTL: time.Duration(ttlMin * float64(time.Minute)), now: now}
}

// tx: ghi nhiều bảng trong 1 transaction. Repo giả trong test không có DB -> chạy thẳng.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.db == nil {
		return fn(ctx)
	}
	return s.db.Tx(ctx, fn)
}

func (s *Service) nowISO() string { return jsval.ToISOString(s.now()) }

func (s *Service) cursorSecret() string {
	if s.cfg != nil && s.cfg.AuthSecret != "" {
		return s.cfg.AuthSecret
	}
	return config.DefaultAuthSecret
}

// enabled: công ty có nằm trong danh sách bật Newsfeed không (rỗng = tắt; "*" = mọi công ty).
func (s *Service) enabled(companyID string) bool {
	if s.cfg == nil || companyID == "" {
		return false
	}
	for _, id := range s.cfg.NewsfeedTenants {
		if id == "*" || id == companyID {
			return true
		}
	}
	return false
}

func (s *Service) can(ctx context.Context, a *actor.Actor, action string) (bool, error) {
	if a.IsSuper() {
		return true, nil
	}
	if s.access == nil {
		return false, nil
	}
	return s.access.Can(ctx, a, Module, Tab, action)
}

// allow: kiểm actor + công ty + feature flag + quyền newsfeed/tintuc/<action>. Trả tenant id và uid.
func (s *Service) allow(ctx context.Context, a *actor.Actor, action string) (string, string, error) {
	if a == nil {
		return "", "", apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ct := jsval.Str(tenant.TenantID(ctx))
	if ct == "" {
		if a.IsSuper() {
			return "", "", apperr.BadRequest("Chọn công ty (Xem như công ty) để dùng Newsfeed")
		}
		return "", "", apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
	}
	if !s.enabled(ct) {
		return "", "", apperr.E(403, "Newsfeed chưa bật cho công ty này", CodeDisabled)
	}
	ok, err := s.can(ctx, a, action)
	if err != nil {
		return "", "", err
	}
	if !ok {
		return "", "", apperr.Forbidden("Tài khoản không có quyền " + actionLabel[action] + " bài viết ở Newsfeed")
	}
	uid := jsval.Str(a.UID)
	if uid == "" {
		return "", "", apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	return ct, uid, nil
}

func (s *Service) authorName(ctx context.Context, a *actor.Actor) (string, error) {
	if s.users != nil && a != nil {
		row, err := s.users.GetByID(ctx, a.UID)
		if err != nil {
			return "", err
		}
		if row != nil {
			if n := displayName(row); n != "" {
				return n, nil
			}
		}
	}
	return actorName(a), nil
}
