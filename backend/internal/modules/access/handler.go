package access

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

const tag = "Phân quyền"

// RegisterRPC: không có hàm /api/:fn, chỉ khai route chỉ bản Go.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	grantsField := rpc.GoField{Name: "grants", In: "body", Type: "object",
		Desc: `{"<module>": {"<tab>" | "*": ["view","create","edit","delete","approve","export"], ` +
			`"!": {"<tab>": {"<mục nhỏ>": ["view","edit"]}}}} ("!" = mục nhỏ BỊ BỎ, bỏ view = bỏ luôn edit; module không gửi "!" thì giữ ` +
			`danh sách đang lưu, gửi {} = bỏ hết danh sách); null = xoá (về cách cũ)`}
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessCatalog", Method: "GET", Path: "/access/catalog", Perm: rpc.Login, Tag: tag,
		Summary: "Danh mục quyền Module > Tab > Thao tác -> {actions: [{key, label}], modules: [{key, label, " +
			"tabs: [{key, label, actions, items?: [{key, label, group?, actions, secure?}]}]}]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessMe", Method: "GET", Path: "/access/me", Perm: rpc.Login, Tag: tag,
		Summary: "Quyền thực của tài khoản đang đăng nhập -> {grants, grantable} (grantable: super = mọi quyền, admin và Admin (subadmin) = quyền của mình, nhân viên = {}); " +
			"module có mục nhỏ bị bỏ thì kèm khoá \"!\" {tab: {mục: [thao tác]}}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessMyDesigners", Method: "GET", Path: "/access/me/designers", Perm: rpc.Login, Tag: tag,
		Summary: "Đơn vị thiết kế của tài khoản nhà cung cấp đang đăng nhập (phiếu IT #115) -> {supplierAccount, suppliers: [nhà cung cấp đã mở], " +
			"kts: [tên chọn thêm], studio: [tên chọn thêm]}; tài khoản khác: supplierAccount = false, mảng rỗng",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessSetMyDesigners", Method: "PUT", Path: "/access/me/designers", Perm: rpc.Login, Tag: tag,
		Summary: "Ghi đè danh sách kiến trúc sư / studio chọn thêm của tài khoản nhà cung cấp đang đăng nhập (tài khoản khác 403) -> như GET",
		Fields: []rpc.GoField{
			{Name: "kts", In: "body", Type: "array", Desc: "tên kiến trúc sư (null / thiếu = [])"},
			{Name: "studio", In: "body", Type: "array", Desc: "tên studio / công ty thiết kế (null / thiếu = [])"},
		},
	})
	roleGrantsField := rpc.GoField{Name: "grants", In: "body", Type: "object",
		Desc: `cùng dạng grants của PUT /users/:id/access (null / thiếu = không quyền nào); module không gửi "!" thì giữ danh sách đang lưu`}
	roleIDField := rpc.GoField{Name: "id", In: "path", Type: "string", Required: true, Desc: "id vai trò"}
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessRoles", Method: "GET", Path: "/access/roles", Perm: rpc.Super, Tag: tag,
		Summary: "Vai trò tự tạo (dùng chung mọi công ty) -> {roles: [{id, name, baseRole (admin | subadmin | staff), grants, sortOrder, " +
			"userIds: [id tài khoản đang theo vai trò]}]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessCreateRole", Method: "POST", Path: "/access/roles", Perm: rpc.Super, Tag: tag,
		Summary: "Tạo vai trò -> {role}. Tên trùng (không phân biệt hoa thường) -> 409; cấp gốc cố định sau khi tạo",
		Fields: []rpc.GoField{{Name: "name", In: "body", Type: "string", Required: true, Desc: "tên vai trò (tối đa 80 ký tự)"},
			{Name: "baseRole", In: "body", Type: "string", Required: true, Desc: "admin | subadmin | staff"}, roleGrantsField,
			{Name: "sortOrder", In: "body", Type: "number", Desc: "thứ tự hiển thị (thiếu = xếp cuối)"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessUpdateRole", Method: "PATCH", Path: "/access/roles/:id", Perm: rpc.Super, Tag: tag,
		Summary: "Sửa tên / quyền / thứ tự của vai trò (chỉ đụng khoá gửi lên; có hiệu lực ngay với mọi tài khoản theo vai trò) -> {role}. " +
			"baseRole khác cấp đang lưu -> 400",
		Fields: []rpc.GoField{roleIDField, {Name: "name", In: "body", Type: "string", Desc: "tên mới"}, roleGrantsField,
			{Name: "sortOrder", In: "body", Type: "number", Desc: "thứ tự hiển thị"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessDeleteRole", Method: "DELETE", Path: "/access/roles/:id", Perm: rpc.Super, Tag: tag,
		Summary: "Xoá vai trò -> {id}. Còn tài khoản theo vai trò -> 409",
		Fields:  []rpc.GoField{roleIDField},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessStaffRoles", Method: "GET", Path: "/access/staff-roles", Perm: rpc.Admin, Tag: tag,
		Summary: "Nhóm quyền phòng ban (vai trò tự tạo cấp Nhân viên) để quản trị công ty xếp nhân viên -> {roles: [{id, name, allowed}]}; " +
			"allowed = false khi vượt quyền của người xem",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "companyAccess", Method: "GET", Path: "/companies/:id/access", Perm: rpc.Super, Tag: tag,
		Summary: "Trần quyền của 1 công ty -> {grants: đã đặt | null (theo tính năng công ty), effective}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id công ty"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setCompanyAccess", Method: "PUT", Path: "/companies/:id/access", Perm: rpc.Super, Tag: tag,
		Summary: "Quản trị hệ thống đặt trần quyền của 1 công ty -> {grants, effective}",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id công ty"}, grantsField},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "userAccess", Method: "GET", Path: "/users/:id/access", Perm: rpc.Admin, Tag: tag,
		Summary: "Quyền của 1 tài khoản (admin: tài khoản cùng công ty; Admin (subadmin): nhân viên công ty mình và chính mình) -> " +
			"{grants: đã đặt | null (cách cũ), effective}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setUserAccess", Method: "PUT", Path: "/users/:id/access", Perm: rpc.Admin, Tag: tag,
		Summary: "Phân quyền 1 tài khoản -> {grants, effective}. Super: admin và nhân viên; admin: nhân viên công ty mình, " +
			"chỉ trong quyền của chính mình (mục nhỏ người phân quyền bị bỏ thì tự bỏ theo); Admin (subadmin): chỉ nhân viên công ty mình, trong quyền của mình, không đặt null; " +
			"không đặt cho tài khoản super",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"}, grantsField},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "userOwnerAccess", Method: "GET", Path: "/users/:id/owner-access", Perm: rpc.Admin, Tag: tag,
		Summary: "Quyền theo người tạo của 1 tài khoản (người xem; ai xem được như GET /users/:id/access) -> " +
			"{rules: [{ownerId, ownerName, fullName, denied: {\"<module>\": {\"<tab>\": {\"<mục>\": [\"view\"] | [\"edit\"]}}}}], " +
			"items: [{module, tab, key}] (các mục dùng được)}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản người xem"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setUserOwnerAccess", Method: "PUT", Path: "/users/:id/owner-access", Perm: rpc.Admin, Tag: tag,
		Summary: "Thay toàn bộ quyền theo người tạo của 1 tài khoản (người xem): bỏ Xem / Sửa từng mục trên các dòng do tài khoản chủ " +
			"(cùng công ty, khác người xem, không phải super) tạo; rules [] = xoá hết. Ai sửa được như PUT /users/:id/access -> như GET",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản người xem"},
			{Name: "rules", In: "body", Type: "array", Required: true,
				Desc: `[{"ownerId": "<id tài khoản chủ>", "denied": {"qs": {"sanpham": {"gia_ban_le": ["view"], "ma_sp": ["edit"]}}}}] ` +
					`(bỏ view = bỏ luôn edit; mục không có trong items -> 400)`}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "userSupplierAccess", Method: "GET", Path: "/users/:id/supplier-access", Perm: rpc.Admin, Tag: tag,
		Summary: "Giá theo nhà cung cấp của 1 tài khoản (ai xem được như GET /users/:id/access) -> {all, suppliers: [tên], " +
			"options: [tên nhà cung cấp đang có trên sản phẩm của công ty, \"\" (Chưa ghi NCC) đứng đầu]}; admin công ty / super: all = true",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setUserSupplierAccess", Method: "PUT", Path: "/users/:id/supplier-access", Perm: rpc.Admin, Tag: tag,
		Summary: "Đặt nhà cung cấp mà 1 nhân viên / Admin phụ được xem giá sản phẩm (luôn thấy giá sản phẩm do chính mình tạo; chưa có " +
			"dòng = chưa mở nhà cung cấp nào). Ai sửa được như PUT /users/:id/access; Admin phụ chỉ mở trong phạm vi của mình -> như GET",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"},
			{Name: "all", In: "body", Type: "boolean", Required: true, Desc: "true = mọi nhà cung cấp (kể cả thêm sau này)"},
			{Name: "suppliers", In: "body", Type: "array", Desc: `["Tên nhà cung cấp", ""] ("" = sản phẩm chưa ghi nhà cung cấp)`}},
	})
}

// RegisterRoutes: REST dưới /api/v1.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/access", middleware.RequireLogin())
	g.GET("/catalog", func(c *gin.Context) { response.OK(c, s.CatalogOut()) })
	g.GET("/me", func(c *gin.Context) {
		r, err := s.Me(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/me/designers", func(c *gin.Context) {
		r, err := s.MyDesigners(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.PUT("/me/designers", func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.SetMyDesigners(c.Request.Context(), actor.FromGin(c), b.Val("kts"), b.Val("studio"))
		response.Result(c, r, err)
	})
	g.GET("/roles", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.Roles(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/roles", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.CreateRole(c.Request.Context(), actor.FromGin(c), middleware.BodyMap(c))
		response.Result(c, r, err)
	})
	g.PATCH("/roles/:id", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.UpdateRole(c.Request.Context(), actor.FromGin(c), c.Param("id"), middleware.BodyMap(c))
		response.Result(c, r, err)
	})
	g.DELETE("/roles/:id", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.DeleteRole(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.GET("/staff-roles", middleware.RequireAdmin(), func(c *gin.Context) {
		r, err := s.StaffRoles(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	v1.GET("/companies/:id/access", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.CompanyAccess(c.Request.Context(), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.PUT("/companies/:id/access", middleware.RequireSuper(), func(c *gin.Context) {
		g, ok := grantsOf(c)
		if !ok {
			return
		}
		r, err := s.SetCompanyAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"), g)
		response.Result(c, r, err)
	})
	v1.GET("/users/:id/access", middleware.RequireStaffManager(), func(c *gin.Context) {
		r, err := s.UserAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/access", middleware.RequireStaffManager(), func(c *gin.Context) {
		g, ok := grantsOf(c)
		if !ok {
			return
		}
		r, err := s.SetUserAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"), g)
		response.Result(c, r, err)
	})
	v1.GET("/users/:id/owner-access", middleware.RequireStaffManager(), func(c *gin.Context) {
		r, err := s.OwnerAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/owner-access", middleware.RequireStaffManager(), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		if !b.Has("rules") {
			response.Fail(c, 400, msgOwnerNoRules)
			return
		}
		r, err := s.SetOwnerAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Val("rules"))
		response.Result(c, r, err)
	})
	v1.GET("/users/:id/supplier-access", middleware.RequireStaffManager(), func(c *gin.Context) {
		r, err := s.SupplierAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/supplier-access", middleware.RequireStaffManager(), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		if !b.Has("all") {
			response.Fail(c, 400, msgNccShape)
			return
		}
		r, err := s.SetSupplierAccessFull(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Val("all"), b.Val("suppliers"), b.Val("supplierAccount"), b.Val("selfApprove"))
		response.Result(c, r, err)
	})
}

// grantsOf: khoá grants của thân PUT (bắt buộc gửi; null = xoá). Thiếu -> trả 400.
func grantsOf(c *gin.Context) (any, bool) {
	b := middleware.BodyMap(c)
	if !b.Has("grants") {
		response.Fail(c, 400, msgNoGrants)
		return nil, false
	}
	return b.Val("grants"), true
}
