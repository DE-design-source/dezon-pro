package users

import (
	"context"
	"strings"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tên đăng nhập đuôi mã công ty (chỉ bản Go, 2026-12-10): tài khoản không phải super có tên "<tên>.<mã công ty>"
// (công ty mã decox -> dung.decox). Máy chủ tự nối đuôi khi tạo mới / đổi tên; super chuyển tài khoản sang công ty khác thì
// đuôi ".<mã cũ>" đổi thành ".<mã mới>". Tài khoản đang có không theo quy tắc mà không đổi tên / công ty thì giữ nguyên.

// ctSuffix: đuôi ".<mã>" (mã trim, chữ thường); mã rỗng -> "".
func ctSuffix(ma string) string {
	ma = toLowerCase(strings.TrimSpace(ma))
	if ma == "" {
		return ""
	}
	return "." + ma
}

// withCtSuffix: username chưa kết thúc bằng ".<mã>" thì nối thêm; mã rỗng -> giữ nguyên.
func withCtSuffix(username, ma string) string {
	suf := ctSuffix(ma)
	if suf == "" || strings.HasSuffix(username, suf) {
		return username
	}
	return username + suf
}

// swapCtSuffix: username có đuôi ".<mã cũ>" (phần đầu khác rỗng) -> đổi sang ".<mã mới>"; còn lại (không có đuôi cũ,
// một trong hai mã rỗng, hai mã như nhau) giữ nguyên.
func swapCtSuffix(username, oldMa, newMa string) string {
	o, n := ctSuffix(oldMa), ctSuffix(newMa)
	if o == "" || n == "" || o == n || len(username) <= len(o) || !strings.HasSuffix(username, o) {
		return username
	}
	return strings.TrimSuffix(username, o) + n
}

// ctUsername: tên cuối của tài khoản không phải super = withCtSuffix; phần trước đuôi rỗng hoặc tên cuối sai dạng -> msgUsername.
func ctUsername(username, ma string) (string, error) {
	name := withCtSuffix(username, ma)
	if suf := ctSuffix(ma); suf != "" && name == suf {
		return "", apperr.New(msgUsername)
	}
	if !reUsername.MatchString(name) {
		return "", apperr.New(msgUsername)
	}
	return name, nil
}

// maOf: mã của công ty (ctOut_ của CompanyReader); nil -> "".
func maOf(ct *omap.Map) string {
	if ct == nil {
		return ""
	}
	return jsval.Trim(jsval.StrOr(ct.Val("ma"), ""))
}

// companyMa: mã công ty id (id rỗng, không có công ty, chưa nối CompanyReader -> "").
func (s *Service) companyMa(ctx context.Context, id any) (string, error) {
	if s.companies == nil || !jsval.Truthy(id) {
		return "", nil
	}
	ct, err := s.companies.GetCongTy(ctx, id)
	if err != nil {
		return "", err
	}
	return maOf(ct), nil
}

// msgUsernameDup: tên đăng nhập đã có tài khoản khác dùng (câu của adminCreateUser A:337).
func msgUsernameDup(username string) string {
	return `Tên đăng nhập "` + username + `" đã có người dùng — chọn tên khác`
}

// renameUsername (AdminUpdateUser): tính tên đăng nhập mới của tài khoản u khi gửi khoá username (khác tên đang có) hoặc
// super chuyển công ty (patch có cong_ty_id khác công ty hiện tại), rồi ghi vào patch. Vai trò sau khi sửa là super -> miễn
// đuôi (đổi tên tự do, chuyển công ty không đổi tên). Tên mới trùng tài khoản khác -> 409; tên của tài khoản đã xoá còn là
// người tạo sản phẩm -> 409 (creatorNameFree). Không đổi gì -> patch giữ nguyên.
func (s *Service) renameUsername(ctx context.Context, u, fields, patch *omap.Map) error {
	cur := jsval.StrOr(u.Val("username"), "")
	name, renamed := cur, false
	if fields.Has("username") {
		typed := toLowerCase(jsval.Trim(jsval.StrOr(fields.Val("username"), "")))
		if typed != cur { // gửi lại đúng tên đang có = không đổi tên
			if !reUsername.MatchString(typed) {
				return apperr.New(msgUsername)
			}
			name, renamed = typed, true
		}
	}
	oldCt := u.Val("cong_ty_id")
	newCt := oldCt
	if patch.Has("cong_ty_id") {
		newCt = patch.Val("cong_ty_id")
	}
	move := jsval.StrOr(newCt, "") != jsval.StrOr(oldCt, "")
	if !renamed && !move {
		return nil
	}
	role := u.Val("role")
	if patch.Has("role") {
		role = patch.Val("role")
	}
	if !jsval.StrictEquals(role, "super") {
		newMa, err := s.companyMa(ctx, newCt)
		if err != nil {
			return err
		}
		if move {
			oldMa, err := s.companyMa(ctx, oldCt)
			if err != nil {
				return err
			}
			name = swapCtSuffix(name, oldMa, newMa)
		}
		if renamed {
			if name, err = ctUsername(name, newMa); err != nil {
				return err
			}
		}
	}
	if name == cur {
		return nil
	}
	dup, err := s.repo.UsersByUsername(ctx, name)
	if err != nil {
		return err
	}
	for _, d := range dup {
		if jsval.ToString(d.Val("id")) != jsval.ToString(u.Val("id")) {
			return apperr.E(409, msgUsernameDup(name))
		}
	}
	if err := s.creatorNameFree(ctx, name); err != nil {
		return err
	}
	patch.Set("username", name)
	return nil
}
