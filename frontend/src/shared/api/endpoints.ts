import { api } from './client'
import type {
  AbuseReport,
  AccessRequest,
  ActivityLog,
  AdminLoginAudit,
  AdminQuotaUpdateResponse,
  AdminUserQuotasResponse,
  AuthResponse,
  ChangePasswordRequest,
  CompleteUploadResponse,
  CreateAbuseReportRequest,
  CreateInvitationRequest,
  CreateProjectRequest,
  FileComment,
  FileLock,
  FileNode,
  FileNodeDetails,
  GambleRouletteResponse,
  GambleSlotResponse,
  Invitation,
  InitUploadRequest,
  InitUploadResponse,
  LoginRequest,
  NodeRole,
  OwnershipTransfer,
  PresignedURLResponse,
  ProcessingJob,
  Project,
  ProjectDetails,
  ProjectListItem,
  ProjectMember,
  Quota,
  QuotaSummary,
  ResolveAbuseReportRequest,
  SearchResult,
  Settings,
  SharedNode,
  Snapshot,
  SyncFeedResponse,
  UpdateProfileRequest,
  UpdateProjectRequest,
  UpdateSettingsRequest,
  User,
  UserDirectoryItem,
  UserSession,
  UserTag,
} from './types'

export const authApi = {
  register: (body: { username: string; password: string; first_name?: string | null; second_name?: string | null }) =>
    api.post<AuthResponse>('/api/auth/register', body),
  login: (body: LoginRequest) => api.post<AuthResponse>('/api/auth/login', body),
  logout: () => api.post<void>('/api/auth/logout'),
}

export const meApi = {
  getMe: () => api.get<User>('/api/me'),
  updateProfile: (body: UpdateProfileRequest) => api.patch<User>('/api/me/profile', body),
  changePassword: (body: ChangePasswordRequest) => api.post<void>('/api/me/password', body),
  getSettings: () => api.get<Settings>('/api/me/settings'),
  updateSettings: (body: UpdateSettingsRequest) => api.patch<Settings>('/api/me/settings', body),
  listSessions: () => api.get<UserSession[]>('/api/me/sessions'),
  revokeSession: (sessionId: number) => api.del<void>(`/api/me/sessions/${sessionId}`),
  getQuota: () => api.get<QuotaSummary>('/api/me/quota'),
  gambleSlot: () => api.post<GambleSlotResponse>('/api/me/gamble/slot'),
  gambleRoulette: (numbers: number[]) => api.post<GambleRouletteResponse>('/api/me/gamble/roulette', { numbers }),
  markNotificationsRead: (readAt?: string) =>
    api.post<{ notifications_read_at: string }>('/api/me/notifications/read', readAt ? { read_at: readAt } : {}),
}

export const usersApi = {
  search: (q: string, limit = 15) =>
    api.get<UserDirectoryItem[]>('/api/users/search', { q: q.trim() || undefined, limit }),
}

export const projectsApi = {
  list: async (scope?: 'owned' | 'member' | 'public' | 'all' | 'mine_and_member') => {
    if (scope === 'owned' || scope === 'member' || scope === 'public') {
      return api.get<ProjectListItem[]>('/api/projects', { scope, limit: 200 })
    }
    const scopes: Array<'owned' | 'member' | 'public'> =
      scope === 'mine_and_member' ? ['member', 'owned'] : ['public', 'member', 'owned']
    const lists = await Promise.all(
      scopes.map((s) => api.get<ProjectListItem[]>('/api/projects', { scope: s, limit: 200 })),
    )
    const byId = new Map<number, ProjectListItem>()
    for (const items of lists) {
      for (const item of items) {
        byId.set(item.id, item)
      }
    }
    return Array.from(byId.values()).sort(
      (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime() || b.id - a.id,
    )
  },
  create: (body: CreateProjectRequest) => api.post<Project>('/api/projects', body),
  get: (projectId: number) => api.get<ProjectDetails>(`/api/projects/${projectId}`),
  update: (projectId: number, body: UpdateProjectRequest) => api.patch<Project>(`/api/projects/${projectId}`, body),
  remove: (projectId: number) => api.del<void>(`/api/projects/${projectId}`),
  listMembers: (projectId: number) => api.get<ProjectMember[]>(`/api/projects/${projectId}/members`),
  updateMemberRole: (projectId: number, userId: number, roleType: string) =>
    api.patch<ProjectMember>(`/api/projects/${projectId}/members/${userId}`, { role_type: roleType }),
  removeMember: (projectId: number, userId: number) => api.del<void>(`/api/projects/${projectId}/members/${userId}`),
  listIncomingTransfers: (status?: string) =>
    api.get<OwnershipTransfer[]>('/api/ownership-transfers', { status }),
  createTransfer: (projectId: number, toUserId: number) =>
    api.post<OwnershipTransfer>(`/api/projects/${projectId}/ownership-transfers`, { to_user_id: toUserId }),
  acceptTransfer: (transferId: number) => api.post<OwnershipTransfer>(`/api/ownership-transfers/${transferId}/accept`),
  declineTransfer: (transferId: number) => api.post<OwnershipTransfer>(`/api/ownership-transfers/${transferId}/decline`),
  revokeTransfer: (transferId: number) => api.post<OwnershipTransfer>(`/api/ownership-transfers/${transferId}/revoke`),
}

export const nodesApi = {
  listChildren: (projectId: number, parentId?: number | null) =>
    api.get<FileNode[]>(`/api/projects/${projectId}/nodes`, { parent_id: parentId ?? undefined }),
  createFolder: (projectId: number, name: string, parentId?: number | null) =>
    api.post<FileNode>(`/api/projects/${projectId}/folders`, { name, parent_id: parentId ?? null }),
  listTrash: (projectId: number) => api.get<FileNode[]>(`/api/projects/${projectId}/trash`, { limit: 200 }),
  getNode: (nodeId: number) => api.get<FileNodeDetails>(`/api/nodes/${nodeId}`),
  updateNode: (nodeId: number, body: { name?: string; move_parent?: boolean; parent_id?: number | null }) =>
    api.patch<FileNode>(`/api/nodes/${nodeId}`, body),
  deletePermanently: (nodeId: number) => api.del<void>(`/api/nodes/${nodeId}`),
  trash: (nodeId: number) => api.post<FileNode>(`/api/nodes/${nodeId}/trash`),
  restore: (nodeId: number) => api.post<FileNode>(`/api/nodes/${nodeId}/restore`),
  listSharedWithMe: () => api.get<SharedNode[]>('/api/shared-nodes'),
  listRoles: (nodeId: number) => api.get<NodeRole[]>(`/api/nodes/${nodeId}/roles`),
  upsertRole: (nodeId: number, userId: number, roleType: string) =>
    api.put<NodeRole>(`/api/nodes/${nodeId}/roles/${userId}`, { role_type: roleType }),
  deleteRole: (nodeId: number, userId: number) => api.del<void>(`/api/nodes/${nodeId}/roles/${userId}`),
  addTag: (nodeId: number, tag: string) => api.post<UserTag>(`/api/nodes/${nodeId}/tags`, { tag }),
  removeTag: (nodeId: number, tag: string) => api.del<void>(`/api/nodes/${nodeId}/tags/${encodeURIComponent(tag)}`),
}

export const uploadsApi = {
  init: (projectId: number, body: InitUploadRequest) =>
    api.post<InitUploadResponse>(`/api/projects/${projectId}/uploads`, body),
  complete: (ticketId: number) => api.post<CompleteUploadResponse>(`/api/uploads/${ticketId}/complete`),
  cancel: (ticketId: number) => api.post<void>(`/api/uploads/${ticketId}/cancel`),
}

export const filesApi = {
  listVersions: (fileId: number) => api.get<Snapshot[]>(`/api/files/${fileId}/versions`),
  restoreVersion: (fileId: number, snapshotId: number) =>
    api.post<Snapshot>(`/api/files/${fileId}/versions/${snapshotId}/restore`),
  getDownloadUrl: (fileId: number, snapshotId?: number) =>
    api.get<PresignedURLResponse>(`/api/files/${fileId}/download`, { snapshot_id: snapshotId }),
  getPreviewUrl: (fileId: number, snapshotId?: number) =>
    api.get<PresignedURLResponse>(`/api/files/${fileId}/preview`, { snapshot_id: snapshotId }),
  acquireLock: (fileId: number, ttlSeconds?: number) =>
    api.post<FileLock>(`/api/files/${fileId}/lock`, ttlSeconds ? { ttl_seconds: ttlSeconds } : {}),
  releaseLock: (fileId: number, force = false) => api.del<void>(`/api/files/${fileId}/lock`, { force: force || undefined }),
  deleteAutoTag: (fileId: number, tag: string) =>
    api.del<void>(`/api/files/${fileId}/auto-tags/${encodeURIComponent(tag)}`),
}

export const searchApi = {
  search: (params: {
    q?: string
    exact?: boolean
    file_kind?: string
    taken_from?: string
    taken_to?: string
    tags?: string[]
    limit?: number
  }) =>
    api.get<SearchResult[]>('/api/search', {
      q: params.q,
      exact: params.exact ? 'true' : undefined,
      file_kind: params.file_kind,
      taken_from: params.taken_from,
      taken_to: params.taken_to,
      tags: params.tags?.join(','),
      limit: params.limit ?? 50,
    }),
}

export const collabApi = {
  listInvitations: () => api.get<Invitation[]>('/api/invitations'),
  listProjectInvitations: (projectId: number) =>
    api.get<Invitation[]>(`/api/projects/${projectId}/invitations`),
  createInvitation: (projectId: number, body: CreateInvitationRequest) =>
    api.post<Invitation>(`/api/projects/${projectId}/invitations`, body),
  acceptInvitation: (invitationId: number) => api.post<Invitation>(`/api/invitations/${invitationId}/accept`),
  declineInvitation: (invitationId: number) => api.post<Invitation>(`/api/invitations/${invitationId}/decline`),
  revokeInvitation: (invitationId: number) => api.post<Invitation>(`/api/invitations/${invitationId}/revoke`),
  listMyAccessRequests: () => api.get<AccessRequest[]>('/api/access-requests'),
  listProjectAccessRequests: (projectId: number) =>
    api.get<AccessRequest[]>(`/api/projects/${projectId}/access-requests`),
  createAccessRequest: (projectId: number, body: { node_id?: number | null; message?: string | null }) =>
    api.post<AccessRequest>(`/api/projects/${projectId}/access-requests`, body),
  approveAccessRequest: (requestId: number, grantedRole: string) =>
    api.post<AccessRequest>(`/api/access-requests/${requestId}/approve`, { granted_role: grantedRole }),
  declineAccessRequest: (requestId: number) => api.post<AccessRequest>(`/api/access-requests/${requestId}/decline`),
  listFileComments: (fileId: number) => api.get<FileComment[]>(`/api/files/${fileId}/comments`, { limit: 200 }),
  listSnapshotComments: (snapshotId: number) => api.get<FileComment[]>(`/api/snapshots/${snapshotId}/comments`),
  createComment: (snapshotId: number, content: string) =>
    api.post<FileComment>(`/api/snapshots/${snapshotId}/comments`, { content }),
  updateComment: (commentId: number, content: string) =>
    api.patch<FileComment>(`/api/comments/${commentId}`, { content }),
  deleteComment: (commentId: number) => api.del<void>(`/api/comments/${commentId}`),
}

export const activityApi = {
  syncFeed: (since: string, limit = 50) => api.get<SyncFeedResponse>('/api/sync', { since, limit }),
  listFileActivity: (fileId: number) => api.get<ActivityLog[]>(`/api/files/${fileId}/activity`, { limit: 100 }),
  listProjectActivity: (projectId: number) => api.get<ActivityLog[]>(`/api/projects/${projectId}/activity`, { limit: 100 }),
}

export const moderationApi = {
  createReport: (body: CreateAbuseReportRequest) => api.post<AbuseReport>('/api/abuse-reports', body),
  listReports: (status?: string, reason?: string) =>
    api.get<AbuseReport[]>('/api/moderation/reports', { status, reason }),
  claimReport: (reportId: number) => api.post<AbuseReport>(`/api/moderation/reports/${reportId}/claim`),
  resolveReport: (reportId: number, body: ResolveAbuseReportRequest) =>
    api.post<AbuseReport>(`/api/moderation/reports/${reportId}/resolve`, body),
}

export const adminApi = {
  listUsers: (params: { system_role?: string; is_disabled?: boolean; search?: string; limit?: number }) =>
    api.get<User[]>('/_admin/api/users', params),
  updateUserRole: (userId: number, systemRole: string) =>
    api.patch<User>(`/_admin/api/users/${userId}/role`, { system_role: systemRole }),
  setUserDisabled: (userId: number, isDisabled: boolean) =>
    api.patch<User>(`/_admin/api/users/${userId}/disabled`, { is_disabled: isDisabled }),
  listUserQuotas: (userId: number) => api.get<AdminUserQuotasResponse>(`/_admin/api/users/${userId}/quotas`),
  setBaseQuota: (userId: number, capacity: number) =>
    api.put<AdminQuotaUpdateResponse>(`/_admin/api/users/${userId}/quotas/base`, { capacity }),
  addTemporaryQuota: (userId: number, capacity: number, expiresAt: string) =>
    api.post<Quota>(`/_admin/api/users/${userId}/quotas/temporary`, { capacity, expires_at: expiresAt }),
  deleteQuota: (quotaId: number) => api.del<void>(`/_admin/api/quotas/${quotaId}`),
  listJobs: (params: { status?: string; job_type?: string; limit?: number }) =>
    api.get<ProcessingJob[]>('/_admin/api/jobs', params),
  retryJob: (jobId: number) => api.post<ProcessingJob>(`/_admin/api/jobs/${jobId}/retry`),
  listGlobalActivity: (params: { action?: string; user_id?: number; project_id?: number; limit?: number }) =>
    api.get<ActivityLog[]>('/_admin/api/activity', params),
  listAdminLogins: () => api.get<AdminLoginAudit[]>('/_admin/api/audit/admin-logins'),
}