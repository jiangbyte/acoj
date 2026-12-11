package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testLocalCfg(t *testing.T, access string) Config {
	t.Helper()
	root := t.TempDir()
	cfg := Config{
		Provider:            ProviderLocal,
		AccessMode:          access,
		ChunkSizeBytes:      64,
		MaxObjectBytes:      1024,
		UploadExpireSeconds: 3600,
		Local: LocalConfig{
			Root:       root,
			SignSecret: "test-sign-secret",
			APIPrefix:  "/api/v1",
		},
	}
	if access == AccessPublic {
		cfg.PublicBaseURL = "https://api.example.com"
	}
	return cfg
}

func shaHex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestLocalUploadHappyPathAndPublicURL(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPublic))
	if err != nil {
		t.Fatal(err)
	}
	key := "demo/hello.txt"
	p1 := bytes.Repeat([]byte("a"), 64)
	p2 := []byte("tail")
	id, err := store.Initiate(ctx, key, InitiateOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(p1), int64(len(p1)), shaHex(p1)); err != nil {
		t.Fatal(err)
	}
	// 幂等重传
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(p1), int64(len(p1)), shaHex(p1)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.PutPart(ctx, key, id, 2, bytes.NewReader(p2), int64(len(p2)), shaHex(p2)); err != nil {
		t.Fatal(err)
	}
	integ, err := BuildIntegrity(64, []string{shaHex(p1), shaHex(p2)}, "")
	if err != nil {
		t.Fatal(err)
	}
	info, err := store.Complete(ctx, key, id, nil, integ.MerkleSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size != int64(len(p1)+len(p2)) {
		t.Fatalf("size=%d", info.Size)
	}
	rc, _, err := store.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	all, _ := io.ReadAll(rc)
	if !bytes.Equal(all, append(p1, p2...)) {
		t.Fatal("content mismatch")
	}
	u, err := store.PublicURL(key)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u, "https://api.example.com/api/v1/file/public?key=") {
		t.Fatalf("url=%s", u)
	}
	if strings.Contains(u, "X-Amz-") || strings.Contains(strings.ToLower(u), "expires=") {
		t.Fatalf("public url must not carry ttl/signature: %s", u)
	}
	// 物理路径应是哈希布局，而非原始 key
	ls := store.(*localStore)
	_, dataPath, _ := ls.objectPaths(key)
	if strings.Contains(dataPath, "demo") {
		t.Fatalf("path leaked key: %s", dataPath)
	}
	if filepath.Base(dataPath) != ObjectHash(key)+".bin" {
		t.Fatalf("unexpected object path %s", dataPath)
	}
	version, err := ls.readCurrentVersion(key)
	if err != nil || len(version) != 32 {
		t.Fatalf("current version=%q err=%v", version, err)
	}
	versionData, versionSide := ls.versionPaths(key, version)
	for _, p := range []string{versionData, versionSide, ls.currentPath(key)} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLocalLegacyLayoutReadCompatibility(t *testing.T) {
	ctx := context.Background()
	cfg := testLocalCfg(t, AccessPrivate)
	store, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ls := store.(*localStore)
	key := "legacy/file.txt"
	dir, dataPath, sidePath := ls.objectPaths(key)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dataPath, []byte("legacy"), 0o600); err != nil {
		t.Fatal(err)
	}
	side := objectSidecar{Key: key, Size: 6, Integrity: Integrity{ChunkCount: 1}}
	raw, _ := json.Marshal(side)
	if err := os.WriteFile(sidePath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := store.Head(ctx, key)
	if err != nil || info.Size != 6 {
		t.Fatalf("legacy Head info=%+v err=%v", info, err)
	}
}

func TestLocalChecksumAndConflict(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	key := "k1"
	id, err := store.Initiate(ctx, key, InitiateOpts{})
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("abcdefgh")
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(body), int64(len(body)), shaHex([]byte("wrong!!!"))); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("want checksum mismatch, got %v", err)
	}
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(body), int64(len(body)), shaHex(body)); err != nil {
		t.Fatal(err)
	}
	other := []byte("ABCDEFGH")
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(other), int64(len(other)), shaHex(other)); !errors.Is(err, ErrPartExistsConflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	caps := store.Capabilities()
	if !caps.DirectUpload || !caps.ServerPutPart || !caps.PresignGet || caps.PublicURL {
		t.Fatalf("private caps=%+v", caps)
	}
	u, err := store.PresignGet(ctx, key, time.Minute)
	if err != nil || !strings.Contains(u, "sig=") || !strings.Contains(u, "/file/download") {
		t.Fatalf("local private PresignGet: u=%q err=%v", u, err)
	}
	prep, err := store.PreparePart(ctx, key, id, 1, PartOpts{Size: int64(len(body)), ChunkSHA256: shaHex(body)})
	if err != nil || !strings.Contains(prep.UploadURL, "sig=") || !strings.Contains(prep.UploadURL, "/file/upload/part") {
		t.Fatalf("PreparePart: %+v err=%v", prep, err)
	}
	if _, err := store.PublicURL(key); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("local private PublicURL: %v", err)
	}
}

func TestLocalPublicPresignGetNotSupported(t *testing.T) {
	store, err := New(testLocalCfg(t, AccessPublic))
	if err != nil {
		t.Fatal(err)
	}
	caps := store.Capabilities()
	if !caps.DirectUpload || !caps.ServerPutPart || caps.PresignGet || !caps.PublicURL {
		t.Fatalf("public caps=%+v", caps)
	}
	if _, err := store.PresignGet(context.Background(), "k", time.Minute); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("public PresignGet: %v", err)
	}
}

func TestLocalRejectsPathTraversalKey(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Initiate(ctx, "../etc/passwd", InitiateOpts{}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("got %v", err)
	}
}

func TestLocalPartNumberAndSizeLimits(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	key := "lim"
	id, _ := store.Initiate(ctx, key, InitiateOpts{})
	body := bytes.Repeat([]byte("x"), 65)
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(body), 65, shaHex(body)); !errors.Is(err, ErrInvalidPart) {
		t.Fatalf("oversize part: %v", err)
	}
	if _, err := store.PutPart(ctx, key, id, 0, bytes.NewReader([]byte("a")), 1, shaHex([]byte("a"))); !errors.Is(err, ErrInvalidPart) {
		t.Fatalf("part 0: %v", err)
	}
}

func TestLocalStoresCoordinateUploadLockAcrossInstances(t *testing.T) {
	ctx := context.Background()
	cfg := testLocalCfg(t, AccessPrivate)
	first, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	key := "cross-process"
	uploadID, err := first.Initiate(ctx, key, InitiateOpts{})
	if err != nil {
		t.Fatal(err)
	}
	a := []byte("aaaa")
	b := []byte("bbbb")
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, tc := range []struct {
		store Store
		body  []byte
	}{{first, a}, {second, b}} {
		wg.Add(1)
		go func(store Store, body []byte) {
			defer wg.Done()
			<-start
			_, err := store.PutPart(ctx, key, uploadID, 1, bytes.NewReader(body), int64(len(body)), shaHex(body))
			results <- err
		}(tc.store, tc.body)
	}
	close(start)
	wg.Wait()
	close(results)
	success, conflict := 0, 0
	for err := range results {
		switch {
		case err == nil:
			success++
		case errors.Is(err, ErrPartExistsConflict):
			conflict++
		default:
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestConfigRejectsLocalPublicWithoutBase(t *testing.T) {
	cfg := Config{
		Provider:   ProviderLocal,
		AccessMode: AccessPublic,
		Local:      LocalConfig{Root: t.TempDir()},
	}
	if _, err := New(cfg); err == nil {
		t.Fatal("want public base url error")
	}
}

func TestS3PublicURLShape(t *testing.T) {
	u, err := BuildS3PublicURL("https://cdn.example.com/bucket", "a/b")
	if err != nil {
		t.Fatal(err)
	}
	if u != "https://cdn.example.com/bucket/a/b" {
		t.Fatalf("got %s", u)
	}
}

func TestLocalZeroByteUpload(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	key := "demo/empty.bin"
	id, err := store.Initiate(ctx, key, InitiateOpts{})
	if err != nil {
		t.Fatal(err)
	}
	empty := []byte{}
	if _, err := store.PutPart(ctx, key, id, 1, bytes.NewReader(empty), 0, shaHex(empty)); err != nil {
		t.Fatalf("put empty part: %v", err)
	}
	integ, err := BuildIntegrity(64, []string{shaHex(empty)}, "")
	if err != nil {
		t.Fatal(err)
	}
	info, err := store.Complete(ctx, key, id, nil, integ.MerkleSHA256)
	if err != nil {
		t.Fatalf("complete empty: %v", err)
	}
	if info.Size != 0 {
		t.Fatalf("size=%d, want 0", info.Size)
	}
	rc, _, err := store.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	all, _ := io.ReadAll(rc)
	if len(all) != 0 {
		t.Fatalf("content len=%d, want 0", len(all))
	}
}

func TestAbortRemovesReservation(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	ls := store.(*localStore)
	key := "demo/abort.bin"
	id, err := store.Initiate(ctx, key, InitiateOpts{})
	if err != nil {
		t.Fatal(err)
	}
	resPath := filepath.Join(ls.root, ".reservations", ObjectHash(id))
	if err := os.MkdirAll(filepath.Dir(resPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resPath, []byte("8"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.Abort(ctx, key, id); err != nil {
		t.Fatalf("abort: %v", err)
	}
	if _, err := os.Stat(resPath); !os.IsNotExist(err) {
		t.Fatalf("reservation should be removed after abort, err=%v", err)
	}
}

func TestGCExpiredRemovesOrphanReservation(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	ls := store.(*localStore)
	resDir := filepath.Join(ls.root, ".reservations")
	if err := os.MkdirAll(resDir, 0o700); err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(resDir, ObjectHash("deadbeef"))
	if err := os.WriteFile(orphan, []byte("16"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GCExpired(ctx, time.Now()); err != nil {
		t.Fatalf("gc: %v", err)
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Fatalf("orphan reservation should be removed, err=%v", err)
	}
}
