package auth

import (
	"context"
	"testing"

	"qspro-backend/internal/config"
)

func TestSessionAliveChecker(t *testing.T) {
	now := 1790000000000.0
	repo := &fakeRepo{phien: map[string]string{sid1: "u1"}}
	s := New(Deps{Cfg: &config.Config{AuthSecret: testSecret}})
	s.repo = repo
	s.now = func() float64 { return now }
	ctx := context.Background()
	if ok, err := s.SessionAlive(ctx, "u1", sid1); err != nil || !ok {
		t.Fatalf("phiên hợp lệ phải alive: %v %v", ok, err)
	}
	if ok, err := s.SessionAlive(ctx, "u2", sid1); err != nil || ok {
		t.Fatalf("sai uid phải false: %v %v", ok, err)
	}
	before := repo.alive
	if ok, err := s.SessionAlive(ctx, "u1", "bad-sid"); err != nil || ok || repo.alive != before {
		t.Fatalf("sid sai dạng phải false, không đọc DB: %v %v alive=%d", ok, err, repo.alive)
	}
	// Phiên vừa bị thu hồi trong cache bị từ chối ngay cả khi dòng DB chưa kịp xoá.
	s.revokeCache(func(string, sessEntry) bool { return false }, sid1)
	if ok, err := s.SessionAlive(ctx, "u1", sid1); err != nil || ok {
		t.Fatalf("sid vừa thu hồi phải false: %v %v", ok, err)
	}
}
