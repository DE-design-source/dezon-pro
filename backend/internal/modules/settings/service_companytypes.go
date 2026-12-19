package settings

import (
	"context"
	"regexp"
	"strings"

	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Hạng mục công ty (mục mặc định hệ thống companyTypes, bảng system_settings):
// {them: [{key, ten, nhom}], sua: {<khoá hạng mục có sẵn>: {ten, nhom}}}; nhom là khoá của contracts.CompanyTypeGroups.
// them = hạng mục super tự thêm; sua = đổi tên / đổi nhóm hạng mục có sẵn (contracts.BuiltinCompanyTypes), khoá giữ nguyên
// nên công ty, vai trò, gói theo loại đang trỏ khoá vẫn đúng. Trang Đăng ký đọc danh sách gộp qua GET /api/v1/company-types (công khai).

const secCompanyTypes = "companyTypes"

const (
	maxCompanyTypes = 50
	maxTypeTen      = 60
)

const (
	msgCtShape    = `Hạng mục công ty phải có dạng {"them": [{"key": "...", "ten": "...", "nhom": "to-chuc" | "ca-nhan" | "end-user"}]}`
	msgCtMany     = "Quá nhiều hạng mục tự thêm (tối đa 50)"
	msgCtKey      = "Khoá hạng mục chỉ gồm chữ thường không dấu, số và dấu gạch ngang (tối đa 40 ký tự): "
	msgCtDup      = "Hạng mục bị trùng: "
	msgCtTen      = "Tên hạng mục phải có từ 1 đến 60 ký tự"
	msgCtNhom     = "Nhóm hạng mục không hợp lệ: "
	msgCtSuaShape = `Phần sửa hạng mục có sẵn phải có dạng {"sua": {"<khoá hạng mục có sẵn>": {"ten": "...", "nhom": "to-chuc" | "ca-nhan" | "end-user"}}}`
	msgCtSuaKey   = "Chỉ đổi tên / nhóm được hạng mục có sẵn, không có hạng mục có sẵn: "
)

var reCtKey = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func ctNhomOK(k string) bool {
	for _, g := range contracts.CompanyTypeGroups {
		if g[0] == k {
			return true
		}
	}
	return false
}

func ctTen(v any) string { return strings.Join(strings.Fields(jsval.StrOr(v, "")), " ") }

// cleanCompanyTypes: kiểm và chuẩn hoá giá trị mục companyTypes trước khi lưu -> {them: [{key, ten, nhom}], sua: {key: {ten, nhom}}}.
// sua xếp theo thứ tự hạng mục có sẵn, bỏ mục trùng đúng tên + nhóm mặc định. Tên hiệu lực (có sẵn sau khi đổi + tự thêm)
// không trùng nhau (không phân biệt hoa thường).
func cleanCompanyTypes(value any) (*omap.Map, error) {
	m, ok := value.(*omap.Map)
	if !ok {
		return nil, apperr.BadRequest(msgCtShape)
	}
	raw := m.Val("them")
	arr, ok := raw.([]any)
	if !ok && !jsval.IsNullish(raw) {
		return nil, apperr.BadRequest(msgCtShape)
	}
	if len(arr) > maxCompanyTypes {
		return nil, apperr.BadRequest(msgCtMany)
	}
	rawSua := m.Val("sua")
	suaIn, ok := rawSua.(*omap.Map)
	if !ok && !jsval.IsNullish(rawSua) {
		return nil, apperr.BadRequest(msgCtSuaShape)
	}
	doi := map[string]contracts.CompanyType{}
	if suaIn != nil {
		for _, k := range suaIn.Keys() {
			if !contracts.IsBuiltinCompanyType(k) {
				return nil, apperr.BadRequest(msgCtSuaKey + k)
			}
			it, ok := suaIn.Val(k).(*omap.Map)
			if !ok {
				return nil, apperr.BadRequest(msgCtSuaShape)
			}
			ten, nhom := ctTen(it.Val("ten")), jsval.Trim(jsval.StrOr(it.Val("nhom"), ""))
			if n := len([]rune(ten)); n == 0 || n > maxTypeTen {
				return nil, apperr.BadRequest(msgCtTen)
			}
			if !ctNhomOK(nhom) {
				return nil, apperr.BadRequest(msgCtNhom + nhom)
			}
			doi[k] = contracts.CompanyType{Key: k, Ten: ten, Nhom: nhom}
		}
	}
	seenK, seenT := map[string]bool{}, map[string]bool{}
	sua := omap.New()
	for _, t := range contracts.BuiltinCompanyTypes {
		if d, ok := doi[t.Key]; ok && (d.Ten != t.Ten || d.Nhom != t.Nhom) {
			t = d
			sua.Set(t.Key, omap.Of("ten", t.Ten, "nhom", t.Nhom))
		}
		if seenT[strings.ToLower(t.Ten)] {
			return nil, apperr.BadRequest(msgCtDup + t.Ten)
		}
		seenK[t.Key], seenT[strings.ToLower(t.Ten)] = true, true
	}
	out := make([]any, 0, len(arr))
	for _, x := range arr {
		it, ok := x.(*omap.Map)
		if !ok {
			return nil, apperr.BadRequest(msgCtShape)
		}
		key, ten, nhom := jsval.Trim(jsval.StrOr(it.Val("key"), "")), ctTen(it.Val("ten")), jsval.Trim(jsval.StrOr(it.Val("nhom"), ""))
		if len(key) > 40 || !reCtKey.MatchString(key) {
			return nil, apperr.BadRequest(msgCtKey + key)
		}
		if n := len([]rune(ten)); n == 0 || n > maxTypeTen {
			return nil, apperr.BadRequest(msgCtTen)
		}
		if !ctNhomOK(nhom) {
			return nil, apperr.BadRequest(msgCtNhom + nhom)
		}
		if seenK[key] || seenT[strings.ToLower(ten)] {
			return nil, apperr.BadRequest(msgCtDup + ten)
		}
		seenK[key], seenT[strings.ToLower(ten)] = true, true
		out = append(out, omap.Of("key", key, "ten", ten, "nhom", nhom))
	}
	return omap.Of("them", out, "sua", sua), nil
}

// typeConfig: mục companyTypes đang lưu đã chuẩn hoá (dữ liệu hỏng / chưa có bảng / chưa lưu -> nil).
func (s *Service) typeConfig(ctx context.Context) (*omap.Map, error) {
	rows, err := s.repo.ListSettings(ctx)
	if err != nil {
		if thieuBang(err) {
			return nil, nil
		}
		return nil, err
	}
	for _, r := range rows {
		if jsval.S(r.Val("khoa")) != secCompanyTypes {
			continue
		}
		v, err := cleanCompanyTypes(r.Val("gia_tri"))
		if err != nil {
			return nil, nil
		}
		return v, nil
	}
	return nil, nil
}

// customTypes: hạng mục super tự thêm trong cfg.
func customTypes(cfg *omap.Map) []contracts.CompanyType {
	if cfg == nil {
		return nil
	}
	var out []contracts.CompanyType
	for _, x := range cfg.Val("them").([]any) {
		m := x.(*omap.Map)
		out = append(out, contracts.CompanyType{Key: jsval.S(m.Val("key")), Ten: jsval.S(m.Val("ten")), Nhom: jsval.S(m.Val("nhom"))})
	}
	return out
}

// builtinTypes: hạng mục có sẵn với tên / nhóm hiệu lực (đã áp sua của cfg).
func builtinTypes(cfg *omap.Map) []contracts.CompanyType {
	out := append([]contracts.CompanyType(nil), contracts.BuiltinCompanyTypes...)
	if cfg == nil {
		return out
	}
	sua := cfg.Val("sua").(*omap.Map)
	for i, t := range out {
		if d, ok := sua.Val(t.Key).(*omap.Map); ok {
			out[i].Ten, out[i].Nhom = jsval.S(d.Val("ten")), jsval.S(d.Val("nhom"))
		}
	}
	return out
}

// CustomCompanyType (contracts.CompanyTypeChecker): key là hạng mục super tự thêm.
func (s *Service) CustomCompanyType(ctx context.Context, key string) (bool, error) {
	cfg, err := s.typeConfig(ctx)
	if err != nil {
		return false, err
	}
	for _, t := range customTypes(cfg) {
		if t.Key == key {
			return true, nil
		}
	}
	return false, nil
}

// CompanyTypes: GET /company-types -> {groups: [{key, ten, items: [{key, ten, custom}]}], them: [{key, ten, nhom}], sua: {key: {ten, nhom}}}.
// groups dùng tên / nhóm hiệu lực: hạng mục có sẵn đổi nhóm nằm ở nhóm mới (vẫn custom: false).
func (s *Service) CompanyTypes(ctx context.Context) (*omap.Map, error) {
	cfg, err := s.typeConfig(ctx)
	if err != nil {
		return nil, err
	}
	bs, ts := builtinTypes(cfg), customTypes(cfg)
	groups := make([]any, 0, len(contracts.CompanyTypeGroups))
	for _, g := range contracts.CompanyTypeGroups {
		items := []any{}
		for _, t := range bs {
			if t.Nhom == g[0] {
				items = append(items, omap.Of("key", t.Key, "ten", t.Ten, "custom", false))
			}
		}
		for _, t := range ts {
			if t.Nhom == g[0] {
				items = append(items, omap.Of("key", t.Key, "ten", t.Ten, "custom", true))
			}
		}
		groups = append(groups, omap.Of("key", g[0], "ten", g[1], "items", items))
	}
	them := make([]any, 0, len(ts))
	for _, t := range ts {
		them = append(them, omap.Of("key", t.Key, "ten", t.Ten, "nhom", t.Nhom))
	}
	sua := omap.New()
	if cfg != nil {
		sua = cfg.Val("sua").(*omap.Map)
	}
	return omap.Of("groups", groups, "them", them, "sua", sua), nil
}
