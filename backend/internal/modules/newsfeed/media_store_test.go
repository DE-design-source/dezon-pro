package newsfeed

import (
	"bytes"
	"context"
	"io"
	"testing"

	"qspro-backend/internal/platform/storage"
)

func TestLocalMediaStorePrivateNotUnderFiles(t *testing.T) {
	dir := t.TempDir()
	store := NewLocalMediaStore(dir)
	ctx := context.Background()
	data := []byte("private-bytes")
	if err := store.Put(ctx, "co-a/abc", bytes.NewReader(data), int64(len(data))); err != nil {
		t.Fatal(err)
	}
	f, _, err := store.Open(ctx, "co-a/abc")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(f)
	f.Close()
	if !bytes.Equal(got, data) {
		t.Fatalf("đọc lại sai: %q", got)
	}
	if _, _, err := store.Open(ctx, "../co-a/abc"); err == nil {
		t.Error("key leo thư mục phải bị từ chối")
	}
	if _, _, err := store.Open(ctx, ".newsfeed-private/co-a/abc"); err == nil {
		t.Error("key thư mục ẩn phải bị từ chối")
	}
	// Kho công khai /files/ không mở được file private vì thư mục bắt đầu bằng dấu chấm.
	pub := storage.New(dir)
	if _, _, err := pub.Open(".newsfeed-private/co-a/abc"); err == nil {
		t.Error("storage công khai không được mở file private")
	}
	if err := store.Remove(ctx, "co-a/abc"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Open(ctx, "co-a/abc"); err == nil {
		t.Error("file đã xoá vẫn mở được")
	}
}
