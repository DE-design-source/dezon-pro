package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func TestProjectEditRequests(t *testing.T) {
	v := &fakeView{editReqs: omap.Of("canApprove", true, "items", []any{
		omap.Of("id", 3.0, "maDA", "DA-1", "tenDA", "Nhà phố Q7", "requester", "An", "status", "pending", "at", "2026-12-01",
			"lyDo", "khách đổi số 0909 000 111", "changes", omap.Of("ten", "Nhà phố Quận 7", "sdt", "0912345678", "linkDezon", "http://bi-mat"),
			"oldValues", omap.Of("ten", "Nhà phố Q7", "sdt", "0909000111")),
		omap.Of("id", 4.0, "maDA", "DA-1", "status", "rejected", "resolver", "Bình", "resolvedAt", "x", "lyDoTuChoi", "sai"),
	})}
	g := runView(newSvcView(nil, &fakeAccess{}, newData(), v), nil, "duan", "DA-1", "projectEditRequests", map[string]any{"projectCode": "DA-1"})
	for _, w := range []string{`"moi":"Nhà phố Quận 7"`, `"cu":"Nhà phố Q7"`, `"trangThai":"Chờ duyệt"`, `"Từ chối":1`, `"laNguoiDuyet":true`, `"nguoiDuyet":"Bình"`} {
		if !strings.Contains(g, w) {
			t.Errorf("thiếu %s: %s", w, g)
		}
	}
	for _, bad := range []string{"0912", "0909", "bi-mat"} {
		if strings.Contains(g, bad) {
			t.Errorf("lộ %s: %s", bad, g)
		}
	}
	if g := runView(newSvcView(nil, &fakeAccess{}, newData(), v), nil, "", "", "projectEditRequests", map[string]any{"projectCode": "DA-9"}); !strings.Contains(g, "Không tìm thấy dự án") {
		t.Errorf("dự án lạ: %s", g)
	}
	v2 := &fakeView{}
	acc := &fakeAccess{noTab: map[string]bool{"duan": true, "dsduan": true}}
	if g := runView(newSvcView(nil, acc, newData(), v2), nil, "", "", "projectEditRequests", nil); g != `{"error":"Bạn không có quyền xem tab Dự án"}` || len(v2.calls) != 0 {
		t.Errorf("không quyền: %s %v", g, v2.calls)
	}
}
