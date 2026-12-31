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
			"module có mục nhỏ bị bỏ thì kèm khoá \"!\" {tab: {mục: [thao tác]}}; khoá cuối companyType = loại công ty của phiên " +
			"(cong_ty.phan_loai, vd \"ncc\"; super không xem như = \"\")",
	})
	roleGrantsField := rpc.GoField{Name: "grants", In: "body", Type: "object",
		Desc: `cùng dạng grants của PUT /users/:id/access (null / thiếu = không quyền nào); module không gửi "!" thì giữ danh sách đang lưu`}
	roleIDField := rpc.GoField{Name: "id", In: "path", Type: "string", Required: true, Desc: "id vai trò"}
	roleTypesField := rpc.GoField{Name: "companyTypes", In: "body", Type: "array",
		Desc: "khoá loại công ty được dùng vai trò (cong_ty.phan_loai: loại có sẵn hoặc loại tự thêm; tối đa 50); rỗng = mọi loại"}
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessRoles", Method: "GET", Path: "/access/roles", Perm: rpc.Super, Tag: tag,
		Summary: "Vai trò tự tạo (dùng chung mọi công ty) -> {roles: [{id, name, baseRole (admin | subadmin | staff), grants, sortOrder, " +
			"userIds: [id tài khoản đang theo vai trò], companyTypes: [khoá loại công ty; rỗng = mọi loại]}]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessCreateRole", Method: "POST", Path: "/access/roles", Perm: rpc.Super, Tag: tag,
		Summary: "Tạo vai trò -> {role}. Tên trùng (không phân biệt hoa thường) -> 409; cấp gốc cố định sau khi tạo",
		Fields: []rpc.GoField{{Name: "name", In: "body", Type: "string", Required: true, Desc: "tên vai trò (tối đa 80 ký tự)"},
			{Name: "baseRole", In: "body", Type: "string", Required: true, Desc: "admin | subadmin | staff"}, roleGrantsField,
			{Name: "sortOrder", In: "body", Type: "number", Desc: "thứ tự hiển thị (thiếu = xếp cuối)"}, roleTypesField},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessUpdateRole", Method: "PATCH", Path: "/access/roles/:id", Perm: rpc.Super, Tag: tag,
		Summary: "Sửa tên / quyền / thứ tự / loại công ty của vai trò (chỉ đụng khoá gửi lên; có hiệu lực ngay với mọi tài khoản theo vai trò) -> {role}. " +
			"baseRole khác cấp đang lưu -> 400",
		Fields: []rpc.GoField{roleIDField, {Name: "name", In: "body", Type: "string", Desc: "tên mới"}, roleGrantsField,
			{Name: "sortOrder", In: "body", Type: "number", Desc: "thứ tự hiển thị"}, roleTypesField},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessDeleteRole", Method: "DELETE", Path: "/access/roles/:id", Perm: rpc.Super, Tag: tag,
		Summary: "Xoá vai trò -> {id}. Còn tài khoản theo vai trò -> 409",
		Fields:  []rpc.GoField{roleIDField},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessCompanyModules", Method: "GET", Path: "/access/company-modules", Perm: rpc.Super, Tag: tag,
		Summary: "Phân hệ từng công ty được dùng (cột Phân hệ ở Quản lý công ty) -> {modules: [{key, label}] theo danh mục, " +
			"companies: [{id, modules: [khoá module có ít nhất 1 tab được xem trong trần hiệu lực, theo thứ tự danh mục], " +
			"custom: true = theo trần riêng của công ty, false = suy từ tính năng công ty (theo mặc định cũ)}]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessStaffRoles", Method: "GET", Path: "/access/staff-roles", Perm: rpc.Admin, Tag: tag,
		Summary: "Nhóm quyền phòng ban (vai trò tự tạo cấp Nhân viên) để quản trị công ty xếp nhân viên -> {roles: [{id, name, allowed, companyTypes}]}; " +
			"allowed = false khi vượt quyền của người xem; chỉ vai trò dùng được cho loại công ty của người xem (super thấy hết)",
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
		Name: "companyDezonShare", Method: "GET", Path: "/companies/:id/dezon-share", Perm: rpc.Super, Tag: tag,
		Summary: "Dữ liệu của công ty chính (Dezon) mà 1 công ty khác được XEM -> {share: {projects: \"none\" | \"all\" | \"selected\", " +
			"projectCodes, parts: {gia, von, khach, boc, anh, taiLieu}, brandDefault: \"hidden\" | \"view\" | \"price\", brandLevels: " +
			"{\"<thương hiệu>\": mức}, spNoi: {sanpham, boc}} | null (công ty chính), options: {projects: [{maDA, ten}] (dự án của công ty chính theo tên), " +
			"brands: [thương hiệu trên sản phẩm của công ty chính]}, isMain, ownSuppliers: [nhà cung cấp trong kho Dezon được chỉ định cho các tài khoản của công ty (gộp), chỉ đọc]}; chưa đặt = none, phần mặc định, price",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id công ty nhận"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "dezonShareOptions", Method: "GET", Path: "/dezon-share/options", Perm: rpc.Super, Tag: tag,
		Summary: "Danh sách chọn của chia sẻ dữ liệu Dezon, không gắn công ty nhận (chia sẻ mặc định theo loại công ty, form tạo công ty) -> " +
			"{projects: [{maDA, ten}] (dự án của công ty chính theo tên), brands: [thương hiệu trên sản phẩm của công ty chính]}; chưa có công ty chính = rỗng",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "accessDezonShareMine", Method: "GET", Path: "/dezon-share/mine", Perm: rpc.Login, Tag: tag,
		Summary: "Nơi hiện sản phẩm kho chung Dezon của công ty đang đăng nhập -> {spNoi: {sanpham: tab Danh sách sản phẩm, " +
			"boc: danh mục sản phẩm của Bóc tách}, brandNoi: {sanpham, boc, ncc: {default, levels}}, ownNcc: [nhà cung cấp trong kho Dezon được " +
			"chỉ định cho tài khoản đang đăng nhập: sản phẩm ghi tên này luôn hiện đủ giá ở mọi nơi], ownNccBrands: {tên nhà cung cấp: [thương hiệu] - " +
			"chỉ nhà cung cấp có giới hạn thương hiệu: chỉ sản phẩm mang thương hiệu này thuộc phần chỉ định]}; chưa đặt / công ty chính / " +
			"không có công ty = cả hai true, ownNcc [], ownNccBrands {}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setCompanyDezonShare", Method: "PUT", Path: "/companies/:id/dezon-share", Perm: rpc.Super, Tag: tag,
		Summary: "Quản trị hệ thống đặt dữ liệu Dezon mà 1 công ty được xem (chỉ xem; khoá không gửi = giữ như đang có) -> share như GET. " +
			"Mã dự án không thuộc công ty chính / công ty là công ty chính -> 400",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id công ty nhận"},
			{Name: "projects", In: "body", Type: "string", Desc: "none | all | selected"},
			{Name: "projectCodes", In: "body", Type: "array", Desc: "mã dự án của công ty chính (dùng khi projects = selected; tối đa 2000)"},
			{Name: "parts", In: "body", Type: "object",
				Desc: `{"gia", "von", "khach", "boc", "anh", "taiLieu": true | false} (khoá không gửi giữ như đang có; null = mặc định: ` +
					`gia, boc, anh, taiLieu bật, von, khach tắt)`},
			{Name: "brandDefault", In: "body", Type: "string", Desc: "hidden | view | price: mức của thương hiệu kho chung không đặt riêng"},
			{Name: "brandLevels", In: "body", Type: "object",
				Desc: `{"<thương hiệu>": "hidden" | "view" | "price"} (mục bằng brandDefault bị bỏ; tối đa 2000)`},
			{Name: "spNoi", In: "body", Type: "object",
				Desc: `{"sanpham": true | false, "boc": true | false}: nơi hiện sản phẩm kho chung Dezon (tab Danh sách sản phẩm, danh mục ` +
					`Bóc tách; khoá không gửi giữ như đang có; null = cả hai true); tắt cả hai = không gửi sản phẩm kho chung`},
			{Name: "projectDash", In: "body", Type: "boolean",
				Desc: "dự án Dezon hiện cả ở Bảng điều khiển; false (mặc định) = chỉ ở Danh sách dự án"}},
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
		Name: "userBrandAccess", Method: "GET", Path: "/users/:id/brand-access", Perm: rpc.Admin, Tag: tag,
		Summary: "Mức xem theo thương hiệu của 1 tài khoản (ai xem được như GET /users/:id/access) -> {defaultLevel: \"hidden\" | \"view\" | " +
			"\"price\", brands: [{name, level}], options: [tên thương hiệu đang có trên sản phẩm của công ty + kho chung, \"\" (Chưa ghi thương hiệu) " +
			"đứng đầu]}; admin công ty / super: defaultLevel price, brands []",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setUserBrandAccess", Method: "PUT", Path: "/users/:id/brand-access", Perm: rpc.Admin, Tag: tag,
		Summary: "Đặt mức xem sản phẩm theo thương hiệu của 1 nhân viên / Admin phụ: hidden (không thấy sản phẩm), view (thấy, không giá), " +
			"price (thấy cả giá); luôn thấy giá sản phẩm do chính mình tạo; chưa có dòng = mặc định view. Ai sửa được như PUT /users/:id/access; " +
			"Admin phụ không cấp mức cao hơn mức của mình -> như GET",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"},
			{Name: "defaultLevel", In: "body", Type: "string", Required: true,
				Desc: "hidden | view | price: mức của thương hiệu không đặt riêng (kể cả thương hiệu thêm sau này)"},
			{Name: "brands", In: "body", Type: "array",
				Desc: `[{"name": "Tên thương hiệu", "level": "hidden" | "view" | "price"}] ("" = sản phẩm chưa ghi thương hiệu; lặp tên giữ mục sau cùng; ` +
					`mục bằng defaultLevel bị bỏ; tối đa 2000)`}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "userProductScope", Method: "GET", Path: "/users/:id/product-scope", Perm: rpc.Admin, Tag: tag,
		Summary: "N60: phạm vi Danh sách sản phẩm của 1 tài khoản (ai xem được như GET /users/:id/brand-access; tài khoản khác công ty đang " +
			"làm việc -> 404) -> {mode: \"all\" | \"own\" | \"none\", dezon: bool}; admin công ty / super / Mod: all, true",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "setUserProductScope", Method: "PUT", Path: "/users/:id/product-scope", Perm: rpc.Admin, Tag: tag,
		Summary: "N60: đặt phạm vi Danh sách sản phẩm của 1 nhân viên / Admin phụ: all (mọi sản phẩm), own (chỉ sản phẩm của công ty do " +
			"chính tài khoản nhập), none (không thấy sản phẩm nào, kể cả Kho SP Dezon); dezon = thấy Kho SP Dezon. all + dezon true = về mặc " +
			"định. Ai sửa được như PUT /users/:id/brand-access; Admin phụ không cấp rộng hơn phạm vi của mình -> như GET",
		Fields: []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản"},
			{Name: "mode", In: "body", Type: "string", Required: true, Desc: "all | own | none"},
			{Name: "dezon", In: "body", Type: "boolean", Desc: "thấy dòng Kho SP Dezon (thiếu / null = true)"}},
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
	g.GET("/company-modules", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.CompanyModules(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/staff-roles", middleware.RequireStaffManager(), func(c *gin.Context) { // Mod ở công ty được giao; subadmin bị service chặn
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
	v1.GET("/companies/:id/dezon-share", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.DezonShare(c.Request.Context(), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.GET("/dezon-share/options", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.DezonShareOptions(c.Request.Context())
		response.Result(c, r, err)
	})
	v1.GET("/dezon-share/mine", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.MyDezonShare(c.Request.Context())
		response.Result(c, r, err)
	})
	v1.PUT("/companies/:id/dezon-share", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.SetDezonShare(c.Request.Context(), actor.FromGin(c), c.Param("id"), middleware.BodyMap(c))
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
	v1.GET("/users/:id/brand-access", middleware.RequireStaffManager(), func(c *gin.Context) {
		r, err := s.BrandAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/brand-access", middleware.RequireStaffManager(), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		if !b.Has("defaultLevel") {
			response.Fail(c, 400, msgBrandShape)
			return
		}
		r, err := s.SetBrandAccess(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Val("defaultLevel"), b.Val("brands"))
		response.Result(c, r, err)
	})
	v1.GET("/users/:id/product-scope", middleware.RequireStaffManager(), func(c *gin.Context) {
		r, err := s.ProductScope(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/product-scope", middleware.RequireStaffManager(), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.SetProductScope(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Val("mode"), b.Val("dezon"))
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
