package quotations

// Dự án của công ty chính (Dezon) được chia sẻ cho công ty của phiên (contracts.SharedProjectOpener của projects): CHỈ XEM.
//   - tờ bìa (GetCoverOrInitFor, BuildCoverFromTemplateFor): đọc dưới ngữ cảnh công ty chính; không chia sẻ "boc" -> []; quyền hạng
//     mục của người xem áp tiếp; không chia sẻ "gia" -> chiPhi = 0, "_an": ["chiPhi"] ở cuối mục.
//   - xuất báo giá (ExportBaoGiaFor): cần "boc" và "gia" (403 nếu thiếu); không "von" -> bỏ cột giá vốn / nội bộ + giá nhà thầu
//     Phần thô; không "khach" -> bỏ khách hàng, SĐT, địa chỉ của dự án trong file; quyền mục nhỏ / hạng mục của người xem áp tiếp.
//   - lưu tờ bìa: 403 contracts.MsgDezonShareRO.
//   - dự án chung của công ty khác (share.Peer, N63): như không chia sẻ "gia"; mô tả người dùng tự gõ bị bỏ; không xuất báo giá (403).

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// msgShareExport: xuất báo giá dự án Dezon không được chia sẻ bảng bóc tách hoặc giá bán.
const msgShareExport = "Dự án của Dezon không được chia sẻ bảng bóc tách / giá bán nên không xuất được báo giá"

// msgPeerExport: xuất báo giá dự án chung của công ty khác (N63).
const msgPeerExport = "Dự án của công ty khác chỉ được xem, không xuất được báo giá"

// openShared: chưa nối -> không chia sẻ.
func (s *Service) openShared(ctx context.Context, a *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	if s.opener == nil {
		return ctx, nil, false, nil
	}
	return s.opener.SharedProject(ctx, a, maDA)
}

// shareRO: maDA là dự án Dezon được chia sẻ -> 403.
func (s *Service) shareRO(ctx context.Context, a *actor.Actor, maDA any) error {
	_, sh, ok, err := s.openShared(ctx, a, maDA)
	if err != nil {
		return err
	}
	if ok {
		return apperr.Forbidden(sh.ROMsg())
	}
	return nil
}

// sharedCover: tờ bìa của dự án Dezon maDA (đọc dưới ctx2) cho người xem a (quyền theo ctx); tmpl = dựng từ mẫu.
func (s *Service) sharedCover(ctx, ctx2 context.Context, a *actor.Actor, sh *contracts.DezonShare, maDA any, tmpl bool) ([]any, error) {
	if !sh.Part("boc") {
		return []any{}, nil
	}
	var rows []any
	var err error
	if tmpl {
		rows, err = s.BuildCoverFromTemplate(ctx2, maDA)
	} else {
		rows, err = s.GetCoverOrInit(ctx2, maDA)
	}
	if err != nil {
		return nil, err
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr != nil {
		lines, err := s.lines.GetLines(ctx2, maDA)
		if err != nil {
			return nil, err
		}
		rows = catCoverRows(catCoverCost(rows, lines, exportHidden(cr)), cr)
	}
	if !sh.Part("gia") {
		out := make([]any, len(rows))
		for i, r := range rows {
			if m, ok := r.(*omap.Map); ok && m != nil {
				r = m.Clone().Set("chiPhi", 0.0).Set("_an", []any{"chiPhi"})
			}
			out[i] = r
		}
		rows = out
	}
	if sh.Peer {
		rows = peerCover(rows)
	}
	return rows, nil
}

// peerCover: tờ bìa của dự án chung chỉ còn số thứ tự, tên hạng mục, mô tả theo mẫu; mô tả tự gõ (có thể có giá, ghi chú) = "".
func peerCover(rows []any) []any {
	mau := make(map[string]string, len(qscore.CoverTemplate))
	for _, t := range qscore.CoverTemplate {
		mau[t[0]] = t[2]
	}
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m == nil {
			continue
		}
		stt, moTa := jsval.S(m.Val("stt")), jsval.S(m.Val("moTa"))
		if t, ok := mau[stt]; !ok || t != moTa {
			moTa = ""
		}
		out = append(out, omap.Of("stt", stt, "hangMuc", jsval.S(m.Val("hangMuc")), "moTa", moTa, "chiPhi", 0.0, "_an", []any{"chiPhi"}))
	}
	return out
}

// shareKhach: khoá thông tin khách của dự án (projToObj) bỏ trong file khi không chia sẻ "khach".
var shareKhach = []string{"khachHang", "sdt", "diaChi"}

// sharedExportHide: mục bị bỏ khi xuất báo giá dự án Dezon: quyền của a (exportHideOf + hạng mục) cộng phần không được chia sẻ.
// Luật theo người tạo của a không áp (dòng của công ty chính không có người tạo thuộc công ty của phiên).
func (s *Service) sharedExportHide(ctx context.Context, a *actor.Actor, sh *contracts.DezonShare) (*exportHide, error) {
	if sh.Peer {
		return nil, apperr.Forbidden(msgPeerExport)
	}
	if !sh.Part("boc") || !sh.Part("gia") {
		return nil, apperr.Forbidden(msgShareExport)
	}
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	h := s.exportHideOf(ctx, a)
	if h == nil {
		h = &exportHide{cols: map[string]bool{}}
	}
	h.cat = cr
	if !sh.Part("von") {
		for _, keys := range [][]string{exportSecureCols["von"], exportSecureCols["giaNCC"], exportNoiBo} {
			for _, k := range keys {
				h.cols[k] = true
			}
		}
		h.pt = true
	}
	if !sh.Part("khach") {
		h.proj = func(p *omap.Map) {
			for _, k := range shareKhach {
				if p.Has(k) {
					p.Set(k, "")
				}
			}
		}
	}
	h.ncc, h.th, h.tt = h.cols["ncc"], h.cols["thuongHieu"], h.cols["thanhTien"]
	return h, nil
}
