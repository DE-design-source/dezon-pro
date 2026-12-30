package quoterequests

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// SupplierList: {requests} gửi cho công ty nhà cung cấp của phiên, mới trước.
func (s *Service) SupplierList(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	ncc, err := s.allowSupplier(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.SupplierRequests(ctx, ncc)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.SupplierItems(ctx, ncc, rowIDs(rows), false)
	if err != nil {
		return nil, err
	}
	names, err := s.senderNames(ctx, rows)
	if err != nil {
		return nil, err
	}
	n, out := countItems(items), make([]any, len(rows))
	for i, r := range rows {
		out[i] = s.supplierCardOut(r, n[jsval.Str(r.Val("id"))], names[jsval.Str(r.Val("cong_ty_id"))])
	}
	return omap.Of("requests", out), nil
}

func (s *Service) senderNames(ctx context.Context, rows []*omap.Map) (map[string]string, error) {
	ids, seen := []string{}, map[string]bool{}
	for _, r := range rows {
		if ct := jsval.Str(r.Val("cong_ty_id")); ct != "" && !seen[ct] {
			seen[ct] = true
			ids = append(ids, ct)
		}
	}
	return s.repo.CompanyNames(ctx, ids)
}

// supplierRow: yêu cầu id gửi cho ncc; gửi cho công ty khác hoặc không có -> 404.
func (s *Service) supplierRow(ctx context.Context, ncc, id string, lock bool) (*omap.Map, error) {
	r, err := s.repo.SupplierRequest(ctx, ncc, id, lock)
	if err == nil && r == nil {
		err = errNotFound
	}
	return r, err
}

func (s *Service) supplierDetail(ctx context.Context, ncc, id string) (*omap.Map, error) {
	r, err := s.supplierRow(ctx, ncc, id, false)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.SupplierItems(ctx, ncc, []any{r.Val("id")}, true)
	if err != nil {
		return nil, err
	}
	names, err := s.senderNames(ctx, []*omap.Map{r})
	if err != nil {
		return nil, err
	}
	return s.supplierDetailOut(r, items, names[jsval.Str(r.Val("cong_ty_id"))]), nil
}

// SupplierGet: chi tiết 1 yêu cầu gửi cho công ty của phiên.
func (s *Service) SupplierGet(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	ncc, id, err := s.supplierAt(ctx, a, "view", rawID)
	if err != nil {
		return nil, err
	}
	return s.supplierDetail(ctx, ncc, id)
}

func (s *Service) supplierAt(ctx context.Context, a *actor.Actor, action, rawID string) (ncc, id string, err error) {
	if ncc, err = s.allowSupplier(ctx, a, action); err != nil {
		return "", "", err
	}
	id, err = parseID(rawID)
	return ncc, id, err
}

// SupplierView: ghi giờ nhà cung cấp mở yêu cầu lần đầu, không đổi phiên bản -> {viewedAt}.
func (s *Service) SupplierView(ctx context.Context, a *actor.Actor, rawID string) (*omap.Map, error) {
	ncc, id, err := s.supplierAt(ctx, a, "view", rawID)
	if err != nil {
		return nil, err
	}
	if err = s.repo.MarkViewed(ctx, ncc, id, s.nowISO()); err != nil {
		return nil, err
	}
	r, err := s.supplierRow(ctx, ncc, id, false)
	if err != nil {
		return nil, err
	}
	return omap.Of("viewedAt", strOrNil(r.Val("xem_luc"))), nil
}

// answerIn: phần chung của báo giá (VAT, giao hàng, hiệu lực, ghi chú), chỉ khoá được gửi.
func answerIn(body *omap.Map) (*omap.Map, error) {
	p := omap.New()
	if body.Has("vatPct") {
		v := body.Val("vatPct")
		if v != nil {
			n, ok := v.(float64)
			if !ok || !(n >= 0 && n <= 100) {
				return nil, apperr.BadRequest("VAT phải từ 0 đến 100%")
			}
			v = jsval.RoundTo(n, 2)
		}
		p.Set("vat_pct", v)
	}
	for _, f := range []struct {
		key, col, label string
		max             int
	}{{"deliveryNote", "giao_hang", "Thời gian giao hàng", maxDelivery}, {"note", "ghi_chu_ncc", "Ghi chú", maxNote}} {
		if body.Has(f.key) {
			t, err := textIn(body, f.key, f.label, f.max)
			if err != nil {
				return nil, err
			}
			p.Set(f.col, t)
		}
	}
	if body.Has("validUntil") {
		d, err := dateIn(body, "validUntil", "Ngày hiệu lực")
		if err != nil {
			return nil, err
		}
		p.Set("hieu_luc", d)
	}
	return p, nil
}

// SupplierSave: lưu nháp (submit = false, chỉ khi Đã gửi) hoặc gửi báo giá (submit = true, Đã gửi / Đã báo giá -> Đã báo giá) -> chi tiết.
// Dòng hàng: editsIn, saveLines. Tạm tính do máy chủ cộng lại từ mọi dòng còn báo giá.
func (s *Service) SupplierSave(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	ncc, id, err := s.supplierAt(ctx, a, "edit", rawID)
	if err != nil {
		return nil, err
	}
	version, err := versionIn(body.Val("version"))
	if err != nil {
		return nil, err
	}
	submit, ok := body.Val("submit").(bool)
	if !ok {
		return nil, apperr.BadRequest("Thiếu submit (true = gửi báo giá, false = lưu nháp)")
	}
	edits, err := editsIn(body)
	if err != nil {
		return nil, err
	}
	patch, err := answerIn(body)
	if err != nil {
		return nil, err
	}
	name, err := s.myName(ctx, a)
	if err != nil {
		return nil, err
	}
	var r *omap.Map
	revised := false
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.supplierRow(ctx, ncc, id, true)
		if err != nil {
			return err
		}
		if jsval.ToNumber(cur.Val("phien_ban")) != version {
			return errStale
		}
		st := jsval.Str(cur.Val("trang_thai"))
		if st == stQuoted && !submit {
			return apperr.E(409, "Báo giá đã gửi, không lưu nháp được. Sửa xong bấm Gửi báo giá để cập nhật")
		}
		if st != stSent && st != stQuoted {
			return apperr.E(409, "Yêu cầu đã đóng, không báo giá được nữa")
		}
		revised = !draftHidden(cur)
		if err := s.saveLines(ctx, ncc, id, cur.Val("id"), edits, submit, patch); err != nil {
			return err
		}
		now := s.nowISO()
		if submit {
			patch.Set("trang_thai", stQuoted).Set("bao_gia_luc", now).Set("ten_nguoi_bao", name)
		}
		r, err = s.repo.SupplierUpdate(ctx, ncc, id, patch.Set("phien_ban", version+1).Set("cap_nhat", now))
		if err == nil && r == nil {
			err = errNotFound
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if submit {
		s.audit(ctx, a, "Gửi báo giá", jsval.Str(r.Val("ten_du_an")), ncc)
		title := "Nhà cung cấp đã báo giá"
		if revised {
			title = "Nhà cung cấp cập nhật báo giá"
		}
		s.toSender(ctx, r, kindQuoted, title, "đã gửi báo giá cho dự án "+jsval.Str(r.Val("ten_du_an")))
	}
	return s.supplierDetail(ctx, ncc, id)
}

// SupplierDecline: nhà cung cấp từ chối báo giá (Đã gửi / Đã báo giá), lý do bắt buộc -> chi tiết.
func (s *Service) SupplierDecline(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	ncc, id, err := s.supplierAt(ctx, a, "edit", rawID)
	if err != nil {
		return nil, err
	}
	version, err := versionIn(body.Val("version"))
	if err != nil {
		return nil, err
	}
	reason, err := textIn(body, "reason", "Lý do", maxReason)
	if err != nil {
		return nil, err
	}
	if reason == "" {
		return nil, apperr.BadRequest("Nhập lý do từ chối")
	}
	var r *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.supplierRow(ctx, ncc, id, true)
		if err != nil {
			return err
		}
		if jsval.ToNumber(cur.Val("phien_ban")) != version {
			return errStale
		}
		if st := jsval.Str(cur.Val("trang_thai")); st != stSent && st != stQuoted {
			return apperr.E(409, "Yêu cầu đã đóng, không từ chối được nữa")
		}
		r, err = s.repo.SupplierUpdate(ctx, ncc, id, omap.Of("trang_thai", stRejected, "dong_boi", bySupplier, "ly_do", reason,
			"phien_ban", version+1, "cap_nhat", s.nowISO()))
		if err == nil && r == nil {
			err = errNotFound
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, a, "Từ chối báo giá", jsval.Str(r.Val("ten_du_an")), ncc)
	s.toSender(ctx, r, kindDeclined, "Nhà cung cấp từ chối báo giá", "từ chối báo giá dự án "+jsval.Str(r.Val("ten_du_an"))+": "+reason)
	return s.supplierDetail(ctx, ncc, id)
}
