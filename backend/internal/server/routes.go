package server

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/middleware"
	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/modules/assistant"
	"qspro-backend/internal/modules/auth"
	"qspro-backend/internal/modules/calendar"
	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/modules/chat"
	"qspro-backend/internal/modules/chat/realtime"
	"qspro-backend/internal/modules/companies"
	"qspro-backend/internal/modules/delivery"
	"qspro-backend/internal/modules/estimates"
	"qspro-backend/internal/modules/files"
	"qspro-backend/internal/modules/floorplan"
	"qspro-backend/internal/modules/hr"
	"qspro-backend/internal/modules/it"
	"qspro-backend/internal/modules/larkreport"
	"qspro-backend/internal/modules/marketing"
	"qspro-backend/internal/modules/materials"
	"qspro-backend/internal/modules/notifications"
	"qspro-backend/internal/modules/paintcolors"
	"qspro-backend/internal/modules/projects"
	"qspro-backend/internal/modules/purchasing"
	"qspro-backend/internal/modules/quotations"
	"qspro-backend/internal/modules/reports"
	"qspro-backend/internal/modules/requests"
	"qspro-backend/internal/modules/sales"
	"qspro-backend/internal/modules/settings"
	"qspro-backend/internal/modules/system"
	"qspro-backend/internal/modules/takeoff"
	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/modules/workbench"
	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/platform/mailer"
	"qspro-backend/internal/platform/objstore"
	"qspro-backend/internal/platform/webpush"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/response"
)

// Module: mẫu chung của một module nghiệp vụ (internal/modules/<tên>).
//   - RegisterRPC:    đăng ký các hàm /api/:fn (tên + quyền giữ nguyên như REGISTRY của Node)
//   - RegisterRoutes: gắn route REST dưới /api/v1 (group đã có Auth + Tenant; quyền gắn theo từng route)
type Module interface {
	RegisterRPC(reg *rpc.Registry)
	RegisterRoutes(v1 *gin.RouterGroup)
}

// RootModule: module có thêm route LẺ ở gốc (không nằm dưới /api), vd /export/san-pham, /upload/file, /media.
// root đã có Auth + Tenant như v1 (trừ route công khai trong publicRoot: không tra phiên); đường dẫn giữ nguyên như server Node.
type RootModule interface {
	RegisterRoot(root *gin.RouterGroup)
}

// publicRoot: route lẻ không cần đăng nhập của server/index.js (635-646, 797-829).
var publicRoot = map[string]bool{
	"/media":                          true,
	"/mau-nhap-thiet-bi-ve-sinh.xlsx": true,
	"/mau-nhap-cong-tac-o-cam.xlsx":   true,
	"/mau-nhap-son-nuoc.xlsx":         true,
}

func (s *Server) routes() {
	d, e := s.deps, s.engine

	e.GET("/healthz", func(c *gin.Context) {
		response.JSON(c, 200, struct {
			OK bool `json:"ok"`
		}{true})
	})

	// Cổng tương thích với giao diện hiện tại
	e.POST("/api/:fn", d.Reg.Handle(d.Sessions, d.Cfg.AppVer))

	// REST: xác định người đăng nhập + ngữ cảnh công ty cho mọi route; chặn theo quyền ở từng route
	// (middleware.RequireLogin / RequireAdmin / RequireSuper).
	// AppVer đứng đầu: mọi response REST (kể cả 401/403) có x-app-ver như cổng /api/:fn (M1.1).
	v1 := e.Group("/api/v1", middleware.AppVer(d.Cfg.AppVer), middleware.Auth(d.Sessions), middleware.Tenant())
	// Route lẻ: /media và 3 file mẫu là CÔNG KHAI ở Node (không gọi actorOf_) nên không tra phiên đăng nhập
	// (không đụng database, không ghi log lỗi phiên); các route còn lại tra như v1.
	rootAuth := middleware.Auth(d.Sessions)
	root := e.Group("", func(c *gin.Context) {
		if !publicRoot[c.FullPath()] {
			rootAuth(c)
		}
	}, middleware.Tenant())

	// File tĩnh nhúng (thay cho public/ của app Node): logo của server, spec + file mẫu của module
	s.addAsset("/logo.svg", logoSVG)
	for _, m := range s.modules() {
		m.RegisterRPC(d.Reg)
		m.RegisterRoutes(v1)
		if rm, ok := m.(RootModule); ok {
			rm.RegisterRoot(root)
		}
		if am, ok := m.(AssetModule); ok {
			for p, b := range am.Assets() {
				s.addAsset(p, b)
			}
		}
	}

	// Tài liệu API: dựng SAU khi mọi module đã đăng ký (đọc registry + bảng route REST)
	s.swaggerOn = s.mountSwagger()
}

// modules: NƠI DUY NHẤT tạo và nối các module nghiệp vụ.
//
// ═══════════════════ MODULE WIRING - BẮT ĐẦU ═══════════════════
// Thứ tự dựng theo ARCHITECTURE mục 11.2. Phụ thuộc chéo truyền qua Deps bằng interface của gói contracts;
// vòng auth <-> users <-> companies cắt bằng đúng hai setter trên users.
// Các gói module KHÔNG import lẫn nhau.
func (s *Server) modules() []Module {
	d := s.deps

	sys := system.New(system.Deps{DB: d.DB, Cfg: d.Cfg})

	// Phân quyền 3 cấp (N21): accessSvc cài contracts.AccessChecker (Module > Tab > Thao tác) và contracts.AccessGranter,
	// không gọi module khác; dựng đầu tiên để module nào cần kiểm quyền chi tiết nhận qua Deps (Access: users - perms admin /
	// subadmin cấp không vượt quyền người cấp + cắt quyền nhân viên khi xoá / hạ admin, subadmin + subadmin chỉ quản lý nhân
	// viên không vượt quyền mình (CheckUserWithin) và ghim người cấp khi tạo / sửa nhân viên (PinGrantedBy); sales, delivery, hr, it, chat, purchasing và các
	// module QS - projects, takeoff, estimates, quotations, materials)
	accessSvc := access.New(access.Deps{DB: d.DB, Cfg: d.Cfg})
	// HR dựng trước users: subadmin không quản lý tài khoản có vai trò HR cao hơn mình (HR: contracts.HRRoleReader, M14.7)
	hrSvc := hr.New(hr.Deps{DB: d.DB, Cfg: d.Cfg, Access: accessSvc})

	usersSvc := users.New(users.Deps{DB: d.DB, Cfg: d.Cfg, Access: accessSvc, HR: hrSvc})
	// notifications dựng trước companies: nhắc gia hạn (M17.3) lấy admin đang hoạt động qua Admins
	notifSvc := notifications.New(notifications.Deps{DB: d.DB, Cfg: d.Cfg, Users: usersSvc, Auditor: usersSvc, Access: accessSvc})
	// Ceiling, DezonShare: đăng ký tự phục vụ đặt trần quyền + chia sẻ dữ liệu Dezon theo gói hạng mục (Quản trị Dezon Pro) qua module access
	compSvc := companies.New(companies.Deps{DB: d.DB, Cfg: d.Cfg, UserCreator: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc,
		Admins: notifSvc, Ceiling: accessSvc, DezonShare: accessSvc, SupplierAssigner: accessSvc})
	authSvc := auth.New(auth.Deps{DB: d.DB, Cfg: d.Cfg, Users: usersSvc, UserFormatter: usersSvc, Auditor: usersSvc, Companies: compSvc})
	usersSvc.SetCompanyReader(compSvc)
	usersSvc.SetSessionInvalidator(authSvc)
	// cổng /api/:fn và REST nhận ra người đăng nhập qua auth
	d.Sessions.Set(authSvc)

	catSvc := categories.New(categories.Deps{})
	filesSvc := files.New(files.Deps{Cfg: d.Cfg})
	matSvc := materials.New(materials.Deps{DuyetDelay: time.Minute, DB: d.DB, Cfg: d.Cfg, Auditor: usersSvc, Users: usersSvc, UserFmt: usersSvc,
		Notifier: notifSvc, Admins: notifSvc, Uploader: d.Storage, Access: accessSvc, Share: accessSvc, ProductScope: accessSvc})
	// estimates dựng trước takeoff (không phụ thuộc takeoff): takeoff đọc thư viện công tác (WorkItems) để tìm người tạo công tác
	// nguồn của dòng bóc tách (quyền theo người tạo)
	estSvc := estimates.New(estimates.Deps{DB: d.DB, Cfg: d.Cfg, Perms: matSvc, Auditor: usersSvc, Access: accessSvc})
	takeoffSvc := takeoff.New(takeoff.Deps{DB: d.DB, Cfg: d.Cfg, Perms: matSvc, Saver: matSvc.Saver(), Approval: matSvc, Access: accessSvc,
		WorkItems: estSvc, Share: accessSvc, CompanyTypes: accessSvc, Notifier: notifSvc,
		OwnSuppliers: matSvc}) // N67: phiếu ghi danh của nhà cung cấp; N68: nhà cung cấp của chính công ty
	// projects đọc thư viện công tác (WorkItems) để cắt / điền giá Phần thô theo người tạo
	projSvc := projects.New(projects.Deps{DB: d.DB, Cfg: d.Cfg, Catalog: matSvc, Lines: takeoffSvc, Users: usersSvc, UserFmt: usersSvc,
		Notifier: notifSvc, Admins: notifSvc, Files: d.Storage, Access: accessSvc, WorkItems: estSvc, Share: accessSvc})
	takeoffSvc.SetSharedOpener(projSvc) // dự án Dezon được chia sẻ: chỉ xem (projects dựng sau takeoff)
	// N68: duyệt phiếu thêm nhà cung cấp -> ghi nccThem của dự án đích
	takeoffSvc.SetProjectSuppliers(projSvc)
	quoteSvc := quotations.New(quotations.Deps{DB: d.DB, Cfg: d.Cfg, Lines: takeoffSvc, Projects: projSvc, Media: filesSvc,
		Files: d.Storage, Access: accessSvc, Share: accessSvc, Shared: projSvc})
	// purchasing đọc danh mục (Catalog) + thư viện công tác (WorkItems) để tìm người tạo nguồn của dòng mua hàng (quyền theo người
	// tạo; nil = ẩn giá dòng cần tra nguồn đó)
	purchSvc := purchasing.New(purchasing.Deps{DB: d.DB, Cfg: d.Cfg, PurchaseNotifier: notifSvc, Notifier: notifSvc,
		Users: usersSvc, Auditor: usersSvc, Access: accessSvc, Catalog: matSvc, WorkItems: estSvc, Lines: takeoffSvc, Projects: projSvc,
		Shared: projSvc})
	reportsSvc := reports.New(reports.Deps{DB: d.DB, Cfg: d.Cfg})
	// Kinh doanh -> Quản lý thiết kế / Quản lý dự án: khách gửi tới phòng nào thì có dự án triển khai ở trang phòng đó (DeliveryFromLead)
	delivSvc := delivery.New(delivery.Deps{DB: d.DB, Cfg: d.Cfg, Projects: projSvc, Access: accessSvc})
	gc := geminiClient(d.Cfg) // 1 client Gemini dùng chung cho Kinh doanh và Dezbot QS; nil = chưa đặt GEMINI_API_KEY
	salesSvc := sales.New(sales.Deps{DB: d.DB, Cfg: d.Cfg, Users: usersSvc, UserFmt: usersSvc, Lines: takeoffSvc, Projects: projSvc,
		Delivery: delivSvc, Notifier: notifSvc, AI: salesAI(gc), Files: d.Storage, Access: accessSvc})
	// Dezbot QS (N54, CHỈ ĐỌC): đọc dữ liệu mọi tab QS qua hàm "...For" / cổng xem đã cắt theo quyền của người hỏi
	asstSvc := assistant.New(assistant.Deps{Access: accessSvc, Share: accessSvc, Projects: projSvc, ProjectList: projSvc, ProjectData: projSvc,
		EditRequests: projSvc, Lines: takeoffSvc, Cover: quoteSvc, Purchases: purchSvc, Products: matSvc.CachedViewer(), ProductInfo: matSvc,
		ImportDrafts: matSvc, WorkItems: estSvc, WorkHistory: estSvc, Company: compSvc, AI: assistantAI(gc)})
	// đổi họ tên tài khoản -> tên người phụ trách đã lưu ở Kinh doanh đổi theo (users dựng trước sales nên nối bằng setter)
	usersSvc.SetRenameListener(salesSvc)
	projSvc.SetLeadScoper(salesSvc) // N25: kdOptions chỉ còn mục của khách trong phạm vi (sales dựng sau projects)
	// N25: subadmin bị giới hạn khách hàng - tài khoản mình tạo nhận phạm vi của mình, chỉ quản lý tài khoản trong phạm vi
	usersSvc.SetLeadScopeManager(salesSvc)
	accessSvc.SetLeadScopeManager(salesSvc) // N25: subadmin bị giới hạn không phân quyền N21 cho tài khoản rộng hơn mình
	// Chat (tài khoản theo số điện thoại / email, hoặc gắn tài khoản Dezon Pro: POST /chat/auth/dezon đọc users qua Users / UserFmt, quyền vào Chat qua Access). Gateway WebSocket một tiến trình (realtime.Hub)
	// hỏi nghiệp vụ qua chatSvc (Backend) và chatSvc đẩy tin qua hub (Gateway): vòng này cắt bằng SetGateway.
	// Tắt server: hub báo client "reconnect" + đóng TRƯỚC http.Server.Shutdown (không theo dõi kết nối đã hijack);
	// bộ chạy phân phối + worker push dừng SAU, khi request REST đang dở đã xong (tin hệ thống của chúng vẫn phân phối + push).
	chatSvc := chat.New(chat.Deps{DB: d.DB, Cfg: d.Cfg, Mail: chatMail(d.Cfg), Push: chatPush(d.Cfg),
		Media: chatMedia(d.Cfg, s), Users: usersSvc, Access: accessSvc})
	chatHub := realtime.NewHub(realtime.Options{Backend: chatSvc, OriginPatterns: wsOrigins(d.Cfg.CORSOrigins)})
	chatSvc.SetGateway(chatHub)
	s.OnShutdownFirst(chatHub.Drain) // chỉ đóng kết nối; bộ chạy phân phối dừng trong chatSvc.Shutdown (sau HTTP)
	s.OnShutdown(chatSvc.Shutdown)
	s.chatSched = chatSvc.StartScheduler // worker tin hẹn giờ: cmd/api bật qua Server.StartChatScheduler
	// cài đặt mặc định toàn hệ thống (super lưu, mọi tài khoản đăng nhập đọc); access kiểm chia sẻ Dezon của gói công ty mới
	settingsSvc := settings.New(settings.Deps{DB: d.DB, Cfg: d.Cfg, ShareCheck: accessSvc})
	// đăng ký tự phục vụ lấy gói công ty mới theo hạng mục (newCompany.theoLoai) từ mặc định hệ thống
	compSvc.SetNewCompanyDefaulter(settingsSvc)
	// chia sẻ Dezon mặc định theo loại công ty = trần áp ngay cho mọi công ty thuộc loại (công ty chỉ chỉnh hẹp hơn)
	accessSvc.SetNewCompanyDefaulter(settingsSvc)
	// vai trò tự tạo theo loại công ty: access nhận cả loại công ty do quản trị hệ thống tự thêm (settings)
	accessSvc.SetCompanyTypeChecker(settingsSvc)
	// IT: yêu cầu hỗ trợ + thiết bị; báo người được giao qua Notifier, ảnh đính kèm lưu vào kho file
	itSvc := it.New(it.Deps{DB: d.DB, Cfg: d.Cfg, Users: usersSvc, UserFmt: usersSvc, Notifier: notifSvc, Uploader: d.Storage, Access: accessSvc})
	// Mặt bằng (Kinh doanh): thư viện nội thất + mặt bằng mẫu dùng chung trong công ty
	fpSvc := floorplan.New(floorplan.Deps{DB: d.DB, Files: d.Storage, Access: accessSvc})
	// Bảng màu sơn theo hãng (bộ chọn màu ở Bóc tách), dùng chung trong công ty; Share: phần kho Dezon chỉ định cho công ty nhà cung cấp
	paintSvc := paintcolors.New(paintcolors.Deps{DB: d.DB, Share: accessSvc})
	// Lịch: sự kiện + khách mời của công ty, kèm lịch hẹn Kinh doanh của người xem (Sales: contracts.CalendarAppointmentSource);
	// tab Nhiệm vụ gom việc của Kinh doanh + Dự án triển khai (Tasks: contracts.CalendarTaskSource)
	calSvc := calendar.New(calendar.Deps{DB: d.DB, Access: accessSvc, Sales: salesSvc,
		Tasks: []contracts.CalendarTaskSource{salesSvc, delivSvc}})
	// Marketing: lead giao việc làm nội dung cho thành viên (tab Nhiệm vụ của trang Marketing), báo chuông qua Notifier
	mktSvc := marketing.New(marketing.Deps{DB: d.DB, Access: accessSvc, Notifier: notifSvc, Leads: salesSvc, Auditor: usersSvc})
	// Kênh thông báo Lark theo lịch (N26, chỉ super): tự đọc dự án / sản phẩm / nhà cung ứng / báo giá của từng công ty
	// qua database (ContentRepo), không gọi module khác
	larkSvc := larkreport.New(larkreport.Deps{DB: d.DB, AppURL: d.Cfg.AppURL, Access: accessSvc, Share: accessSvc})
	// Đổi tên đăng nhập (admin sửa / super chuyển công ty / super đổi mã công ty): dữ liệu lưu tên đăng nhập làm khoá đổi theo
	// trong cùng transaction (luật ẩn giá theo người tạo, dự án của mình, nháp nhập, phiếu IT, người phụ trách...).
	// delivery chưa cài UsernameRenamer: thêm delivSvc vào đây khi có.
	for _, r := range []contracts.UsernameRenamer{matSvc, estSvc, projSvc, itSvc, salesSvc} {
		usersSvc.AddUsernameRenamer(r)
	}
	compSvc.SetUsernameCascader(usersSvc)
	compSvc.SetCatalogCacheClearer(matSvc)
	// Vai trò tự tạo + kéo thả tài khoản giữa công ty / vai trò (chỉ super): users đọc cấp gốc của vai trò và xoá phân quyền
	// riêng ở công ty cũ khi tài khoản rời công ty, qua module access.
	usersSvc.SetCustomRoleReader(accessSvc)
	usersSvc.SetUserAccessDropper(accessSvc)
	usersSvc.SetStaffRoleChecker(accessSvc)
	usersSvc.SetRoleCompanyChecker(accessSvc) // vai trò chỉ gắn được ở công ty có loại thuộc loại công ty của vai trò
	// Bàn làm việc đọc qua module sở hữu; quyền cùng tenant/phạm vi được kiểm tại từng nguồn.
	wbSvc := workbench.New(workbench.Deps{
		DB: d.DB, Cfg: d.Cfg, Access: accessSvc, Companies: compSvc, HRRequestWriter: hrSvc, HRRequests: hrSvc, Departments: hrSvc, PreferencesReady: true,
		Providers: map[string]contracts.WorkbenchReadFunc{
			"sales":    salesSvc.WorkbenchTasks,
			"delivery": delivSvc.WorkbenchTasks, "it": itSvc.WorkbenchTasks,
			"marketing": mktSvc.WorkbenchTasks, "marketingReview": mktSvc.WorkbenchReview,
			"purchasing": purchSvc.WorkbenchApprovals, "qs": projSvc.WorkbenchApprovals,
			"notifications": notifSvc.WorkbenchNotifications, "hrAttendance": hrSvc.WorkbenchAttendance,
			"hrRequests": hrSvc.WorkbenchRequests, "hrApprovals": hrSvc.WorkbenchApprovals,
		},
	})
	reqSvc := requests.New(requests.Deps{DB: d.DB, Cfg: d.Cfg, Access: accessSvc, Companies: compSvc, Auditor: usersSvc})
	// job nền (cmd/api/main.go) lấy qua Server.Reports() / Server.Expiry() / Server.Lark()
	s.reports = reportsSvc
	s.expiry = compSvc
	s.lark = larkSvc

	return []Module{
		sys,
		usersSvc, compSvc, authSvc, notifSvc, catSvc, filesSvc, matSvc, takeoffSvc, projSvc, quoteSvc, estSvc, purchSvc, reportsSvc, salesSvc, delivSvc, chatSvc, hrSvc, settingsSvc, itSvc, accessSvc, larkSvc, fpSvc, paintSvc, calSvc, asstSvc, mktSvc, wbSvc, reqSvc,
	}
}

// ═══════════════════ MODULE WIRING - KẾT THÚC ═══════════════════

// chatMail: client SMTP gửi mã OTP khi đăng nhập chat bằng email; chưa đặt SMTP_HOST hoặc cấu hình sai -> nil (mã OTP
// email ghi vào log server, ghi 1 dòng log). Trả interface nil thật như chatPush.
func chatMail(cfg *config.Config) chat.MailSender {
	if cfg.SMTPHost == "" {
		logger.Info("chat", "email chat tắt: chưa đặt SMTP_HOST, mã OTP email ghi vào log")
		return nil
	}
	c, err := mailer.New(mailer.Config{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword,
		From: cfg.SMTPFrom})
	if err != nil {
		logger.Error("chat", "email chat tắt (mã OTP email ghi vào log):", err.Error())
		return nil
	}
	return c
}

// geminiClient: client Gemini dựng 1 lần khi đặt GEMINI_API_KEY; không có hoặc lỗi -> nil (ghi 1 dòng log, không ghi khoá).
func geminiClient(cfg *config.Config) *gemini.Client {
	if cfg.GeminiAPIKey == "" {
		logger.Info("gemini", "Gemini tắt: chưa đặt GEMINI_API_KEY (Kinh doanh dùng gợi ý theo quy tắc, Dezbot QS báo chưa bật)")
		return nil
	}
	c, err := gemini.New(gemini.Config{APIKey: cfg.GeminiAPIKey, Model: cfg.GeminiModel})
	if err != nil {
		logger.Error("gemini", "Gemini tắt:", err.Error())
		return nil
	}
	return c
}

// salesAI: client Gemini cho phân tích khách hàng Kinh doanh; gc nil -> nil (gợi ý theo quy tắc).
// Trả interface nil thật như chatPush.
func salesAI(gc *gemini.Client) sales.AIClient {
	if gc == nil {
		return nil
	}
	return gc
}

// assistantAI: client Gemini cho Dezbot QS; gc nil -> interface nil thật (503 "Chưa cấu hình Gemini").
func assistantAI(gc *gemini.Client) assistant.AIClient {
	if gc == nil {
		return nil
	}
	return gc
}

// chatPush: client Web Push của chat khi đủ 3 biến CHAT_VAPID_*; thiếu hoặc khoá sai -> nil (tắt push, ghi 1 dòng log).
// Trả interface nil thật (không phải *webpush.Client nil) để chat.Service nhận đúng là "tắt".
func chatPush(cfg *config.Config) chat.PushSender {
	pub, priv, sub := cfg.ChatVAPIDPublic, cfg.ChatVAPIDPrivate, cfg.ChatVAPIDSubject
	if pub == "" && priv == "" && sub == "" {
		logger.Info("chat", "push chat tắt: chưa đặt CHAT_VAPID_PUBLIC_KEY / CHAT_VAPID_PRIVATE_KEY / CHAT_VAPID_SUBJECT (sinh khoá: go run ./cmd/vapid)")
		return nil
	}
	if pub == "" || priv == "" || sub == "" {
		logger.Error("chat", "push chat tắt: phải đặt đủ cả 3 biến CHAT_VAPID_PUBLIC_KEY, CHAT_VAPID_PRIVATE_KEY, CHAT_VAPID_SUBJECT")
		return nil
	}
	c, err := webpush.New(webpush.Options{PublicKey: pub, PrivateKey: priv, Subject: sub})
	if err != nil {
		logger.Error("chat", "push chat tắt:", err.Error())
		return nil
	}
	return c
}

// chatMedia: kho tệp chat (MinIO / S3) khi đặt CHAT_S3_ENDPOINT; thiếu khoá hoặc cấu hình sai -> nil (route tệp trả
// MEDIA_DISABLED, ghi 1 dòng log). Bucket kiểm / tạo ở nền (Ready), dừng thử lại khi server tắt. Trả interface nil thật.
func chatMedia(cfg *config.Config, s *Server) chat.MediaStore {
	if cfg.ChatS3Endpoint == "" {
		logger.Info("chat", "tệp chat tắt: chưa đặt CHAT_S3_ENDPOINT")
		return nil
	}
	if cfg.ChatS3AccessKey == "" || cfg.ChatS3SecretKey == "" {
		logger.Error("chat", "tệp chat tắt: phải đặt CHAT_S3_ACCESS_KEY và CHAT_S3_SECRET_KEY khi có CHAT_S3_ENDPOINT")
		return nil
	}
	c, err := objstore.New(objstore.Config{Endpoint: cfg.ChatS3Endpoint, PublicURL: cfg.ChatS3PublicURL, AccessKey: cfg.ChatS3AccessKey,
		SecretKey: cfg.ChatS3SecretKey, Bucket: cfg.ChatS3Bucket, Region: cfg.ChatS3Region})
	if err != nil {
		logger.Error("chat", "tệp chat tắt:", err.Error())
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.Start(ctx)
	s.OnShutdown(func(context.Context) { cancel() })
	return c
}

var _ chat.MediaStore = (*objstore.Client)(nil)

// wsOrigins: OriginPatterns của gateway chat = host (bỏ scheme) của CORS_ORIGINS - trang ở origin khác API (giao diện
// React) được mở WebSocket; cùng host với API luôn được phép. CORS so khớp nguyên chuỗi nên ký tự đặc biệt của
// path.Match ([ ] * ? \, vd "[::1]:5199") được thoát; riêng "*" giữ nguyên = mọi origin, như CORS.
func wsOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, o := range origins {
		o = strings.TrimSpace(o)
		if o == "*" {
			out = append(out, o)
			continue
		}
		if i := strings.Index(o, "://"); i >= 0 {
			o = o[i+3:]
		}
		o = strings.TrimRight(o, "/")
		if o == "" {
			continue
		}
		var b strings.Builder
		for _, r := range o {
			if strings.ContainsRune(`[]*?\`, r) {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		out = append(out, b.String())
	}
	return out
}
