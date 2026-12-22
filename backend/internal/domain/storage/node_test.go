package storage

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestValidateNodeName(t *testing.T) {
	valid := []string{"report.pdf", "folder 1", "отчёт_2026.docx", ".hidden"}
	for _, name := range valid {
		if err := ValidateNodeName(name); err != nil {
			t.Fatalf("expected %q to be valid, got %v", name, err)
		}
	}

	invalid := []string{"", "   ", ".", "..", "a/b", `a\b`, strings.Repeat("x", 256)}
	for _, name := range invalid {
		err := ValidateNodeName(name)
		if !errors.Is(err, shared.ErrValidation) {
			t.Fatalf("expected validation error for %q, got %v", name, err)
		}
	}
}

func TestValidateTag(t *testing.T) {
	got, err := ValidateTag("  finance  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "finance" {
		t.Fatalf("expected trimmed tag 'finance', got %q", got)
	}

	for _, bad := range []string{"", "   ", strings.Repeat("a", 101)} {
		if _, err := ValidateTag(bad); !errors.Is(err, shared.ErrValidation) {
			t.Fatalf("expected validation error for %q, got %v", bad, err)
		}
	}
}

func TestDetectFileKind(t *testing.T) {
	cases := []struct {
		name     string
		mime     string
		expected FileKind
	}{
		{"photo.bin", "image/jpeg", FileKindImage},
		{"scan.pdf", "application/pdf; charset=binary", FileKindDocument},
		{"notes.txt", "text/plain; charset=utf-8", FileKindDocument},
		{"doc.docx", "", FileKindDocument},
		{"pic.WEBP", "", FileKindImage},
		{"archive.tar.gz", "application/gzip", FileKindOther},
	}

	for _, tc := range cases {
		if got := DetectFileKind(tc.name, tc.mime); got != tc.expected {
			t.Fatalf("DetectFileKind(%q, %q) = %q, want %q", tc.name, tc.mime, got, tc.expected)
		}
	}
}

func TestFileLockHelpers(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	lock := FileLock{
		ID:               10,
		FileID:           55,
		LockedBy:         7,
		LockedByUsername: "alice",
		Status:           LockStatusActive,
		CreatedAt:        now.Add(-10 * time.Minute),
		ExpiresAt:        now.Add(1 * time.Hour),
	}

	if !lock.IsActiveAt(now) {
		t.Fatal("expected lock to be active")
	}
	if lock.IsHeldByOther(7, now) {
		t.Fatal("lock holder should not be considered other")
	}
	if !lock.IsHeldByOther(8, now) {
		t.Fatal("different user should see lock as held by other")
	}
	if lock.IsHeldByOther(8, now.Add(2*time.Hour)) {
		t.Fatal("expired lock should not be held by other")
	}

	lockErr := lock.ToError()
	if !errors.Is(lockErr, shared.ErrFileLocked) {
		t.Fatalf("expected ErrFileLocked unwrap, got %v", lockErr)
	}
	if lockErr.LockedByUsername != "alice" || lockErr.FileID != 55 {
		t.Fatalf("unexpected lock error details: %+v", lockErr)
	}
}

func TestUploadTicketCanCompleteAt(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	base := UploadTicket{
		Status:    UploadStatusPending,
		ExpiresAt: now.Add(10 * time.Minute),
	}

	if !base.CanCompleteAt(now) {
		t.Fatal("pending non-expired ticket should be completable")
	}

	uploaded := base
	uploaded.Status = UploadStatusUploaded
	if !uploaded.CanCompleteAt(now) {
		t.Fatal("uploaded non-expired ticket should be completable")
	}

	expired := base
	expired.ExpiresAt = now.Add(-time.Second)
	if expired.CanCompleteAt(now) {
		t.Fatal("expired ticket should not be completable")
	}

	completed := base
	completed.Status = UploadStatusCompleted
	if completed.CanCompleteAt(now) {
		t.Fatal("completed ticket should not be completable")
	}
}

func TestSnapshotHasPreview(t *testing.T) {
	var s Snapshot
	if s.HasPreview() {
		t.Fatal("nil preview key should not report preview")
	}
	empty := ""
	s.PreviewObjectKey = &empty
	if s.HasPreview() {
		t.Fatal("empty preview key should not report preview")
	}
	key := "previews/1/thumb.jpg"
	s.PreviewObjectKey = &key
	if !s.HasPreview() {
		t.Fatal("non-empty preview key should report preview")
	}
}
