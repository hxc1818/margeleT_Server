package blob

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// BlobStore abstracts binary object storage (compatible with local disk or S3/MinIO).
type BlobStore interface {
	Put(ctx context.Context, r io.Reader) (key string, size int64, err error)
	WritePart(ctx context.Context, authKeyID, fileID int64, part int32, data []byte) (partPath string, err error)
	AssembleParts(ctx context.Context, partPaths []string) (key string, size int64, err error)
	ReadRange(ctx context.Context, key string, offset, limit int64) ([]byte, error)
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// LocalStore stores upload parts and finalized content-addressed blobs on local disk.
type LocalStore struct {
	root string
}

// NewLocalStore initializes a local content-addressed blob directory.
func NewLocalStore(root string) (*LocalStore, error) {
	for _, sub := range []string{"blobs", "parts", "tmp"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			return nil, err
		}
	}
	return &LocalStore{root: root}, nil
}

func (s *LocalStore) blobPath(key string) (string, error) {
	if len(key) < 4 {
		return "", fmt.Errorf("blob: invalid key %q", key)
	}
	return filepath.Join(s.root, "blobs", key[:2], key[2:4], key), nil
}

func (s *LocalStore) Put(_ context.Context, r io.Reader) (string, int64, error) {
	tmpFile, err := os.CreateTemp(filepath.Join(s.root, "tmp"), "put-*")
	if err != nil {
		return "", 0, err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		_ = tmpFile.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmpFile, h), r)
	if err != nil {
		return "", 0, err
	}
	if err := tmpFile.Close(); err != nil {
		return "", 0, err
	}
	key := hex.EncodeToString(h.Sum(nil))
	dst, err := s.blobPath(key)
	if err != nil {
		return "", 0, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", 0, err
	}
	if _, err := os.Stat(dst); err == nil {
		_ = os.Remove(tmpPath)
		cleanup = false
		return key, n, nil
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return "", 0, err
	}
	cleanup = false
	return key, n, nil
}

func (s *LocalStore) WritePart(_ context.Context, authKeyID, fileID int64, part int32, data []byte) (string, error) {
	dir := filepath.Join(s.root, "parts", fmt.Sprintf("%d_%d", authKeyID, fileID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, fmt.Sprintf("%08d.part", part))
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return "", err
	}
	return p, nil
}

func (s *LocalStore) AssembleParts(ctx context.Context, partPaths []string) (string, int64, error) {
	tmpFile, err := os.CreateTemp(filepath.Join(s.root, "tmp"), "asm-*")
	if err != nil {
		return "", 0, err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		_ = tmpFile.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	h := sha256.New()
	var total int64
	mw := io.MultiWriter(tmpFile, h)
	for _, pp := range partPaths {
		if ctx.Err() != nil {
			return "", 0, ctx.Err()
		}
		f, err := os.Open(pp)
		if err != nil {
			return "", 0, fmt.Errorf("blob: open part %s: %w", pp, err)
		}
		n, copyErr := io.Copy(mw, f)
		_ = f.Close()
		if copyErr != nil {
			return "", 0, copyErr
		}
		total += n
	}
	if err := tmpFile.Close(); err != nil {
		return "", 0, err
	}
	key := hex.EncodeToString(h.Sum(nil))
	dst, err := s.blobPath(key)
	if err != nil {
		return "", 0, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", 0, err
	}
	if _, err := os.Stat(dst); err == nil {
		_ = os.Remove(tmpPath)
	} else if err := os.Rename(tmpPath, dst); err != nil {
		return "", 0, err
	}
	cleanup = false

	// Clean up staged part files best-effort.
	for _, pp := range partPaths {
		_ = os.Remove(pp)
	}
	if len(partPaths) > 0 {
		_ = os.Remove(filepath.Dir(partPaths[0]))
	}
	return key, total, nil
}

func (s *LocalStore) ReadRange(_ context.Context, key string, offset, limit int64) ([]byte, error) {
	p, err := s.blobPath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return nil, err
		}
	}
	if limit <= 0 {
		return io.ReadAll(f)
	}
	buf := make([]byte, limit)
	n, err := io.ReadFull(f, buf)
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		return buf[:n], nil
	}
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

func (s *LocalStore) Open(_ context.Context, key string) (io.ReadCloser, error) {
	p, err := s.blobPath(key)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

func (s *LocalStore) Delete(_ context.Context, key string) error {
	p, err := s.blobPath(key)
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
