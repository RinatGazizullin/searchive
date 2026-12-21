package shared

import "context"

type Role string

const (
	RoleViewer   Role = "viewer"
	RoleComment  Role = "comment"
	RoleRedactor Role = "redactor"
	RoleAdmin    Role = "admin"
)

func (r Role) Valid() bool {
	switch r {
	case RoleViewer, RoleComment, RoleRedactor, RoleAdmin:
		return true
	default:
		return false
	}
}

func (r Role) Rank() int {
	switch r {
	case RoleAdmin:
		return 4
	case RoleRedactor:
		return 3
	case RoleComment:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}

func (r Role) AtLeast(required Role) bool {
	return r.Rank() >= required.Rank() && required.Rank() > 0
}

func (r Role) CanManage(isOwner bool, targetIsOwner bool, targetRole Role) bool {
	if targetIsOwner {
		return false
	}
	if isOwner {
		return true
	}
	if r != RoleAdmin {
		return false
	}
	return targetRole != RoleAdmin
}

type SystemRole string

const (
	SystemRoleUser      SystemRole = "user"
	SystemRoleModerator SystemRole = "moderator"
	SystemRoleAdmin     SystemRole = "admin"
)

func (r SystemRole) Valid() bool {
	switch r {
	case SystemRoleUser, SystemRoleModerator, SystemRoleAdmin:
		return true
	default:
		return false
	}
}

func (r SystemRole) IsModeratorOrAdmin() bool {
	return r == SystemRoleModerator || r == SystemRoleAdmin
}

type Actor struct {
	UserID        int64
	Username      string
	SystemRole    SystemRole
	SessionID     int64
	Authenticated bool
}

func (a Actor) IsAdmin() bool {
	return a.Authenticated && a.SystemRole == SystemRoleAdmin
}

func (a Actor) IsModeratorOrAdmin() bool {
	return a.Authenticated && a.SystemRole.IsModeratorOrAdmin()
}

type actorContextKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, actor)
}

func ActorFromContext(ctx context.Context) Actor {
	actor, ok := ctx.Value(actorContextKey{}).(Actor)
	if !ok {
		return Actor{}
	}
	return actor
}
