package marketing

import (
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Module / Tab: khoá phân quyền của tab Nhiệm vụ (backend/internal/modules/access/catalog.json). "create" = Head.
// TabStaff: tab Nhân sự & thiết lập.
const (
	Module = "marketing"
	Tab    = "tasks"

	TabStaff = "staff"
)

const (
	tblTask       = "mk_cong_viec"       // marketing_tasks (thuộc công ty)
	tblMember     = "mk_cong_viec_nguoi" // marketing_task_members (bảng con, công ty qua dòng cha)
	tblSession    = "mk_phien_lam"       // marketing_task_sessions (bảng con): 1 lượt Bắt đầu -> Tạm dừng
	tblSubmission = "mk_ban_nop"         // marketing_task_submissions (bảng con): 1 bản nộp duyệt
	tblComment    = "mk_trao_doi"        // marketing_task_comments (bảng con): 1 dòng trao đổi
	tblCost       = "mk_phat_sinh"       // marketing_task_costs (bảng con): 1 khoản phát sinh
	tblEvent      = "mk_lich_su"         // marketing_task_events (bảng con): 1 dòng lịch sử
	tblPage       = "mk_trang"           // marketing_pages (thuộc công ty)
	tblType       = "mk_loai_viec"       // marketing_task_types (thuộc công ty): loại việc tự thêm
	tblStaff      = "mk_nhan_su"         // marketing_staff (thuộc công ty)
	tblSalary     = "mk_luong"           // marketing_salaries (lọc công ty qua dòng nhân sự)
	tblTarget     = "mk_chi_tieu"        // marketing_targets (thuộc công ty): KPI tháng, điểm quy đổi theo tháng áp dụng
	tblWriter     = "mk_content_nhom"    // marketing_team_writers (thuộc công ty): người viết content của mỗi team

	tblItem    = "mk_vat_dung"       // marketing_items (thuộc công ty): thiết bị, phần mềm
	tblItemVer = "mk_vat_dung_thang" // marketing_item_versions (bảng con): thông tin theo tháng áp dụng
	tblHour    = "mk_gio_chuan"      // marketing_standard_hours (thuộc công ty): giờ chuẩn mỗi loại việc
	tblAdsKPI  = "mk_kpi_ads"        // marketing_ads_kpis (lọc công ty qua dòng nhân sự)

	roleDoer    = "doer"
	roleContent = "content"

	maxTitle     = 300
	maxDesc      = 5000
	maxAssignees = 20
	maxTasks     = 2000
	maxItems     = 20
	maxItemName  = 200
	maxURL       = 2000
	maxCaption   = 10000
	maxNote      = 1000
	maxReason    = 1000
	maxComment   = 2000
	maxComments  = 500 // số dòng trao đổi trả kèm chi tiết việc
	maxEvent     = 2000
	maxEvents    = 200 // số dòng lịch sử trả kèm chi tiết việc
	maxListName  = 60  // tên page, tên loại việc
	maxPageCode  = 10
	maxStaffName = 100
	maxPoints    = 1000
	dayFmt       = "2006-01-02"
)

var (
	reHHMM = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	reUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reID   = regexp.MustCompile(`^[1-9][0-9]{0,14}$`)
	reLink = regexp.MustCompile(`(?i)^https?://[^\s/?#]+[^\s]*$`)
	reMkt  = regexp.MustCompile(`(^|[^a-z])mkt([^a-z]|$)`)
)

// isMarketingDept: phòng ban ghi tay của tài khoản có phải Marketing / MKT không (bỏ dấu, hoa thường; khớp isMktDept ở giao diện).
func isMarketingDept(v string) bool {
	var b strings.Builder
	for _, r := range norm.NFD.String(v) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	d := b.String()
	return strings.Contains(d, "marketing") || reMkt.MatchString(d)
}

// assignable: tài khoản u (đã lọc đang hoạt động, đúng công ty) giao việc Marketing được không.
func assignable(u *omap.Map) bool {
	return jsval.Str(u.Val("role")) != "super" && isMarketingDept(jsval.Str(u.Val("phong_ban")))
}

func displayName(u *omap.Map) string {
	if n := jsval.Trim(jsval.Str(u.Val("ho_ten"))); n != "" {
		return n
	}
	return jsval.Str(u.Val("username"))
}

func memberOut(u *omap.Map) *omap.Map {
	return omap.Of("id", jsval.Str(u.Val("id")), "username", jsval.Str(u.Val("username")), "name", displayName(u))
}

// personOut: người của việc / lượt giờ / bản nộp {id, username, name}. Tên theo tài khoản hiện tại (users), tài khoản đã xoá thì theo
// tên đã lưu (id null).
func personOut(id, savedName any, users map[string]*omap.Map) *omap.Map {
	m := omap.Of("id", nil, "username", "", "name", jsval.Str(savedName))
	if uid := jsval.Str(id); uid != "" {
		m.Set("id", uid)
		if u := users[uid]; u != nil {
			return memberOut(u)
		}
	}
	return m
}

// validDay: "YYYY-MM-DD" là ngày có thật.
func validDay(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse(dayFmt, s)
	return err == nil
}

func runeLen(s string) int { return len([]rune(s)) }

// cut: v dài hơn n ký tự thì cắt còn n ký tự, kết bằng "…".
func cut(v string, n int) string {
	r := []rune(v)
	if len(r) <= n {
		return v
	}
	return string(r[:n-1]) + "…"
}

// taskOut: object việc trả ra client (thứ tự khoá cố định, xem API.md). people = các dòng người của việc; users = tài khoản còn trong
// công ty theo id.
func taskOut(r *omap.Map, people []*omap.Map, users map[string]*omap.Map) *omap.Map {
	assignees := []any{}
	var content any
	for _, p := range people {
		m := personOut(p.Val("tai_khoan_id"), p.Val("ten"), users)
		if ref := guestRef(p); ref != "" {
			m.Set("id", ref)
		}
		if jsval.Str(p.Val("vai_tro")) == roleContent {
			content = m
		} else {
			assignees = append(assignees, m)
		}
	}
	out := omap.Of("id", r.Val("id"), "title", jsval.Str(r.Val("tieu_de")), "page", jsval.Str(r.Val("trang")),
		"type", jsval.Str(r.Val("loai")), "status", jsval.Str(r.Val("trang_thai")), "deadline", jsval.Str(r.Val("han")),
		"publishDate", jsval.Str(r.Val("ngay_dang")), "publishTime", jsval.Str(r.Val("gio_dang")),
		"description", jsval.Str(r.Val("mo_ta")), "assignees", assignees, "contentBy", content,
		"createdBy", jsval.Str(r.Val("nguoi_tao")), "createdByName", jsval.Str(r.Val("ten_nguoi_tao")),
		"createdAt", jsval.Str(r.Val("ngay_tao")), "updatedAt", jsval.Str(r.Val("cap_nhat")))
	// đã đăng mà không có link: chỉ việc nhập từ Lark, rời Đã đăng là mất ngày cũ
	if jsval.Str(r.Val("trang_thai")) == "posted" && jsval.Str(r.Val("link_bai")) == "" {
		out.Set("postedNoLink", true)
	}
	// buổi quay: giờ, địa điểm, thiết bị; đã hủy: lý do, người hủy (khoá mới đặt cuối)
	if isShoot(r) {
		out.Set("shoot", shootOut(r))
	}
	if jsval.Str(r.Val("trang_thai")) == statusCancel {
		out.Set("cancel", omap.Of("reason", jsval.Str(r.Val("ly_do_huy")), "by", personOut(r.Val("nguoi_huy"), r.Val("ten_nguoi_huy"), users),
			"at", jsval.Str(r.Val("huy_luc"))))
	}
	return out
}
