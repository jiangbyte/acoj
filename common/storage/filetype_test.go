package storage

import "testing"

func TestValidateUploadFileType(t *testing.T) {
	cfg := "jpg,png,pdf"
	if err := ValidateUploadFileType("a.jpg", "image/jpeg", cfg); err != nil {
		t.Fatalf("jpg: %v", err)
	}
	if err := ValidateUploadFileType("a.exe", "application/octet-stream", cfg); err == nil {
		t.Fatal("exe should reject")
	}
	if err := ValidateUploadFileType("a.html", "text/html", "*"); err == nil {
		t.Fatal("html should reject even with *")
	}
	if err := ValidateUploadFileType("a.svg", "image/svg+xml", "svg"); err == nil {
		t.Fatal("svg mime should reject")
	}
	if err := ValidateUploadFileType("a.jpg", "", cfg); err == nil {
		t.Fatal("empty content-type should reject")
	}
	if err := ValidateUploadFileType("a.html", "application/octet-stream", "*"); err == nil {
		t.Fatal("html ext should reject even with *")
	}
	if err := ValidateUploadFileType("noext", "application/octet-stream", cfg); err == nil {
		t.Fatal("missing ext should reject")
	}
	if err := ValidateAllowedExtensionsConfig("*"); err == nil {
		t.Fatal("* config should reject")
	}
}

func TestValidateAvatarUpload(t *testing.T) {
	if err := ValidateAvatarUpload("a.png", "image/png"); err != nil {
		t.Fatalf("png: %v", err)
	}
	if err := ValidateAvatarUpload("a.pdf", "application/pdf"); err == nil {
		t.Fatal("pdf avatar should reject")
	}
	if err := ValidateAvatarUpload("a.svg", "image/svg+xml"); err == nil {
		t.Fatal("svg avatar should reject")
	}
}

func TestResolveAvatarContentType(t *testing.T) {
	ct, err := ResolveAvatarContentType("image/png", "x.png")
	if err != nil || ct != "image/png" {
		t.Fatalf("got %q %v", ct, err)
	}
	if _, err := ResolveAvatarContentType("text/html", "x.png"); err == nil {
		t.Fatal("html ct should reject")
	}
}
