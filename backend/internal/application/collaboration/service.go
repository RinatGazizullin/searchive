package collaboration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultPageLimit int32 = 50
	maxPageLimit     int32 = 200
)

type SendInvitationInput struct {
	ProjectID int64
	NodeID    *int64
	InviteeID int64
	Role      shared.Role
}

type CreateAccessRequestInput struct {
	ProjectID int64
	NodeID    *int64
	Message   *string
}

type Service struct {
	repo     domaincollab.Repository
	tx       application.TxManager
	access   application.AccessChecker
	recorder application.ActivityRecorder
	now      func() time.Time
}

func NewService(
	repo domaincollab.Repository,
	tx application.TxManager,
	access application.AccessChecker,
	recorder application.ActivityRecorder,
) *Service {
	return &Service{
		repo:     repo,
		tx:       tx,
		access:   access,
		recorder: recorder,
		now:      time.Now,
	}
}

func (s *Service) WithClock(now func() time.Time) *Service {
	if now != nil {
		s.now = now
	}
	return s
}

func (s *Service) SendInvitation(ctx context.Context, actor shared.Actor, input SendInvitationInput) (domaincollab.Invitation, error) {
	if !actor.Authenticated {
		return domaincollab.Invitation{}, shared.ErrUnauthorized
	}
	if input.ProjectID <= 0 {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"}
	}
	if input.InviteeID <= 0 {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "invitee_id", Message: "must be a positive integer"}
	}
	if input.InviteeID == actor.UserID {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "invitee_id", Message: "cannot invite yourself"}
	}
	if input.NodeID != nil && *input.NodeID <= 0 {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "node_id", Message: "must be a positive integer"}
	}
	if err := domaincollab.ValidateRoleForTarget(input.Role, input.NodeID, "role"); err != nil {
		return domaincollab.Invitation{}, err
	}

	if _, err := s.access.RequireProjectRole(ctx, actor, input.ProjectID, shared.RoleAdmin); err != nil {
		return domaincollab.Invitation{}, err
	}

	project, err := s.repo.GetProjectInfo(ctx, input.ProjectID)
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	if project.OwnerID == input.InviteeID {
		return domaincollab.Invitation{}, fmt.Errorf("%w: user is already the project owner", shared.ErrConflict)
	}

	if input.NodeID != nil {
		node, err := s.repo.GetNodeInfo(ctx, *input.NodeID)
		if err != nil {
			return domaincollab.Invitation{}, err
		}
		if node.ProjectID != input.ProjectID {
			return domaincollab.Invitation{}, &shared.ValidationError{Field: "node_id", Message: "node does not belong to project"}
		}
	}

	exists, err := s.repo.UserExists(ctx, input.InviteeID)
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	if !exists {
		return domaincollab.Invitation{}, shared.ErrNotFound
	}

	var created domaincollab.Invitation
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		inv, err := s.repo.CreateInvitation(txCtx, domaincollab.CreateInvitationParams{
			ProjectID: input.ProjectID,
			NodeID:    input.NodeID,
			InviterID: actor.UserID,
			InviteeID: input.InviteeID,
			Role:      input.Role,
		})
		if err != nil {
			return err
		}
		created = inv
		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &input.ProjectID,
			FileID:        input.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{input.InviteeID},
			Action:        "invitation.created",
			Details: marshalDetails(map[string]any{
				"invitation_id": inv.ID,
				"invitee_id":    inv.InviteeID,
				"role":          inv.Role,
				"node_id":       inv.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	return created, nil
}

func (s *Service) AcceptInvitation(ctx context.Context, actor shared.Actor, invitationID int64) (domaincollab.Invitation, error) {
	if !actor.Authenticated {
		return domaincollab.Invitation{}, shared.ErrUnauthorized
	}
	if invitationID <= 0 {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "invitation_id", Message: "must be a positive integer"}
	}

	inv, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	if inv.InviteeID != actor.UserID {
		return domaincollab.Invitation{}, shared.ErrForbidden
	}
	if !inv.CanRespond(s.now()) {
		return domaincollab.Invitation{}, shared.ErrInvalidTransition
	}

	var updated domaincollab.Invitation
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.UpdateInvitationStatus(txCtx, invitationID, domaincollab.InvitationStatusAccepted)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		if res.NodeID == nil {
			if err := s.repo.UpsertProjectMember(txCtx, res.ProjectID, res.InviteeID, res.Role); err != nil {
				return err
			}
		} else {
			if err := s.repo.UpsertNodeRole(txCtx, *res.NodeID, res.InviteeID, res.Role); err != nil {
				return err
			}
		}
		updated = res

		var targets []int64
		if res.InviterID != nil {
			targets = []int64{*res.InviterID}
		}
		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &res.ProjectID,
			FileID:        res.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: targets,
			Action:        "invitation.accepted",
			Details: marshalDetails(map[string]any{
				"invitation_id": res.ID,
				"role":          res.Role,
				"node_id":       res.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	return updated, nil
}

func (s *Service) DeclineInvitation(ctx context.Context, actor shared.Actor, invitationID int64) (domaincollab.Invitation, error) {
	if !actor.Authenticated {
		return domaincollab.Invitation{}, shared.ErrUnauthorized
	}
	if invitationID <= 0 {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "invitation_id", Message: "must be a positive integer"}
	}

	inv, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	if inv.InviteeID != actor.UserID {
		return domaincollab.Invitation{}, shared.ErrForbidden
	}
	if !inv.CanRespond(s.now()) {
		return domaincollab.Invitation{}, shared.ErrInvalidTransition
	}

	var updated domaincollab.Invitation
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.UpdateInvitationStatus(txCtx, invitationID, domaincollab.InvitationStatusDeclined)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		updated = res

		var targets []int64
		if res.InviterID != nil {
			targets = []int64{*res.InviterID}
		}
		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &res.ProjectID,
			FileID:        res.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: targets,
			Action:        "invitation.declined",
			Details: marshalDetails(map[string]any{
				"invitation_id": res.ID,
				"node_id":       res.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	return updated, nil
}

func (s *Service) RevokeInvitation(ctx context.Context, actor shared.Actor, invitationID int64) (domaincollab.Invitation, error) {
	if !actor.Authenticated {
		return domaincollab.Invitation{}, shared.ErrUnauthorized
	}
	if invitationID <= 0 {
		return domaincollab.Invitation{}, &shared.ValidationError{Field: "invitation_id", Message: "must be a positive integer"}
	}

	inv, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return domaincollab.Invitation{}, err
	}

	isInviter := inv.InviterID != nil && *inv.InviterID == actor.UserID
	if !isInviter {
		if _, err := s.access.RequireProjectRole(ctx, actor, inv.ProjectID, shared.RoleAdmin); err != nil {
			return domaincollab.Invitation{}, shared.ErrForbidden
		}
	}
	if !inv.CanRespond(s.now()) {
		return domaincollab.Invitation{}, shared.ErrInvalidTransition
	}

	var updated domaincollab.Invitation
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.UpdateInvitationStatus(txCtx, invitationID, domaincollab.InvitationStatusRevoked)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		updated = res

		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &res.ProjectID,
			FileID:        res.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{res.InviteeID},
			Action:        "invitation.revoked",
			Details: marshalDetails(map[string]any{
				"invitation_id": res.ID,
				"node_id":       res.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.Invitation{}, err
	}
	return updated, nil
}

func (s *Service) ListIncomingInvitations(ctx context.Context, actor shared.Actor, status *domaincollab.InvitationStatus, page shared.Page) ([]domaincollab.Invitation, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	if status != nil && !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid invitation status"}
	}
	items, err := s.repo.ListIncomingInvitations(ctx, actor.UserID, status, page.Normalize(defaultPageLimit, maxPageLimit))
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domaincollab.Invitation{}, nil
	}
	return items, nil
}

func (s *Service) ListProjectInvitations(ctx context.Context, actor shared.Actor, projectID int64, status *domaincollab.InvitationStatus, page shared.Page) ([]domaincollab.Invitation, error) {
	if projectID <= 0 {
		return nil, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"}
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, projectID, shared.RoleAdmin); err != nil {
		return nil, err
	}
	if status != nil && !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid invitation status"}
	}
	items, err := s.repo.ListProjectInvitations(ctx, projectID, status, page.Normalize(defaultPageLimit, maxPageLimit))
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domaincollab.Invitation{}, nil
	}
	return items, nil
}

func (s *Service) CreateAccessRequest(ctx context.Context, actor shared.Actor, input CreateAccessRequestInput) (domaincollab.AccessRequest, error) {
	if !actor.Authenticated {
		return domaincollab.AccessRequest{}, shared.ErrUnauthorized
	}
	if input.ProjectID <= 0 {
		return domaincollab.AccessRequest{}, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"}
	}
	if input.NodeID != nil && *input.NodeID <= 0 {
		return domaincollab.AccessRequest{}, &shared.ValidationError{Field: "node_id", Message: "must be a positive integer"}
	}

	var message *string
	if input.Message != nil {
		trimmed := strings.TrimSpace(*input.Message)
		if utf8.RuneCountInString(trimmed) > domaincollab.MaxAccessRequestMessageLength {
			return domaincollab.AccessRequest{}, &shared.ValidationError{Field: "message", Message: "message exceeds maximum length"}
		}
		if trimmed != "" {
			message = &trimmed
		}
	}

	project, err := s.repo.GetProjectInfo(ctx, input.ProjectID)
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if project.OwnerID == actor.UserID {
		return domaincollab.AccessRequest{}, fmt.Errorf("%w: user already owns this project", shared.ErrConflict)
	}

	if input.NodeID != nil {
		node, err := s.repo.GetNodeInfo(ctx, *input.NodeID)
		if err != nil {
			return domaincollab.AccessRequest{}, err
		}
		if node.ProjectID != input.ProjectID {
			return domaincollab.AccessRequest{}, &shared.ValidationError{Field: "node_id", Message: "node does not belong to project"}
		}
		role, err := s.access.EffectiveNodeRole(ctx, actor, *input.NodeID)
		if err == nil && role.Valid() {
			return domaincollab.AccessRequest{}, fmt.Errorf("%w: user already has access to this resource", shared.ErrConflict)
		}
		if err != nil && !errors.Is(err, shared.ErrForbidden) && !errors.Is(err, shared.ErrAccessDeniedRequestable) {
			return domaincollab.AccessRequest{}, err
		}
	} else {
		role, err := s.access.EffectiveProjectRole(ctx, actor, input.ProjectID)
		if err == nil && role.Valid() {
			return domaincollab.AccessRequest{}, fmt.Errorf("%w: user already has access to this project", shared.ErrConflict)
		}
		if err != nil && !errors.Is(err, shared.ErrForbidden) && !errors.Is(err, shared.ErrAccessDeniedRequestable) {
			return domaincollab.AccessRequest{}, err
		}
	}

	lastDeclinedAt, err := s.repo.GetLatestDeclinedAccessRequestAt(ctx, input.ProjectID, input.NodeID, actor.UserID)
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if lastDeclinedAt != nil {
		until := lastDeclinedAt.Add(domaincollab.AccessRequestCooldown)
		now := s.now()
		if until.After(now) {
			return domaincollab.AccessRequest{}, &shared.CooldownError{
				RetryAfter: until.Sub(now),
				Until:      until,
			}
		}
	}

	var created domaincollab.AccessRequest
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		req, err := s.repo.CreateAccessRequest(txCtx, domaincollab.CreateAccessRequestParams{
			ProjectID:   input.ProjectID,
			NodeID:      input.NodeID,
			RequesterID: actor.UserID,
			Message:     message,
		})
		if err != nil {
			return err
		}
		created = req

		adminIDs, err := s.repo.ListProjectAdminUserIDs(txCtx, input.ProjectID)
		if err != nil {
			return err
		}
		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &input.ProjectID,
			FileID:        input.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: adminIDs,
			Action:        "access_request.created",
			Details: marshalDetails(map[string]any{
				"request_id":   req.ID,
				"requester_id": actor.UserID,
				"node_id":      req.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	return created, nil
}

func (s *Service) ApproveAccessRequest(ctx context.Context, actor shared.Actor, requestID int64, grantedRole shared.Role) (domaincollab.AccessRequest, error) {
	if !actor.Authenticated {
		return domaincollab.AccessRequest{}, shared.ErrUnauthorized
	}
	if requestID <= 0 {
		return domaincollab.AccessRequest{}, &shared.ValidationError{Field: "request_id", Message: "must be a positive integer"}
	}

	req, err := s.repo.GetAccessRequestByID(ctx, requestID)
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, req.ProjectID, shared.RoleAdmin); err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if err := domaincollab.ValidateRoleForTarget(grantedRole, req.NodeID, "granted_role"); err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if req.Status != domaincollab.RequestStatusPending {
		return domaincollab.AccessRequest{}, shared.ErrInvalidTransition
	}

	var approved domaincollab.AccessRequest
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.ApproveAccessRequest(txCtx, requestID, grantedRole, actor.UserID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		if res.NodeID == nil {
			if err := s.repo.UpsertProjectMember(txCtx, res.ProjectID, res.RequesterID, grantedRole); err != nil {
				return err
			}
		} else {
			if err := s.repo.UpsertNodeRole(txCtx, *res.NodeID, res.RequesterID, grantedRole); err != nil {
				return err
			}
		}
		approved = res

		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &res.ProjectID,
			FileID:        res.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{res.RequesterID},
			Action:        "access_request.approved",
			Details: marshalDetails(map[string]any{
				"request_id":   res.ID,
				"granted_role": grantedRole,
				"node_id":      res.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	return approved, nil
}

func (s *Service) DeclineAccessRequest(ctx context.Context, actor shared.Actor, requestID int64) (domaincollab.AccessRequest, error) {
	if !actor.Authenticated {
		return domaincollab.AccessRequest{}, shared.ErrUnauthorized
	}
	if requestID <= 0 {
		return domaincollab.AccessRequest{}, &shared.ValidationError{Field: "request_id", Message: "must be a positive integer"}
	}

	req, err := s.repo.GetAccessRequestByID(ctx, requestID)
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, req.ProjectID, shared.RoleAdmin); err != nil {
		return domaincollab.AccessRequest{}, err
	}
	if req.Status != domaincollab.RequestStatusPending {
		return domaincollab.AccessRequest{}, shared.ErrInvalidTransition
	}

	var declined domaincollab.AccessRequest
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.DeclineAccessRequest(txCtx, requestID, actor.UserID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		declined = res

		return s.record(txCtx, application.ActivityEvent{
			ProjectID:     &res.ProjectID,
			FileID:        res.NodeID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{res.RequesterID},
			Action:        "access_request.declined",
			Details: marshalDetails(map[string]any{
				"request_id": res.ID,
				"node_id":    res.NodeID,
			}),
		})
	})
	if err != nil {
		return domaincollab.AccessRequest{}, err
	}
	return declined, nil
}

func (s *Service) ListProjectAccessRequests(ctx context.Context, actor shared.Actor, projectID int64, status *domaincollab.RequestStatus, page shared.Page) ([]domaincollab.AccessRequest, error) {
	if projectID <= 0 {
		return nil, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"}
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, projectID, shared.RoleAdmin); err != nil {
		return nil, err
	}
	if status != nil && !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid request status"}
	}
	items, err := s.repo.ListProjectAccessRequests(ctx, projectID, status, page.Normalize(defaultPageLimit, maxPageLimit))
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domaincollab.AccessRequest{}, nil
	}
	return items, nil
}

func (s *Service) ListMyAccessRequests(ctx context.Context, actor shared.Actor, page shared.Page) ([]domaincollab.AccessRequest, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	items, err := s.repo.ListRequesterAccessRequests(ctx, actor.UserID, page.Normalize(defaultPageLimit, maxPageLimit))
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domaincollab.AccessRequest{}, nil
	}
	return items, nil
}

func (s *Service) CreateComment(ctx context.Context, actor shared.Actor, snapshotID int64, content string) (domaincollab.FileComment, error) {
	if !actor.Authenticated {
		return domaincollab.FileComment{}, shared.ErrUnauthorized
	}
	if snapshotID <= 0 {
		return domaincollab.FileComment{}, &shared.ValidationError{Field: "snapshot_id", Message: "must be a positive integer"}
	}
	trimmed, err := validateCommentContent(content)
	if err != nil {
		return domaincollab.FileComment{}, err
	}

	target, err := s.repo.GetSnapshotTarget(ctx, snapshotID)
	if err != nil {
		return domaincollab.FileComment{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, target.FileID, shared.RoleComment); err != nil {
		return domaincollab.FileComment{}, err
	}

	var created domaincollab.FileComment
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		comment, err := s.repo.CreateFileComment(txCtx, domaincollab.CreateCommentParams{
			SnapshotID: snapshotID,
			FileID:     target.FileID,
			AuthorID:   actor.UserID,
			Content:    trimmed,
		})
		if err != nil {
			return err
		}
		created = comment
		return s.record(txCtx, application.ActivityEvent{
			ProjectID: &target.ProjectID,
			FileID:    &target.FileID,
			UserID:    &actor.UserID,
			Action:    "comment.created",
			Details: marshalDetails(map[string]any{
				"comment_id":  comment.ID,
				"snapshot_id": snapshotID,
			}),
		})
	})
	if err != nil {
		return domaincollab.FileComment{}, err
	}
	return created, nil
}

func (s *Service) UpdateComment(ctx context.Context, actor shared.Actor, commentID int64, content string) (domaincollab.FileComment, error) {
	if !actor.Authenticated {
		return domaincollab.FileComment{}, shared.ErrUnauthorized
	}
	if commentID <= 0 {
		return domaincollab.FileComment{}, &shared.ValidationError{Field: "comment_id", Message: "must be a positive integer"}
	}
	trimmed, err := validateCommentContent(content)
	if err != nil {
		return domaincollab.FileComment{}, err
	}

	comment, err := s.repo.GetFileCommentByID(ctx, commentID)
	if err != nil {
		return domaincollab.FileComment{}, err
	}
	node, err := s.repo.GetNodeInfo(ctx, comment.FileID)
	if err != nil {
		return domaincollab.FileComment{}, err
	}
	if err := s.requireCommentAuthorOrAdmin(ctx, actor, comment, node.ProjectID); err != nil {
		return domaincollab.FileComment{}, err
	}

	var updated domaincollab.FileComment
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.UpdateFileComment(txCtx, commentID, trimmed)
		if err != nil {
			return err
		}
		updated = res
		return s.record(txCtx, application.ActivityEvent{
			ProjectID: &node.ProjectID,
			FileID:    &comment.FileID,
			UserID:    &actor.UserID,
			Action:    "comment.updated",
			Details: marshalDetails(map[string]any{
				"comment_id":  comment.ID,
				"snapshot_id": comment.SnapshotID,
			}),
		})
	})
	if err != nil {
		return domaincollab.FileComment{}, err
	}
	return updated, nil
}

func (s *Service) DeleteComment(ctx context.Context, actor shared.Actor, commentID int64) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	if commentID <= 0 {
		return &shared.ValidationError{Field: "comment_id", Message: "must be a positive integer"}
	}

	comment, err := s.repo.GetFileCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	node, err := s.repo.GetNodeInfo(ctx, comment.FileID)
	if err != nil {
		return err
	}
	if err := s.requireCommentAuthorOrAdmin(ctx, actor, comment, node.ProjectID); err != nil {
		return err
	}

	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repo.DeleteFileComment(txCtx, commentID); err != nil {
			return err
		}
		return s.record(txCtx, application.ActivityEvent{
			ProjectID: &node.ProjectID,
			FileID:    &comment.FileID,
			UserID:    &actor.UserID,
			Action:    "comment.deleted",
			Details: marshalDetails(map[string]any{
				"comment_id":  comment.ID,
				"snapshot_id": comment.SnapshotID,
			}),
		})
	})
}

func (s *Service) ListFileComments(ctx context.Context, actor shared.Actor, fileID int64, page shared.Page) ([]domaincollab.FileComment, error) {
	if fileID <= 0 {
		return nil, &shared.ValidationError{Field: "file_id", Message: "must be a positive integer"}
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleViewer); err != nil {
		return nil, err
	}
	items, err := s.repo.ListFileComments(ctx, fileID, page.Normalize(defaultPageLimit, maxPageLimit))
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domaincollab.FileComment{}, nil
	}
	return items, nil
}

func (s *Service) ListSnapshotComments(ctx context.Context, actor shared.Actor, snapshotID int64) ([]domaincollab.FileComment, error) {
	if snapshotID <= 0 {
		return nil, &shared.ValidationError{Field: "snapshot_id", Message: "must be a positive integer"}
	}
	target, err := s.repo.GetSnapshotTarget(ctx, snapshotID)
	if err != nil {
		return nil, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, target.FileID, shared.RoleViewer); err != nil {
		return nil, err
	}
	items, err := s.repo.ListSnapshotComments(ctx, snapshotID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domaincollab.FileComment{}, nil
	}
	return items, nil
}

func (s *Service) requireCommentAuthorOrAdmin(ctx context.Context, actor shared.Actor, comment domaincollab.FileComment, projectID int64) error {
	if comment.AuthorID != nil && *comment.AuthorID == actor.UserID {
		return nil
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, projectID, shared.RoleAdmin); err != nil {
		return shared.ErrForbidden
	}
	return nil
}

func (s *Service) record(ctx context.Context, event application.ActivityEvent) error {
	if s.recorder == nil {
		return nil
	}
	return s.recorder.Record(ctx, event)
}

func validateCommentContent(content string) (string, error) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return "", &shared.ValidationError{Field: "content", Message: "content must not be empty"}
	}
	if utf8.RuneCountInString(trimmed) > domaincollab.MaxCommentLength {
		return "", &shared.ValidationError{Field: "content", Message: "content exceeds maximum length"}
	}
	return trimmed, nil
}

func marshalDetails(payload map[string]any) json.RawMessage {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	return raw
}
