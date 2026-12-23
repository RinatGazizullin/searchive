package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type stubSearchService struct {
	lastInput      appindexing.SearchInput
	lastDeleteFile int64
	lastDeleteTag  string
	results        []domainindexing.SearchResult
	searchErr      error
	deleteErr      error
}

func (s *stubSearchService) SearchFiles(_ context.Context, _ shared.Actor, input appindexing.SearchInput) ([]domainindexing.SearchResult, error) {
	s.lastInput = input
	if s.searchErr != nil {
		return nil, s.searchErr
	}
	return s.results, nil
}

func (s *stubSearchService) DeleteAutoTag(_ context.Context, _ shared.Actor, fileID int64, tag string) error {
	s.lastDeleteFile = fileID
	s.lastDeleteTag = tag
	return s.deleteErr
}

func TestSearchHandlerSearchFilesAndDeleteAutoTag(t *testing.T) {
	kind := domainindexing.FileKindImage
	snippet := "lecture notes"
	preview := "https://minio.local/previews/10.jpg"
	taken := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)

	svc := &stubSearchService{
		results: []domainindexing.SearchResult{
			{
				ProjectID:   1,
				FileID:      10,
				FileName:    "slide.jpg",
				FileKind:    &kind,
				SnapshotID:  100,
				Version:     2,
				SnippetText: &snippet,
				PreviewURL:  &preview,
				Rank:        0.95,
				AutoTags:    []string{"whiteboard"},
				UserTags:    []string{"itmo"},
				TakenAt:     &taken,
			},
		},
	}

	router := chi.NewRouter()
	httptransport.NewSearchHandler(svc).RegisterRoutes(router)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/search?q=lecture&file_kind=image&taken_from=2026-01-01T00:00:00Z&taken_to=2026-12-31T00:00:00Z&tags=itmo,exam&tags=2026&limit=25",
		nil,
	)
	req = req.WithContext(shared.WithActor(req.Context(), shared.Actor{UserID: 5, Authenticated: true}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.lastInput.Query != "lecture" || svc.lastInput.Limit != 25 || len(svc.lastInput.Tags) != 3 {
		t.Fatalf("unexpected parsed search input: %+v", svc.lastInput)
	}

	var items []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(items) != 1 || items[0]["file_name"] != "slide.jpg" || items[0]["preview_url"] != preview {
		t.Fatalf("unexpected search response payload: %+v", items)
	}

	badReq := httptest.NewRequest(http.MethodGet, "/api/search?taken_from=not-a-date", nil)
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid taken_from, got %d", badRec.Code)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/files/10/auto-tags/whiteboard", nil)
	delReq = delReq.WithContext(shared.WithActor(delReq.Context(), shared.Actor{UserID: 5, Authenticated: true}))
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)

	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", delRec.Code, delRec.Body.String())
	}
	if svc.lastDeleteFile != 10 || svc.lastDeleteTag != "whiteboard" {
		t.Fatalf("unexpected delete args: file=%d tag=%q", svc.lastDeleteFile, svc.lastDeleteTag)
	}

	cyrReq := httptest.NewRequest(http.MethodDelete, "/api/files/10/auto-tags/%D0%BA%D0%BE%D1%88%D0%BA%D0%B0", nil)
	cyrReq = cyrReq.WithContext(shared.WithActor(cyrReq.Context(), shared.Actor{UserID: 5, Authenticated: true}))
	cyrRec := httptest.NewRecorder()
	router.ServeHTTP(cyrRec, cyrReq)
	if cyrRec.Code != http.StatusNoContent || svc.lastDeleteTag != "кошка" {
		t.Fatalf("expected 204 and decoded cyrillic tag, got code=%d tag=%q", cyrRec.Code, svc.lastDeleteTag)
	}

	svc.deleteErr = shared.ErrForbidden
	forbReq := httptest.NewRequest(http.MethodDelete, "/api/files/10/auto-tags/whiteboard", nil)
	forbRec := httptest.NewRecorder()
	router.ServeHTTP(forbRec, forbReq)
	if forbRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", forbRec.Code)
	}
}
