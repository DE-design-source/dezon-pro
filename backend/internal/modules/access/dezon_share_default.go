package access

// Chia sẻ dữ liệu Dezon theo mặc định hệ thống (Quản trị Dezon Pro, newCompany.theoLoai[loai].chiaSe):
// settings kiểm hình dạng khi lưu (CheckDezonShare), companies áp cho công ty tự đăng ký (SetCompanyDezonShare).

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	_ contracts.DezonShareChecker = (*Service)(nil)
	_ contracts.DezonShareSetter  = (*Service)(nil)
)

// CheckDezonShare (contracts.DezonShareChecker): cùng luật hình dạng với PUT dezon-share, không đọc database.
func (s *Service) CheckDezonShare(body any) error {
	if jsval.IsNullish(body) {
		return nil
	}
	m, ok := body.(*omap.Map)
	if !ok {
		return apperr.BadRequest(msgShareShape)
	}
	_, err := parseShare(defaultShare(), m)
	return err
}

// SetCompanyDezonShare (contracts.DezonShareSetter): hệ thống đặt chia sẻ cho công ty companyID (người sửa "he-thong").
// body nil -> không làm gì; chưa có công ty chính / companyID là công ty chính -> bỏ qua; mã dự án lạ -> bỏ mã đó.
func (s *Service) SetCompanyDezonShare(ctx context.Context, companyID any, body any) error {
	if jsval.IsNullish(body) {
		return nil
	}
	m, ok := body.(*omap.Map)
	if !ok {
		return apperr.BadRequest(msgShareShape)
	}
	id := jsval.Str(companyID)
	if id == "" {
		return apperr.NotFound(msgNoCompany)
	}
	main, err := s.shareTarget(ctx, id)
	if err != nil {
		return err
	}
	if main == "" || strings.EqualFold(main, id) {
		return nil
	}
	_, err = s.saveShare(ctx, id, main, m, systemActor.U, true)
	return err
}
