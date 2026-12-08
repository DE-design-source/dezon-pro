package assistant

// Công cụ CHỈ ĐỌC của tab Dự án / Danh sách dự án: projectEditRequests = phiếu yêu cầu sửa thông tin dự án (ProjectEditRequestViewer:
// người duyệt thấy mọi phiếu của công ty, người khác chỉ phiếu mình gửi). Thay đổi của trường liên hệ (SĐT, email, địa chỉ...) và
// link nội bộ chỉ gửi tên trường, không gửi giá trị; chữ tự do (lý do) che dãy số dài (có thể là SĐT / số tài khoản).

import (
	"context"
	"regexp"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func init() {
	register(toolSpec{Name: "projectEditRequests", Tabs: []string{"duan", "dsduan"}, Show: []string{"duan", "dsduan"}, NoTab: noProjTab,
		Desc: "Phiếu yêu cầu sửa thông tin dự án (chờ duyệt / đã duyệt / từ chối): người gửi, trường sửa, giá trị cũ / mới, người duyệt. " +
			"Người duyệt thấy mọi phiếu, người khác chỉ phiếu mình gửi.",
		Params: obj(nil, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án; trống = mọi dự án"),
			"trangThai":   {Type: gemini.TypeString, Description: "Lọc trạng thái", Format: "enum", Enum: []string{"pending", "approved", "rejected"}},
			"limit":       integer("Số phiếu, mặc định 20"),
		}),
		Run: prjEditReqs})
}

var prjStatus = map[string]string{"pending": "Chờ duyệt", "approved": "Đã duyệt", "rejected": "Từ chối"}

// prjDigits: dãy từ 8 chữ số trở lên (cho phép dấu cách / chấm / gạch giữa các số).
var prjDigits = regexp.MustCompile(`\+?\d[\d .\-]{6,}\d`)

func prjMask(s string) string { return prjDigits.ReplaceAllString(s, "(đã ẩn số)") }

// prjHideVal: trường của dự án chỉ gửi tên, không gửi giá trị.
func prjHideVal(k string) bool { return scrubKey(k) || k == "linkDezon" || k == "maBaoGia" }

func prjEditReqs(ctx context.Context, t *turn, args map[string]any) (any, error) {
	code := argStr(args, "projectCode")
	if code != "" {
		if _, msg, err := projectOf(ctx, t, code); err != nil || msg != "" {
			return errRes(msg), err
		}
	}
	if t.s.editReqs == nil {
		return errRes("Chưa có dữ liệu yêu cầu sửa"), nil
	}
	st := argStr(args, "trangThai")
	if st != "" && prjStatus[st] == "" {
		return errRes("Trạng thái chỉ nhận pending, approved, rejected"), nil
	}
	r, err := t.s.editReqs.ListProjectEditRequests(ctx, t.a, code, st)
	if err != nil {
		return nil, err
	}
	cnt := omap.New()
	list := []any{}
	for _, x := range jsval.AsArray(r.Val("items")) {
		m := jsval.AsMap(x)
		if m == nil {
			continue
		}
		stt := prjStatus[jsval.S(m.Val("status"))]
		if stt == "" {
			stt = txt(m.Val("status"))
		}
		cnt.Set(stt, jsval.Num0(cnt.Val(stt))+1)
		o := omap.Of("id", jsval.ToString(m.Val("id")), "maDA", txt(m.Val("maDA")), "tenDA", txt(m.Val("tenDA")),
			"nguoiGui", txt(m.Val("requester")), "trangThai", stt, "luc", txt(m.Val("at")))
		if v := prjMask(txt(m.Val("lyDo"))); v != "" {
			o.Set("lyDo", v)
		}
		if v := txt(m.Val("resolver")); v != "" {
			o.Set("nguoiDuyet", v).Set("lucDuyet", txt(m.Val("resolvedAt")))
		}
		if v := prjMask(txt(m.Val("lyDoTuChoi"))); v != "" {
			o.Set("lyDoTuChoi", v)
		}
		ch, old := jsval.AsMap(m.Val("changes")), jsval.AsMap(m.Val("oldValues"))
		sua := []any{}
		if ch != nil {
			ch.Each(func(k string, v any) {
				if prjHideVal(k) {
					sua = append(sua, omap.Of("truong", clean(k, 40), "giaTri", "không gửi (thông tin liên hệ / nội bộ)"))
					return
				}
				e := omap.Of("truong", clean(k, 40), "moi", prjMask(txt(v)))
				if old != nil {
					e.Set("cu", prjMask(txt(old.Val(k))))
				}
				sua = append(sua, e)
			})
		}
		o.Set("thayDoi", sua)
		list = append(list, o)
	}
	res := fitRows("phieu", list, argInt(args, "limit", 20, 1, maxRows))
	res.Set("theoTrangThai", cnt).Set("laNguoiDuyet", r.Val("canApprove") == true)
	return res, nil
}
