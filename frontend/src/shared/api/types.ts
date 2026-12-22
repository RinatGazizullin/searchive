export type ThemeType = 'system' | 'light' | 'dark'
export type PaletteType = 'sapphire' | 'indigo' | 'amethyst' | 'teal' | 'emerald' | 'terracotta' | 'graphite'
export type SystemRole = 'user' | 'admin' | 'moderator'
export type RoleType = 'viewer' | 'comment' | 'redactor' | 'admin'
export type InvitationStatus = 'pending' | 'accepted' | 'declined' | 'revoked' | 'expired'
export type RequestStatus = 'pending' | 'approved' | 'declined'
export type TransferStatus = 'pending' | 'accepted' | 'declined' | 'revoked' | 'expired'
export type ProjectType = 'private' | 'public'
export type NodeType = 'folder' | 'file'
export type FileKind = 'document' | 'image' | 'other'
export type LockStatus = 'active' | 'released' | 'expired'
export type ReasonType = 'spam' | 'harassment' | 'inappropriate' | 'illegal' | 'violence' | 'other'
export type AbuseReportStatus = 'pending' | 'reviewing' | 'closed'
export type ReportDecision = 'dismissed' | 'action_taken'
export type ModerationAction =
  | 'content_removed'
  | 'content_restored'
  | 'author_warned'
  | 'author_banned'
  | 'reporter_warned'
export type UploadStatus = 'pending' | 'uploaded' | 'completed' | 'failed' | 'expired'
export type JobType = 'process_snapshot' | 'delete_blob'
export type JobStatus = 'pending' | 'acquired' | 'done' | 'failed'

export type ErrorCode =
  | 'VALIDATION_ERROR'
  | 'UNAUTHORIZED'
  | 'FORBIDDEN'
  | 'ACCESS_DENIED_REQUESTABLE'
  | 'NOT_FOUND'
  | 'CONFLICT'
  | 'QUOTA_EXCEEDED'
  | 'FILE_LOCKED'
  | 'INVALID_STATE'
  | 'COOLDOWN_ACTIVE'
  | 'RATE_LIMITED'
  | 'STORAGE_UNAVAILABLE'
  | 'INTERNAL_ERROR'

export interface ErrorResponse {
  error: {
    code: ErrorCode
    message: string
    details?: Record<string, unknown>
  }
}

export interface RegisterRequest {
  username: string
  password: string
  first_name?: string | null
  second_name?: string | null
}

export interface LoginRequest {
  username: string
  password: string
}

export interface AuthResponse {
  user: User
  token: string
  expires_at: string
}

export interface UpdateProfileRequest {
  first_name?: string | null
  second_name?: string | null
}

export interface ChangePasswordRequest {
  current_password: string
  new_password: string
}

export interface Settings {
  id: number
  theme: ThemeType
  palette: PaletteType
  created_at: string
}

export interface UpdateSettingsRequest {
  theme?: ThemeType
  palette?: PaletteType
}

export interface User {
  id: number
  username: string
  created_at: string
  first_name?: string | null
  second_name?: string | null
  system_role: SystemRole
  is_disabled: boolean
  notifications_read_at: string
}

export interface UserDirectoryItem {
  id: number
  username: string
  first_name?: string | null
  second_name?: string | null
}

export interface UserSession {
  id: number
  user_id: number
  user_agent?: string | null
  ip_address?: string | null
  created_at: string
  last_used_at: string
  expires_at: string
}

export interface Quota {
  id: number
  user_id: number
  capacity: number
  expires_at?: string | null
}

export interface QuotaSummary {
  total_capacity: number
  used_bytes: number
  reserved_bytes: number
  available_bytes: number
  quotas?: Quota[]
}

export interface GambleSlotResponse {
  reels: [number, number, number]
  outcome: 'win' | 'bomb' | 'miss'
  won: boolean
  multiplier: number
  previous_capacity: number
  new_capacity: number
  summary: QuotaSummary
}

export interface GambleRouletteResponse {
  ball: number
  hit: boolean
  banned: boolean
}

export interface AdminUserQuotasResponse {
  summary: QuotaSummary
  quotas: Quota[]
}

export interface AdminQuotaUpdateResponse {
  quota: Quota
  summary: QuotaSummary
  over_quota: boolean
}

export interface CreateProjectRequest {
  name: string
  description?: string | null
  project_type?: ProjectType
}

export interface UpdateProjectRequest {
  name?: string
  update_description?: boolean
  description?: string | null
  project_type?: ProjectType
}

export interface Project {
  id: number
  name: string
  description?: string | null
  owner_id: number
  created_at: string
  project_type: ProjectType
}

export interface ProjectListItem extends Project {
  owner_username?: string
  role_type?: RoleType
  joined_at?: string
}

export interface ProjectDetails extends Project {
  effective_role: RoleType
}

export interface ProjectMember {
  project_id: number
  user_id: number
  username: string
  first_name?: string | null
  second_name?: string | null
  role_type: RoleType
  joined_at: string
}

export interface OwnershipTransfer {
  id: number
  project_id: number
  project_name?: string
  from_user_id: number
  from_username?: string
  to_user_id: number
  status: TransferStatus
  created_at: string
  expires_at: string
  resolved_at?: string | null
}

export interface FileNode {
  id: number
  project_id: number
  name: string
  node_type: NodeType
  file_kind?: FileKind | null
  mime_type?: string | null
  created_by?: number | null
  created_at: string
  updated_at: string
  trashed_at?: string | null
  parent_id?: number | null
  size?: number | null
  active_lock?: FileLock | null
  processing_status?: JobStatus | null
}

export interface FileNodeDetails extends FileNode {
  path: string
  effective_role: RoleType
  user_tags: UserTag[]
  active_lock?: FileLock | null
  latest_snapshot?: Snapshot | null
  content?: FileContent | null
  processing_status?: JobStatus | null
}

export interface NodeRole {
  node_id: number
  user_id: number
  username?: string
  first_name?: string | null
  second_name?: string | null
  role_type: RoleType
  joined_at: string
}

export interface SharedNode {
  node_id: number
  project_id: number
  project_name: string
  owner_username: string
  node_name: string
  node_type: NodeType
  file_kind?: FileKind | null
  role_type: RoleType
  joined_at: string
}

export interface UserTag {
  node_id: number
  tag: string
  created_by?: number | null
  created_at: string
}

export interface InitUploadRequest {
  file_name: string
  size: number
  parent_id?: number | null
  target_file_id?: number | null
}

export interface InitUploadResponse {
  ticket_id: number
  upload_url: string
  object_key: string
  expires_at: string
}

export interface CompleteUploadResponse {
  file: FileNode
  snapshot: Snapshot
}

export interface PresignedURLResponse {
  url: string
  expires_at: string
}

export interface Snapshot {
  id: number
  file_id: number
  blob_id: number
  version: number
  size?: number
  hash?: string | null
  has_preview: boolean
  modified_at: string
  modified_by?: number | null
  modified_by_username?: string | null
}

export interface FileLock {
  id: number
  file_id: number
  locked_by: number
  locked_by_username?: string
  status: LockStatus
  created_at: string
  expires_at: string
}

export interface FileContent {
  snapshot_id: number
  snippet_text?: string | null
  auto_tags: string[]
  taken_at?: string | null
  camera_model?: string | null
  latitude?: number | null
  longitude?: number | null
  created_at: string
}

export interface SearchResult {
  project_id: number
  file_id: number
  file_name: string
  file_kind?: FileKind | null
  snapshot_id: number
  version: number
  snippet_text?: string | null
  preview_url?: string | null
  rank: number
  auto_tags: string[]
  user_tags: string[]
  taken_at?: string | null
}

export interface CreateInvitationRequest {
  node_id?: number | null
  invitee_id: number
  role: RoleType
}

export interface Invitation {
  id: number
  project_id: number
  project_name?: string
  node_id?: number | null
  node_name?: string | null
  node_type?: NodeType | null
  inviter_id?: number | null
  inviter_username?: string | null
  invitee_id: number
  invitee_username: string
  role: RoleType
  status: InvitationStatus
  created_at: string
  expires_at: string
}

export interface AccessRequest {
  id: number
  project_id: number
  project_name?: string
  node_id?: number | null
  node_name?: string | null
  node_type?: NodeType | null
  requester_id: number
  requester_username: string
  message?: string | null
  status: RequestStatus
  granted_role?: RoleType | null
  reviewed_by?: number | null
  created_at: string
  reviewed_at?: string | null
}

export interface FileComment {
  id: number
  snapshot_id: number
  snapshot_version?: number
  file_id: number
  author_id?: number | null
  author_username?: string | null
  content: string
  created_at: string
}

export interface SyncFeedResponse {
  events: ActivityLog[]
  unread_count: number
  server_time: string
}

export interface ActivityLog {
  id: number
  project_id?: number | null
  project_name?: string | null
  file_id?: number | null
  file_name?: string | null
  node_type?: NodeType | null
  user_id?: number | null
  actor_username?: string | null
  target_user_ids: number[]
  action: string
  details?: Record<string, unknown> | null
  created_at: string
}

export interface AdminLoginAudit {
  id: number
  user_id?: number | null
  actor_username?: string | null
  details?: Record<string, unknown> | null
  created_at: string
}

export interface CreateAbuseReportRequest {
  project_id?: number | null
  file_id?: number | null
  snapshot_id?: number | null
  reason: ReasonType
}

export interface ResolveAbuseReportRequest {
  decision: ReportDecision
  resolution_actions?: ModerationAction[]
  resolution?: string | null
}

export interface AbuseReport {
  id: number
  reason: ReasonType
  status: AbuseReportStatus
  resolution_actions: ModerationAction[]
  created_at: string
  project_id?: number | null
  project_name?: string | null
  file_id?: number | null
  file_name?: string | null
  snapshot_id?: number | null
  reporter_id?: number | null
  reporter_username?: string | null
  moderator_id?: number | null
  moderator_username?: string | null
  decision?: ReportDecision | null
  resolution?: string | null
  resolved_at?: string | null
}

export interface ProcessingJob {
  id: number
  job_type: JobType
  status: JobStatus
  attempts: number
  max_attempts: number
  next_retry_at: string
  created_at: string
  snapshot_id?: number | null
  blob_id?: number | null
  target_object_key?: string | null
  acquired_at?: string | null
  lease_expires_at?: string | null
  error_message?: string | null
}