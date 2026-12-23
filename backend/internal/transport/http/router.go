package http

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type RouterDeps struct {
	SessionAuth        middleware.SessionAuthenticator
	AccessRequestLimit *middleware.TokenBucketLimiter
	AbuseReportLimit   *middleware.TokenBucketLimiter
	Auth               *AuthHandler
	Users              *UsersHandler
	Quota              *QuotaHandler
	Projects           *ProjectsHandler
	Files              *FilesHandler
	Uploads            *UploadsHandler
	Versions           *VersionsHandler
	Locks              *LocksHandler
	Search             *SearchHandler
	AdminJobs          *AdminJobsHandler
	Invitations        *InvitationsHandler
	Requests           *RequestsHandler
	Comments           *CommentsHandler
	Moderation         *ModerationHandler
	Activity           *ActivityHandler
	AdminAudit         *AdminAuditHandler
	WS                 *WSHandler
	SPAFS              fs.FS
}

func NewRouter(deps RouterDeps) chi.Router {
	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	optionalAuth := middleware.OptionalAuth(deps.SessionAuth)
	requireAuth := middleware.RequireAuth(deps.SessionAuth)
	requireAdmin := middleware.RequireSystemRole(shared.SystemRoleAdmin)
	requireMod := middleware.RequireSystemRole(shared.SystemRoleModerator, shared.SystemRoleAdmin)

	if deps.Auth != nil {
		deps.Auth.RegisterRoutes(r, requireAuth)
	}
	if deps.Users != nil {
		deps.Users.RegisterRoutes(r, requireAuth, requireAdmin)
	}
	if deps.Quota != nil {
		deps.Quota.RegisterRoutes(r, requireAuth, requireAdmin)
	}
	if deps.Projects != nil {
		deps.Projects.RegisterRoutes(r, optionalAuth, requireAuth)
	}

	if deps.Files != nil {
		r.Group(func(or chi.Router) {
			or.Use(optionalAuth)
			or.Get("/api/projects/{projectId}/nodes", deps.Files.ListFolderChildren)
			or.Get("/api/nodes/{nodeId}", deps.Files.GetNode)
		})
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Post("/api/projects/{projectId}/folders", deps.Files.CreateFolder)
			pr.Get("/api/projects/{projectId}/trash", deps.Files.ListProjectTrash)
			pr.Patch("/api/nodes/{nodeId}", deps.Files.UpdateNode)
			pr.Delete("/api/nodes/{nodeId}", deps.Files.DeleteNodePermanently)
			pr.Post("/api/nodes/{nodeId}/trash", deps.Files.TrashNode)
			pr.Post("/api/nodes/{nodeId}/restore", deps.Files.RestoreNode)
			pr.Post("/api/nodes/{nodeId}/tags", deps.Files.AddUserTag)
			pr.Delete("/api/nodes/{nodeId}/tags/{tag}", deps.Files.RemoveUserTag)
		})
	}

	if deps.Uploads != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Post("/api/projects/{projectId}/uploads", deps.Uploads.InitUpload)
			pr.Post("/api/uploads/{ticketId}/complete", deps.Uploads.CompleteUpload)
			pr.Post("/api/uploads/{ticketId}/cancel", deps.Uploads.CancelUpload)
		})
	}

	if deps.Versions != nil {
		r.Group(func(or chi.Router) {
			or.Use(optionalAuth)
			or.Get("/api/files/{fileId}/versions", deps.Versions.ListFileVersions)
			or.Get("/api/files/{fileId}/download", deps.Versions.GetFileDownloadURL)
			or.Get("/api/files/{fileId}/preview", deps.Versions.GetFilePreviewURL)
		})
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Post("/api/files/{fileId}/versions/{snapshotId}/restore", deps.Versions.RestoreFileVersion)
		})
	}

	if deps.Locks != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Post("/api/files/{fileId}/lock", deps.Locks.AcquireFileLock)
			pr.Delete("/api/files/{fileId}/lock", deps.Locks.ReleaseFileLock)
		})
	}

	if deps.Search != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			deps.Search.RegisterRoutes(pr)
		})
	}

	if deps.Invitations != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Get("/api/invitations", deps.Invitations.ListIncomingInvitations)
			pr.Get("/api/projects/{projectId}/invitations", deps.Invitations.ListProjectInvitations)
			pr.Post("/api/projects/{projectId}/invitations", deps.Invitations.CreateInvitation)
			pr.Post("/api/invitations/{invitationId}/accept", deps.Invitations.AcceptInvitation)
			pr.Post("/api/invitations/{invitationId}/decline", deps.Invitations.DeclineInvitation)
			pr.Post("/api/invitations/{invitationId}/revoke", deps.Invitations.RevokeInvitation)
		})
	}

	if deps.Requests != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Get("/api/access-requests", deps.Requests.ListMyAccessRequests)
			pr.Get("/api/projects/{projectId}/access-requests", deps.Requests.ListProjectAccessRequests)
			if deps.AccessRequestLimit != nil {
				pr.With(deps.AccessRequestLimit.Middleware).Post("/api/projects/{projectId}/access-requests", deps.Requests.CreateAccessRequest)
			} else {
				pr.Post("/api/projects/{projectId}/access-requests", deps.Requests.CreateAccessRequest)
			}
			pr.Post("/api/access-requests/{requestId}/approve", deps.Requests.ApproveAccessRequest)
			pr.Post("/api/access-requests/{requestId}/decline", deps.Requests.DeclineAccessRequest)
		})
	}

	if deps.Comments != nil {
		r.Group(func(or chi.Router) {
			or.Use(optionalAuth)
			or.Get("/api/files/{fileId}/comments", deps.Comments.ListFileComments)
			or.Get("/api/snapshots/{snapshotId}/comments", deps.Comments.ListSnapshotComments)
		})
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Post("/api/snapshots/{snapshotId}/comments", deps.Comments.CreateFileComment)
			pr.Patch("/api/comments/{commentId}", deps.Comments.UpdateFileComment)
			pr.Delete("/api/comments/{commentId}", deps.Comments.DeleteFileComment)
		})
	}

	if deps.Activity != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Get("/api/sync", deps.Activity.GetSyncFeed)
			pr.Get("/api/files/{fileId}/activity", deps.Activity.ListFileActivity)
			pr.Get("/api/projects/{projectId}/activity", deps.Activity.ListProjectActivity)
		})
	}

	if deps.WS != nil {
		r.Group(func(pr chi.Router) {
			pr.Use(requireAuth)
			pr.Get("/api/ws", deps.WS.ServeWS)
		})
	}

	if deps.Moderation != nil {
		r.Group(func(or chi.Router) {
			or.Use(optionalAuth)
			if deps.AbuseReportLimit != nil {
				or.With(deps.AbuseReportLimit.Middleware).Post("/api/abuse-reports", deps.Moderation.CreateAbuseReport)
			} else {
				or.Post("/api/abuse-reports", deps.Moderation.CreateAbuseReport)
			}
		})
		r.Group(func(mr chi.Router) {
			mr.Use(requireAuth, requireMod)
			mr.Get("/api/moderation/reports", deps.Moderation.ListAbuseReportQueue)
			mr.Post("/api/moderation/reports/{reportId}/claim", deps.Moderation.ClaimAbuseReport)
			mr.Post("/api/moderation/reports/{reportId}/resolve", deps.Moderation.ResolveAbuseReport)
		})
	}

	r.Group(func(ar chi.Router) {
		ar.Use(requireAuth, requireAdmin)
		if deps.AdminJobs != nil {
			deps.AdminJobs.RegisterRoutes(ar)
		}
		if deps.AdminAudit != nil {
			ar.Get("/_admin/api/activity", deps.AdminAudit.ListGlobalActivity)
			ar.Get("/_admin/api/audit/admin-logins", deps.AdminAudit.ListAdminLoginAudit)
		}
	})

	if deps.SPAFS != nil {
		mountSPA(r, deps.SPAFS)
	}

	return r
}

func mountSPA(r chi.Router, fsys fs.FS) {
	fileServer := http.FileServer(http.FS(fsys))
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, "/api/") || strings.HasPrefix(req.URL.Path, "/_admin/api/") {
			WriteError(w, shared.ErrNotFound)
			return
		}
		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			WriteError(w, shared.ErrNotFound)
			return
		}

		clean := strings.TrimPrefix(path.Clean("/"+req.URL.Path), "/")
		if clean != "" {
			if info, err := fs.Stat(fsys, clean); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, req)
				return
			}
		}

		indexBytes, err := fs.ReadFile(fsys, "index.html")
		if err != nil {
			WriteError(w, shared.ErrNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if req.Method == http.MethodGet {
			_, _ = w.Write(indexBytes)
		}
	})
}
