package newsfeed

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type commentCreate struct {
	postID    float64
	parentID  float64
	body      string
	mediaIDs  []float64
	requestID string
	hash      string
}

type commentPatch struct {
	version  int
	hasBody  bool
	body     string
	hasMedia bool
	mediaIDs []float64
}

func parseCommentMediaIDs(v any) ([]float64, error) {
	if jsval.IsNullish(v) {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest("mediaIds phải là mảng")
	}
	if len(arr) > maxCommentMedia {
		return nil, apperr.BadRequest("Bình luận tối đa " + strconv.Itoa(maxCommentMedia) + " tệp đính kèm")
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

func parseCommentCreate(b *omap.Map, postID float64) (*commentCreate, error) {
	if b == nil {
		b = omap.New()
	}
	in := &commentCreate{postID: postID}
	var err error
	if b.Has("parentId") && !jsval.IsNullish(b.Val("parentId")) && jsval.Str(b.Val("parentId")) != "" {
		n, err := parseIDNumber(b.Val("parentId"))
		if err != nil || n <= 0 {
			return nil, apperr.BadRequest("parentId không hợp lệ")
		}
		in.parentID = n
	}
	if b.Has("body") && !jsval.IsNullish(b.Val("body")) {
		if in.body, err = cleanLimited(b.Val("body"), maxCommentBody, "Nội dung bình luận"); err != nil {
			return nil, err
		}
	}
	if b.Has("mediaIds") && !jsval.IsNullish(b.Val("mediaIds")) {
		if in.mediaIDs, err = parseCommentMediaIDs(b.Val("mediaIds")); err != nil {
			return nil, err
		}
	}
	if in.body == "" && len(in.mediaIDs) == 0 {
		return nil, apperr.BadRequest("Nội dung bình luận không được để trống")
	}
	if in.requestID, err = parseRequestID(b); err != nil {
		return nil, err
	}
	ids := make([]string, len(in.mediaIDs))
	for i, id := range in.mediaIDs {
		ids[i] = strconv.FormatInt(int64(id), 10)
	}
	raw := strings.Join([]string{strconv.FormatInt(int64(postID), 10), strconv.FormatInt(int64(in.parentID), 10),
		in.body, strings.Join(ids, ",")}, "\x00")
	h := sha256.Sum256([]byte(raw))
	in.hash = hex.EncodeToString(h[:])
	return in, nil
}

func parseCommentPatch(b *omap.Map) (*commentPatch, error) {
	if b == nil {
		b = omap.New()
	}
	p := &commentPatch{}
	var err error
	if p.version, err = parseVersion(b.Val("version")); err != nil {
		return nil, err
	}
	if b.Has("body") {
		p.hasBody = true
		if p.body, err = cleanLimited(b.Val("body"), maxCommentBody, "Nội dung bình luận"); err != nil {
			return nil, err
		}
	}
	if b.Has("mediaIds") {
		p.hasMedia = true
		if p.mediaIDs, err = parseCommentMediaIDs(b.Val("mediaIds")); err != nil {
			return nil, err
		}
	}
	if !p.hasBody && !p.hasMedia {
		return nil, apperr.BadRequest("Không có thay đổi")
	}
	return p, nil
}

func parseReactionKind(b *omap.Map) (string, error) {
	if b == nil {
		return "", apperr.BadRequest("Thiếu cảm xúc")
	}
	v, ok := b.Val("kind").(string)
	if !ok {
		return "", apperr.BadRequest("Cảm xúc không hợp lệ")
	}
	k := strings.TrimSpace(v)
	if !reactionKindSet[k] {
		return "", apperr.BadRequest("Cảm xúc không hợp lệ")
	}
	return k, nil
}
