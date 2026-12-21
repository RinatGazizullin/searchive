package postgres

import (
	"reflect"
	"testing"
)

func TestBuildExactMatchRegex(t *testing.T) {
	got := buildExactMatchRegex("был")
	if !got.Valid || got.String != `(^|[^[:alnum:]_])был([^[:alnum:]_]|$)` {
		t.Fatalf("unexpected regex for word: %+v", got)
	}

	phrase := buildExactMatchRegex("Тут   был")
	if !phrase.Valid || phrase.String != `(^|[^[:alnum:]_])Тут[[:space:]]+был([^[:alnum:]_]|$)` {
		t.Fatalf("unexpected regex for phrase: %+v", phrase)
	}

	punct := buildExactMatchRegex("c++")
	if !punct.Valid || punct.String != `(^|[^[:alnum:]_])c\+\+` {
		t.Fatalf("unexpected regex for punctuation ending: %+v", punct)
	}

	if empty := buildExactMatchRegex("   "); empty.Valid {
		t.Fatalf("expected invalid pgtype.Text for blank query, got %+v", empty)
	}
}

func TestBuildILikePatterns(t *testing.T) {
	got := buildILikePatterns("бы 100%_test\\x")
	want := []string{"%бы%", `%100\%\_test\\x%`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
