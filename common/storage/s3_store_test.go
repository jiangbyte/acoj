package storage

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestS3AccessModeAndDirectUpload(t *testing.T) {
	priv := Config{
		Provider:       ProviderS3,
		AccessMode:     AccessPrivate,
		ChunkSizeBytes: MinS3ChunkSizeBytes,
		MaxObjectBytes: 32 << 20,
		S3: S3Config{
			Bucket:    "light-gozero",
			AccessKey: "ak",
			SecretKey: "sk",
			Region:    "us-east-1",
		},
	}
	store, err := New(priv)
	if err != nil {
		t.Fatal(err)
	}
	if !store.Capabilities().DirectUpload || store.Capabilities().ServerPutPart {
		t.Fatalf("caps=%+v", store.Capabilities())
	}
	if _, err := store.PutPart(context.Background(), "a/b", "upload", 1, strings.NewReader("x"), 1, strings.Repeat("a", 64)); !errors.Is(err, ErrDirectUploadOnly) {
		t.Fatalf("PutPart: %v", err)
	}
	if _, err := store.PreparePart(context.Background(), "a/b", "upload", 1, PartOpts{}); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("PreparePart must require sha256: %v", err)
	}
	if _, err := store.PublicURL("a/b"); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("private PublicURL: %v", err)
	}

	pub := priv
	pub.AccessMode = AccessPublic
	pub.PublicBaseURL = "https://cdn.example.com/light"
	store2, err := New(pub)
	if err != nil {
		t.Fatal(err)
	}
	u, err := store2.PublicURL("a/b")
	if err != nil {
		t.Fatal(err)
	}
	if u != "https://cdn.example.com/light/a/b" {
		t.Fatalf("url=%s", u)
	}
	if _, err := store2.PresignGet(context.Background(), "a/b", 0); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("public PresignGet: %v", err)
	}
}

func TestS3CompleteUsesServerParts(t *testing.T) {
	payload := bytes.Repeat([]byte("x"), 1024)
	sum := shaHex(payload)
	raw, _ := DecodeSHA256Hex(sum)
	checkSum := base64.StdEncoding.EncodeToString(raw)
	var completeCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		switch r.Method {
		case http.MethodGet:
			_, _ = fmt.Fprintf(w, `<ListPartsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Bucket>bucket</Bucket><Key>a/b</Key><UploadId>upload</UploadId><PartNumberMarker>0</PartNumberMarker><MaxParts>1000</MaxParts><IsTruncated>false</IsTruncated><Part><PartNumber>1</PartNumber><ETag>"etag-1"</ETag><Size>%d</Size><ChecksumSHA256>%s</ChecksumSHA256></Part></ListPartsResult>`, len(payload), checkSum)
		case http.MethodPost:
			completeCalls++
			_, _ = w.Write([]byte(`<CompleteMultipartUploadResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Bucket>bucket</Bucket><Key>a/b</Key><ETag>"final"</ETag></CompleteMultipartUploadResult>`))
		default:
			http.Error(w, "unexpected", http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	store, err := newS3Store(Config{
		Provider:       ProviderS3,
		AccessMode:     AccessPrivate,
		ChunkSizeBytes: MinS3ChunkSizeBytes,
		MaxObjectBytes: 32 << 20,
		S3: S3Config{
			Endpoint: server.URL, Bucket: "bucket", AccessKey: "ak", SecretKey: "sk",
			Region: "us-east-1", ForcePathStyle: true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := store.Complete(context.Background(), "a/b", "upload", []PartResult{{
		PartNumber: 1, Size: int64(len(payload)), SHA256: sum, ETag: "etag-1",
	}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if info.Size != int64(len(payload)) || completeCalls != 1 {
		t.Fatalf("info=%+v completeCalls=%d", info, completeCalls)
	}
}

func TestS3CompleteRejectsClientDigestMismatch(t *testing.T) {
	sum := shaHex([]byte("server"))
	raw, _ := DecodeSHA256Hex(sum)
	checkSum := base64.StdEncoding.EncodeToString(raw)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = fmt.Fprintf(w, `<ListPartsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Bucket>bucket</Bucket><Key>a/b</Key><UploadId>upload</UploadId><PartNumberMarker>0</PartNumberMarker><MaxParts>1000</MaxParts><IsTruncated>false</IsTruncated><Part><PartNumber>1</PartNumber><ETag>"etag-1"</ETag><Size>6</Size><ChecksumSHA256>%s</ChecksumSHA256></Part></ListPartsResult>`, checkSum)
	}))
	defer server.Close()
	store, err := newS3Store(Config{
		Provider: ProviderS3, AccessMode: AccessPrivate, ChunkSizeBytes: MinS3ChunkSizeBytes,
		MaxObjectBytes: 32 << 20,
		S3:             S3Config{Endpoint: server.URL, Bucket: "bucket", AccessKey: "ak", SecretKey: "sk", Region: "us-east-1", ForcePathStyle: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Complete(context.Background(), "a/b", "upload", []PartResult{{
		PartNumber: 1, Size: 6, SHA256: shaHex([]byte("client")), ETag: "etag-1",
	}}, "")
	if !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("want checksum mismatch, got %v", err)
	}
}
