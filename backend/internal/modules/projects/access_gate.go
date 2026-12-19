package projects

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/response"
)

// Phân quyền 3 cấp (N21, chỉ bản Go): cổng rpc / REST của module bọc hàm lõi bằng accRPC / accMW - người đăng nhập phải có
// thao tác (view / create / edit / delete / approve / export) ở ít nhất 1 chỗ (module, tab) của danh mục quyền - đúng tab của
// giao diện gọi lệnh (pages/QS/state/qsAccess.js). Chưa có dòng phân quyền nào (không dòng riêng, không trần công ty) = Can
// theo quyền cũ (nhân viên: tab trong users.perms; admin: trần công ty); riêng admin / subadmin cũ còn được ghi mọi tab QS khi
// vào được QS (LegacyAny). Hàm lõi giữ nguyên như bản Node: test golden đối chiếu
// Node dựng Service không có Access nên không kiểm (như Approval của takeoff). Đọc dữ liệu dùng chung không kiểm ở đây:
// bootstrap (trang /qs gọi khi mở) chỉ trả dự án + dòng bóc tách / danh mục sản phẩm khi xem được tab QS cần chúng (item_scope_boot.go).

// accScope: 1 chỗ trong danh mục quyền; tab "" = tab bất kỳ của module.
type accScope struct{ module, tab string }

// accProjTab: tab Dự án của QS (xoá dự án, sửa thông tin qua yêu cầu sửa - giao diện: projectActions.js).
var accProjTab = []accScope{{"qs", "duan"}, {"qs", "dsduan"}}

// accProjCreate: tạo / nhân bản dự án - tab Dự án hoặc Bóc tách.
var accProjCreate = []accScope{{"qs", "duan"}, {"qs", "boc"}, {"qs", "dsduan"}}

// accProjEdit: sửa thuộc tính dự án (VAT, tầng, hạng mục tự tạo...) - ở tab đang mở có bảng dòng (giao diện: projGate của
// qsGuard.js = lineTab('edit', 'duan')).
var accProjEdit = []accScope{{"qs", "duan"}, {"qs", "boc"}, {"qs", "chiphi"}, {"qs", "muahang"}, {"qs", "export"}, {"qs", "dsduan"}}

// accProjData: dữ liệu phụ của dự án / công ty (__cty) còn được trang Kinh doanh, Marketing ghi.
var accProjData = []accScope{{"qs", ""}, {"kinhdoanh", ""}, {"marketing", ""}}

var accActionVN = map[string]string{"view": "xem", "create": "thêm", "edit": "sửa", "delete": "xoá", "approve": "duyệt", "export": "xuất"}

// accGate: nil = được. Super luôn được (AccessChecker); chưa nối Access = không kiểm.
func (s *Service) accGate(ctx context.Context, a *actor.Actor, action, area string, where []accScope) error {
	if s.access == nil {
		return nil
	}
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	qs := false
	for _, w := range where {
		ok, err := s.access.Can(ctx, a, w.module, w.tab, action)
		if err != nil || ok {
			return err
		}
		qs = qs || w.module == "qs"
	}
	// chưa phân quyền N21 (không dòng riêng, không trần công ty): Can đã tính quyền cũ - nhân viên chỉ ghi ở tab users.perms cho,
	// không còn "vào được 1 tab QS là ghi được mọi tab". Riêng admin / subadmin cũ giữ cách cũ (không mất quyền ghi đang có).
	if qs && a.CanManageStaff() {
		if ok, err := s.access.LegacyAny(ctx, a, "qs"); err != nil || ok {
			return err
		}
	}
	return apperr.Forbidden("Tài khoản không có quyền " + accActionVN[action] + " ở " + area)
}

// accRPC: bọc hàm rpc - kiểm accGate trước khi chạy h.
func (s *Service) accRPC(action, area string, where []accScope, h rpc.Handler) rpc.Handler {
	return func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		if err := s.accGate(ctx, a, action, area, where); err != nil {
			return nil, err
		}
		return h(ctx, a, args)
	}
}

// accMW: middleware gin tương ứng cho REST. Chưa đăng nhập: để route tự báo (giữ nguyên thông báo của route).
func (s *Service) accMW(action, area string, where []accScope) gin.HandlerFunc {
	return func(c *gin.Context) {
		a := actor.FromGin(c)
		if a == nil {
			return
		}
		if err := s.accGate(c.Request.Context(), a, action, area, where); err != nil {
			response.Error(c, err)
		}
	}
}
