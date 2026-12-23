package workspace

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

type ProjectScope string

const (
	ProjectScopeOwned  ProjectScope = "owned"
	ProjectScopeMember ProjectScope = "member"
	ProjectScopePublic ProjectScope = "public"
)

type CreateProjectCommand struct {
	Name        string
	Description *string
	ProjectType *workspace.ProjectType
}

type UpdateProjectCommand struct {
	Name              *string
	UpdateDescription bool
	Description       *string
	ProjectType       *workspace.ProjectType
}

type Service struct {
	repo     workspace.Repository
	authz    application.AccessChecker
	activity application.ActivityRecorder
}

func NewService(
	repo workspace.Repository,
	authz application.AccessChecker,
	activity application.ActivityRecorder,
) *Service {
	return &Service{
		repo:     repo,
		authz:    authz,
		activity: activity,
	}
}

func (s *Service) ListProjects(ctx context.Context, actor shared.Actor, scope ProjectScope, page shared.Page) ([]workspace.ProjectListItem, error) {
	if scope == "" {
		scope = ProjectScopeOwned
	}
	switch scope {
	case ProjectScopePublic:
		return s.repo.ListPublicProjects(ctx, page)
	case ProjectScopeOwned:
		if !actor.Authenticated {
			return nil, shared.ErrUnauthorized
		}
		return s.repo.ListUserOwnedProjects(ctx, actor.UserID, page)
	case ProjectScopeMember:
		if !actor.Authenticated {
			return nil, shared.ErrUnauthorized
		}
		return s.repo.ListUserMemberProjects(ctx, actor.UserID, page)
	default:
		return nil, &shared.ValidationError{Field: "scope", Message: "must be owned, member, or public"}
	}
}

func (s *Service) CreateProject(ctx context.Context, actor shared.Actor, cmd CreateProjectCommand) (workspace.Project, error) {
	if !actor.Authenticated {
		return workspace.Project{}, shared.ErrUnauthorized
	}
	name, err := workspace.ValidateProjectName(cmd.Name)
	if err != nil {
		return workspace.Project{}, err
	}
	description, err := workspace.NormalizeProjectDescription(cmd.Description)
	if err != nil {
		return workspace.Project{}, err
	}
	ptype := workspace.ProjectTypePrivate
	if cmd.ProjectType != nil {
		if !cmd.ProjectType.Valid() {
			return workspace.Project{}, &shared.ValidationError{Field: "project_type", Message: "must be private or public"}
		}
		ptype = *cmd.ProjectType
	}

	project, err := s.repo.CreateProject(ctx, workspace.CreateProjectInput{
		Name:        name,
		Description: description,
		OwnerID:     actor.UserID,
		ProjectType: ptype,
	})
	if err != nil {
		return workspace.Project{}, err
	}

	_ = s.recordEvent(ctx, application.ActivityEvent{
		ProjectID: &project.ID,
		UserID:    &actor.UserID,
		Action:    "project.created",
		Details:   marshalDetails(map[string]any{"name": project.Name, "project_type": project.ProjectType}),
	})
	return project, nil
}

func (s *Service) GetProject(ctx context.Context, actor shared.Actor, projectID int64) (workspace.ProjectDetails, error) {
	role, err := s.authz.EffectiveProjectRole(ctx, actor, projectID)
	if err != nil {
		return workspace.ProjectDetails{}, err
	}
	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return workspace.ProjectDetails{}, err
	}
	return workspace.ProjectDetails{
		Project:       project,
		EffectiveRole: role,
	}, nil
}

func (s *Service) UpdateProject(ctx context.Context, actor shared.Actor, projectID int64, cmd UpdateProjectCommand) (workspace.Project, error) {
	if !actor.Authenticated {
		return workspace.Project{}, shared.ErrUnauthorized
	}
	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return workspace.Project{}, err
	}

	isOwner := project.OwnerID == actor.UserID
	if cmd.ProjectType != nil {
		if !cmd.ProjectType.Valid() {
			return workspace.Project{}, &shared.ValidationError{Field: "project_type", Message: "must be private or public"}
		}
		if !isOwner {
			return workspace.Project{}, shared.ErrForbidden
		}
	}
	if !isOwner {
		if _, err := s.authz.RequireProjectRole(ctx, actor, projectID, shared.RoleAdmin); err != nil {
			return workspace.Project{}, err
		}
	}

	var validatedName *string
	if cmd.Name != nil {
		n, err := workspace.ValidateProjectName(*cmd.Name)
		if err != nil {
			return workspace.Project{}, err
		}
		validatedName = &n
	}
	var normalizedDesc *string
	if cmd.UpdateDescription {
		d, err := workspace.NormalizeProjectDescription(cmd.Description)
		if err != nil {
			return workspace.Project{}, err
		}
		normalizedDesc = d
	}

	updated, err := s.repo.UpdateProject(ctx, workspace.UpdateProjectInput{
		ID:                projectID,
		Name:              validatedName,
		UpdateDescription: cmd.UpdateDescription,
		Description:       normalizedDesc,
		ProjectType:       cmd.ProjectType,
	})
	if err != nil {
		return workspace.Project{}, err
	}

	_ = s.recordEvent(ctx, application.ActivityEvent{
		ProjectID: &updated.ID,
		UserID:    &actor.UserID,
		Action:    "project.updated",
		Details:   marshalDetails(map[string]any{"name": updated.Name, "project_type": updated.ProjectType}),
	})
	return updated, nil
}

func (s *Service) DeleteProject(ctx context.Context, actor shared.Actor, projectID int64) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != actor.UserID {
		return shared.ErrForbidden
	}
	return s.repo.DeleteProject(ctx, projectID)
}

func (s *Service) ListProjectMembers(ctx context.Context, actor shared.Actor, projectID int64) ([]workspace.ProjectMember, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	if _, err := s.authz.RequireProjectRole(ctx, actor, projectID, shared.RoleComment); err != nil {
		return nil, err
	}
	return s.repo.ListProjectMembers(ctx, projectID)
}

func (s *Service) UpdateProjectMemberRole(ctx context.Context, actor shared.Actor, projectID, targetUserID int64, newRole shared.Role) (workspace.ProjectMember, error) {
	if !actor.Authenticated {
		return workspace.ProjectMember{}, shared.ErrUnauthorized
	}
	if !newRole.Valid() {
		return workspace.ProjectMember{}, &shared.ValidationError{Field: "role_type", Message: "invalid role"}
	}

	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return workspace.ProjectMember{}, err
	}

	actorRole, err := s.authz.RequireProjectRole(ctx, actor, projectID, shared.RoleAdmin)
	if err != nil {
		return workspace.ProjectMember{}, err
	}

	isOwner := project.OwnerID == actor.UserID
	targetIsOwner := project.OwnerID == targetUserID
	if targetIsOwner {
		return workspace.ProjectMember{}, shared.ErrForbidden
	}

	existing, err := s.repo.GetProjectMember(ctx, projectID, targetUserID)
	if err != nil {
		return workspace.ProjectMember{}, err
	}
	if !actorRole.CanManage(isOwner, targetIsOwner, existing.RoleType) {
		return workspace.ProjectMember{}, shared.ErrForbidden
	}
	if !isOwner && newRole == shared.RoleAdmin {
		return workspace.ProjectMember{}, shared.ErrForbidden
	}

	updated, err := s.repo.UpdateProjectMemberRole(ctx, projectID, targetUserID, newRole)
	if err != nil {
		return workspace.ProjectMember{}, err
	}

	_ = s.recordEvent(ctx, application.ActivityEvent{
		ProjectID:     &projectID,
		UserID:        &actor.UserID,
		TargetUserIDs: []int64{targetUserID},
		Action:        "project.member_role_updated",
		Details:       marshalDetails(map[string]any{"user_id": targetUserID, "role_type": newRole}),
	})
	return updated, nil
}

func (s *Service) RemoveProjectMember(ctx context.Context, actor shared.Actor, projectID, targetUserID int64) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return err
	}

	actorRole, err := s.authz.RequireProjectRole(ctx, actor, projectID, shared.RoleAdmin)
	if err != nil {
		return err
	}

	isOwner := project.OwnerID == actor.UserID
	targetIsOwner := project.OwnerID == targetUserID
	if targetIsOwner {
		return shared.ErrForbidden
	}

	existing, err := s.repo.GetProjectMember(ctx, projectID, targetUserID)
	if err != nil {
		return err
	}
	if !actorRole.CanManage(isOwner, targetIsOwner, existing.RoleType) {
		return shared.ErrForbidden
	}

	if err := s.repo.RemoveProjectMember(ctx, projectID, targetUserID); err != nil {
		return err
	}

	_ = s.recordEvent(ctx, application.ActivityEvent{
		ProjectID:     &projectID,
		UserID:        &actor.UserID,
		TargetUserIDs: []int64{targetUserID},
		Action:        "project.member_removed",
		Details:       marshalDetails(map[string]any{"user_id": targetUserID}),
	})
	return nil
}

func (s *Service) ListNodeRoles(ctx context.Context, actor shared.Actor, nodeID int64) ([]workspace.NodeRole, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	node, err := s.repo.GetNodeSummary(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	if _, err := s.authz.RequireProjectRole(ctx, actor, node.ProjectID, shared.RoleAdmin); err != nil {
		return nil, err
	}
	return s.repo.ListNodeRoles(ctx, nodeID)
}

func (s *Service) ListMySharedNodes(ctx context.Context, actor shared.Actor) ([]workspace.SharedNode, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	items, err := s.repo.ListUserSharedNodes(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []workspace.SharedNode{}, nil
	}
	return items, nil
}

func (s *Service) UpsertNodeRole(ctx context.Context, actor shared.Actor, nodeID, targetUserID int64, role shared.Role) (workspace.NodeRole, error) {
	if !actor.Authenticated {
		return workspace.NodeRole{}, shared.ErrUnauthorized
	}
	if !role.Valid() {
		return workspace.NodeRole{}, &shared.ValidationError{Field: "role_type", Message: "invalid role"}
	}
	if role == shared.RoleAdmin {
		return workspace.NodeRole{}, &shared.ValidationError{Field: "role_type", Message: "admin role cannot be granted on individual nodes"}
	}

	node, err := s.repo.GetNodeSummary(ctx, nodeID)
	if err != nil {
		return workspace.NodeRole{}, err
	}
	project, err := s.repo.GetProjectByID(ctx, node.ProjectID)
	if err != nil {
		return workspace.NodeRole{}, err
	}

	actorRole, err := s.authz.RequireProjectRole(ctx, actor, node.ProjectID, shared.RoleAdmin)
	if err != nil {
		return workspace.NodeRole{}, err
	}

	isOwner := project.OwnerID == actor.UserID
	targetIsOwner := project.OwnerID == targetUserID
	if targetIsOwner {
		return workspace.NodeRole{}, shared.ErrForbidden
	}

	if err := s.checkCanManageNodeTarget(ctx, actorRole, isOwner, project.ID, nodeID, targetUserID); err != nil {
		return workspace.NodeRole{}, err
	}

	if _, err := s.repo.GetUserStatus(ctx, targetUserID); err != nil {
		return workspace.NodeRole{}, err
	}

	granted, err := s.repo.UpsertNodeRole(ctx, nodeID, targetUserID, role)
	if err != nil {
		return workspace.NodeRole{}, err
	}

	_ = s.recordEvent(ctx, application.ActivityEvent{
		ProjectID:     &project.ID,
		FileID:        &nodeID,
		UserID:        &actor.UserID,
		TargetUserIDs: []int64{targetUserID},
		Action:        "node.role_updated",
		Details:       marshalDetails(map[string]any{"node_id": nodeID, "user_id": targetUserID, "role_type": role}),
	})
	return granted, nil
}

func (s *Service) DeleteNodeRole(ctx context.Context, actor shared.Actor, nodeID, targetUserID int64) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	node, err := s.repo.GetNodeSummary(ctx, nodeID)
	if err != nil {
		return err
	}
	project, err := s.repo.GetProjectByID(ctx, node.ProjectID)
	if err != nil {
		return err
	}

	actorRole, err := s.authz.RequireProjectRole(ctx, actor, node.ProjectID, shared.RoleAdmin)
	if err != nil {
		return err
	}

	isOwner := project.OwnerID == actor.UserID
	if project.OwnerID == targetUserID {
		return shared.ErrForbidden
	}

	if err := s.checkCanManageNodeTarget(ctx, actorRole, isOwner, project.ID, nodeID, targetUserID); err != nil {
		return err
	}

	if err := s.repo.DeleteNodeRole(ctx, nodeID, targetUserID); err != nil {
		return err
	}

	_ = s.recordEvent(ctx, application.ActivityEvent{
		ProjectID:     &project.ID,
		FileID:        &nodeID,
		UserID:        &actor.UserID,
		TargetUserIDs: []int64{targetUserID},
		Action:        "node.role_revoked",
		Details:       marshalDetails(map[string]any{"node_id": nodeID, "user_id": targetUserID}),
	})
	return nil
}

func (s *Service) checkCanManageNodeTarget(ctx context.Context, actorRole shared.Role, isOwner bool, projectID, nodeID, targetUserID int64) error {
	if isOwner {
		return nil
	}
	if member, err := s.repo.GetProjectMember(ctx, projectID, targetUserID); err == nil {
		if !actorRole.CanManage(false, false, member.RoleType) {
			return shared.ErrForbidden
		}
	} else if !errors.Is(err, shared.ErrNotFound) {
		return err
	}

	if nr, err := s.repo.GetNodeRole(ctx, nodeID, targetUserID); err == nil {
		if !actorRole.CanManage(false, false, nr.RoleType) {
			return shared.ErrForbidden
		}
	} else if !errors.Is(err, shared.ErrNotFound) {
		return err
	}
	return nil
}

func (s *Service) recordEvent(ctx context.Context, event application.ActivityEvent) error {
	if s.activity == nil {
		return nil
	}
	return s.activity.Record(ctx, event)
}

func marshalDetails(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return data
}
