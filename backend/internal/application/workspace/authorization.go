package workspace

import (
	"context"
	"errors"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

type AuthorizationService struct {
	repo workspace.Repository
}

var _ application.AccessChecker = (*AuthorizationService)(nil)

func NewAuthorizationService(repo workspace.Repository) *AuthorizationService {
	return &AuthorizationService{repo: repo}
}

func (a *AuthorizationService) EffectiveProjectRole(ctx context.Context, actor shared.Actor, projectID int64) (shared.Role, error) {
	project, err := a.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return "", err
	}

	if !actor.Authenticated {
		if project.ProjectType == workspace.ProjectTypePublic {
			return shared.RoleViewer, nil
		}
		return "", shared.ErrForbidden
	}

	if project.OwnerID == actor.UserID {
		return shared.RoleAdmin, nil
	}

	role, err := a.repo.GetEffectiveProjectRole(ctx, projectID, actor.UserID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			if project.ProjectType == workspace.ProjectTypePublic {
				return shared.RoleViewer, nil
			}
			if actor.IsModeratorOrAdmin() {
				if hasReport, rErr := a.repo.HasAbuseReportForProject(ctx, projectID); rErr == nil && hasReport {
					return shared.RoleViewer, nil
				}
			}
			return "", &shared.AccessDeniedRequestableError{ProjectID: projectID}
		}
		return "", err
	}
	return role, nil
}

func (a *AuthorizationService) EffectiveNodeRole(ctx context.Context, actor shared.Actor, nodeID int64) (shared.Role, error) {
	node, err := a.repo.GetNodeSummary(ctx, nodeID)
	if err != nil {
		return "", err
	}
	project, err := a.repo.GetProjectByID(ctx, node.ProjectID)
	if err != nil {
		return "", err
	}

	if !actor.Authenticated {
		if project.ProjectType == workspace.ProjectTypePublic {
			return shared.RoleViewer, nil
		}
		return "", shared.ErrForbidden
	}

	if project.OwnerID == actor.UserID {
		return shared.RoleAdmin, nil
	}

	role, err := a.repo.GetEffectiveNodeRole(ctx, nodeID, actor.UserID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			if project.ProjectType == workspace.ProjectTypePublic {
				return shared.RoleViewer, nil
			}
			if actor.IsModeratorOrAdmin() {
				if hasReport, rErr := a.repo.HasAbuseReportForProject(ctx, node.ProjectID); rErr == nil && hasReport {
					return shared.RoleViewer, nil
				}
			}
			nid := nodeID
			return "", &shared.AccessDeniedRequestableError{ProjectID: node.ProjectID, NodeID: &nid}
		}
		return "", err
	}
	return role, nil
}

func (a *AuthorizationService) RequireProjectRole(ctx context.Context, actor shared.Actor, projectID int64, minRole shared.Role) (shared.Role, error) {
	role, err := a.EffectiveProjectRole(ctx, actor, projectID)
	if err != nil {
		return "", err
	}
	if !role.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return role, nil
}

func (a *AuthorizationService) RequireNodeRole(ctx context.Context, actor shared.Actor, nodeID int64, minRole shared.Role) (shared.Role, error) {
	role, err := a.EffectiveNodeRole(ctx, actor, nodeID)
	if err != nil {
		return "", err
	}
	if !role.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return role, nil
}

func (a *AuthorizationService) RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	for _, r := range allowed {
		if actor.SystemRole == r {
			return nil
		}
	}
	return shared.ErrForbidden
}
