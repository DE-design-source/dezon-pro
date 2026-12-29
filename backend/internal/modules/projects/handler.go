package projects

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

// RegisterRPC: 8 hàm /api/:fn của module. Chỉ setProjData thuộc ACTOR_FNS (index.js:118). Hàm ghi bọc accRPC (N21, access_gate.go).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.Register("bootstrap", rpc.Login, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.BootstrapFor(ctx, a, args.ArgU(0))
	})
	reg.Register("getProjects", rpc.Login, func(ctx context.Context, a *actor.Actor, _ rpc.Args) (any, error) {
		return s.GetProjectsFor(ctx, a)
	})
	reg.Register("createProject", rpc.Login, s.accRPC("create", "QS > Dự án", accProjCreate, func(ctx context.Context, _ *actor.Actor, args rpc.Args) (any, error) {
		return s.CreateProject(ctx, args.ArgU(0))
	}))
	reg.Register("updateProject", rpc.Login, s.accRPC("edit", "QS", accProjEdit, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.UpdateProjectFor(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.Register("deleteProject", rpc.Login, s.accRPC("delete", "QS > Dự án", accProjTab, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.DeleteProjectFor(ctx, a, args.ArgU(0))
	}))
	reg.Register("duplicateProject", rpc.Login, s.accRPC("create", "QS > Dự án", accProjCreate, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.DuplicateProjectFor(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.Register("getProjData", rpc.Login, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.GetProjDataFor(ctx, a, args.ArgU(0))
	})
	reg.Register("setProjData", rpc.Login, s.accRPC("edit", "QS", accProjData, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.SetProjDataFor(ctx, a, args.ArgU(0), args.ArgU(1), args.ArgU(2), args.Arg(3))
	}))
	// Route chỉ bản Go (migration 0037): yêu cầu sửa thông tin dự án; quyền duyệt kiểm trong service (admin / super / da_duyet)
	reg.RegisterGoRoute(rpc.GoRoute{Name: "requestProjectEdit", Method: "POST", Path: "/projects/:id/edit-requests", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Sửa thông tin dự án: người duyệt lưu thẳng, người khác gửi yêu cầu chờ duyệt",
		Fields: []rpc.GoField{{Name: "id", In: "path", Desc: "Mã dự án"},
			{Name: "fields", In: "body", Desc: "{khoá: giá trị mới} - ten, khachHang, diaChi, sdt, kienTrucSu…"},
			{Name: "lyDo", In: "body", Desc: "Lý do / ghi chú cho người duyệt (tuỳ chọn)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "listProjectEditRequests", Method: "GET", Path: "/project-edit-requests", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Yêu cầu sửa dự án: người duyệt thấy cả công ty, người khác chỉ thấy phiếu mình gửi",
		Fields: []rpc.GoField{{Name: "maDA", In: "query", Desc: "Lọc theo mã dự án"},
			{Name: "status", In: "query", Desc: "pending | approved | rejected"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "resolveProjectEditRequest", Method: "POST", Path: "/project-edit-requests/:rid/resolve", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Duyệt (áp thay đổi) / từ chối yêu cầu sửa dự án",
		Fields: []rpc.GoField{{Name: "rid", In: "path", Desc: "Mã phiếu"}, {Name: "approve", In: "body", Desc: "true = duyệt"},
			{Name: "lyDo", In: "body", Desc: "Lý do từ chối (tuỳ chọn)"}}})
	// Số liệu mọi dự án gộp 1 lần (service_stats.go): thay cho GET /projects/:id/lines + /projects/:id/data từng dự án
	reg.RegisterGoRoute(rpc.GoRoute{Name: "projectStats", Method: "GET", Path: "/project-stats", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Dòng bóc tách (bản gọn), khoá công thức, ảnh bìa, nhà cung cấp của mọi dự án có dữ liệu -> {projects, shared}; cắt quyền như đọc từng dự án",
		Fields: []rpc.GoField{{Name: "maDA", In: "query", Desc: "Mã dự án Dezon được chia sẻ: chỉ số liệu của dự án đó (bỏ trống = mọi dự án của công ty)"}}})
	// Nhập dự án từ website dezon.vn (service_dezonvn.go): chạy nền, mỗi công ty 1 lượt; super phải chọn công ty (x-view-company)
	reg.RegisterGoRoute(rpc.GoRoute{Name: "importDezonvn", Method: "POST", Path: "/projects/import-dezonvn", Perm: rpc.Admin,
		Tag: "Dự án", Summary: "Bắt đầu nhập dự án từ dezon.vn vào Danh sách dự án (chạy nền) -> trạng thái lượt nhập; đang chạy -> 409",
		Fields: []rpc.GoField{{Name: "limit", In: "body", Type: "number", Desc: "Số dự án tối đa (0 / bỏ trống = tất cả)"},
			{Name: "dryRun", In: "body", Type: "boolean", Desc: "true = chỉ đọc và đếm, không ghi gì, không tải ảnh"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "importDezonvnStatus", Method: "GET", Path: "/projects/import-dezonvn", Perm: rpc.Admin,
		Tag: "Dự án", Summary: "Trạng thái lượt nhập dự án từ dezon.vn gần nhất của công ty"})
	// Lấy ảnh đại diện NCC / KTS / studio từ dezon.vn + shop.dezon.vn về kho file (service_dezonvn_logos.go): chạy đồng bộ, tối đa ~3 phút
	reg.RegisterGoRoute(rpc.GoRoute{Name: "importDezonvnLogos", Method: "POST", Path: "/projects/dezonvn-logos", Perm: rpc.Admin,
		Tag: "Dự án", Summary: "Lấy ảnh đại diện từ dezon.vn: logo nhà cung cấp (nccLogo) hoặc ảnh KTS / studio (ntkInfo); chỉ điền chỗ chưa có ảnh -> {target, total, matched, saved, skipped, failed, errors}",
		Fields: []rpc.GoField{{Name: "target", In: "body", Desc: "suppliers | designers"}}})
	// Nhập hàng loạt dự án từ Excel (phiếu IT #61, service_import_excel.go): chỉ đọc file + dò cột, giao diện tạo từng dự án
	reg.RegisterGoRoute(rpc.GoRoute{Name: "projectExcelParse", Method: "POST", Path: "/projects/excel-parse", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Đọc file Excel / CSV danh sách dự án (vd xuất từ Lark) -> {headers, mapped, rows, skipped}; không ghi gì",
		Fields: []rpc.GoField{{Name: "base64", In: "body", Desc: "Nội dung file (base64)"},
			{Name: "ext", In: "body", Desc: "Đuôi file: xlsx | csv"}}})
	// Duyệt nhà cung cấp của công ty con lên kho Dezon (supplier_reviews.go, migration 0100): công ty xem trạng thái, chỉ super duyệt
	reg.RegisterGoRoute(rpc.GoRoute{Name: "listSupplierReviews", Method: "GET", Path: "/supplier-reviews", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Trạng thái duyệt nhà cung cấp (tạo tay / đã sửa) của công ty lên kho Dezon -> {items, duyet}; super xem công ty khác bằng x-view-company"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "resolveSupplierReview", Method: "POST", Path: "/supplier-reviews/resolve", Perm: rpc.Super,
		Tag: "Dự án", Summary: "Super duyệt (chép hồ sơ + logo sang công ty chính, vào kho Dezon) / từ chối nhà cung cấp của công ty đang xem (x-view-company)",
		Fields: []rpc.GoField{{Name: "ten", In: "body", Desc: "Tên nhà cung cấp"},
			{Name: "approve", In: "body", Type: "boolean", Desc: "true = duyệt, false = từ chối"},
			{Name: "note", In: "body", Desc: "Lý do (bắt buộc khi từ chối)"}}})
	// Duyệt dự án lên Danh sách dự án (N63, project_reviews.go, migration 0103): công ty gửi / rút, chỉ super duyệt; đã duyệt thì mọi
	// công ty xem được (shared_peer.go)
	reg.RegisterGoRoute(rpc.GoRoute{Name: "requestListProject", Method: "POST", Path: "/projects/:id/list-request", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Gửi duyệt dự án của công ty lên Danh sách dự án -> {trangThai: \"cho\"}; đang chờ / đã duyệt -> 409",
		Fields: []rpc.GoField{{Name: "id", In: "path", Desc: "Mã dự án (maDA)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "cancelListProject", Method: "DELETE", Path: "/projects/:id/list-request", Perm: rpc.Login,
		Tag: "Dự án", Summary: "Rút yêu cầu / bỏ kết quả từ chối / gỡ dự án của công ty khỏi Danh sách dự án -> {trangThai: \"\"}; trạng thái đã đổi -> 409",
		Fields: []rpc.GoField{{Name: "id", In: "path", Desc: "Mã dự án (maDA)"},
			{Name: "trangThai", In: "query", Desc: "Trạng thái đang thấy (cho | tuChoi | daDuyet), bỏ trống = không kiểm"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "listProjectReviews", Method: "GET", Path: "/project-reviews", Perm: rpc.Admin,
		Tag: "Dự án", Summary: "Dự án đã gửi duyệt của công ty, chờ duyệt trước -> {items, duyet}; super xem công ty khác bằng x-view-company"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "resolveProjectReview", Method: "POST", Path: "/project-reviews/resolve", Perm: rpc.Super,
		Tag: "Dự án", Summary: "Super duyệt / từ chối / gỡ dự án của công ty đang xem (x-view-company); đã xử lý -> 409",
		Fields: []rpc.GoField{{Name: "maDA", In: "body", Desc: "Mã dự án"},
			{Name: "approve", In: "body", Type: "boolean", Desc: "true = duyệt, false = từ chối (đang chờ) hoặc gỡ (đã duyệt)"},
			{Name: "note", In: "body", Desc: "Lý do (bắt buộc khi từ chối / gỡ, tối đa 500 ký tự)"}}})
}

// RegisterRoutes: REST /api/v1 (PORTING_MAP mục A). :id là mã dự án (ma_da); với .../data/:khoa có thể là "__cty".
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/bootstrap", middleware.RequireLogin(), func(c *gin.Context) {
		// tham số query luôn là chuỗi: ?maDA=0 tương đương rpc bootstrap("0") (truthy, mã dự án "0"), không phải bootstrap(0)
		// có ?stamp= (kể cả rỗng) hoặc ?v=2 / ?v=3: kèm dấu bản, khớp thì chỉ trả {unchanged, stamp}; v=3 bỏ ô trống trong raw (bootstrap_stamp.go)
		v := c.Query("v")
		if prev, ok := c.GetQuery("stamp"); ok || v == "2" || v == "3" {
			r, err := s.BootstrapStamped(c.Request.Context(), actor.FromGin(c), validator.Query(c, "maDA"), prev, v == "3")
			response.Result(c, r, err)
			return
		}
		r, err := s.BootstrapFor(c.Request.Context(), actor.FromGin(c), validator.Query(c, "maDA"))
		response.Result(c, r, err)
	})
	v1.GET("/project-stats", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.ProjectStatsOf(c.Request.Context(), actor.FromGin(c), validator.Query(c, "maDA"))
		response.Result(c, r, err)
	})
	// nhập từ dezon.vn: admin / super (gắn ngoài nhóm /projects: middleware quyền khớp Perm rpc.Admin) + phân quyền 3 cấp (N21)
	// như tạo dự án: bắt đầu nhập = thêm, xem trạng thái = xem ở tab Dự án / Bóc tách / Danh sách dự án
	v1.POST("/projects/import-dezonvn", middleware.RequireAdmin(), s.accMW("create", "QS > Dự án", accProjCreate), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.StartDezonImport(c.Request.Context(), actor.FromGin(c), b.Val("limit"), b.Val("dryRun"))
		response.Result(c, r, err)
	})
	v1.GET("/projects/import-dezonvn", middleware.RequireAdmin(), s.accMW("view", "QS > Dự án", accProjCreate), func(c *gin.Context) {
		r, err := s.DezonImportStatus(c.Request.Context())
		response.Result(c, r, err)
	})
	v1.POST("/projects/dezonvn-logos", middleware.RequireAdmin(), s.accMW("edit", "QS > Dự án", accProjCreate), func(c *gin.Context) {
		r, err := s.ImportDezonvnLogos(c.Request.Context(), actor.FromGin(c), middleware.BodyMap(c).Val("target"))
		response.Result(c, r, err)
	})
	v1.GET("/supplier-reviews", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.ListSupplierReviews(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	v1.POST("/supplier-reviews/resolve", middleware.RequireSuper(), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.ResolveSupplierReview(c.Request.Context(), actor.FromGin(c), b.Val("ten"), b.Val("approve"), b.Val("note"))
		response.Result(c, r, err)
	})
	v1.GET("/project-reviews", middleware.RequireAdmin(), func(c *gin.Context) {
		r, err := s.ListProjectReviews(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	v1.POST("/project-reviews/resolve", middleware.RequireSuper(), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.ResolveProjectReview(c.Request.Context(), actor.FromGin(c), b.Val("maDA"), b.Val("approve"), b.Val("note"))
		response.Result(c, r, err)
	})
	g := v1.Group("/projects", middleware.RequireLogin())
	// gửi duyệt / rút: cùng quyền với sửa thuộc tính dự án
	g.POST("/:id/list-request", s.accMW("edit", "QS > Dự án", accProjEdit), func(c *gin.Context) {
		r, err := s.RequestListProject(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.DELETE("/:id/list-request", s.accMW("edit", "QS > Dự án", accProjEdit), func(c *gin.Context) {
		r, err := s.CancelListProject(c.Request.Context(), actor.FromGin(c), c.Param("id"), c.Query("trangThai"))
		response.Result(c, r, err)
	})
	g.GET("", func(c *gin.Context) {
		r, err := s.GetProjectsFor(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("", s.accMW("create", "QS > Dự án", accProjCreate), func(c *gin.Context) {
		r, err := s.CreateProject(c.Request.Context(), middleware.Body(c))
		response.Result(c, r, err)
	})
	g.POST("/excel-parse", s.accMW("create", "QS > Dự án", accProjCreate), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.ProjectExcelParse(b.Val("base64"), b.Val("ext"))
		response.Result(c, r, err)
	})
	g.PATCH("/:id", s.accMW("edit", "QS", accProjEdit), func(c *gin.Context) {
		r, err := s.UpdateProjectFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), middleware.Body(c))
		response.Result(c, r, err)
	})
	g.DELETE("/:id", s.accMW("delete", "QS > Dự án", accProjTab), func(c *gin.Context) {
		r, err := s.DeleteProjectFor(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/:id/duplicate", s.accMW("create", "QS > Dự án", accProjCreate), func(c *gin.Context) {
		r, err := s.DuplicateProjectFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), middleware.Body(c))
		response.Result(c, r, err)
	})
	g.GET("/:id/data", func(c *gin.Context) {
		r, err := s.GetProjDataFor(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	// Yêu cầu sửa thông tin dự án: body {fields, lyDo}; người duyệt -> sửa thẳng ({applied, project}), người khác -> phiếu ({pending, id})
	g.POST("/:id/edit-requests", s.accMW("edit", "QS > Dự án", accProjTab), func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.RequestProjectEdit(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Val("fields"), b.Val("lyDo"))
		response.Result(c, r, err)
	})
	er := v1.Group("/project-edit-requests", middleware.RequireLogin())
	er.GET("", func(c *gin.Context) {
		r, err := s.ListProjectEditRequests(c.Request.Context(), actor.FromGin(c), validator.Query(c, "maDA"), validator.Query(c, "status"))
		response.Result(c, r, err)
	})
	er.POST("/:rid/resolve", func(c *gin.Context) {
		b := middleware.BodyMap(c)
		r, err := s.ResolveProjectEditRequest(c.Request.Context(), actor.FromGin(c), c.Param("rid"), b.Val("approve"), b.Val("lyDo"))
		response.Result(c, r, err)
	})
	g.PUT("/:id/data/:khoa", s.accMW("edit", "QS", accProjData), func(c *gin.Context) {
		b := readSetDataBody(c)
		r, err := s.SetProjDataFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), c.Param("khoa"), b.GiaTri, b.An)
		response.Result(c, r, err)
	})
}
