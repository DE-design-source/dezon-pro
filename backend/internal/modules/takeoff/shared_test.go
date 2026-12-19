package takeoff

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeOpener: dự án "DZ1" là dự án Dezon được chia sẻ (đọc dưới công ty "A").
type fakeOpener struct{ sh *contracts.DezonShare }

func (f fakeOpener) SharedProject(ctx context.Context, _ *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	if jsval.S(maDA) != "DZ1" {
		return ctx, nil, false, nil
	}
	return tenant.With(ctx, tenant.Ctx{CongTyID: "A", ViewAs: "A", Role: "admin"}), f.sh, true, nil
}

// coLines: dòng bóc tách theo công ty của ctx.
type coLines struct {
	*fakeRepo
	by map[string][]*omap.Map
}

func (r coLines) ListLines(ctx context.Context, maDA any) ([]*omap.Map, error) {
	return r.by[jsval.Str(tenant.TenantID(ctx))], nil
}

func zzShareLines(parts map[string]bool) (*Service, context.Context) {
	r := coLines{fakeRepo: &fakeRepo{}, by: map[string][]*omap.Map{"A": {omap.Of("id", 1.0, "ma_du_an", "DZ1", "nhom", "3.2.1", "ten_sp", "Đèn",
		"so_luong", 2.0, "gia_ban_le", 1000.0, "ck_dai_ly_pct", 30.0, "gia_dai_ly", 700.0, "loi_nhuan_pct", 20.0, "gia_ban", 1200.0,
		"don_gia", 1200.0, "giam_gia_ncc_pct", 5.0, "thanh_tien", 2400.0)}}}
	s := New(Deps{Repo: r, Perms: stubPerms{}, Saver: &stubSaver{}})
	s.SetSharedOpener(fakeOpener{sh: &contracts.DezonShare{MainID: "A", Projects: "all", Parts: parts}})
	return s, tenant.With(context.Background(), tenant.Ctx{UID: "u", Role: "admin", CongTyID: "B"})
}

func TestSharedLinesParts(t *testing.T) {
	a := &actor.Actor{UID: "u", U: "b", R: "admin", CT: "B"}
	s, ctx := zzShareLines(map[string]bool{"gia": true, "von": false, "boc": true})
	ls, err := s.GetLinesFor(ctx, a, "DZ1")
	if err != nil || len(ls) != 1 {
		t.Fatalf("dòng dự án chia sẻ: %v %v", ls, err)
	}
	l := jsval.AsMap(ls[0])
	for k, want := range map[string]float64{"donGiaVon": 0, "chietKhau": 0, "giamGiaNcc": 0, "thanhTienVon": 0, "lnPct": 0,
		"donGiaBan": 1200, "thanhTienBan": 2400, "soLuong": 2} {
		if l.Val(k) != want {
			t.Fatalf("%s = %v, cần %v", k, l.Val(k), want)
		}
	}
	keys := l.Keys()
	if keys[len(keys)-1] != "_an" || len(jsval.AsArray(l.Val("_an"))) != 5 {
		t.Fatalf("_an = %v (%v)", l.Val("_an"), keys)
	}
	s, ctx = zzShareLines(map[string]bool{"gia": false, "von": true, "boc": true})
	l = jsval.AsMap(jsval.AsArray(must(s.GetLinesFor(ctx, a, "DZ1")))[0])
	if l.Val("donGiaBan") != 0.0 || l.Val("thanhTienBan") != 0.0 || l.Val("donGia") != 0.0 || l.Val("donGiaVon") != 1000.0 {
		t.Fatalf("không chia sẻ giá bán: %v", l)
	}
	s, ctx = zzShareLines(map[string]bool{"gia": true, "von": true, "boc": false})
	if ls := must(s.GetLinesFor(ctx, a, "DZ1")); len(ls) != 0 {
		t.Fatalf("không chia sẻ bảng bóc tách mà có %d dòng", len(ls))
	}
	if ls := must(s.GetLinesFor(ctx, a, "BB1")); len(ls) != 0 {
		t.Fatalf("dự án của B đọc dòng của công ty khác: %v", ls)
	}
	stat, err := s.StatLinesOf(ctx, a, "DZ1")
	if err != nil || len(stat) != 0 {
		t.Fatalf("StatLinesOf: %v %v", stat, err)
	}
}

func must(v []any, err error) []any {
	if err != nil {
		panic(err)
	}
	return v
}

func TestSharedLinesWritesForbidden(t *testing.T) {
	a := &actor.Actor{UID: "u", U: "b", R: "admin", CT: "B"}
	s, ctx := zzShareLines(map[string]bool{"gia": true, "von": true, "boc": true})
	for name, fn := range map[string]func() error{
		"thêm dòng":       func() error { _, err := s.AddLineFor(ctx, a, "DZ1", omap.Of("ten", "x"), 1.0); return err },
		"thêm dòng trống": func() error { _, err := s.AddBlankLineFor(ctx, a, "DZ1", nil); return err },
		"lưu sản phẩm":    func() error { _, err := s.SaveLineAsProductFor(ctx, a, omap.Of("maDA", "DZ1", "ten", "x")); return err },
	} {
		if err := fn(); err == nil || err.Error() != contracts.MsgDezonShareRO {
			t.Fatalf("%s: lỗi = %v", name, err)
		}
	}
}
