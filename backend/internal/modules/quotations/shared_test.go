package quotations

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type zzOpener struct{ sh *contracts.DezonShare }

func (f zzOpener) SharedProject(ctx context.Context, _ *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	if jsval.S(maDA) != "DZ1" {
		return ctx, nil, false, nil
	}
	return tenant.With(ctx, tenant.Ctx{CongTyID: "A", ViewAs: "A", Role: "admin"}), f.sh, true, nil
}

// coCover: tờ bìa / dòng chỉ có ở công ty "A".
type coCover struct{ *fakeRepo }

func (r coCover) CoverRows(ctx context.Context, maDA any) ([]*omap.Map, error) {
	if tenant.TenantID(ctx) != "A" {
		return nil, nil
	}
	return r.fakeRepo.CoverRows(ctx, maDA)
}

type coLines struct{}

func (coLines) GetLines(ctx context.Context, _ any) ([]any, error) {
	if tenant.TenantID(ctx) != "A" {
		return []any{}, nil
	}
	return []any{omap.Of("nhom", "3.2.1", "thanhTienBan", 500.0)}, nil
}

func zzShareQuote(parts map[string]bool) (*Service, context.Context, *actor.Actor) {
	r := coCover{&fakeRepo{rows: []*omap.Map{omap.Of("id", 1.0, "ma_da", "DZ1", "stt", "3.2", "hang_muc", "Thiết bị", "chi_phi", 500.0, "sort_no", 0.0)}}}
	s := New(Deps{Repo: r, Lines: coLines{}, Shared: zzOpener{sh: &contracts.DezonShare{MainID: "A", Projects: "all", Parts: parts}}})
	return s, tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "admin", CongTyID: "B"}), &actor.Actor{UID: "u", U: "b", R: "admin", CT: "B"}
}

func TestSharedCover(t *testing.T) {
	s, ctx, a := zzShareQuote(map[string]bool{"gia": true, "boc": true})
	cv, err := s.GetCoverOrInitFor(ctx, a, "DZ1")
	if err != nil || len(cv) != 1 || jsval.Get(cv[0], "chiPhi") != 500.0 {
		t.Fatalf("tờ bìa chia sẻ: %v %v", cv, err)
	}
	s, ctx, a = zzShareQuote(map[string]bool{"gia": false, "boc": true})
	cv, _ = s.GetCoverOrInitFor(ctx, a, "DZ1")
	if jsval.Get(cv[0], "chiPhi") != 0.0 || jsval.S(jsval.AsArray(jsval.Get(cv[0], "_an"))[0]) != "chiPhi" {
		t.Fatalf("không chia sẻ giá bán: %v", cv)
	}
	tm, _ := s.BuildCoverFromTemplateFor(ctx, a, "DZ1")
	for _, r := range tm {
		if jsval.Get(r, "chiPhi") != 0.0 {
			t.Fatalf("mẫu còn giá: %v", r)
		}
	}
	s, ctx, a = zzShareQuote(map[string]bool{"gia": true, "boc": false})
	if cv, _ := s.GetCoverOrInitFor(ctx, a, "DZ1"); len(cv) != 0 {
		t.Fatalf("không chia sẻ bóc tách mà có tờ bìa: %v", cv)
	}
	if _, err := s.SaveCoverFor(ctx, a, "DZ1", []any{}); err == nil || err.Error() != contracts.MsgDezonShareRO {
		t.Fatalf("lưu tờ bìa: %v", err)
	}
	if _, err := s.ExportBaoGiaFor(ctx, a, "DZ1", []any{}, nil, nil, nil, nil, nil, nil, nil); err == nil || err.Error() != msgShareExport {
		t.Fatalf("xuất khi không chia sẻ bóc tách: %v", err)
	}
}

func TestSharedExportHide(t *testing.T) {
	s, ctx, a := zzShareQuote(map[string]bool{"gia": true, "boc": true, "von": false, "khach": false})
	h, err := s.sharedExportHide(ctx, a, s.opener.(zzOpener).sh)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"giaNCC", "chietKhau", "giaDaiLy", "lnPct", "markup", "margin", "lnVnd", "donGiaVon"} {
		if !h.cols[k] {
			t.Fatalf("cột %s chưa bị bỏ", k)
		}
	}
	if h.cols["thanhTien"] || h.cols["donGia"] || !h.pt {
		t.Fatalf("cột giá bán bị bỏ nhầm / giá nhà thầu còn: %v %v", h.cols, h.pt)
	}
	p := omap.Of("ten", "x", "khachHang", "Ông A", "sdt", "09", "diaChi", "HN")
	h.proj(p)
	if p.Val("khachHang") != "" || p.Val("sdt") != "" || p.Val("diaChi") != "" || p.Val("ten") != "x" {
		t.Fatalf("thông tin khách: %v", p)
	}
}
