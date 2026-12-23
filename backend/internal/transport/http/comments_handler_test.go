package http_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type stubCommentService struct {
	comment domaincollab.FileComment
	list    []domaincollab.FileComment
	deleted int64
	err     error
}

func (s *stubCommentService) CreateComment(_ context.Context, _ shared.Actor, snapshotID int64, content string) (domaincollab.FileComment, error) {
	if s.err != nil {
		return domaincollab.FileComment{}, s.err
	}
	res := s.comment
	res.SnapshotID = snapshotID
	res.Content = content
	return res, nil
}

func (s *stubCommentService) UpdateComment(_ context.Context, _ shared.Actor, commentID int64, content string) (domaincollab.FileComment, error) {
	if s.err != nil {
		return domaincollab.FileComment{}, s.err
	}
	res := s.comment
	res.ID = commentID
	res.Content = content
	return res, nil
}

func (s *stubCommentService) DeleteComment(_ context.Context, _ shared.Actor, commentID int64) error {
	s.deleted = commentID
	return s.err
}

func (s *stubCommentService) ListFileComments(_ context.Context, _ shared.Actor, _ int64, _ shared.Page) ([]domaincollab.FileComment, error) {
	return s.list, s.err
}

func (s *stubCommentService) ListSnapshotComments(_ context.Context, _ shared.Actor, _ int64) ([]domaincollab.FileComment, error) {
	return s.list, s.err
}

func TestCommentsHandlerEndpoints(t *testing.T) {
	authorID := int64(5)
	svc := &stubCommentService{
		comment: domaincollab.FileComment{
			ID:         4,
			SnapshotID: 20,
			FileID:     10,
			AuthorID:   &authorID,
			Content:    "hello",
			CreatedAt:  time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC),
		},
		list: []domaincollab.FileComment{
			{ID: 4, SnapshotID: 20, SnapshotVersion: 2, FileID: 10, AuthorID: &authorID, Content: "hello"},
		},
	}

	h := httptransport.NewCommentsHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/files/{fileId}/comments", h.ListFileComments)
	r.Get("/api/snapshots/{snapshotId}/comments", h.ListSnapshotComments)
	r.Post("/api/snapshots/{snapshotId}/comments", h.CreateFileComment)
	r.Patch("/api/comments/{commentId}", h.UpdateFileComment)
	r.Delete("/api/comments/{commentId}", h.DeleteFileComment)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/snapshots/20/comments", bytes.NewBufferString(`{"content":"Nice work"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/files/10/comments", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 listing file comments, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/snapshots/20/comments", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 listing snapshot comments, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/comments/4", bytes.NewBufferString(`{"content":"Edited"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating comment, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/comments/4", nil))
	if rec.Code != http.StatusNoContent || svc.deleted != 4 {
		t.Fatalf("expected 204 deleting comment 4, got code=%d deleted=%d", rec.Code, svc.deleted)
	}
}
