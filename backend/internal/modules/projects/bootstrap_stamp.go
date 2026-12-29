package projects

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Dấu bản (stamp) của GET /api/v1/bootstrap (chỉ REST, chỉ khi request có tham số stamp hoặc v=2 / v=3; cổng rpc và bootstrap không
// tham số giữ nguyên byte cũ): băm sha256 của đúng byte JSON projects + products sắp trả cho người xem này (đã cắt theo quyền,
// công ty), lấy 32 ký tự hex đầu. Client gửi lại stamp đang đệm; khớp thì chỉ trả {"unchanged":true,"stamp":s}, khỏi tải lại
// danh mục (vài chục MB); lệch thì trả đủ như cũ, thêm khoá "stamp" ở cuối.

// stampVer: đổi khi đổi cách băm / cách dựng JSON để mọi bản đệm cũ tự lệch.
const stampVer = "b1"

// bootStamp: dấu bản của hai đoạn JSON đã dựng.
func bootStamp(projects, products []byte) string {
	h := sha256.New()
	h.Write([]byte(stampVer))
	h.Write([]byte{0})
	h.Write(projects)
	h.Write([]byte{0})
	h.Write(products)
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// BootstrapStamped: như BootstrapFor, kèm "stamp" ở cuối; prev (stamp client đang đệm) bằng stamp mới -> {"unchanged":true,"stamp":prev}.
// projects / products được mã hoá JSON đúng một lần (dùng lại bản đã băm khi trả), nên không tốn gấp đôi.
// trim (v=3): bỏ ô "" trong raw của sản phẩm (hơn nửa dung lượng danh mục), kèm "rawBlank" = tên các cột đã bỏ để client đọc lại là "".
func (s *Service) BootstrapStamped(ctx context.Context, a *actor.Actor, maDA any, prev string, trim bool) (*omap.Map, error) {
	out, err := s.BootstrapFor(ctx, a, maDA)
	if err != nil {
		return nil, err
	}
	pj, err := omap.Marshal(out.Val("projects"))
	if err != nil {
		return nil, err
	}
	products, blank := out.Val("products"), []any{}
	if list, ok := products.([]any); ok && trim {
		products, blank = trimRaw(list)
	}
	pr, err := omap.Marshal(products)
	if err != nil {
		return nil, err
	}
	st := bootStamp(pj, pr)
	if prev != "" && prev == st {
		return omap.Of("unchanged", true, "stamp", st), nil
	}
	out.Set("projects", json.RawMessage(pj)).Set("products", json.RawMessage(pr))
	if trim {
		out.Set("rawBlank", blank)
	}
	return out.Set("stamp", st), nil
}

// trimRaw: bản sao nông của danh sách sản phẩm, raw không còn ô "", kèm tên các cột đã bỏ ở ít nhất một sản phẩm.
// Không sửa sản phẩm gốc: danh mục đệm dùng chung giữa các request.
func trimRaw(products []any) (list, blank []any) {
	list, blank = make([]any, len(products)), []any{}
	seen := map[string]bool{}
	for i, v := range products {
		list[i] = v
		p, ok := v.(*omap.Map)
		if !ok {
			continue
		}
		raw, ok := p.Val("raw").(*omap.Map)
		if !ok || raw == nil {
			continue
		}
		slim := omap.New()
		raw.Each(func(k string, x any) {
			if x != "" {
				slim.Set(k, x)
			} else if !seen[k] {
				seen[k] = true
				blank = append(blank, k)
			}
		})
		list[i] = p.Clone().Set("raw", slim)
	}
	return list, blank
}
