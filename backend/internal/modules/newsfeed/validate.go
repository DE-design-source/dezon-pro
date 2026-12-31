package newsfeed

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"unicode/utf16"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type audienceInput struct {
	typ string
	ref any // float64 cho group, nil cho company
}

type postCreate struct {
	kind         string
	title        string
	body         string
	background   string
	location     string
	feeling      string
	status       string
	audience     audienceInput
	mediaIDs     []float64
	afterMediaID float64
	requestID    string
	hash         string
}

type postPatch struct {
	version      int
	kind         *string
	title        *string
	body         *string
	background   *string
	location     *string
	feeling      *string
	status       *string
	audience     *audienceInput
	hasMedia     bool
	mediaIDs     []float64
	hasAfter     bool
	afterMediaID float64
}

// utf16Len: độ dài theo UTF-16 code units (cùng quy tắc maxLength của HTML/JS).
func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}

func cleanLimited(v any, max int, msg string) (string, error) {
	if !jsval.IsString(v) {
		return "", apperr.BadRequest(msg + " phải là chuỗi")
	}
	s := jsval.Trim(v.(string))
	if strings.IndexByte(s, 0) >= 0 {
		return "", apperr.BadRequest(msg + " chứa ký tự không hợp lệ")
	}
	if utf16Len(s) > max {
		return "", apperr.BadRequest(msg + " tối đa " + strconv.Itoa(max) + " ký tự")
	}
	return s, nil
}

func parseKind(v any, def string) (string, error) {
	if v == nil || jsval.IsUndefined(v) || jsval.IsNullish(v) {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		return "", apperr.BadRequest("Loại bài viết không hợp lệ")
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return def, nil
	}
	if !postKinds[s] {
		return "", apperr.BadRequest("Loại bài viết không hợp lệ")
	}
	return s, nil
}

func parseAudience(b *omap.Map) (audienceInput, error) {
	if !b.Has("audience") || jsval.IsNullish(b.Val("audience")) {
		return audienceInput{}, apperr.BadRequest("Thiếu phạm vi người xem")
	}
	m, ok := b.Val("audience").(*omap.Map)
	if !ok || m == nil {
		return audienceInput{}, apperr.BadRequest("Phạm vi người xem không hợp lệ")
	}
	typ, ok := m.Val("type").(string)
	if !ok || typ == "" {
		return audienceInput{}, apperr.BadRequest("Thiếu loại phạm vi người xem")
	}
	switch typ {
	case "company":
		if id := m.Val("id"); !jsval.IsNullish(id) && jsval.Str(id) != "" {
			return audienceInput{}, apperr.BadRequest("Phạm vi toàn công ty không nhận id")
		}
		return audienceInput{typ: "company"}, nil
	case "group":
		id := m.Val("id")
		n, err := parseIDNumber(id)
		if err != nil || n <= 0 {
			return audienceInput{}, apperr.BadRequest("Thiếu mã nhóm cho phạm vi nhóm")
		}
		return audienceInput{typ: "group", ref: n}, nil
	case "department", "project", "public":
		return audienceInput{}, apperr.BadRequest("Phạm vi người xem không hợp lệ (chỉ toàn công ty hoặc nhóm)")
	default:
		return audienceInput{}, apperr.BadRequest("Phạm vi người xem không hợp lệ (chỉ toàn công ty hoặc nhóm)")
	}
}

func parseIDNumber(v any) (float64, error) {
	if jsval.IsNullish(v) {
		return 0, apperr.BadRequest("Mã không hợp lệ")
	}
	switch x := v.(type) {
	case float64:
		if x < 1 || x != float64(int64(x)) {
			return 0, apperr.BadRequest("Mã không hợp lệ")
		}
		return x, nil
	case string:
		s := strings.TrimSpace(x)
		if s == "" || len(s) > 18 {
			return 0, apperr.BadRequest("Mã không hợp lệ")
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 1 {
			return 0, apperr.BadRequest("Mã không hợp lệ")
		}
		return float64(n), nil
	default:
		return 0, apperr.BadRequest("Mã không hợp lệ")
	}
}

func parseMediaIDList(v any) ([]float64, error) {
	if jsval.IsNullish(v) {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest("mediaIds phải là mảng")
	}
	if len(arr) > maxMediaPost {
		return nil, apperr.BadRequest("Tối đa " + strconv.Itoa(maxMediaPost) + " tệp đính kèm")
	}
	out := make([]float64, 0, len(arr))
	seen := map[float64]bool{}
	for _, x := range arr {
		n, err := parseIDNumber(x)
		if err != nil {
			return nil, apperr.BadRequest("mediaIds không hợp lệ")
		}
		if seen[n] {
			return nil, apperr.BadRequest("mediaIds bị trùng")
		}
		seen[n] = true
		out = append(out, n)
	}
	return out, nil
}

func parseOptionalMediaID(b *omap.Map, key string) (float64, bool, error) {
	if !b.Has(key) {
		return 0, false, nil
	}
	v := b.Val(key)
	if jsval.IsNullish(v) || jsval.Str(v) == "" {
		return 0, true, nil
	}
	n, err := parseIDNumber(v)
	if err != nil || n <= 0 {
		return 0, true, apperr.BadRequest(key + " không hợp lệ")
	}
	return n, true, nil
}

func parseRequestID(b *omap.Map) (string, error) {
	v, ok := b.Val("clientRequestId").(string)
	if !ok {
		return "", apperr.BadRequest("Thiếu clientRequestId")
	}
	s := strings.TrimSpace(v)
	if s == "" {
		return "", apperr.BadRequest("Thiếu clientRequestId")
	}
	if len(s) > maxRequestID || strings.IndexByte(s, 0) >= 0 {
		return "", apperr.BadRequest("clientRequestId không hợp lệ")
	}
	return s, nil
}

func parseStatus(v any, def string) (string, error) {
	if jsval.IsNullish(v) {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		return "", apperr.BadRequest("Trạng thái bài viết không hợp lệ")
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return def, nil
	}
	if s != "draft" && s != "published" {
		return "", apperr.BadRequest("Trạng thái bài viết không hợp lệ (draft / published)")
	}
	return s, nil
}

func checkPostCross(in *postCreate) error {
	if in.kind == "comparison" {
		if len(in.mediaIDs) != 1 || in.afterMediaID <= 0 {
			return apperr.BadRequest("Bài ảnh trước–sau cần đúng 1 ảnh trước và 1 ảnh sau")
		}
		if in.background != "" {
			return apperr.BadRequest("Bài ảnh trước–sau không dùng nền màu")
		}
	} else if in.afterMediaID > 0 {
		return apperr.BadRequest("Chỉ bài ảnh trước–sau mới có ảnh sau")
	}
	if in.background != "" {
		if in.kind != "post" || len(in.mediaIDs) > 0 || in.afterMediaID > 0 {
			return apperr.BadRequest("Nền màu chỉ dùng cho bài chữ không có tệp đính kèm")
		}
		if utf16Len(in.body) > backgroundMax {
			return apperr.BadRequest("Bài có nền màu tối đa 125 ký tự")
		}
	}
	if in.status == "published" && in.body == "" && len(in.mediaIDs) == 0 && in.afterMediaID == 0 {
		return apperr.BadRequest("Nội dung bài viết không được để trống")
	}
	return nil
}

func postHash(in *postCreate) string {
	ids := make([]string, len(in.mediaIDs))
	for i, id := range in.mediaIDs {
		ids[i] = strconv.FormatInt(int64(id), 10)
	}
	after := ""
	if in.afterMediaID > 0 {
		after = strconv.FormatInt(int64(in.afterMediaID), 10)
	}
	parts := []string{in.kind, in.title, in.body, in.background, in.location, in.feeling, in.status,
		in.audience.typ, jsval.Str(in.audience.ref), strings.Join(ids, ","), after}
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(h[:])
}

func parsePostCreate(b *omap.Map) (*postCreate, error) {
	if b == nil {
		b = omap.New()
	}
	in := &postCreate{}
	var err error
	if in.kind, err = parseKind(b.Val("kind"), "post"); err != nil {
		return nil, err
	}
	if b.Has("title") {
		if in.title, err = cleanLimited(b.Val("title"), maxPostTitle, "Tiêu đề bài viết"); err != nil {
			return nil, err
		}
	}
	if b.Has("body") && !jsval.IsNullish(b.Val("body")) {
		if in.body, err = cleanLimited(b.Val("body"), maxPostBody, "Nội dung bài viết"); err != nil {
			return nil, err
		}
	}
	if b.Has("background") && !jsval.IsNullish(b.Val("background")) {
		if in.background, err = cleanLimited(b.Val("background"), maxBackground, "Nền bài viết"); err != nil {
			return nil, err
		}
	}
	if b.Has("location") && !jsval.IsNullish(b.Val("location")) {
		if in.location, err = cleanLimited(b.Val("location"), maxLocation, "Địa điểm"); err != nil {
			return nil, err
		}
	}
	if b.Has("feeling") && !jsval.IsNullish(b.Val("feeling")) {
		if in.feeling, err = cleanLimited(b.Val("feeling"), maxFeeling, "Cảm xúc"); err != nil {
			return nil, err
		}
	}
	if in.status, err = parseStatus(b.Val("status"), "published"); err != nil {
		return nil, err
	}
	if b.Has("audience") && !jsval.IsNullish(b.Val("audience")) {
		if in.audience, err = parseAudience(b); err != nil {
			return nil, err
		}
	} else if in.status != "draft" {
		return nil, apperr.BadRequest("Thiếu phạm vi người xem")
	}
	if b.Has("mediaIds") && !jsval.IsNullish(b.Val("mediaIds")) {
		if in.mediaIDs, err = parseMediaIDList(b.Val("mediaIds")); err != nil {
			return nil, err
		}
	}
	if in.afterMediaID, _, err = parseOptionalMediaID(b, "afterMediaId"); err != nil {
		return nil, err
	}
	if err = checkPostCross(in); err != nil {
		return nil, err
	}
	if in.requestID, err = parseRequestID(b); err != nil {
		return nil, err
	}
	in.hash = postHash(in)
	return in, nil
}

// parsePostPatch: PATCH chỉ đụng khoá gửi lên; audience chỉ đổi khi service xác nhận bài còn nháp.
func parsePostPatch(b *omap.Map) (*postPatch, error) {
	if b == nil {
		b = omap.New()
	}
	p := &postPatch{}
	var err error
	if p.version, err = parseVersion(b.Val("version")); err != nil {
		return nil, err
	}
	if b.Has("kind") {
		k, err := parseKind(b.Val("kind"), "")
		if err != nil {
			return nil, err
		}
		if k == "" {
			return nil, apperr.BadRequest("Loại bài viết không hợp lệ")
		}
		p.kind = &k
	}
	textField := func(key string, max int, msg string) (*string, error) {
		if !b.Has(key) {
			return nil, nil
		}
		v, err := cleanLimited(b.Val(key), max, msg)
		if err != nil {
			return nil, err
		}
		return &v, nil
	}
	if p.title, err = textField("title", maxPostTitle, "Tiêu đề bài viết"); err != nil {
		return nil, err
	}
	if p.body, err = textField("body", maxPostBody, "Nội dung bài viết"); err != nil {
		return nil, err
	}
	if p.background, err = textField("background", maxBackground, "Nền bài viết"); err != nil {
		return nil, err
	}
	if p.location, err = textField("location", maxLocation, "Địa điểm"); err != nil {
		return nil, err
	}
	if p.feeling, err = textField("feeling", maxFeeling, "Cảm xúc"); err != nil {
		return nil, err
	}
	if b.Has("status") {
		s, err := parseStatus(b.Val("status"), "")
		if err != nil {
			return nil, err
		}
		if s == "" {
			return nil, apperr.BadRequest("Trạng thái bài viết không hợp lệ (draft / published)")
		}
		p.status = &s
	}
	if b.Has("audience") {
		a, err := parseAudience(b)
		if err != nil {
			return nil, err
		}
		p.audience = &a
	}
	if b.Has("mediaIds") {
		p.hasMedia = true
		if p.mediaIDs, err = parseMediaIDList(b.Val("mediaIds")); err != nil {
			return nil, err
		}
	}
	if p.afterMediaID, p.hasAfter, err = parseOptionalMediaID(b, "afterMediaId"); err != nil {
		return nil, err
	}
	if p.kind == nil && p.title == nil && p.body == nil && p.background == nil && p.location == nil && p.feeling == nil &&
		p.status == nil && p.audience == nil && !p.hasMedia && !p.hasAfter {
		return nil, apperr.BadRequest("Không có thay đổi")
	}
	return p, nil
}

func parseVersion(v any) (int, error) {
	if jsval.IsNullish(v) {
		return 0, apperr.BadRequest("Thiếu version")
	}
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case int:
		f = float64(x)
	case int64:
		f = float64(x)
	case string:
		n, err := parsePositiveInt(x)
		if err != nil {
			return 0, apperr.BadRequest("version không hợp lệ")
		}
		return n, nil
	default:
		return 0, apperr.BadRequest("version không hợp lệ")
	}
	n := int(f)
	if float64(n) != f || n < 1 || n > 1<<30 {
		return 0, apperr.BadRequest("version không hợp lệ")
	}
	return n, nil
}

func parsePositiveInt(s string) (int, error) {
	if s == "" || len(s) > 10 {
		return 0, apperr.BadRequest("version không hợp lệ")
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, apperr.BadRequest("version không hợp lệ")
		}
		n = n*10 + int(s[i]-'0')
	}
	if n < 1 {
		return 0, apperr.BadRequest("version không hợp lệ")
	}
	return n, nil
}
