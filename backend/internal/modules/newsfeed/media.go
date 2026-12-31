package newsfeed

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

var (
	errMediaNotFound = apperr.NotFound("Không tìm thấy tệp")
	errMediaNoAuth   = apperr.E(401, "Phiên xem tệp không hợp lệ", CodeNoAuth)
)

var allowedImageMimes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true, "image/gif": true}
var allowedVideoMimes = map[string]bool{"video/mp4": true, "video/webm": true, "video/quicktime": true}

func nullableNum(v any) any {
	if jsval.IsNullish(v) {
		return nil
	}
	return jsval.ToNumber(v)
}

func mediaOut(row *omap.Map, role string, position int) *omap.Map {
	id := jsval.Str(row.Val("id"))
	mime := jsval.Str(row.Val("loai_mime"))
	m := omap.Of(
		"id", id,
		"kind", mediaKind(mime),
		"mime", mime,
		"size", jsval.ToNumber(row.Val("kich_thuoc_byte")),
		"width", nullableNum(row.Val("rong")),
		"height", nullableNum(row.Val("cao")),
		"durationMs", nullableNum(row.Val("thoi_luong_ms")),
		"fileName", jsval.Str(row.Val("ten_tep")),
		"url", "/api/v1/newsfeed/media/"+id+"/content",
		"thumbnailUrl", "/api/v1/newsfeed/media/"+id+"/thumbnail",
	)
	if role != "" {
		m.Set("role", role).Set("position", float64(position))
	}
	return m
}

func mediaResult(row *omap.Map) *omap.Map {
	return omap.Of("media", mediaOut(row, "", 0))
}

// mediaForPosts: media đã gắn của nhiều bài, theo đúng thứ tự vi_tri.
func (s *Service) mediaForPosts(ctx context.Context, postIDs []float64) (map[string][]any, error) {
	out := map[string][]any{}
	if len(postIDs) == 0 {
		return out, nil
	}
	links, err := s.repo.PostMedia(ctx, postIDs)
	if err != nil || len(links) == 0 {
		return out, err
	}
	ids := make([]float64, 0, len(links))
	seen := map[float64]bool{}
	for _, l := range links {
		id := jsval.ToNumber(l.Val("media_id"))
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	rows, err := s.repo.MediaByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := map[string]*omap.Map{}
	for _, r := range rows {
		byID[jsval.Str(r.Val("id"))] = r
	}
	for _, l := range links {
		postID := jsval.Str(l.Val("bai_viet_id"))
		mediaRow := byID[jsval.Str(l.Val("media_id"))]
		if postID == "" || mediaRow == nil {
			continue
		}
		out[postID] = append(out[postID], mediaOut(mediaRow, jsval.Str(l.Val("vai_tro")), int(jsval.ToNumber(l.Val("vi_tri")))))
	}
	return out, nil
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	var b strings.Builder
	for _, r := range name {
		if r < 0x20 || r == 0x7f || r == '"' || r == '\\' || r == '/' {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if len([]rune(out)) > maxFileName {
		out = string([]rune(out)[:maxFileName])
	}
	return out
}

func sniffMediaMime(head []byte) string {
	ct := http.DetectContentType(head)
	if ct == "image/webp" || ct == "image/jpeg" || ct == "image/png" || ct == "image/gif" {
		return ct
	}
	if len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(head) >= 12 && string(head[4:8]) == "ftyp" {
		if string(head[8:12]) == "qt  " {
			return "video/quicktime"
		}
		return "video/mp4"
	}
	if len(head) >= 4 && head[0] == 0x1a && head[1] == 0x45 && head[2] == 0xdf && head[3] == 0xa3 {
		return "video/webm"
	}
	return ""
}

// UploadMedia: nhận tệp multipart, dò loại thật bằng nội dung (không tin client), lưu kho riêng, ghi dòng ready.
func (s *Service) UploadMedia(ctx context.Context, a *actor.Actor, kind string, file io.Reader, fileName string) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != "" && kind != "image" && kind != "video" {
		return nil, apperr.BadRequest("Loại tệp phải là image hoặc video")
	}
	hardMax := s.mediaMaxImage
	if s.mediaMaxVideo > hardMax {
		hardMax = s.mediaMaxVideo
	}
	tmp, err := os.CreateTemp("", "nf-media-*")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(file, hardMax+1))
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, apperr.BadRequest("Tệp rỗng")
	}
	if n > hardMax {
		return nil, apperr.E(413, "Tệp quá lớn", "MEDIA_TOO_LARGE")
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	head := make([]byte, 512)
	hn, _ := io.ReadFull(tmp, head)
	head = head[:hn]
	mime := sniffMediaMime(head)
	if mime == "" {
		return nil, apperr.E(415, "Loại tệp không được hỗ trợ", "MEDIA_UNSUPPORTED")
	}
	if allowedImageMimes[mime] {
		if kind == "video" {
			return nil, apperr.E(415, "Tệp là ảnh, không phải video", "MEDIA_UNSUPPORTED")
		}
		kind = "image"
		if n > s.mediaMaxImage {
			return nil, apperr.E(413, "Ảnh vượt quá giới hạn", "MEDIA_TOO_LARGE")
		}
	} else if allowedVideoMimes[mime] {
		if kind == "image" {
			return nil, apperr.E(415, "Tệp là video, không phải ảnh", "MEDIA_UNSUPPORTED")
		}
		kind = "video"
		if n > s.mediaMaxVideo {
			return nil, apperr.E(413, "Video vượt quá giới hạn", "MEDIA_TOO_LARGE")
		}
	} else {
		return nil, apperr.E(415, "Loại tệp không được hỗ trợ", "MEDIA_UNSUPPORTED")
	}
	var width, height any
	if kind == "image" {
		if _, err := tmp.Seek(0, io.SeekStart); err == nil {
			if cfg, _, err := image.DecodeConfig(tmp); err == nil && cfg.Width > 0 && cfg.Height > 0 {
				width, height = float64(cfg.Width), float64(cfg.Height)
			}
		}
	}
	key := ct + "/" + randomHex(16)
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if err := s.mediaStore.Put(ctx, key, tmp, n); err != nil {
		return nil, err
	}
	now := s.nowISO()
	name := sanitizeFileName(fileName)
	row := omap.Of(
		"chu_so_huu_id", uid,
		"khoa_luu_tru", key,
		"loai_mime", mime,
		"kich_thuoc_byte", float64(n),
		"rong", width,
		"cao", height,
		"ma_bam_sha256", hex.EncodeToString(h.Sum(nil)),
		"ten_tep", name,
		"trang_thai", "ready",
		"ngay_tao", now,
		"cap_nhat", now,
		"san_sang_luc", now,
	)
	media, err := s.repo.InsertMedia(ctx, row)
	if err != nil {
		_ = s.mediaStore.Remove(ctx, key)
		return nil, err
	}
	return mediaResult(media), nil
}

// authorizeMedia: chủ sở hữu chỉ được xem tệp CHƯA gắn parent; tệp đã gắn bài/comment phải kiểm quyền parent hiện tại
// (kể cả chủ sở hữu/tác giả đã rời nhóm hoặc bài/comment đã xoá mềm).
func (s *Service) authorizeMedia(ctx context.Context, row *omap.Map, uid string) error {
	if row == nil || jsval.Str(row.Val("trang_thai")) != "ready" || !jsval.IsNullish(row.Val("xoa_luc")) {
		return errMediaNotFound
	}
	mediaID := jsval.ToNumber(row.Val("id"))
	postIDs, err := s.repo.MediaPostIDs(ctx, mediaID)
	if err != nil {
		return err
	}
	for _, pid := range postIDs {
		post, err := s.repo.GetPost(ctx, pid, false)
		if err != nil {
			return err
		}
		ok, err := s.visiblePost(ctx, post, uid)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	commentIDs, err := s.repo.MediaCommentIDs(ctx, mediaID)
	if err != nil {
		return err
	}
	for _, cid := range commentIDs {
		c, err := s.repo.GetComment(ctx, cid, false)
		if err != nil {
			return err
		}
		if c == nil || jsval.Str(c.Val("trang_thai")) != "active" {
			continue
		}
		post, err := s.repo.GetPost(ctx, jsval.ToNumber(c.Val("bai_viet_id")), false)
		if err != nil {
			return err
		}
		ok, err := s.visiblePost(ctx, post, uid)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	if len(postIDs) == 0 && len(commentIDs) == 0 && jsval.Str(row.Val("chu_so_huu_id")) == uid {
		return nil
	}
	return errMediaNotFound
}

func (s *Service) mediaRow(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, string, string, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, "", "", err
	}
	row, err := s.repo.GetMedia(ctx, id)
	if err != nil {
		return nil, "", "", err
	}
	if err := s.authorizeMedia(ctx, row, uid); err != nil {
		return nil, "", "", err
	}
	return row, uid, jsval.Str(tenant.TenantID(ctx)), nil
}

// GetMedia: metadata tệp cho người được xem (chủ chưa gắn hoặc người xem được bài gắn tệp).
func (s *Service) GetMedia(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	row, _, _, err := s.mediaRow(ctx, a, id)
	if err != nil {
		return nil, err
	}
	return mediaResult(row), nil
}

// OpenMedia: mở tệp cho gateway; kiểm ACL lại ở mỗi request. thumb = true chỉ trả ảnh thu nhỏ (ảnh gốc).
func (s *Service) OpenMedia(ctx context.Context, a *actor.Actor, id float64, thumb bool) (mime, name string, mod time.Time, f ReadSeekCloser, err error) {
	row, _, _, err := s.mediaRow(ctx, a, id)
	if err != nil {
		return "", "", time.Time{}, nil, err
	}
	mime = jsval.Str(row.Val("loai_mime"))
	if thumb && mediaKind(mime) != "image" {
		return "", "", time.Time{}, nil, errMediaNotFound
	}
	f, mod, err = s.mediaStore.Open(ctx, jsval.Str(row.Val("khoa_luu_tru")))
	if err != nil {
		return "", "", time.Time{}, nil, errMediaNotFound
	}
	return mime, sanitizeFileName(jsval.Str(row.Val("ten_tep"))), mod, f, nil
}

type mediaTokenPayload struct {
	UID string `json:"u"`
	CT  string `json:"c"`
	R   string `json:"r"`
	SID string `json:"s"`
	MID string `json:"m"`
	Exp int64  `json:"e"`
}

func (s *Service) signMediaToken(p mediaTokenPayload) string {
	b, _ := json.Marshal(p)
	payload := base64.RawURLEncoding.EncodeToString(b)
	m := hmac.New(sha256.New, []byte(s.cursorSecret()))
	_, _ = m.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(m.Sum(nil))
}

// IssueMediaAccess: cấp URL gateway ngắn hạn cho <img>/<video> (token riêng, không phải Bearer; vẫn kiểm ACL mỗi request).
func (s *Service) IssueMediaAccess(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	row, _, _, err := s.mediaRow(ctx, a, id)
	if err != nil {
		return nil, err
	}
	exp := s.now().Add(s.mediaTokenTTL).Unix()
	tok := s.signMediaToken(mediaTokenPayload{
		UID: jsval.Str(a.UID), CT: jsval.Str(tenant.TenantID(ctx)), R: a.R, SID: a.SID,
		MID: jsval.Str(row.Val("id")), Exp: exp,
	})
	base := "/api/v1/newsfeed/media/" + jsval.Str(row.Val("id"))
	q := "?mt=" + url.QueryEscape(tok)
	return omap.Of(
		"url", base+"/content"+q,
		"thumbnailUrl", base+"/thumbnail"+q,
		"expiresAt", jsval.ToISOString(time.Unix(exp, 0)),
	), nil
}

// ActorFromMediaToken: xác thực token media gateway và dựng lại actor/tenant; tài khoản phải còn hoạt động, đúng công ty.
func (s *Service) ActorFromMediaToken(ctx context.Context, token string, mediaID float64) (*actor.Actor, context.Context, error) {
	i := strings.LastIndexByte(token, '.')
	if i <= 0 || i == len(token)-1 || len(token) > maxCursorLen {
		return nil, nil, errMediaNoAuth
	}
	payload, sig := token[:i], token[i+1:]
	m := hmac.New(sha256.New, []byte(s.cursorSecret()))
	_, _ = m.Write([]byte(payload))
	if !hmac.Equal([]byte(sig), []byte(hex.EncodeToString(m.Sum(nil)))) {
		return nil, nil, errMediaNoAuth
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, nil, errMediaNoAuth
	}
	var p mediaTokenPayload
	if err := json.Unmarshal(raw, &p); err != nil || p.UID == "" || p.CT == "" || p.MID == "" {
		return nil, nil, errMediaNoAuth
	}
	if p.Exp <= s.now().Unix() || p.MID != strconv.FormatInt(int64(mediaID), 10) {
		return nil, nil, errMediaNoAuth
	}
	// Token media là capability ngắn hạn nhưng vẫn phải gắn với phiên đăng nhập còn hiệu lực: logout / reset mật khẩu /
	// thu hồi phiên làm token cũ hết quyền ngay, không chờ TTL.
	if p.SID == "" || s.sessions == nil {
		return nil, nil, errMediaNoAuth
	}
	alive, err := s.sessions.SessionAlive(ctx, p.UID, p.SID)
	if err != nil {
		return nil, nil, err
	}
	if !alive {
		return nil, nil, errMediaNoAuth
	}
	role := p.R
	if s.users != nil {
		u, err := s.users.GetByID(ctx, p.UID)
		if err != nil {
			return nil, nil, err
		}
		if u == nil || jsval.StrictEquals(u.Val("active"), false) {
			return nil, nil, errMediaNoAuth
		}
		if r := jsval.Str(u.Val("role")); r != "" {
			role = r
		}
		if role != "super" && jsval.Str(u.Val("cong_ty_id")) != p.CT {
			return nil, nil, errMediaNoAuth
		}
	}
	a := &actor.Actor{UID: p.UID, U: "", R: role, CT: p.CT, SID: p.SID, Exp: float64(p.Exp * 1000)}
	ctx2 := tenant.With(ctx, tenant.Ctx{UID: p.UID, Role: role, CongTyID: p.CT})
	ctx2 = actor.With(ctx2, a)
	return a, ctx2, nil
}
