package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func TestCountByTenantFailClosedAndTxVisibility(t *testing.T) {
	d := testDB(t)
	bg := context.Background()
	mark := "ZZ_CB_" + time.Now().Format("20060102150405.000000")
	cleanup := func() {
		_, _ = d.Remove(bg, "audit_log", "action=like."+mark+"*", Opt{NoScope: true})
	}
	cleanup()
	t.Cleanup(cleanup)
	coA := "00000000-0000-4000-8000-0000000000a1"
	coB := "00000000-0000-4000-8000-0000000000b1"
	ctxA := tenant.With(bg, tenant.Ctx{Role: "staff", CongTyID: coA})
	ctxB := tenant.With(bg, tenant.Ctx{Role: "staff", CongTyID: coB})
	// Thiếu ngữ cảnh công ty trên bảng TenantTables: fail closed, không trả tổng toàn hệ thống.
	if _, err := d.CountBy(bg, "audit_log", "action", "action=like."+mark+"*"); err == nil {
		t.Fatal("CountBy thiếu tenant phải lỗi fail closed")
	}
	if _, err := d.InsertOne(ctxA, "audit_log", omap.Of("action", mark+"_a", "detail", "count")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.InsertOne(ctxB, "audit_log", omap.Of("action", mark+"_b", "detail", "count")); err != nil {
		t.Fatal(err)
	}
	countsA, err := d.CountBy(ctxA, "audit_log", "action", "action=like."+mark+"*")
	if err != nil || countsA[mark+"_a"] != 1 || countsA[mark+"_b"] != 0 {
		t.Fatalf("CountBy công ty A sai: %v %v", countsA, err)
	}
	countsB, err := d.CountBy(ctxB, "audit_log", "action", "action=like."+mark+"*")
	if err != nil || countsB[mark+"_b"] != 1 || countsB[mark+"_a"] != 0 {
		t.Fatalf("CountBy công ty B sai: %v %v", countsB, err)
	}
	// Transaction visibility: dữ liệu chưa commit trong cùng DB.Tx phải được CountBy nhìn thấy; rollback thì biến mất.
	rollback := errors.New("rollback count test")
	err = d.Tx(ctxA, func(txctx context.Context) error {
		if _, err := d.InsertOne(txctx, "audit_log", omap.Of("action", mark+"_tx", "detail", "count")); err != nil {
			return err
		}
		inTx, err := d.CountBy(txctx, "audit_log", "action", "action=like."+mark+"*")
		if err != nil {
			return err
		}
		if inTx[mark+"_a"] != 1 || inTx[mark+"_tx"] != 1 {
			t.Errorf("CountBy trong tx phải thấy row chưa commit: %v", inTx)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("tx phải rollback đúng lỗi: %v", err)
	}
	after, err := d.CountBy(ctxA, "audit_log", "action", "action=like."+mark+"*")
	if err != nil || after[mark+"_a"] != 1 || after[mark+"_tx"] != 0 {
		t.Fatalf("sau rollback CountBy không được thấy row tx: %v %v", after, err)
	}
	// NoScope phải được chỉ định tường minh mới đếm xuyên công ty.
	all, err := d.CountBy(bg, "audit_log", "action", "action=like."+mark+"*", Opt{NoScope: true})
	if err != nil || all[mark+"_a"] != 1 || all[mark+"_b"] != 1 {
		t.Fatalf("CountBy NoScope sai: %v %v", all, err)
	}
}
