package access

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// Unset (N63): chưa có dòng và loại công ty không có trần -> true; có dòng (kể cả "none") hoặc có trần -> false.
func TestShareOfUnset(t *testing.T) {
	for _, tran := range []any{nil, omap.Of("projects", "none")} {
		_, s := ownSvc(tran)
		sh, err := s.ShareOf(ceilCtx("c1"))
		if err != nil || sh.Projects != "none" || sh.Unset != (tran == nil) {
			t.Errorf("trần %v, chưa cấu hình: %+v %v", tran, sh, err)
		}
		if _, err := s.SetDezonShare(context.Background(), superA, "c1", omap.Of("projects", "none")); err != nil {
			t.Fatal(err)
		}
		if sh, err = s.ShareOf(ceilCtx("c1")); err != nil || sh.Projects != "none" || sh.Unset {
			t.Errorf("trần %v, đặt none: %+v %v", tran, sh, err)
		}
	}
}
