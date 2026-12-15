package categories

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/jsval"
)

const xlsxMime = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// RegisterRPC: module không có hàm /api/:fn nào; chỉ khai route "chỉ bản Go" file mẫu Điện lạnh
// (bảng route gốc /mau-nhap-*.xlsx đóng băng theo bản Node nên ngành mới đi dưới /api/v1).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mauNhapDienLanh", Method: "GET", Path: "/product-templates/dien-lanh", Perm: rpc.Public,
		Tag: "Sản phẩm", Summary: "File mẫu nhập hàng loạt Điện lạnh (.xlsx), tạo động từ dl-spec.js",
		Fields: []rpc.GoField{{Name: "hm", In: "query", Desc: "Hạng mục (vd Điều hoà không khí); trống = mọi hạng mục"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mauNhapGach", Method: "GET", Path: "/product-templates/gach", Perm: rpc.Public,
		Tag: "Sản phẩm", Summary: "File mẫu nhập hàng loạt Gạch ốp lát (.xlsx), tạo động từ gach-spec.js",
		Fields: []rpc.GoField{{Name: "hm", In: "query", Desc: "Hạng mục (vd Gạch lát nền); trống = mọi hạng mục"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mauNhapSonNuocTest", Method: "GET", Path: "/product-templates/son-nuoc-test", Perm: rpc.Public,
		Tag: "Sản phẩm", Summary: "File mẫu nhập hàng loạt Sơn nước (.xlsx), tạo động từ son2-spec.js",
		Fields: []rpc.GoField{{Name: "hm", In: "query", Desc: "Hạng mục (vd Sơn ngoại thất); trống = mọi hạng mục"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mauNhapCbTuDien", Method: "GET", Path: "/product-templates/cb-tu-dien", Perm: rpc.Public,
		Tag: "Sản phẩm", Summary: "File mẫu nhập hàng loạt CB - tủ điện (.xlsx), tạo động từ các hạng mục CB / tủ điện của ct-spec.js",
		Fields: []rpc.GoField{{Name: "hm", In: "query", Desc: "Hạng mục (Thiết bị đóng cắt hoặc Tủ điện / Vỏ tủ điện); trống = cả hai"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mauNhapCua", Method: "GET", Path: "/product-templates/cua", Perm: rpc.Public,
		Tag: "Sản phẩm", Summary: "File mẫu nhập hàng loạt Cửa nội thất (.xlsx), tạo động từ cua-spec.js; mỗi hạng mục 1 sheet",
		Fields: []rpc.GoField{{Name: "hm", In: "query", Desc: "Hạng mục (Cửa nội thất hoặc Phụ kiện cửa); trống = cả hai"}}})
}

// RegisterRoutes: GET /api/v1/product-templates/{dien-lanh,gach,son-nuoc-test,cb-tu-dien,cua}, công khai như các file mẫu ở gốc.
// son-nuoc-test: đường dẫn đã công bố, giữ tên cũ; nay là file mẫu ngành Sơn nước (son2).
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/product-templates/dien-lanh", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildDlTemplate(hm)
		}
		sendTemplate(c, "Mau-nhap-dien-lanh", buf, err)
	})
	v1.GET("/product-templates/gach", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildGachTemplate(hm)
		}
		sendTemplate(c, "Mau-nhap-gach", buf, err)
	})
	v1.GET("/product-templates/son-nuoc-test", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildSon2Template(hm)
		}
		sendTemplate(c, SonTemplateName(hm), buf, err)
	})
	v1.GET("/product-templates/cb-tu-dien", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildCbTemplate(hm)
		}
		sendTemplate(c, CbTemplateName, buf, err)
	})
	v1.GET("/product-templates/cua", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildCuaTemplate(hm)
		}
		sendTemplate(c, CuaTemplateName, buf, err)
	})
}

// RegisterRoot gắn 3 route tải file mẫu nhập hàng loạt (server/index.js dòng 797-829). Không cần đăng nhập.
func (s *Service) RegisterRoot(root *gin.RouterGroup) {
	root.GET("/mau-nhap-thiet-bi-ve-sinh.xlsx", func(c *gin.Context) {
		buf, err := BuildVsTemplate()
		sendTemplate(c, "Mau-nhap-thiet-bi-ve-sinh", buf, err)
	})
	root.GET("/mau-nhap-cong-tac-o-cam.xlsx", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildCtTemplate(hm)
		}
		sendTemplate(c, "Mau-nhap-cong-tac-o-cam", buf, err)
	})
	root.GET("/mau-nhap-son-nuoc.xlsx", func(c *gin.Context) {
		hm, err := queryHM(c)
		var buf []byte
		if err == nil {
			buf, err = BuildSonTemplate(hm)
		}
		sendTemplate(c, SonTemplateName(hm), buf, err)
	})
}

// queryHM = String((req.query && req.query.hm) || "").trim(). Lỗi = String() ném TypeError (nằm trong try của Node -> 500).
func queryHM(c *gin.Context) (string, error) {
	q := expressQuery(rawQuery(c.Request), "hm")
	return jsval.Trim(q.Str), q.Err
}

func sendTemplate(c *gin.Context, ten string, buf []byte, err error) {
	if err != nil {
		sendText(c, 500, "Lỗi tạo file mẫu: "+err.Error())
		return
	}
	h := c.Writer.Header()
	h.Set("Content-Type", xlsxMime)
	h.Set("Content-Disposition", `attachment; filename="`+ten+`-DezonQS.xlsx"`)
	h.Set("Cache-Control", "no-cache")
	send(c, 200, xlsxMime, buf)
}
