package companies

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// Chỉ bản Go (2026-12-10): super đổi được mã công ty; công ty chính (la_cong_ty_chinh) không xoá được.

// LaCongTyChinh mặc định của repo giả: không công ty nào là công ty chính.
func (f *fakeRepo) LaCongTyChinh(context.Context, any) (bool, error) { return false, nil }

// maRepo: công ty hiện có mã ma; CongTyByMa trả dup; ghi lại các lần tìm theo mã.
type maRepo struct {
	mauRepo
	ma       string
	dup      []*omap.Map
	timMa    []string
	chinh    bool
	chinhErr error
}

func (r *maRepo) CongTyByID(_ context.Context, id any) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", id, "ten", "Cty giả", "ma", r.ma)}, nil
}

func (r *maRepo) CongTyByMa(_ context.Context, ma string) ([]*omap.Map, error) {
	r.timMa = append(r.timMa, ma)
	return r.dup, nil
}

func (r *maRepo) LaCongTyChinh(context.Context, any) (bool, error) { return r.chinh, r.chinhErr }

func TestUpdateCongTyDoiMa(t *testing.T) {
	ctx := context.Background()
	r := &maRepo{ma: "dezon"}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	out, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", " Công Ty Đổi Mới "))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, r.patches); got != `[{"ma":"cong-ty-doi-moi"}]` {
		t.Errorf("patch = %s", got)
	}
	if out.Val("ma") != "cong-ty-doi-moi" {
		t.Errorf("kết quả trả mã %v", out.Val("ma"))
	}
	if got := js(t, r.timMa); got != `["cong-ty-doi-moi"]` {
		t.Errorf("kiểm trùng theo %s", got)
	}
	if got, want := js(t, au.calls), `[{"action":"update_company","detail":"Cập nhật công ty C1 (đổi mã dezon -> cong-ty-doi-moi)","uid":"u1"}]`; got != want {
		t.Errorf("audit\n Go:  %s\n cần: %s", got, want)
	}
	if got := js(t, au.cts); got != `["C1"]` {
		t.Errorf("công ty ghi nhật ký %s", got)
	}

	// mã dài: cắt 32 ký tự như lúc tạo; kèm tên thì nhật ký theo tên
	r2 := &maRepo{ma: "cu"}
	au2 := &auditStub{}
	s2 := &Service{repo: r2, now: time.Now, auditor: au2}
	if _, err := s2.UpdateCongTy(ctx, super, "C1", omap.Of("ten", "Mới", "ma", strings.Repeat("ab", 20))); err != nil {
		t.Fatal(err)
	}
	if got := js(t, r2.patches); got != `[{"ten":"Mới","ma":"`+strings.Repeat("ab", 16)+`"}]` {
		t.Errorf("patch = %s", got)
	}
	if got := js(t, au2.calls); !strings.Contains(got, `"Cập nhật công ty Mới (đổi mã cu -> `+strings.Repeat("ab", 16)+`)"`) {
		t.Errorf("audit %s", got)
	}
}

// Mã giữ nguyên (sau chuẩn hoá) thì không ghi, không kiểm trùng, nhật ký như cũ.
func TestUpdateCongTyMaKhongDoi(t *testing.T) {
	ctx := context.Background()
	r := &maRepo{ma: "dezon", dup: []*omap.Map{omap.Of("id", "C1")}}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", " DEZON ")); err != nil {
		t.Fatal(err)
	}
	if len(r.patches) != 0 || len(r.timMa) != 0 || len(au.calls) != 0 {
		t.Errorf("mã không đổi: patch=%s timMa=%v audit=%s", js(t, r.patches), r.timMa, js(t, au.calls))
	}
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "dezon", "sdt", "0909")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, r.patches); got != `[{"sdt":"0909"}]` {
		t.Errorf("patch = %s", got)
	}
	if got := js(t, au.calls); got != `[{"action":"update_company","detail":"Cập nhật công ty C1","uid":"u1"}]` {
		t.Errorf("audit %s", got)
	}
}

func TestUpdateCongTyMaRong(t *testing.T) {
	ctx := context.Background()
	for _, ma := range []any{"", "   ", "!!!", "--", "́"} {
		r := &maRepo{ma: "dezon"}
		s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
		_, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", ma, "ten", "X"))
		if err == nil || err.Error() != "Mã công ty không được để trống." {
			t.Errorf("ma %q: muốn lỗi mã trống, được %v", ma, err)
			continue
		}
		if st, _ := apperr.Status(err); st != 400 {
			t.Errorf("ma %q: mã HTTP %d, muốn 400", ma, st)
		}
		if len(r.patches) != 0 || len(r.timMa) != 0 {
			t.Errorf("ma %q: không được ghi / kiểm trùng", ma)
		}
	}
	// ma null / không gửi: bỏ qua như trước
	r := &maRepo{ma: "dezon"}
	s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", nil, "ten", "X")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, r.patches); got != `[{"ten":"X"}]` {
		t.Errorf("patch = %s", got)
	}
}

func TestUpdateCongTyMaTrung(t *testing.T) {
	ctx := context.Background()
	r := &maRepo{ma: "cu", dup: []*omap.Map{omap.Of("id", "C2", "ma", "decox")}}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	_, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "Decox", "ten", "X"))
	if err == nil || err.Error() != `Mã công ty "decox" đã tồn tại` {
		t.Fatalf("muốn lỗi trùng mã, được %v", err)
	}
	if st, _ := apperr.Status(err); st != 409 {
		t.Errorf("mã HTTP %d, muốn 409", st)
	}
	if len(r.patches) != 0 || len(au.calls) != 0 {
		t.Error("trùng mã thì không ghi gì")
	}
	// dòng trùng chính là công ty đang sửa (dữ liệu đọc lệch) thì không coi là trùng
	r2 := &maRepo{ma: "cu", dup: []*omap.Map{omap.Of("id", "C1")}}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}}
	if _, err := s2.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "moi")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, r2.patches); got != `[{"ma":"moi"}]` {
		t.Errorf("patch = %s", got)
	}
}

// Không phải super: khoá "ma" bị bỏ qua như trước (không kiểm trùng, không lỗi mã trống).
func TestUpdateCongTyMaChiSuper(t *testing.T) {
	ctx := context.Background()
	admin := &actor.Actor{UID: "a1", U: "ad", R: "admin", CT: "C1"}
	for _, ma := range []any{"moi", ""} {
		r := &maRepo{ma: "cu", dup: []*omap.Map{omap.Of("id", "C2")}}
		s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
		if _, err := s.UpdateCongTy(ctx, admin, "C1", omap.Of("ma", ma, "sdt", "0909")); err != nil {
			t.Fatalf("ma %q: %v", ma, err)
		}
		if got := js(t, r.patches); got != `[{"sdt":"0909"}]` {
			t.Errorf("ma %q: patch = %s", ma, got)
		}
		if len(r.timMa) != 0 {
			t.Errorf("ma %q: admin không được kiểm / đổi mã", ma)
		}
	}
	// staff: lỗi quyền như cũ
	r := &maRepo{ma: "cu"}
	s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
	staff := &actor.Actor{UID: "s1", U: "st", R: "staff", CT: "C1"}
	if _, err := s.UpdateCongTy(ctx, staff, "C1", omap.Of("ma", "moi")); err == nil || err.Error() != msgNoPerm {
		t.Errorf("muốn %q, được %v", msgNoPerm, err)
	}
}

// Công ty chính không xoá được; lỗi đọc cờ cũng không xoá gì.
func TestDeleteCongTyChinh(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		r   *maRepo
		err string
	}{
		{&maRepo{chinh: true}, msgCongTyChinh},
		{&maRepo{chinhErr: errors.New("mất kết nối")}, "mất kết nối"},
	} {
		au := &auditStub{}
		s := &Service{repo: c.r, now: time.Now, auditor: au}
		if _, err := s.DeleteCongTy(ctx, super, "C1"); err == nil || err.Error() != c.err {
			t.Errorf("muốn %q, được %v", c.err, err)
		}
		if len(c.r.removed) != 0 || len(au.calls) != 0 {
			t.Errorf("không được xoá / ghi nhật ký: removed=%v audit=%s", c.r.removed, js(t, au.calls))
		}
	}
	// không phải công ty chính: xoá như cũ
	r := &maRepo{}
	s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
	if _, err := s.DeleteCongTy(ctx, super, "C1"); err != nil {
		t.Fatal(err)
	}
	if n := len(r.removed); n == 0 || r.removed[n-1] != "cong_ty?id=eq.C1" {
		t.Errorf("phải xoá công ty: %v", r.removed)
	}
}
