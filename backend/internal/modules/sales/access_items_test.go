package sales

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// itemAccess: được mọi thao tác, chỉ ẩn nhóm số nhạy cảm "von" của QS.
type itemAccess struct{ hidden bool }

func (itemAccess) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return true, nil
}
func (itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (itemAccess) ItemDenied(context.Context, *actor.Actor, string, string, string, string) bool {
	return false
}
func (f itemAccess) SecureHidden(_ context.Context, _ *actor.Actor, module, secure string) bool {
	return f.hidden && module == "qs" && secure == "von"
}

// Ẩn vốn ở QS: quote của khách hàng có von = 0 và khoá an ở cuối (tạo / sửa / danh sách); getQuote nội bộ (AI) vẫn đủ.
func TestQuoteAnVon(t *testing.T) {
	const du, an = `{"ban":1500,"von":900,"soDong":2}`, `{"ban":1500,"von":0,"soDong":2,"an":true}`
	ctx, a := ctxAs("user", "ct-1")
	for _, hidden := range []bool{false, true} {
		want := du
		if hidden {
			want = an
		}
		s := newSvc(newFake(), "")
		s.access = itemAccess{hidden: hidden}
		l, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", "DA-1"))
		if err != nil {
			t.Fatal(err)
		}
		if got := mustJSON(t, l.(*omap.Map).Val("quote")); got != want {
			t.Errorf("tạo (ẩn %v): %s", hidden, got)
		}
		if l, err = s.UpdateLead(ctx, a, l.(*omap.Map).Val("id").(float64), omap.Of("note", "x")); err != nil {
			t.Fatal(err)
		}
		if got := mustJSON(t, l.(*omap.Map).Val("quote")); got != want {
			t.Errorf("sửa (ẩn %v): %s", hidden, got)
		}
		r, err := s.ListLeads(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		if got := mustJSON(t, r.(*omap.Map).Val("leads").([]any)[0].(*omap.Map).Val("quote")); got != want {
			t.Errorf("danh sách (ẩn %v): %s", hidden, got)
		}
		if q, err := s.getQuote(ctx, omap.Of("ma_da", "DA-1")); err != nil || mustJSON(t, q) != du {
			t.Errorf("getQuote nội bộ: %v %v", q, err)
		}
	}
}

// errAccess: đọc quyền số nhạy cảm bị lỗi (contracts.SecureReader), như lúc database chớp.
type errAccess struct{ itemAccess }

func (errAccess) SecureHidden(context.Context, *actor.Actor, string, string) bool { return true }
func (errAccess) SecureHiddenErr(context.Context, *actor.Actor, string, string) (bool, error) {
	return false, errDocQuyen
}

var errDocQuyen = errors.New("mất kết nối")

// Lỗi đọc quyền: tạo / sửa / danh sách báo lỗi thay vì gửi vốn 0.
func TestQuoteLoiDocQuyen(t *testing.T) {
	ctx, a := ctxAs("user", "ct-1")
	s := newSvc(newFake(), "")
	s.access = itemAccess{}
	l, err := s.CreateLead(ctx, a, omap.Of("name", "A", "maDA", "DA-1"))
	if err != nil {
		t.Fatal(err)
	}
	s.access = errAccess{}
	if _, err := s.ListLeads(ctx, a); !errors.Is(err, errDocQuyen) {
		t.Errorf("danh sách: %v", err)
	}
	if _, err := s.UpdateLead(ctx, a, l.(*omap.Map).Val("id").(float64), omap.Of("note", "x")); !errors.Is(err, errDocQuyen) {
		t.Errorf("sửa: %v", err)
	}
	if _, err := s.CreateLead(ctx, a, omap.Of("name", "B", "maDA", "DA-1")); !errors.Is(err, errDocQuyen) {
		t.Errorf("tạo: %v", err)
	}
}
