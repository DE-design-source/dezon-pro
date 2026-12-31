package newsfeed

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MediaStore: kho tệp riêng của Newsfeed. Không phục vụ qua /files/; mọi lần đọc đi qua gateway có kiểm ACL.
type MediaStore interface {
	Put(ctx context.Context, key string, r io.Reader, size int64) error
	Open(ctx context.Context, key string) (ReadSeekCloser, time.Time, error)
	Remove(ctx context.Context, key string) error
}

// ReadSeekCloser: tệp đọc được theo Range (http.ServeContent cần io.ReadSeeker).
type ReadSeekCloser interface {
	io.Reader
	io.Seeker
	io.Closer
}

// LocalMediaStore: kho trên đĩa dưới <UPLOAD_DIR>/.newsfeed-private. Thư mục bắt đầu bằng dấu chấm nên
// storage.ValidPath (và /files/) từ chối, không lộ file qua đường công khai.
type LocalMediaStore struct{ dir string }

// NewLocalMediaStore: uploadDir rỗng -> "uploads" (cùng mặc định UPLOAD_DIR).
func NewLocalMediaStore(uploadDir string) *LocalMediaStore {
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	return &LocalMediaStore{dir: filepath.Join(uploadDir, ".newsfeed-private")}
}

func validMediaKey(key string) bool {
	if key == "" || len(key) > 300 || strings.ContainsAny(key, "\\:\x00") || strings.HasPrefix(key, "/") {
		return false
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return false
		}
	}
	return true
}

func (s *LocalMediaStore) Put(_ context.Context, key string, r io.Reader, _ int64) error {
	if !validMediaKey(key) {
		return errors.New("khoá tệp không hợp lệ")
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	dir := filepath.FromSlash(key[:strings.LastIndexByte(key, '/')])
	if err := root.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".tmp-"+randomHex(8))
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = root.Rename(tmp, filepath.FromSlash(key))
	}
	if err != nil {
		_ = root.Remove(tmp)
	}
	return err
}

func (s *LocalMediaStore) Open(_ context.Context, key string) (ReadSeekCloser, time.Time, error) {
	if !validMediaKey(key) {
		return nil, time.Time{}, os.ErrNotExist
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return nil, time.Time{}, os.ErrNotExist
	}
	defer root.Close()
	f, err := root.Open(filepath.FromSlash(key))
	if err != nil {
		return nil, time.Time{}, os.ErrNotExist
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		f.Close()
		return nil, time.Time{}, os.ErrNotExist
	}
	return f, st.ModTime(), nil
}

func (s *LocalMediaStore) Remove(_ context.Context, key string) error {
	if !validMediaKey(key) {
		return nil
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return nil
	}
	defer root.Close()
	if err := root.Remove(filepath.FromSlash(key)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "fallback"
	}
	return hex.EncodeToString(b)
}
