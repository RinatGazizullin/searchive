package indexing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type stubAccessChecker struct {
	nodeErr   error
	systemErr error
}

func (a *stubAccessChecker) EffectiveProjectRole(_ context.Context, _ shared.Actor, _ int64) (shared.Role, error) {
	return shared.RoleAdmin, nil
}

func (a *stubAccessChecker) EffectiveNodeRole(_ context.Context, _ shared.Actor, _ int64) (shared.Role, error) {
	return shared.RoleRedactor, nil
}

func (a *stubAccessChecker) RequireProjectRole(_ context.Context, _ shared.Actor, _ int64, minRole shared.Role) (shared.Role, error) {
	return minRole, nil
}

func (a *stubAccessChecker) RequireNodeRole(_ context.Context, _ shared.Actor, _ int64, minRole shared.Role) (shared.Role, error) {
	if a.nodeErr != nil {
		return "", a.nodeErr
	}
	return minRole, nil
}

func (a *stubAccessChecker) RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error {
	if a.systemErr != nil {
		return a.systemErr
	}
	for _, r := range allowed {
		if actor.SystemRole == r {
			return nil
		}
	}
	return shared.ErrForbidden
}

func TestSearchFilesAndGracefulPreviewDegradation(t *testing.T) {
	repo := newFakeIndexingRepo()
	kind := domainindexing.FileKindImage
	repo.searchResults = []domainindexing.SearchResult{
		{
			ProjectID:        1,
			FileID:           10,
			FileName:         "board.jpg",
			FileKind:         &kind,
			SnapshotID:       100,
			Version:          1,
			SnippetText:      strPtr("Architecture diagram for Searchive"),
			PreviewObjectKey: strPtr("previews/snapshot_100.jpg"),
			Rank:             0.8,
			AutoTags:         []string{"whiteboard"},
			UserTags:         []string{"lecture"},
		},
	}

	signer := &stubObjectSigner{}
	svc := appindexing.NewSearchService(repo, stubTxManager{}, &stubAccessChecker{}, signer, nil, nil)
	actor := shared.Actor{UserID: 42, Authenticated: true, SystemRole: shared.SystemRoleUser}

	if _, err := svc.SearchFiles(context.Background(), shared.Actor{}, appindexing.SearchInput{}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest, got %v", err)
	}

	from := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	if _, err := svc.SearchFiles(context.Background(), actor, appindexing.SearchInput{TakenFrom: &from, TakenTo: &to}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for inverted date range, got %v", err)
	}

	results, err := svc.SearchFiles(context.Background(), actor, appindexing.SearchInput{
		Query:    "Searchive",
		FileKind: &kind,
		Tags:     []string{" lecture ", "lecture"},
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("SearchFiles: %v", err)
	}
	if len(results) != 1 || results[0].PreviewURL == nil || *results[0].PreviewURL != "https://minio.local/get/previews/snapshot_100.jpg" {
		t.Fatalf("expected presigned preview URL, got %+v", results)
	}
	if !results[0].SnippetHasMatch {
		t.Fatal("expected SnippetHasMatch to be true")
	}
	if len(repo.lastSearchQuery.Tags) != 1 || repo.lastSearchQuery.Tags[0] != "lecture" {
		t.Fatalf("expected normalized tags passed to repo, got %v", repo.lastSearchQuery.Tags)
	}

	signer.failDownload = true
	degraded, err := svc.SearchFiles(context.Background(), actor, appindexing.SearchInput{Query: "Searchive"})
	if err != nil {
		t.Fatalf("expected graceful degradation on signer failure (REL-3), got %v", err)
	}
	if len(degraded) != 1 || degraded[0].PreviewURL != nil {
		t.Fatalf("expected nil preview_url on signer outage, got %+v", degraded)
	}
}

func TestDeleteAutoTagPermissionsAndSearchVectorRebuild(t *testing.T) {
	repo := newFakeIndexingRepo()
	repo.fileNodes[10] = domainindexing.FileNodeInfo{
		ID:        10,
		ProjectID: 1,
		Name:      "cat.jpg",
		IsFile:    true,
	}
	repo.latestSnapshots[10] = domainindexing.SnapshotInfo{
		SnapshotID: 100,
		FileID:     10,
		ProjectID:  1,
		Version:    1,
	}
	repo.contents[100] = domainindexing.FileContent{
		ID:          1,
		SnapshotID:  100,
		SnippetText: strPtr("recognized text"),
		AutoTags:    []string{"cat", "dog", "sofa"},
		CameraModel: strPtr("Sony A7"),
	}

	activity := &stubActivityRecorder{}
	access := &stubAccessChecker{}
	svc := appindexing.NewSearchService(repo, stubTxManager{}, access, &stubObjectSigner{}, activity, nil)
	actor := shared.Actor{UserID: 7, Authenticated: true, SystemRole: shared.SystemRoleUser}

	access.nodeErr = shared.ErrForbidden
	if err := svc.DeleteAutoTag(context.Background(), actor, 10, "dog"); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for insufficient role, got %v", err)
	}

	access.nodeErr = nil
	if err := svc.DeleteAutoTag(context.Background(), actor, 10, "nonexistent"); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing tag, got %v", err)
	}

	if err := svc.DeleteAutoTag(context.Background(), actor, 10, "dog"); err != nil {
		t.Fatalf("DeleteAutoTag: %v", err)
	}
	if len(repo.lastUpsertContent.AutoTags) != 2 || repo.lastUpsertContent.AutoTags[0] != "cat" || repo.lastUpsertContent.AutoTags[1] != "sofa" {
		t.Fatalf("unexpected remaining auto_tags: %v", repo.lastUpsertContent.AutoTags)
	}
	if repo.lastUpsertContent.SnippetText == nil || *repo.lastUpsertContent.SnippetText != "recognized text" {
		t.Fatal("expected snippet_text to be preserved on search vector rebuild")
	}
	if len(activity.events) != 1 || activity.events[0].Action != "file.auto_tag_removed" {
		t.Fatalf("unexpected activity event: %+v", activity.events)
	}
}
