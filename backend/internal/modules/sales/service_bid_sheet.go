package sales

// Nhà thầu đăng ký (RegisterBid) -> 1 dòng ở Lark Sheet "Danh sách Đăng ký Thầu - Vua Thầu" cho sale chăm sóc.
// BID_SHEET = "<spreadsheet_token>!<sheet_id>"; app LARK_APP_ID / LARK_APP_SECRET phải được thêm vào sheet (quyền sửa).
// Mới nhất ở dòng 2: chèn 1 dòng ngay dưới tiêu đề, kế thừa định dạng dòng dưới (ô tích cột J:M), rồi ghi A:I =
// STT | Thời gian | Tên nhà thầu | SĐT nhà thầu | Tên gói thầu (link trang dự án) | SĐT khách | Email khách | Google map | Mã dự án.
// Sheet nội bộ nên có SĐT / email / vị trí của khách; API công khai (bidOut) thì không bao giờ.

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"qspro-backend/internal/config"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const bidSite = "https://bid.vuathau.com.vn"

var (
	// ponytail: khoá trong 1 tiến trình (production chạy 1 API); nhiều instance thì 2 lần chèn cùng lúc có thể ghi đè dòng của nhau
	bidSheetMu     sync.Mutex
	bidSheetClient = &http.Client{Timeout: 15 * time.Second}
)

// bidSheetRow: giá trị A:I. STT là công thức (dòng cuối = 1) nên chèn dòng mới ở trên không phải đánh số lại.
// reg = dòng kd_dang_ky_thau, lead = dòng kd_khach_hang, geo = kdOptions.geo của khách (có thể nil).
func bidSheetRow(at time.Time, id float64, reg, lead, geo *omap.Map) []any {
	title := bidTitle(lead)
	return []any{
		omap.Of("type", "formula", "text", "=COUNTA(B:B)-ROW()+1"),
		at.In(vn).Format("02/01/2006 15:04"),
		str(reg, "ten_nha_thau"), str(reg, "sdt"),
		omap.Of("type", "url", "text", title, "link", bidSite+"/du-an/"+jsval.Str(id)+"-"+bidSlug(title)+"/"),
		str(lead, "sdt"), str(lead, "email"), jsval.Trim(jsval.Str(geo.Val("map"))),
		bidCode(jsval.Str(id), orArr(lead.Val("hang_muc"))),
	}
}

// writeBidSheet: ghi row vào sheet; thiếu BID_SHEET / LARK_APP_ID / LARK_APP_SECRET thì bỏ qua.
func writeBidSheet(ctx context.Context, c *config.Config, row []any) error {
	tok, sheet, _ := strings.Cut(c.BidSheet, "!")
	if tok == "" || sheet == "" || c.LarkAppID == "" || c.LarkAppSecret == "" {
		return nil
	}
	auth, err := larkCall(ctx, c, http.MethodPost, "/open-apis/auth/v3/tenant_access_token/internal", "",
		omap.Of("app_id", c.LarkAppID, "app_secret", c.LarkAppSecret))
	if err != nil {
		return err
	}
	bearer, base := jsval.Str(auth.Val("tenant_access_token")), "/open-apis/sheets/v2/spreadsheets/"+tok
	bidSheetMu.Lock()
	defer bidSheetMu.Unlock()
	if _, err := larkCall(ctx, c, http.MethodPost, base+"/insert_dimension_range", bearer, omap.Of(
		"dimension", omap.Of("sheetId", sheet, "majorDimension", "ROWS", "startIndex", 1.0, "endIndex", 2.0), "inheritStyle", "AFTER")); err != nil {
		return err
	}
	_, err = larkCall(ctx, c, http.MethodPut, base+"/values", bearer, omap.Of("valueRange", omap.Of("range", sheet+"!A2:I2", "values", []any{row})))
	return err
}

// larkCall: gọi Open API của Lark (LARK_DOMAIN), thân JSON; không có code hoặc code khác 0 -> lỗi kèm msg.
func larkCall(ctx context.Context, c *config.Config, method, path, bearer string, body *omap.Map) (*omap.Map, error) {
	b, err := omap.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.LarkDomain+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := bidSheetClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	v, _ := omap.Decode(raw)
	m, _ := v.(*omap.Map)
	if !m.Has("code") || jsval.ToNumber(m.Val("code")) != 0 {
		return nil, apperr.New("Lark " + path + ": HTTP " + jsval.Str(res.StatusCode) + " " + jsval.Str(m.Val("code")) + " " + jsval.Str(m.Val("msg")))
	}
	return m, nil
}
