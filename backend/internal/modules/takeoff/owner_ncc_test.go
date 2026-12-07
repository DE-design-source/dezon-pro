package takeoff

// N47: giới hạn xem giá theo nhà cung cấp - khoá chủ của dòng lấy từ SẢN PHẨM nguồn = contracts.OwnerKey(người tạo, NCC của sản phẩm).

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// fakeNcc: luật giả theo nhà cung cấp: người xem viewer chỉ thấy giá sản phẩm do mình tạo hoặc thuộc NCC trong open (chữ thường,
// "" = Chưa ghi NCC). Khoá không phải của sản phẩm (username công tác) -> không áp.
type fakeNcc struct {
	viewer string
	open   map[string]bool
}

func (f fakeNcc) hidden(owner string) bool {
	ncc, ok := contracts.OwnerNcc(owner)
	if !ok || strings.EqualFold(contracts.OwnerUser(owner), f.viewer) {
		return false
	}
	return !f.open[strings.ToLower(strings.TrimSpace(ncc))]
}

func (f fakeNcc) Denied(tab, owner, item, action string) bool {
	if tab != "sanpham" || !f.hidden(owner) {
		return false
	}
	switch item {
	case "gia_ban_le", "ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon":
		return true
	case "nha_cung_cap":
		return action == "edit"
	}
	return false
}
func (f fakeNcc) Has(owner string) bool { return f.hidden(owner) }

type nccAccess struct {
	itemAccess
	rules contracts.OwnerRules
}

func (o nccAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return o.rules, nil
}

func nccOpen(list ...string) fakeNcc {
	m := map[string]bool{}
	for _, x := range list {
		m[strings.ToLower(x)] = true
	}
	return fakeNcc{viewer: "an", open: m}
}

// nccSvc: sản phẩm 1 (M1, chi, NCC-A), 2 (M1, Binh, NCC-B), 3 (M3, An = người xem, NCC-B), 4 (M4, không rõ người tạo, chưa ghi
// NCC), 5 / 6 (M5, cùng binh, NCC-A / NCC-B).
func nccSvc(t *testing.T, rules contracts.OwnerRules, row string) (*Service, *fakeRepo) {
	t.Helper()
	v, err := omap.DecodeString(row)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRepo{ret: omap.Of("FindLine", v, "ListLines", v)}
	sv := &catSaver{products: []any{
		omap.Of("recordId", 1.0, "ma", "M1", "ten", "Đèn khác", "giaBanLe", 900.0, "ckDaiLy", 20.0, "donGiaVon", 720.0, "donGiaBan", 720.0, "nguoiTao", "chi", "ncc", "NCC-A"),
		omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "giaBanLe", 2000.0, "ckDaiLy", 40.0, "donGiaVon", 1200.0, "donGiaBan", 1200.0, "nguoiTao", "Binh", "ncc", " NCC-B "),
		omap.Of("recordId", 3.0, "ma", "M3", "ten", "Tủ", "giaBanLe", 500.0, "nguoiTao", "An", "ncc", "NCC-B"),
		omap.Of("recordId", 4.0, "ma", "M4", "ten", "Kệ", "giaBanLe", 400.0, "ncc", ""),
		omap.Of("recordId", 5.0, "ma", "M5", "ten", "Ống", "giaBanLe", 100.0, "nguoiTao", "binh", "ncc", "NCC-A"),
		omap.Of("recordId", 6.0, "ma", "M5", "ten", "Ống", "giaBanLe", 110.0, "nguoiTao", "binh", "ncc", "NCC-B"),
	}}
	return New(Deps{Repo: f, Perms: stubPerms{}, Saver: sv, Access: nccAccess{itemAccess: itemAccess{tabs: "*"}, rules: rules}, WorkItems: ownerWorks()}), f
}

// rowSp: lineRow với mã ma, extra.spId sp ("" = không có), nhà cung cấp của dòng ncc.
func rowSp(ma, sp, ncc string) string {
	r := strings.Replace(lineRow, `"ma_sp":"M1"`, `"ma_sp":"`+ma+`","nha_cung_cap":"`+ncc+`"`, 1)
	if sp != "" {
		r = strings.Replace(r, `"extra":{"nganh":"DL"`, `"extra":{"spId":"`+sp+`","nganh":"DL"`, 1)
	}
	return r
}

func TestNccRead(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	for _, c := range []struct {
		name, row string
		rules     fakeNcc
		hidden    bool
	}{
		{"spId sản phẩm NCC đã mở", rowSp("M1", "1", ""), nccOpen("ncc-a"), false},
		{"spId sản phẩm NCC chưa mở", rowSp("M1", "2", ""), nccOpen("ncc-a"), true},
		{"NCC lấy từ sản phẩm, không lấy NCC của dòng", rowSp("M1", "2", "NCC-A"), nccOpen("ncc-a"), true},
		{"NCC sản phẩm có khoảng trắng hai đầu: so đã bỏ", rowSp("M1", "2", ""), nccOpen("ncc-b"), false},
		{"theo mã, nhiều chủ: hợp (NCC-B chưa mở)", rowSp("M1", "", ""), nccOpen("ncc-a"), true},
		{"theo mã, nhiều chủ: mở đủ cả hai NCC", rowSp("M1", "", ""), nccOpen("ncc-a", "ncc-b"), false},
		{"sản phẩm của chính người xem: thấy dù NCC chưa mở", rowSp("M3", "3", ""), nccOpen(), false},
		{"sản phẩm không rõ người tạo, chưa ghi NCC: ẩn", rowSp("M4", "4", ""), nccOpen(), true},
		{"sản phẩm không rõ người tạo, mở Chưa ghi NCC", rowSp("M4", "4", ""), nccOpen(""), false},
		{"cùng người tạo khác NCC: không gộp theo người", rowSp("M5", "", ""), nccOpen("ncc-a"), true},
		{"mã không có trong danh mục: không ẩn", rowSp("ZZ", "", ""), nccOpen(), false},
	} {
		s, _ := nccSvc(t, c.rules, c.row)
		r, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		l := r[0].(*omap.Map)
		if got := l.Has("_an") && l.Val("donGiaVon") == 0.0 && l.Val("donGiaBan") == 0.0; got != c.hidden {
			t.Errorf("%s: ẩn = %v, muốn %v: %s", c.name, got, c.hidden, mustJSON(t, l))
		}
		if strings.Contains(mustJSON(t, r), "\\u001f") {
			t.Errorf("%s: khoá chủ lọt ra JSON", c.name)
		}
	}
}

func TestNccWrite(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	rules := nccOpen("ncc-a")

	// dòng bị ẩn (sản phẩm NCC-B): số gửi lên không đè bản đang lưu
	s, f := nccSvc(t, rules, rowSp("M1", "2", ""))
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 0.0, "donGiaBan", 0.0, "ghiChu", "g")); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "gia_ban", "ghi_chu"); got != "gia_ban_le=1000 gia_ban=1100 ghi_chu=g" {
		t.Errorf("số đang lưu bị đè: %s", got)
	}
	// đổi nguồn dòng bị ẩn sang sản phẩm NCC đã mở: 403
	s, f = nccSvc(t, rules, rowSp("M1", "2", ""))
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "recordId", "1", "ten", "Đèn khác")); err == nil || err.Error() != msgAnDoiNguon || nCalls(f, "UpdateLine") != 0 {
		t.Errorf("đổi nguồn dòng bị ẩn phải 403: %v", err)
	}
	// đổi nhà cung cấp / xoá dòng bị ẩn: 403
	s, _ = nccSvc(t, rules, rowSp("M1", "2", ""))
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("ncc", "NCC-A")); err == nil || err.Error() != msgAnDoi {
		t.Errorf("đổi NCC dòng bị ẩn phải 403: %v", err)
	}
	s, f = nccSvc(t, rules, rowSp("M1", "2", ""))
	if _, err := s.DeleteLineFor(ctx, a, "7"); err == nil || err.Error() != msgAnDoi || nCalls(f, "DeleteLine") != 0 {
		t.Errorf("xoá dòng bị ẩn phải 403: %v", err)
	}
	// dòng thấy giá (NCC-A) đổi nguồn sang sản phẩm NCC-B: máy chủ điền giá theo danh mục, trả về đã ẩn
	s, f = nccSvc(t, rules, rowSp("M1", "1", ""))
	r, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "recordId", "2", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0, "chietKhau", 0.0))
	if err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le", "ck_dai_ly_pct", "gia_ban"); got != "gia_ban_le=2000 ck_dai_ly_pct=40 gia_ban=2000" {
		t.Errorf("chọn sản phẩm NCC chưa mở: %s", got)
	}
	if !r.Has("_an") || r.Val("donGiaVon") != 0.0 {
		t.Errorf("dòng sau khi đổi sang NCC chưa mở phải ẩn: %s", mustJSON(t, r))
	}
	// thêm sản phẩm NCC chưa mở: giá điền theo danh mục, trả về đã ẩn; sản phẩm của chính mình: giữ giá gửi lên
	s, f = nccSvc(t, rules, rowSp("M1", "1", ""))
	if r, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 2.0, "ma", "M1", "ten", "Đèn", "donGiaVon", 0.0, "donGiaBan", 0.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "gia_ban"); got != "gia_ban_le=2000 gia_ban=2000" || !r.Has("_an") {
		t.Errorf("thêm dòng NCC chưa mở: %s / %s", got, mustJSON(t, r))
	}
	s, f = nccSvc(t, rules, rowSp("M1", "1", ""))
	if r, err = s.AddLineFor(ctx, a, "DA", omap.Of("recordId", 3.0, "ma", "M3", "ten", "Tủ", "donGiaVon", 450.0, "donGiaBan", 480.0), 1.0); err != nil {
		t.Fatal(err)
	}
	if got := vals(sent(t, f, "InsertLine"), "gia_ban_le", "gia_ban"); got != "gia_ban_le=450 gia_ban=480" || r.Has("_an") {
		t.Errorf("thêm sản phẩm của chính mình: %s / %s", got, mustJSON(t, r))
	}
}

// nccOnlyRules: luật của access khi người xem chỉ có giới hạn giá theo nhà cung cấp (không luật theo người tạo, HasUserRules = false).
type nccOnlyRules struct{ fakeNcc }

func (nccOnlyRules) HasUserRules() bool { return false }

// countWorks: thư viện công tác giả đếm số lần đọc.
type countWorks struct {
	fakeWorks
	n int
}

func (w *countWorks) CtList(ctx context.Context) ([]any, error) {
	w.n++
	return w.fakeWorks.CtList(ctx)
}

// Hồi quy N47: nhân viên chỉ có giới hạn nhà cung cấp (không luật theo người tạo) - dòng lấy từ công tác đã xoá khỏi thư viện
// (ctLost) hoặc thư viện đủ LIM / không có bộ đọc (noCt) không bị ẩn, xoá / sửa / đổi nguồn được, không đọc thư viện công tác.
// Luật không khai HasUserRules (không rõ có luật theo người tạo không) giữ đóng như N46.
func TestNccOnlyKhongAnCongTac(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	lost := strings.Replace(lineRowCt, `"ctId":"c1"`, `"ctId":"c99"`, 1) // công tác c99 đã xoá
	big := &countWorks{fakeWorks: *ownerWorks()}
	for len(big.list) < qscore.LIM {
		big.list = append(big.list, omap.Of("id", fmt.Sprintf("z%d", len(big.list)), "ten", "Z", "dvt", "m2", "nguoiTao", "an"))
	}
	only := nccOnlyRules{nccOpen()}
	for _, c := range []struct {
		name   string
		rules  contracts.OwnerRules
		works  *countWorks
		row    string
		hidden bool
	}{
		{"ctId đã xoá, chỉ luật NCC", only, &countWorks{fakeWorks: *ownerWorks()}, lost, false},
		{"ctId còn, chỉ luật NCC", only, &countWorks{fakeWorks: *ownerWorks()}, lineRowCt, false},
		{"thư viện đủ LIM, chỉ luật NCC", only, big, lineRowCt, false},
		{"không có bộ đọc thư viện, chỉ luật NCC", only, nil, lost, false},
		{"ctId đã xoá, luật không khai HasUserRules: đóng", nccOpen(), &countWorks{fakeWorks: *ownerWorks()}, lost, true},
	} {
		s, f := nccSvc(t, c.rules, c.row)
		s.works = nil
		if c.works != nil {
			c.works.n = 0
			s.works = c.works
		}
		r, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		if l := r[0].(*omap.Map); l.Has("_an") != c.hidden {
			t.Errorf("%s: _an=%v, muốn %v: %s", c.name, l.Has("_an"), c.hidden, mustJSON(t, l))
		}
		if !c.hidden {
			if c.works != nil && c.works.n != 0 {
				t.Errorf("%s: chỉ luật NCC mà vẫn đọc thư viện công tác %d lần", c.name, c.works.n)
			}
			if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("donGiaVon", 1234.0, "ten", "Sơn khác")); err != nil {
				t.Errorf("%s: sửa dòng bị chặn: %v", c.name, err)
			} else if got := vals(sent(t, f, "UpdateLine"), "gia_ban_le"); got != "gia_ban_le=1234" {
				t.Errorf("%s: giá sửa bị bỏ: %s", c.name, got)
			}
			if _, err := s.DeleteLineFor(ctx, a, "7"); err != nil || nCalls(f, "DeleteLine") != 1 {
				t.Errorf("%s: xoá dòng bị chặn: %v", c.name, err)
			}
		}
	}
	// sản phẩm NCC chưa mở vẫn ẩn khi chỉ có luật NCC (cờ không nới giới hạn sản phẩm)
	s, _ := nccSvc(t, only, rowSp("M1", "2", ""))
	r, err := s.GetLinesFor(ctx, a, "DA")
	if err != nil {
		t.Fatal(err)
	}
	if !r[0].(*omap.Map).Has("_an") {
		t.Errorf("chỉ luật NCC: sản phẩm NCC chưa mở phải ẩn: %s", mustJSON(t, r[0]))
	}
}
