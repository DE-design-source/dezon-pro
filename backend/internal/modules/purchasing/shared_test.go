package purchasing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type zzOpener struct{}

func (zzOpener) SharedProject(ctx context.Context, _ *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	return ctx, &contracts.DezonShare{Projects: "all"}, jsval.S(maDA) == "DZ1", nil
}

func TestSharedProjectPurchaseForbidden(t *testing.T) {
	s := New(Deps{Shared: zzOpener{}})
	a := &actor.Actor{UID: "u", U: "b", R: "admin", CT: "B"}
	if _, err := s.SendPurchaseRequestGated(context.Background(), a, omap.Of("maDA", "DZ1", "orders", []any{})); err == nil ||
		err.Error() != contracts.MsgDezonShareRO {
		t.Fatalf("đơn mua hàng: %v", err)
	}
	if _, err := s.SendDeXuatGated(context.Background(), a, omap.Of("maDA", "DZ1", "items", []any{})); err == nil ||
		err.Error() != contracts.MsgDezonShareRO {
		t.Fatalf("phiếu đề xuất: %v", err)
	}
	if err := s.shareRO(context.Background(), a, "BB1"); err != nil {
		t.Fatalf("dự án của mình bị chặn: %v", err)
	}
}
