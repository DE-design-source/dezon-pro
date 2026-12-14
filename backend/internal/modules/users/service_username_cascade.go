package users

import (
	"context"
	"errors"

	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Đổi tên đăng nhập kéo theo dữ liệu (chỉ bản Go, 2026-12-11): nhiều bảng lưu tên đăng nhập dạng chữ làm khoá (người tạo
// sản phẩm / công tác / dự án, nháp nhập, SP yêu thích, phiếu IT, người phụ trách...). Đổi tên mà không đổi theo thì luật
// "ẩn giá sản phẩm do X tạo" không còn khớp (giá bị lộ), người tạo mất dữ liệu "của mình". Mỗi module chủ dữ liệu cài
// contracts.UsernameRenamer, users gọi lần lượt trong CÙNG transaction với việc ghi bảng users.

// AddUsernameRenamer: users -> module chủ dữ liệu lưu tên đăng nhập (nối trong MODULE WIRING). nil bị bỏ qua.
func (s *Service) AddUsernameRenamer(r contracts.UsernameRenamer) {
	if r != nil {
		s.renamers = append(s.renamers, r)
	}
}

// CascadeUsername (contracts.UsernameCascader, companies đổi mã công ty gọi cho từng tài khoản): với từng công ty gọi lần
// lượt mọi renamer (cascadeRenamers) với cùng ctx (cùng transaction nếu ctx đang ở trong transaction), dừng ở lỗi đầu tiên;
// rồi nếu tài khoản chưa có họ tên thì đổi cả TÊN HIỂN THỊ đã lưu trong công ty companyID (renameShown). Công ty rỗng, tên
// rỗng hoặc hai tên như nhau -> không làm gì.
//
// Họ tên không được truyền vào (contract chỉ có tên) nên tự đọc dòng users của tài khoản trong công ty companyID: tìm theo tên
// MỚI trước (companies đổi tên dòng users rồi mới gọi hàm này, cùng transaction nên đọc thấy), không có thì theo tên cũ.
// Không thấy tài khoản -> chỉ đổi tên đăng nhập. Nơi gọi phải ghi tên mới vào users TRƯỚC (xem renameShown).
func (s *Service) CascadeUsername(ctx context.Context, companyID any, oldName, newName string) error {
	if !jsval.Truthy(companyID) || oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	if err := s.cascadeRenamers(ctx, companyID, oldName, newName); err != nil {
		return err
	}
	if s.renames == nil {
		return nil
	}
	u, err := s.accountIn(ctx, companyID, newName, oldName)
	if err != nil || u == nil {
		return err
	}
	if jsval.Trim(jsval.StrOr(u.Val("ho_ten"), "")) != "" {
		return nil
	}
	return s.renameShown(ctx, companyID, oldName, newName)
}

// cascadeRenamers: với TỪNG công ty (allCompanyIDs) gọi lần lượt mọi renamer (đã kiểm tên ở nơi gọi), dừng ở lỗi đầu tiên.
// Tên đăng nhập là duy nhất toàn hệ thống và luật ẩn giá tra người tạo -> tên đăng nhập hiện tại ở MỌI công ty: dữ liệu ở
// công ty cũ của tài khoản đã chuyển công ty còn tên cũ thì luật lệch (giá bị lộ), nên phải đổi ở mọi công ty chứ không
// chỉ công ty của tài khoản. Không có renamer -> không đọc danh sách công ty.
func (s *Service) cascadeRenamers(ctx context.Context, companyID any, oldName, newName string) error {
	if len(s.renamers) == 0 {
		return nil
	}
	cts, err := s.allCompanyIDs(ctx, companyID)
	if err != nil {
		return err
	}
	for _, ct := range cts {
		for _, r := range s.renamers {
			if err := r.RenameUsername(ctx, ct, oldName, newName); err != nil {
				return err
			}
		}
	}
	return nil
}

// allCompanyIDs: id mọi công ty, công ty của tài khoản (first, nếu có) đứng đầu, bỏ id rỗng / trùng.
func (s *Service) allCompanyIDs(ctx context.Context, first any) ([]any, error) {
	ids, err := s.repo.CompanyIDs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(ids)+1)
	seen := map[string]bool{}
	for _, id := range append([]any{first}, ids...) {
		k := jsval.ToString(id)
		if !jsval.Truthy(id) || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, id)
	}
	return out, nil
}

// UsernameFree (contracts.UsernameCascader, companies đổi mã công ty hỏi trước khi đổi tên): name đã thuộc một tài khoản
// (mọi công ty) -> 409 msgUsernameDup; còn là người tạo sản phẩm của tài khoản đã xoá -> 409 (creatorNameFree); lỗi đọc -> trả lỗi.
func (s *Service) UsernameFree(ctx context.Context, name string) error {
	dup, err := s.repo.UsersByUsername(ctx, name)
	if err != nil {
		return err
	}
	if len(dup) > 0 {
		return apperr.E(409, msgUsernameDup(name))
	}
	return s.creatorNameFree(ctx, name)
}

// accountIn: dòng users đầu tiên theo các tên lần lượt (đúng tên, mọi công ty) mà thuộc công ty companyID; không có -> nil.
func (s *Service) accountIn(ctx context.Context, companyID any, names ...string) (*omap.Map, error) {
	ct := jsval.ToString(companyID)
	for _, n := range names {
		rows, err := s.repo.UsersByUsername(ctx, n)
		if err != nil {
			return nil, err
		}
		for _, u := range rows {
			if jsval.ToString(u.Val("cong_ty_id")) == ct {
				return u, nil
			}
		}
	}
	return nil, nil
}

// renameShown: tài khoản chưa có họ tên thì tên hiển thị = tên đăng nhập, mà nhiều chỗ lưu TÊN HIỂN THỊ (lịch hẹn
// kd_lich_hen.thanh_vien - lọc "lịch hẹn của tôi", kd_khach_hang.quan_ly, mục chỉ có tên trong người phụ trách) -> đổi tên
// đăng nhập là đổi tên hiển thị oldName -> newName, báo listener như đường đổi họ tên với username = tên MỚI (mục có username
// đã được renamer đổi sang tên mới).
//
// Khác notifyRename (đổi họ tên: chạy sau khi lưu, lỗi chỉ ghi log), ở đây chạy TRONG transaction đổi tên đăng nhập và lỗi thì
// huỷ cả transaction: tên đăng nhập đã đổi mà tên hiển thị cũ còn nằm lại thì lịch hẹn / khách của người này không còn khớp
// tài khoản nào (mất "của tôi"), và không có đường nào sửa lại sau đó (tên cũ không còn là tài khoản).
//
// Phải gọi SAU khi dòng users đã mang tên mới: listener bỏ qua chính tài khoản theo username mới khi xét tên cũ có trùng tài
// khoản khác trong công ty không; dòng users còn tên cũ thì bị coi là trùng và mục chỉ có tên không được đổi.
func (s *Service) renameShown(ctx context.Context, companyID any, oldName, newName string) error {
	if s.renames == nil {
		return nil
	}
	return s.renames.UserRenamed(ctx, companyID, newName, oldName, newName)
}

// ForgetUserSession (contracts.UsernameCascader): xoá đệm phiên của tài khoản uid để actor.U đọc tên mới ngay.
func (s *Service) ForgetUserSession(uid any) { s.forgetSession(uid) }

// tx: chạy fn trong 1 transaction. Repo giả trong test unit không có DB -> chạy thẳng.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.db == nil {
		return fn(ctx)
	}
	return s.db.Tx(ctx, fn)
}

// errNoUserRow: lệnh sửa không trúng dòng nào (tài khoản vừa bị xoá) -> huỷ transaction, trả như khi không có dòng.
var errNoUserRow = errors.New("users: không có dòng nào được sửa")

// updateUser: ghi patch; database chưa có cột phong_ban thì bỏ khoá ấy rồi ghi lại (A:380-410).
func (s *Service) updateUser(ctx context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	res, err := s.repo.UpdateUser(ctx, id, patch)
	if err == nil {
		return res, nil
	}
	if !phongBanColErr(err) {
		return nil, permsColErr(err)
	}
	patch.Delete("phong_ban")
	return s.repo.UpdateUser(ctx, id, patch)
}

// saveUser (AdminUpdateUser): ghi patch cho tài khoản u. Tên đăng nhập thật sự đổi -> trong MỘT transaction: đổi tên trong
// dữ liệu của các module (CascadeUsername) rồi ghi users; lỗi ở bước nào cũng huỷ cả hai (không còn nửa đổi nửa không).
//
// Renamer chạy cho MỌI công ty (cascadeRenamers), kể cả khi tài khoản chưa thuộc công ty nào: dữ liệu tài khoản đã tạo (sản
// phẩm, dự án, luật ẩn giá theo người tạo...) ở lại công ty cũ khi super chuyển tài khoản sang công ty khác, và có thể còn ở
// các công ty trước nữa. Tên hiển thị (renameShown) chỉ đổi trong công ty CŨ của tài khoản (u = dòng trước khi sửa).
//
// Tài khoản chưa có họ tên (trước khi sửa) và lần này không đặt họ tên khác rỗng: tên hiển thị đổi theo tên đăng nhập ->
// renameShown sau khi ghi users, cùng transaction. Lần này có đặt họ tên khác rỗng: tên hiển thị đổi sang họ tên, việc của
// notifyRename sau khi lưu (luồng đổi họ tên sẵn có) - không gọi ở đây để listener không chạy hai lần với hai tên mới khác nhau.
func (s *Service) saveUser(ctx context.Context, u *omap.Map, id any, patch *omap.Map) ([]*omap.Map, error) {
	oldName := jsval.StrOr(u.Val("username"), "")
	newName := jsval.StrOr(patch.Val("username"), "")
	if !patch.Has("username") || newName == oldName {
		return s.updateUser(ctx, id, patch)
	}
	ct := u.Val("cong_ty_id")
	shown := jsval.Truthy(ct) && oldName != "" && newName != "" &&
		jsval.Trim(jsval.StrOr(u.Val("ho_ten"), "")) == "" &&
		!(patch.Has("ho_ten") && jsval.Trim(jsval.StrOr(patch.Val("ho_ten"), "")) != "")
	var res []*omap.Map
	err := s.tx(ctx, func(ctx context.Context) error {
		if oldName != "" && newName != "" {
			if err := s.cascadeRenamers(ctx, ct, oldName, newName); err != nil {
				return err
			}
		}
		r, err := s.updateUser(ctx, id, patch)
		if err != nil {
			return err
		}
		if len(r) == 0 {
			return errNoUserRow
		}
		if shown {
			if err := s.renameShown(ctx, ct, oldName, newName); err != nil {
				return err
			}
		}
		res = r
		return nil
	})
	if errors.Is(err, errNoUserRow) {
		return nil, nil
	}
	return res, err
}
