package sales

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/tenant"
)

// Chặn lộ và chặn chi phí của huấn luyện tư vấn (service_training.go): che số điện thoại / giấy tờ / email, bỏ phần nội bộ trong
// lịch sử chăm sóc, trần lượt cấp token (trong bộ nhớ: khởi động lại máy chủ thì đếm lại).

const (
	trainUserDay    = 40  // lượt / 24 giờ trượt / người
	trainCompanyDay = 300 // lượt / 24 giờ trượt / công ty
	trainWindow     = 24 * time.Hour
)

// trainReserve: kiểm bấm nhanh + trần lượt rồi giữ chỗ 1 lượt trong cùng 1 khoá; release trả lại chỗ khi cấp token thất bại
// (lượt lỗi không tính).
func (s *Service) trainReserve(ctx context.Context, a *actor.Actor) (release func(), err error) {
	user := "u|" + jsval.Str(a.UID) + "|" + a.U
	company := "c|" + jsval.Str(tenant.TenantID(ctx))
	now := s.now()
	s.testMu.Lock()
	defer s.testMu.Unlock()
	for k, ts := range s.trainUse {
		if ts = slices.DeleteFunc(ts, func(t time.Time) bool { return now.Sub(t) >= trainWindow }); len(ts) == 0 {
			delete(s.trainUse, k)
		} else {
			s.trainUse[k] = ts
		}
	}
	mine := s.trainUse[user]
	switch {
	case slices.ContainsFunc(mine, func(t time.Time) bool { return now.Sub(t) < trainCooldown }):
		return nil, apperr.E(429, "Bấm quá nhanh, đợi vài giây rồi thử lại")
	case len(mine) >= trainUserDay:
		return nil, apperr.E(429, "Bạn đã dùng hết "+itoa(trainUserDay)+" lượt huấn luyện trong 24 giờ, thử lại sau")
	case len(s.trainUse[company]) >= trainCompanyDay:
		return nil, apperr.E(429, "Công ty đã dùng hết "+itoa(trainCompanyDay)+" lượt huấn luyện trong 24 giờ, thử lại sau")
	}
	if s.trainUse == nil {
		s.trainUse = map[string][]time.Time{}
	}
	for _, k := range []string{user, company} {
		s.trainUse[k] = append(s.trainUse[k], now)
	}
	return func() {
		s.testMu.Lock()
		defer s.testMu.Unlock()
		for _, k := range []string{user, company} {
			ts := s.trainUse[k]
			if i := slices.IndexFunc(ts, now.Equal); i >= 0 {
				ts = slices.Delete(ts, i, i+1)
			}
			if s.trainUse[k] = ts; len(ts) == 0 {
				delete(s.trainUse, k)
			}
		}
	}, nil
}

var (
	reTrainMail = regexp.MustCompile(`[\w.+\-]+@[\w\-]+(?:\.[\w\-]+)+`)
	// giấy tờ: sau chữ CCCD / CMND...; hoặc 12 số bắt đầu bằng 0 (liền hoặc nhóm 3)
	reTrainPaperWord = regexp.MustCompile(`(?i)((?:cccd|cmnd|cmt|căn cước|chứng minh|hộ chiếu|passport)[^\d]{0,20})\d(?:[ .]?\d){6,11}`)
	reTrainPaper     = regexp.MustCompile(`\b0(?:\d{11}|\d{2}(?:[ .]\d{3}){3})\b`)
	// điện thoại: mã nước +84 / 0084; mã vùng trong ngoặc; thường; dính sau dấu , . - của số khác (chỉ dạng liền, tránh nhầm nhóm nghìn của số tiền)
	reTrainPhoneIntl = regexp.MustCompile(`\(?(?:\+ ?84|\b0084)\)?[ .\-]*(?:\(0\)|0)?(?:[ .\-]?\d){8,10}\b`)
	reTrainPhoneArea = regexp.MustCompile(`\( ?0\d{1,3} ?\)[ .\-]*\d(?:[ .\-]?\d){5,8}\b`)
	reTrainPhone     = regexp.MustCompile(`(^|[^\d.,\-]|(?:^|\D)[.,\-])(?:0(?:[ .\-]?\d){8,10}|84\d{9})\b`)
	reTrainPhoneNext = regexp.MustCompile(`([.,\-])0\d{8,10}\b|(-)0\d{2,3}(?:[ .]\d{3,4}){2}\b`)
)

// trainClean: chữ đưa vào dữ liệu vai khách: 1 dòng, bỏ email, số điện thoại, số giấy tờ; số tiền giữ nguyên.
func trainClean(v any, max int) string {
	const phone, paper = "(số điện thoại)", "(số giấy tờ)"
	t := strings.Join(strings.Fields(norm.NFC.String(jsval.Str(v))), " ")
	t = reTrainMail.ReplaceAllString(t, "(email)")
	t = reTrainPaperWord.ReplaceAllString(t, "${1}"+paper)
	t = reTrainPhoneIntl.ReplaceAllString(t, phone)
	t = reTrainPaper.ReplaceAllString(t, paper)
	t = reTrainPhoneArea.ReplaceAllString(t, phone)
	t = reTrainPhone.ReplaceAllString(t, "${1}"+phone)
	t = reTrainPhoneNext.ReplaceAllString(t, "${1}${2}"+phone)
	return clip(t, max)
}

// trainPublic: chữ nhân viên ghi, bỏ từ dòng có chữ "nội bộ" tới dòng trống kế tiếp (không có thì tới hết).
func trainPublic(text string) []string {
	out, hide := []string{}, false
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(norm.NFC.String(text))
	for _, l := range strings.Split(text, "\n") {
		l = strings.Join(strings.Fields(l), " ")
		if l == "" {
			hide = false
			continue
		}
		hide = hide || strings.Contains(strings.ToLower(l), "nội bộ")
		if t := trainClean(l, trainActChars); t != "" && !hide {
			out = append(out, t)
		}
	}
	return out
}

// trainHistory: các lần trao đổi với khách (cũ trước): bỏ loại ghi chú, phần nội bộ, đánh giá kết quả, việc cần làm lần sau, người ghi.
func trainHistory(in *insightIn) string {
	out := []string{}
	for _, a := range in.acts {
		k := jsval.Str(a.Val("loai"))
		if k == "note" || kindLabel[k] == "" || len(out) == trainActsMax {
			continue
		}
		s := "- " + jsval.Str(a.Val("ngay")) + " " + kindLabel[k]
		if keep := trainPublic(jsval.Str(a.Val("tieu_de")) + "\n" + jsval.Str(a.Val("noi_dung"))); len(keep) > 0 {
			s += ": " + clip(strings.Join(keep, " / "), trainActChars)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return ""
	}
	slices.Reverse(out)
	return "# Các lần trao đổi trước (nhân viên ghi lại, cũ trước)\n" + strings.Join(out, "\n") + "\n"
}
