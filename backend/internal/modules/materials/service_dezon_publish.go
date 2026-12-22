package materials

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
	"qspro-backend/internal/shared/tenant"
)

// Duyệt lên kho Dezon (migration 0100, bảng duyet_dezon): sản phẩm của công ty KHÔNG phải công ty chính được Dezon Pro duyệt thì
// CHÉP sang công ty chính (kho Dezon); bản gốc giữ nguyên. duyet_dezon.ma_dezon = id bản chép, để lần duyệt sau (công ty con sửa
// lại) cập nhật đúng bản chép thay vì tạo bản trùng. Bỏ duyệt -> gỡ bản chép do hệ thống tạo. Công ty con thấy kho Dezon thì
// ghepKhoChung bỏ các bản chép của chính mình (banChepCuaMinh), không thấy SP của mình 2 lần.

const (
	lsDuaLenDezon = "ĐƯA LÊN KHO DEZON"
	lsGoKhoiDezon = "GỠ KHỎI KHO DEZON"
	anDanhDezon   = "Dezon Pro"
)

// cotKhoaDuyNhat: các trục của chỉ mục duy nhất sản phẩm theo công ty (migration 0074: mã + 4 trục biến thể + kích thước +
// thương hiệu + nhà cung cấp + ngành; NULL và "" là một).
var cotKhoaDuyNhat = []string{"nhiet_do_mau_k", "cong_suat_w", "goc_chieu_deg", "mau_sac", "kich_thuoc", "thuong_hieu", "nha_cung_cap", "nganh"}

// dauBanChep: lịch sử (công ty chính) đánh dấu bản chép do hệ thống tạo - chỉ bản như vậy mới bị gỡ khi bỏ duyệt; dòng có sẵn của
// kho Dezon chỉ được gắn liên kết (trùng khoá duy nhất) thì bỏ duyệt không xoá.
func dauBanChep(banChep, goc any) string {
	return "Tạo bản chép SP #" + jsval.ToString(banChep) + " từ SP #" + jsval.ToString(goc)
}

// asCompany: ctx làm việc trong công ty id - như super "xem như" công ty (x-view-company): mọi truy vấn bảng theo công ty tự lọc
// và tự gắn cong_ty_id = id. Giữ transaction đang mở trong ctx.
func asCompany(ctx context.Context, id any) context.Context {
	c := tenant.From(ctx)
	c.ViewAs = id
	return tenant.With(ctx, c)
}

// congTyChinh: id công ty chính (cờ la_cong_ty_chinh); không có -> nil.
func (s *Service) congTyChinh(ctx context.Context) (any, error) {
	// NoScope: công ty chính là công ty khác công ty đang đăng nhập, lọc tường minh theo cờ (như spChungID)
	dz, err := s.repo.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(dz) == 0 {
		return nil, err
	}
	return dz[0].Val("id"), nil
}

// tenCongTy: tên công ty id (ghi lịch sử); lỗi / không có -> id.
func (s *Service) tenCongTy(ctx context.Context, id any) string {
	// NoScope: đọc tên công ty theo id tường minh (cong_ty không thuộc phạm vi công ty)
	r, err := s.repo.Select(ctx, "cong_ty", database.SelectOpt{Select: "ten", Filter: database.Eq("id", id), Limit: 1, NoScope: true})
	if err == nil && len(r) > 0 && trimS(r[0].Val("ten")) != "" {
		return trimS(r[0].Val("ten"))
	}
	return jsval.ToString(id)
}

// nguoiThaoTac: tên người đang duyệt - nguoi_duyet vừa ghi trên SP gốc (SetSpDuyet ghi trước khi gọi), không có thì tra theo uid.
func (s *Service) nguoiThaoTac(ctx context.Context, src *omap.Map) string {
	if src != nil && trimS(src.Val("nguoi_duyet")) != "" {
		return trimS(src.Val("nguoi_duyet"))
	}
	if uid := tenant.UID(ctx); uid != nil && s.users != nil {
		if u, err := s.users.GetByID(ctx, uid); err == nil && u != nil && trimS(u.Val("username")) != "" {
			return trimS(u.Val("username"))
		}
	}
	return anDanhDezon
}

// locKhoaDuyNhat: bộ lọc dòng trùng khoá duy nhất (cotKhoaDuyNhat) với row, mã ma.
func locKhoaDuyNhat(ma string, row *omap.Map) string {
	conds := make([]string, len(cotKhoaDuyNhat))
	for i, col := range cotKhoaDuyNhat {
		if v := row.Val(col); rong(v) {
			conds[i] = "or(" + col + ".is.null," + col + ".eq.)"
		} else {
			conds[i] = col + ".eq." + jsval.EncodeURIComponent(`"`+reFilterEsc.ReplaceAllString(jsval.ToString(v), `\$0`)+`"`)
		}
	}
	return database.Eq("ma_sp", ma) + "&and=(" + strings.Join(conds, ",") + ")"
}

// dezonPublish: gọi từ SetSpDuyet SAU khi đã ghi trạng thái duyệt của các dòng rows (dòng db_san_pham của công ty hiện hành).
// approve = true: chép / cập nhật bản chép ở kho Dezon + duyet_dezon approved; false: gỡ bản chép + duyet_dezon về pending.
// Công ty hiện hành là công ty chính, hoặc không có công ty chính -> không làm gì.
func (s *Service) dezonPublish(ctx context.Context, rows []omap.Map, approve bool) error {
	ps := make([]*omap.Map, len(rows))
	for i := range rows {
		ps[i] = &rows[i]
	}
	return s.dezonPublishRows(ctx, ps, approve)
}

// dezonPublishRows: như dezonPublish, nhận con trỏ dòng. Dừng ở dòng lỗi đầu tiên (các dòng trước đã xong, mỗi dòng 1 transaction).
func (s *Service) dezonPublishRows(ctx context.Context, rows []*omap.Map, approve bool) error {
	ct := tenant.TenantID(ctx)
	if len(rows) == 0 {
		return nil
	}
	main, err := s.congTyChinh(ctx)
	if err != nil {
		return err
	}
	if !jsval.Truthy(main) || jsval.ToString(main) == jsval.ToString(ct) {
		return nil
	}
	var loi error
	doi := false
	for _, r := range rows {
		if r == nil {
			continue
		}
		id := trimS(r.Val("id"))
		if id == "" {
			continue
		}
		// super không gửi x-view-company (ctx không có công ty): làm việc trong công ty của chính dòng đó
		cctx := ctx
		if !jsval.Truthy(ct) {
			rct := r.Val("cong_ty_id")
			if !jsval.Truthy(rct) || jsval.ToString(rct) == jsval.ToString(main) {
				continue
			}
			cctx = asCompany(ctx, rct)
		}
		var xong bool
		if approve {
			xong, err = s.duaLenDezon(cctx, main, id)
		} else {
			xong, err = s.goKhoiDezon(cctx, main, id)
		}
		doi = doi || xong
		if err != nil {
			loi = err
			break
		}
	}
	if doi {
		s.cacheClear()
	}
	return loi
}

// docDuyet: dòng duyet_dezon của SP id trong công ty của ctx; chưa có -> nil.
func (s *Service) docDuyet(ctx context.Context, id string) (*omap.Map, error) {
	rv, err := s.repo.Select(ctx, "duyet_dezon", database.SelectOpt{Select: "*",
		Filter: "loai=eq.sp&" + database.Eq("khoa", id), Limit: 1})
	if err != nil || len(rv) == 0 {
		return nil, err
	}
	return rv[0], nil
}

// ghiDuyet: sửa dòng duyet_dezon rv (có) hoặc thêm mới (công ty của ctx); hai yêu cầu cùng thêm -> 23505 thì sửa.
func (s *Service) ghiDuyet(ctx context.Context, rv *omap.Map, id string, patch *omap.Map) error {
	patch.Set("updated_at", jsval.NowISO())
	if rv != nil {
		_, err := s.repo.Update(ctx, "duyet_dezon", database.Eq("id", rv.Val("id")), patch)
		return err
	}
	row := omap.Of("loai", "sp", "khoa", id)
	patch.Each(func(k string, v any) { row.Set(k, v) })
	_, err := s.repo.InsertOne(ctx, "duyet_dezon", row)
	if database.CodeOf(err) == "23505" {
		_, err = s.repo.Update(ctx, "duyet_dezon", "loai=eq.sp&"+database.Eq("khoa", id), patch)
	}
	return err
}

// banChepCon: bản chép id ở công ty chính (ctx đã là công ty chính) còn không.
func (s *Service) banChepCon(mctx context.Context, id any) (bool, error) {
	if !jsval.Truthy(id) || !isDigits(trimS(id)) {
		return false, nil
	}
	r, err := s.repo.Select(mctx, "db_san_pham", database.SelectOpt{Select: "id", Filter: database.Eq("id", trimS(id)), Limit: 1})
	return len(r) > 0, err
}

// laBanChepTao: dòng link của kho Dezon (mctx đã là công ty chính) là bản chép do hệ thống tạo từ SP goc (dấu dauBanChep trong lịch sử).
func (s *Service) laBanChepTao(mctx context.Context, link, goc string) (bool, error) {
	dau, err := s.repo.Select(mctx, "db_san_pham_history", database.SelectOpt{Select: "id",
		Filter: "field=eq." + jsval.EncodeURIComponent(lsDuaLenDezon) + "&new_value=like." +
			jsval.EncodeURIComponent(dauBanChep(link, goc)+" ") + "*", Limit: 1})
	return len(dau) > 0, err
}

// duaLenDezon: chép SP id (công ty của ctx) lên kho Dezon (công ty main). Trả true khi có ghi.
// Ô trống của SP gốc không đè lên giá trị đang có ở kho Dezon khi: (1) dòng đó là SP có sẵn của Dezon, chỉ được gắn liên kết (lần
// đầu theo khoá duy nhất, các lần sau qua ma_dezon); (2) cột giá, kể cả bản chép do hệ thống tạo: công ty ở mức "Thấy, không giá"
// không đọc được giá nên ô trống không có nghĩa là xoá giá. Ô trống ngoài giá của bản chép tự tạo vẫn xoá theo bản gốc.
func (s *Service) duaLenDezon(ctx context.Context, main any, id string) (bool, error) {
	ct := tenant.TenantID(ctx)
	mctx := asCompany(ctx, main)
	var src *omap.Map
	var copyID any
	taoMoi, tuTao := false, false
	err := s.tx(ctx, func(tctx context.Context) error {
		mctx := asCompany(tctx, main)
		rs, err := s.repo.Select(tctx, "db_san_pham", database.SelectOpt{Select: "*", Filter: database.Eq("id", id), Limit: 1})
		if err != nil {
			return err
		}
		if len(rs) == 0 || jsval.ToString(rs[0].Val("cong_ty_id")) != jsval.ToString(ct) {
			return nil
		}
		src = rs[0]
		rv, err := s.docDuyet(tctx, id)
		if err != nil {
			return tblErr(err, "duyet_dezon")
		}
		who, now := s.nguoiThaoTac(tctx, src), jsval.NowISO()
		ngay := jsval.Or(src.Val("ngay_duyet"), now)
		ma := trimS(src.Val("ma_sp"))
		// đích: bản chép đã liên kết còn tồn tại; không thì dòng kho Dezon trùng khoá duy nhất (gắn liên kết, không tạo trùng)
		if rv != nil {
			ok, err := s.banChepCon(mctx, rv.Val("ma_dezon"))
			if err != nil {
				return err
			}
			if ok {
				link := trimS(rv.Val("ma_dezon"))
				copyID = link
				if tuTao, err = s.laBanChepTao(mctx, link, id); err != nil {
					return err
				}
			}
		}
		if copyID == nil && ma != "" {
			dup, err := s.repo.Select(mctx, "db_san_pham", database.SelectOpt{Select: "id", Filter: locKhoaDuyNhat(ma, src), Order: "id.asc", Limit: 1})
			if err != nil {
				return err
			}
			if len(dup) > 0 {
				copyID = dup[0].Val("id")
			}
		}
		loiTrung := func(err error) error {
			if database.CodeOf(err) == "23505" {
				return apperr.New("Kho Dezon đã có sản phẩm mã " + ma + " cùng thương hiệu, nhà cung cấp và biến thể")
			}
			return apperr.ColErr(err)
		}
		if copyID != nil {
			patch := omap.New()
			src.Each(func(col string, v any) {
				if boQuaKhiSaoChep[col] || (rong(v) && (!tuTao || giaChiaSe[mucCot(col)])) {
					return
				}
				patch.Set(col, v)
			})
			patch.Set("da_duyet", true).Set("nguoi_duyet", who).Set("ngay_duyet", ngay).Set("nguoi_sua", who)
			if _, err := s.repo.Update(mctx, "db_san_pham", database.Eq("id", copyID), patch); err != nil {
				return loiTrung(err)
			}
		} else {
			row := omap.New()
			src.Each(func(col string, v any) {
				if !boQuaKhiSaoChep[col] && !rong(v) {
					row.Set(col, v)
				}
			})
			row.Set("da_duyet", true).Set("nguoi_duyet", who).Set("ngay_duyet", ngay).Set("nguoi_tao", who).Set("ngay_tao", now)
			res, err := s.repo.InsertOne(mctx, "db_san_pham", row)
			if err != nil {
				return loiTrung(err)
			}
			if len(res) == 0 || res[0] == nil || !jsval.Truthy(res[0].Val("id")) {
				return apperr.New("Không chép được sản phẩm lên kho Dezon")
			}
			copyID, taoMoi = res[0].Val("id"), true
		}
		gui := jsval.Or(trimS(src.Val("nguoi_sua")), trimS(src.Val("nguoi_tao")))
		if rv != nil && trimS(rv.Val("nguoi_gui")) != "" {
			gui = rv.Val("nguoi_gui")
		}
		if err := s.ghiDuyet(tctx, rv, id, omap.Of("ten", jsval.S(src.Val("ten_sp")), "trang_thai", "approved", "ly_do", nil,
			"nguoi_gui", gui, "nguoi_duyet", who, "ngay_duyet", ngay, "ma_dezon", jsval.ToString(copyID))); err != nil {
			return tblErr(err, "duyet_dezon")
		}
		return nil
	})
	if err != nil || src == nil {
		return false, err
	}
	// lịch sử + audit SAU transaction
	who := s.nguoiThaoTac(ctx, src)
	a := &actor.Actor{UID: tenant.UID(ctx), U: who, R: tenant.From(ctx).Role}
	ma, ten := jsval.S(src.Val("ma_sp")), jsval.S(src.Val("ten_sp"))
	maLS := ma
	if maLS == "" {
		maLS = ten
	}
	tenCT := s.tenCongTy(ctx, tenant.TenantID(ctx))
	moiChinh := "Cập nhật SP #" + jsval.ToString(copyID) + " từ SP #" + id
	if taoMoi {
		moiChinh = dauBanChep(copyID, id)
	}
	s.spHistory(mctx, a, maLS, []change{{lsDuaLenDezon, "", moiChinh + " của " + tenCT + " (bởi " + who + ")"}})
	s.spHistory(ctx, a, maLS, []change{{lsDuaLenDezon, "", "Đã đưa lên kho Dezon (SP #" + jsval.ToString(copyID) + ", bởi " + who + ")"}})
	s.logAudit(ctx, a, "dua_len_dezon", "Đưa SP "+ma+" ("+ten+") lên kho Dezon: SP #"+jsval.ToString(copyID))
	return true, nil
}

// goKhoiDezon: bỏ duyệt SP id (công ty của ctx): gỡ bản chép do hệ thống tạo ở kho Dezon, duyet_dezon về pending.
// Dòng kho Dezon có sẵn chỉ được gắn liên kết (không có dấu dauBanChep) thì giữ, chỉ bỏ liên kết. Trả true khi có ghi.
func (s *Service) goKhoiDezon(ctx context.Context, main any, id string) (bool, error) {
	var rv, banChep *omap.Map
	err := s.tx(ctx, func(tctx context.Context) error {
		mctx := asCompany(tctx, main)
		var err error
		if rv, err = s.docDuyet(tctx, id); err != nil {
			return tblErr(err, "duyet_dezon")
		}
		if rv == nil {
			return nil
		}
		if link := trimS(rv.Val("ma_dezon")); isDigits(link) {
			bc, err := s.repo.Select(mctx, "db_san_pham", database.SelectOpt{Select: "id,ma_sp,ten_sp", Filter: database.Eq("id", link), Limit: 1})
			if err != nil {
				return err
			}
			if len(bc) > 0 {
				tuTao, err := s.laBanChepTao(mctx, link, id)
				if err != nil {
					return err
				}
				if tuTao {
					banChep = bc[0]
					if _, err := s.repo.Remove(mctx, "db_san_pham", database.Eq("id", link)); err != nil {
						return err
					}
					// NoScope: combo / yêu thích của MỌI công ty trỏ tới bản chép vừa xoá; điều kiện tường minh theo id bản chép
					// (dòng của công ty chính, đã kiểm ở trên). Lỗi (bảng chưa có) bỏ qua như DeleteDbProduct.
					ns := database.Opt{NoScope: true}
					_, _ = s.repo.Remove(tctx, "sp_combo", database.Eq("sp_id", link), ns)
					_, _ = s.repo.Remove(tctx, "sp_combo", database.Eq("sp_kem_id", link), ns)
					_, _ = s.repo.Remove(tctx, "sp_yeu_thich", database.Eq("sp_id", link), ns)
				}
			}
		}
		if err := s.ghiDuyet(tctx, rv, id, omap.Of("trang_thai", "pending", "ma_dezon", nil, "nguoi_duyet", nil, "ngay_duyet", nil)); err != nil {
			return tblErr(err, "duyet_dezon")
		}
		return nil
	})
	if err != nil || rv == nil {
		return false, err
	}
	if banChep != nil {
		who := s.nguoiThaoTac(ctx, nil)
		a := &actor.Actor{UID: tenant.UID(ctx), U: who, R: tenant.From(ctx).Role}
		ma, ten := jsval.S(banChep.Val("ma_sp")), jsval.S(banChep.Val("ten_sp"))
		maLS := ma
		if maLS == "" {
			maLS = ten
		}
		moi := "Gỡ SP #" + trimS(banChep.Val("id")) + " (chép từ SP #" + id + " của " + s.tenCongTy(ctx, tenant.TenantID(ctx)) + ", bởi " + who + ")"
		s.spHistory(asCompany(ctx, main), a, maLS, []change{{lsGoKhoiDezon, ten, moi}})
		s.spHistory(ctx, a, maLS, []change{{lsGoKhoiDezon, "", "Đã gỡ khỏi kho Dezon (bởi " + who + ")"}})
		s.logAudit(ctx, a, "go_khoi_dezon", "Gỡ SP "+ma+" ("+ten+") khỏi kho Dezon")
	}
	return true, nil
}

// banChepCuaMinh: id các bản chép ở kho Dezon của SP do CHÍNH công ty trong ctx tạo - ghepKhoChung bỏ khỏi danh mục để công ty
// không thấy SP của mình 2 lần. Lấy mọi dòng còn ma_dezon, không chỉ approved: công ty sửa lại SP đã duyệt thì dòng về pending
// nhưng bản chép (bản cũ) vẫn ở kho Dezon tới lần duyệt sau. Chỉ tính khi SP gốc (khoa) còn trong rieng (danh mục của chính công
// ty): đã xoá SP gốc thì dòng kho Dezon hiện lại như của người khác. Chưa có bảng duyet_dezon (chưa migrate 0100) -> rỗng.
func (s *Service) banChepCuaMinh(ctx context.Context, rieng []any) (map[string]bool, error) {
	rows, err := s.repo.Select(ctx, "duyet_dezon", database.SelectOpt{Select: "ma_dezon,khoa",
		Filter: "loai=eq.sp&ma_dezon=not.is.null", Limit: qscore.LIM})
	if err != nil {
		if reThieuTbl.MatchString(err.Error()) {
			logger.Error("duyet_dezon", err.Error())
			return nil, nil
		}
		return nil, err
	}
	con := make(map[string]bool, len(rieng))
	for _, p := range rieng {
		con[trimS(p.(*omap.Map).Val("recordId"))] = true
	}
	out := map[string]bool{}
	for _, r := range rows {
		if k := trimS(r.Val("ma_dezon")); k != "" && con[trimS(r.Val("khoa"))] {
			out[k] = true
		}
	}
	return out, nil
}
