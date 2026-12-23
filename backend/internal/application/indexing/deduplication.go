package indexing

import (
	"context"
	"errors"

	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type DeduplicationService struct {
	repo domainindexing.Repository
}

func NewDeduplicationService(repo domainindexing.Repository) *DeduplicationService {
	return &DeduplicationService{repo: repo}
}

func (s *DeduplicationService) DeduplicateSnapshot(
	ctx context.Context,
	snapshotID int64,
	currentBlobID int64,
	ownerID int64,
	hash string,
	size int64,
) (bool, error) {
	if hash == "" {
		return false, nil
	}

	existing, err := s.repo.FindDuplicateBlobByOwnerAndHash(ctx, ownerID, hash, size, currentBlobID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return false, nil
		}
		return false, err
	}

	if existing.ID == currentBlobID {
		return false, nil
	}

	if err := s.repo.SwitchSnapshotBlob(ctx, snapshotID, existing.ID); err != nil {
		return false, err
	}
	return true, nil
}
