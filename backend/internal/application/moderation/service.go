package moderation

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultPageLimit int32 = 50
	maxPageLimit     int32 = 200
)

type CreateReportInput struct {
	ProjectID  *int64
	FileID     *int64
	SnapshotID *int64
	Reason     domainmod.Reason
}

type ResolveReportInput struct {
	Decision          domainmod.Decision
	ResolutionActions []domainmod.Action
	Resolution        *string
}

type Service struct {
	repo     domainmod.Repository
	tx       application.TxManager
	access   application.AccessChecker
	recorder application.ActivityRecorder
}

func NewService(
	repo domainmod.Repository,
	tx application.TxManager,
	access application.AccessChecker,
	recorder application.ActivityRecorder,
) *Service {
	return &Service{
		repo:     repo,
		tx:       tx,
		access:   access,
		recorder: recorder,
	}
}

func (s *Service) CreateReport(ctx context.Context, actor shared.Actor, input CreateReportInput) (domainmod.Report, error) {
	if !input.Reason.Valid() {
		return domainmod.Report{}, &shared.ValidationError{Field: "reason", Message: "invalid abuse reason"}
	}
	if input.ProjectID == nil && input.FileID == nil && input.SnapshotID == nil {
		return domainmod.Report{}, &shared.ValidationError{Message: "at least one of project_id, file_id, or snapshot_id is required"}
	}
	if input.ProjectID != nil && *input.ProjectID <= 0 {
		return domainmod.Report{}, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"}
	}
	if input.FileID != nil && *input.FileID <= 0 {
		return domainmod.Report{}, &shared.ValidationError{Field: "file_id", Message: "must be a positive integer"}
	}
	if input.SnapshotID != nil && *input.SnapshotID <= 0 {
		return domainmod.Report{}, &shared.ValidationError{Field: "snapshot_id", Message: "must be a positive integer"}
	}

	projectID := input.ProjectID
	fileID := input.FileID
	snapshotID := input.SnapshotID

	if snapshotID != nil {
		snap, err := s.repo.GetSnapshotTarget(ctx, *snapshotID)
		if err != nil {
			return domainmod.Report{}, err
		}
		if fileID != nil && *fileID != snap.FileID {
			return domainmod.Report{}, &shared.ValidationError{Field: "file_id", Message: "snapshot does not belong to file"}
		}
		if projectID != nil && *projectID != snap.ProjectID {
			return domainmod.Report{}, &shared.ValidationError{Field: "project_id", Message: "snapshot does not belong to project"}
		}
		fID := snap.FileID
		pID := snap.ProjectID
		fileID = &fID
		projectID = &pID
	} else if fileID != nil {
		file, err := s.repo.GetFileTarget(ctx, *fileID)
		if err != nil {
			return domainmod.Report{}, err
		}
		if projectID != nil && *projectID != file.ProjectID {
			return domainmod.Report{}, &shared.ValidationError{Field: "project_id", Message: "file does not belong to project"}
		}
		pID := file.ProjectID
		projectID = &pID
	}

	project, err := s.repo.GetProjectTarget(ctx, *projectID)
	if err != nil {
		return domainmod.Report{}, err
	}
	if !project.IsPublic {
		if !actor.Authenticated {
			return domainmod.Report{}, shared.ErrForbidden
		}
		if fileID != nil {
			if _, err := s.access.RequireNodeRole(ctx, actor, *fileID, shared.RoleViewer); err != nil {
				return domainmod.Report{}, shared.ErrForbidden
			}
		} else {
			if _, err := s.access.RequireProjectRole(ctx, actor, project.ID, shared.RoleViewer); err != nil {
				return domainmod.Report{}, shared.ErrForbidden
			}
		}
	}

	var reporterID *int64
	if actor.Authenticated {
		uid := actor.UserID
		reporterID = &uid
	}

	var created domainmod.Report
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		report, err := s.repo.CreateAbuseReport(txCtx, domainmod.CreateReportParams{
			ProjectID:  projectID,
			FileID:     fileID,
			SnapshotID: snapshotID,
			ReporterID: reporterID,
			Reason:     input.Reason,
		})
		if err != nil {
			return err
		}
		created = report

		return s.record(txCtx, application.ActivityEvent{
			ProjectID: projectID,
			FileID:    fileID,
			UserID:    reporterID,
			Action:    "abuse_report.created",
			Details: marshalDetails(map[string]any{
				"report_id":   report.ID,
				"reason":      report.Reason,
				"snapshot_id": report.SnapshotID,
			}),
		})
	})
	if err != nil {
		return domainmod.Report{}, err
	}
	return created, nil
}

func (s *Service) ListQueue(ctx context.Context, actor shared.Actor, status domainmod.Status, reason *domainmod.Reason, page shared.Page) ([]domainmod.Report, error) {
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleModerator, shared.SystemRoleAdmin); err != nil {
		return nil, err
	}
	if status == "" {
		status = domainmod.StatusPending
	}
	if !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid report status"}
	}
	if reason != nil && !reason.Valid() {
		return nil, &shared.ValidationError{Field: "reason", Message: "invalid abuse reason"}
	}

	reports, err := s.repo.ListAbuseReportQueue(ctx, status, reason, page.Normalize(defaultPageLimit, maxPageLimit))
	if err != nil {
		return nil, err
	}
	if reports == nil {
		return []domainmod.Report{}, nil
	}
	return reports, nil
}

func (s *Service) ClaimReport(ctx context.Context, actor shared.Actor, reportID int64) (domainmod.Report, error) {
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleModerator, shared.SystemRoleAdmin); err != nil {
		return domainmod.Report{}, err
	}
	if reportID <= 0 {
		return domainmod.Report{}, &shared.ValidationError{Field: "report_id", Message: "must be a positive integer"}
	}

	existing, err := s.repo.GetAbuseReportByID(ctx, reportID)
	if err != nil {
		return domainmod.Report{}, err
	}
	if existing.Status != domainmod.StatusPending {
		return domainmod.Report{}, shared.ErrInvalidTransition
	}

	var claimed domainmod.Report
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		report, err := s.repo.ClaimAbuseReport(txCtx, reportID, actor.UserID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		claimed = report
		return s.record(txCtx, application.ActivityEvent{
			ProjectID: report.ProjectID,
			FileID:    report.FileID,
			UserID:    &actor.UserID,
			Action:    "abuse_report.claimed",
			Details: marshalDetails(map[string]any{
				"report_id": report.ID,
			}),
		})
	})
	if err != nil {
		return domainmod.Report{}, err
	}
	return claimed, nil
}

func (s *Service) ResolveReport(ctx context.Context, actor shared.Actor, reportID int64, input ResolveReportInput) (domainmod.Report, error) {
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleModerator, shared.SystemRoleAdmin); err != nil {
		return domainmod.Report{}, err
	}
	if reportID <= 0 {
		return domainmod.Report{}, &shared.ValidationError{Field: "report_id", Message: "must be a positive integer"}
	}

	actions, err := domainmod.ValidateResolution(input.Decision, input.ResolutionActions)
	if err != nil {
		return domainmod.Report{}, err
	}

	var resolution *string
	if input.Resolution != nil {
		trimmed := strings.TrimSpace(*input.Resolution)
		if utf8.RuneCountInString(trimmed) > domainmod.MaxResolutionTextLength {
			return domainmod.Report{}, &shared.ValidationError{Field: "resolution", Message: "resolution exceeds maximum length"}
		}
		if trimmed != "" {
			resolution = &trimmed
		}
	}

	existing, err := s.repo.GetAbuseReportByID(ctx, reportID)
	if err != nil {
		return domainmod.Report{}, err
	}
	if existing.Status == domainmod.StatusClosed {
		return domainmod.Report{}, shared.ErrInvalidTransition
	}
	if existing.Status == domainmod.StatusReviewing && existing.ModeratorID != nil && *existing.ModeratorID != actor.UserID && !actor.IsAdmin() {
		return domainmod.Report{}, shared.ErrForbidden
	}

	var resolved domainmod.Report
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		authorID, err := s.resolveTargetAuthorID(txCtx, existing)
		if err != nil {
			return err
		}

		report, err := s.repo.ResolveAbuseReport(txCtx, domainmod.ResolveReportParams{
			ReportID:          reportID,
			ModeratorID:       actor.UserID,
			Decision:          input.Decision,
			ResolutionActions: actions,
			Resolution:        resolution,
		})
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		resolved = report

		for _, action := range actions {
			if err := s.applyAction(txCtx, actor, report, authorID, action, resolution); err != nil {
				return err
			}
		}

		return s.record(txCtx, application.ActivityEvent{
			ProjectID: report.ProjectID,
			FileID:    report.FileID,
			UserID:    &actor.UserID,
			Action:    "abuse_report.resolved",
			Details: marshalDetails(map[string]any{
				"report_id":  report.ID,
				"decision":   report.Decision,
				"actions":    report.ResolutionActions,
				"resolution": resolution,
			}),
		})
	})
	if err != nil {
		return domainmod.Report{}, err
	}
	return resolved, nil
}

func (s *Service) resolveTargetAuthorID(ctx context.Context, report domainmod.Report) (*int64, error) {
	if report.ProjectID != nil {
		project, err := s.repo.GetProjectTarget(ctx, *report.ProjectID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return nil, nil
			}
			return nil, err
		}
		id := project.OwnerID
		return &id, nil
	}
	if report.FileID != nil {
		file, err := s.repo.GetFileTarget(ctx, *report.FileID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return nil, nil
			}
			return nil, err
		}
		project, err := s.repo.GetProjectTarget(ctx, file.ProjectID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return nil, nil
			}
			return nil, err
		}
		id := project.OwnerID
		return &id, nil
	}
	return nil, nil
}

func (s *Service) applyAction(
	ctx context.Context,
	actor shared.Actor,
	report domainmod.Report,
	authorID *int64,
	action domainmod.Action,
	resolution *string,
) error {
	switch action {
	case domainmod.ActionContentRemoved:
		if report.FileID != nil {
			file, err := s.repo.GetFileTarget(ctx, *report.FileID)
			if err != nil {
				if errors.Is(err, shared.ErrNotFound) {
					return nil
				}
				return err
			}
			if !file.Trashed {
				return s.repo.TrashFile(ctx, file.ID)
			}
			return nil
		}
		if report.ProjectID != nil {
			return s.repo.SetProjectPublic(ctx, *report.ProjectID, false)
		}
		return nil

	case domainmod.ActionContentRestored:
		if report.FileID != nil {
			file, err := s.repo.GetFileTarget(ctx, *report.FileID)
			if err != nil {
				if errors.Is(err, shared.ErrNotFound) {
					return nil
				}
				return err
			}
			if file.Trashed {
				return s.repo.RestoreFile(ctx, file.ID)
			}
			return nil
		}
		if report.ProjectID != nil {
			return s.repo.SetProjectPublic(ctx, *report.ProjectID, true)
		}
		return nil

	case domainmod.ActionAuthorBanned:
		if authorID == nil {
			return &shared.ValidationError{Field: "resolution_actions", Message: "cannot ban author because target owner no longer exists"}
		}
		if *authorID == actor.UserID {
			return &shared.ValidationError{Field: "resolution_actions", Message: "cannot ban yourself"}
		}
		targetRole, err := s.repo.GetUserSystemRole(ctx, *authorID)
		if err != nil {
			return err
		}
		if targetRole == shared.SystemRoleAdmin {
			return &shared.ValidationError{Field: "resolution_actions", Message: "cannot ban a system administrator"}
		}
		if err := s.repo.DisableUserAndRevokeSessions(ctx, *authorID); err != nil {
			return err
		}
		return s.record(ctx, application.ActivityEvent{
			ProjectID:     report.ProjectID,
			FileID:        report.FileID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{*authorID},
			Action:        "moderation.author_banned",
			Details: marshalDetails(map[string]any{
				"report_id":  report.ID,
				"reason":     report.Reason,
				"resolution": resolution,
			}),
		})

	case domainmod.ActionAuthorWarned:
		if authorID == nil {
			return nil
		}
		return s.record(ctx, application.ActivityEvent{
			ProjectID:     report.ProjectID,
			FileID:        report.FileID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{*authorID},
			Action:        "moderation.author_warned",
			Details: marshalDetails(map[string]any{
				"report_id":  report.ID,
				"reason":     report.Reason,
				"resolution": resolution,
			}),
		})

	case domainmod.ActionReporterWarned:
		if report.ReporterID == nil {
			return nil
		}
		return s.record(ctx, application.ActivityEvent{
			ProjectID:     report.ProjectID,
			FileID:        report.FileID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{*report.ReporterID},
			Action:        "moderation.reporter_warned",
			Details: marshalDetails(map[string]any{
				"report_id":  report.ID,
				"resolution": resolution,
			}),
		})
	default:
		return &shared.ValidationError{Field: "resolution_actions", Message: "unsupported moderation action"}
	}
}

func (s *Service) record(ctx context.Context, event application.ActivityEvent) error {
	if s.recorder == nil {
		return nil
	}
	return s.recorder.Record(ctx, event)
}

func marshalDetails(payload map[string]any) json.RawMessage {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	return raw
}
