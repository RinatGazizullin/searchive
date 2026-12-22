package indexing_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
)

func TestTruncateUTF8Bytes(t *testing.T) {
	if got := indexing.TruncateUTF8Bytes("hello", 10); got != "hello" {
		t.Fatalf("expected hello, got %q", got)
	}
	if got := indexing.TruncateUTF8Bytes("hello", 0); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}

	cyrillic := strings.Repeat("Я", 2050)
	got := indexing.TruncateUTF8Bytes(cyrillic, indexing.MaxSnippetBytes)
	if len(got) > indexing.MaxSnippetBytes {
		t.Fatalf("expected <= %d bytes, got %d", indexing.MaxSnippetBytes, len(got))
	}
	if !utf8.ValidString(got) {
		t.Fatal("truncated string is not valid UTF-8")
	}
	if len(got) != 4096 {
		t.Fatalf("expected 4096 bytes for 2-byte runes, got %d", len(got))
	}

	oddLimit := indexing.TruncateUTF8Bytes("Привет", 3)
	if oddLimit != "П" || !utf8.ValidString(oddLimit) {
		t.Fatalf("expected single rune П, got %q", oddLimit)
	}

	emoji := "ab😀cd"
	gotEmoji := indexing.TruncateUTF8Bytes(emoji, 4)
	if gotEmoji != "ab" || !utf8.ValidString(gotEmoji) {
		t.Fatalf("expected ab before split 4-byte emoji, got %q", gotEmoji)
	}
}

func TestNormalizeTags(t *testing.T) {
	got := indexing.NormalizeTags([]string{"  cat ", "", "dog", "cat", "   ", "bird"})
	if len(got) != 3 || got[0] != "cat" || got[1] != "dog" || got[2] != "bird" {
		t.Fatalf("unexpected tags: %v", got)
	}
	empty := indexing.NormalizeTags(nil)
	if empty == nil || len(empty) != 0 {
		t.Fatalf("expected non-nil empty slice, got %#v", empty)
	}
}

func TestIsValidSHA256(t *testing.T) {
	valid := strings.Repeat("a1", 32)
	if !indexing.IsValidSHA256(valid) {
		t.Fatal("expected valid sha256")
	}
	if indexing.IsValidSHA256("short") {
		t.Fatal("expected invalid short hash")
	}
	if indexing.IsValidSHA256(strings.Repeat("zz", 32)) {
		t.Fatal("expected invalid non-hex hash")
	}
}

func TestSnippetContainsQueryMatch(t *testing.T) {
	if !indexing.SnippetContainsQueryMatch("Квартальный отчёт по проекту", "отчёт") {
		t.Fatal("expected cyrillic match")
	}
	if !indexing.SnippetContainsQueryMatch("Distributed Storage Design", "storage") {
		t.Fatal("expected case-insensitive match")
	}
	if indexing.SnippetContainsQueryMatch("Hello world", "missing") {
		t.Fatal("expected no match")
	}
	if indexing.SnippetContainsQueryMatch("Hello world", "   ") {
		t.Fatal("expected no match for blank query")
	}
}

func TestValidatorsAndObjectKeys(t *testing.T) {
	if !indexing.JobTypeProcessSnapshot.Valid() || !indexing.JobTypeDeleteBlob.Valid() || indexing.JobType("bad").Valid() {
		t.Fatal("unexpected JobType validation")
	}
	if !indexing.JobStatusPending.Valid() || !indexing.JobStatusDone.Valid() || indexing.JobStatus("bad").Valid() {
		t.Fatal("unexpected JobStatus validation")
	}
	if !indexing.FileKindDocument.Valid() || !indexing.FileKindImage.Valid() || indexing.FileKind("bad").Valid() {
		t.Fatal("unexpected FileKind validation")
	}
	if indexing.PreviewObjectKey(42) != "previews/snapshot_42.jpg" {
		t.Fatalf("unexpected preview key: %s", indexing.PreviewObjectKey(42))
	}
	if indexing.FullTextObjectKey(42) != "fulltext/snapshot_42.txt" {
		t.Fatalf("unexpected fulltext key: %s", indexing.FullTextObjectKey(42))
	}
}
