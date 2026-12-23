import { useMemo } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Box, Button, Chip, Typography } from '@mui/material'
import InboxOutlinedIcon from '@mui/icons-material/InboxOutlined'
import DoneAllIcon from '@mui/icons-material/DoneAll'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { Link as RouterLink, useNavigate } from 'react-router'
import { activityApi, collabApi, meApi, projectsApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { toast } from '@/shared/ui/toast'
import { formatRelative } from '@/shared/lib/format'
import { actionLabel, DECISION_LABELS, REASON_LABELS, ROLE_LABELS } from '@/shared/lib/labels'
import type { ActivityLog, Invitation, OwnershipTransfer, ReasonType, ReportDecision, RoleType } from '@/shared/api/types'

function readString(details: Record<string, unknown> | null | undefined, key: string): string | null {
  const val = details?.[key]
  return typeof val === 'string' && val.trim() ? val.trim() : null
}

function readNumber(details: Record<string, unknown> | null | undefined, key: string): number | null {
  const val = details?.[key]
  return typeof val === 'number' && Number.isFinite(val) ? val : null
}

function resolveProjectName(ev: ActivityLog): string | null {
  return ev.project_name || readString(ev.details, 'project_name') || (ev.project_id ? `Проект #${ev.project_id}` : null)
}

function resolveFileName(ev: ActivityLog): string | null {
  return (
    ev.file_name ||
    readString(ev.details, 'file_name') ||
    readString(ev.details, 'new_name') ||
    readString(ev.details, 'name') ||
    (ev.file_id ? `Файл #${ev.file_id}` : null)
  )
}

function resolveInboxActionLabel(ev: ActivityLog, myUserId?: number): string {
  const isRecipient = Boolean(myUserId && ev.target_user_ids?.includes(myUserId) && ev.user_id !== myUserId)
  if (isRecipient) {
    switch (ev.action) {
      case 'invitation.created':
        return 'Вам пришло приглашение'
      case 'invitation.revoked':
        return 'Приглашение для вас отозвано'
      case 'project.ownership_transfer_created':
        return 'Вам предложили владение проектом'
      case 'access_request.created':
        return 'Поступил запрос на доступ'
      case 'access_request.approved':
        return 'Вашу заявку на доступ одобрили'
      case 'access_request.declined':
        return 'Вашу заявку на доступ отклонили'
      case 'node.role_updated':
        return 'Вам обновили права доступа'
      case 'node.role_revoked':
        return 'Ваш доступ отозван'
      case 'project.member_role_updated':
        return 'Ваша роль в проекте изменена'
      case 'project.member_removed':
        return 'Вас исключили из проекта'
      case 'lock.force_released':
        return 'Вашу блокировку файла сняли'
      case 'moderation.author_warned':
        return 'Вам вынесено предупреждение модератором'
      case 'moderation.reporter_warned':
        return 'Вам вынесено предупреждение по жалобе'
      case 'admin.quota_updated':
        return 'Ваша квота хранилища изменена'
      case 'admin.temporary_quota_added':
        return 'Вам выдана временная квота'
      default:
        break
    }
  }
  return actionLabel(ev.action)
}

function buildEventDetailLine(ev: ActivityLog): string | null {
  const d = ev.details
  const parts: string[] = []

  const roleRaw = readString(d, 'role') ?? readString(d, 'granted_role') ?? readString(d, 'role_type')
  if (roleRaw && roleRaw in ROLE_LABELS) {
    parts.push(`Роль: ${ROLE_LABELS[roleRaw as RoleType]}`)
  }

  const oldName = readString(d, 'old_name')
  const newName = readString(d, 'new_name')
  if (oldName && newName && oldName !== newName) {
    parts.push(`«${oldName}» → «${newName}»`)
  }

  const msg = readString(d, 'message')
  if (msg) {
    parts.push(`Сообщение: «${msg}»`)
  }

  const reasonRaw = readString(d, 'reason')
  if (reasonRaw && reasonRaw in REASON_LABELS) {
    parts.push(`Причина: ${REASON_LABELS[reasonRaw as ReasonType]}`)
  }

  const decisionRaw = readString(d, 'decision')
  if (decisionRaw && decisionRaw in DECISION_LABELS) {
    parts.push(`Решение: ${DECISION_LABELS[decisionRaw as ReportDecision]}`)
  }

  const resolution = readString(d, 'resolution')
  if (resolution) {
    parts.push(`Комментарий: «${resolution}»`)
  }

  const errText = readString(d, 'error') ?? readString(d, 'error_message')
  if (errText) {
    parts.push(`Ошибка: ${errText}`)
  }

  const version = readNumber(d, 'version')
  if (version !== null && (ev.action === 'snapshot.processed' || ev.action === 'snapshot.created' || ev.action === 'snapshot.restored')) {
    parts.push(`Версия v${version}`)
  }

  return parts.length > 0 ? parts.join(' · ') : null
}

export default function InboxPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const me = useAuthStore((st) => st.user)
  const setUser = useAuthStore((st) => st.setUser)

  const syncQuery = useQuery({
    queryKey: ['sync-feed'],
    queryFn: () => activityApi.syncFeed(new Date(0).toISOString(), 100),
  })

  const invitationsQuery = useQuery({
    queryKey: ['my-invitations'],
    queryFn: collabApi.listInvitations,
  })

  const transfersQuery = useQuery({
    queryKey: ['my-transfers'],
    queryFn: () => projectsApi.listIncomingTransfers('pending'),
  })

  const pendingInvitations = useMemo(
    () => (invitationsQuery.data ?? []).filter((inv) => inv.status === 'pending'),
    [invitationsQuery.data],
  )

  const pendingTransfers = useMemo(
    () => (transfersQuery.data ?? []).filter((tr) => tr.status === 'pending'),
    [transfersQuery.data],
  )

  const invalidateAfterAction = () => {
    void queryClient.invalidateQueries({ queryKey: ['my-invitations'] })
    void queryClient.invalidateQueries({ queryKey: ['my-transfers'] })
    void queryClient.invalidateQueries({ queryKey: ['projects'] })
    void queryClient.invalidateQueries({ queryKey: ['shared-nodes'] })
    void queryClient.invalidateQueries({ queryKey: ['sync-feed'] })
    void queryClient.invalidateQueries({ queryKey: ['sync-unread'] })
  }

  const acceptInvitation = useMutation({
    mutationFn: (inv: Invitation) => collabApi.acceptInvitation(inv.id),
    onSuccess: (_res, inv) => {
      invalidateAfterAction()
      toast('Приглашение принято')
      if (inv.node_id && inv.node_type === 'file') {
        navigate(`/files/${inv.node_id}`)
      } else if (inv.node_id && inv.node_type === 'folder') {
        navigate(`/projects/${inv.project_id}?folder=${inv.node_id}`)
      } else {
        navigate(`/projects/${inv.project_id}`)
      }
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const declineInvitation = useMutation({
    mutationFn: (inv: Invitation) => collabApi.declineInvitation(inv.id),
    onSuccess: () => {
      invalidateAfterAction()
      toast('Приглашение отклонено')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const acceptTransfer = useMutation({
    mutationFn: (tr: OwnershipTransfer) => projectsApi.acceptTransfer(tr.id),
    onSuccess: (_res, tr) => {
      invalidateAfterAction()
      toast('Владение проектом принято')
      navigate(`/projects/${tr.project_id}`)
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const declineTransfer = useMutation({
    mutationFn: (tr: OwnershipTransfer) => projectsApi.declineTransfer(tr.id),
    onSuccess: () => {
      invalidateAfterAction()
      toast('Передача владения отклонена')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const markRead = useMutation({
    mutationFn: (readAt: string) => meApi.markNotificationsRead(readAt),
    onSuccess: (res) => {
      if (me) setUser({ ...me, notifications_read_at: res.notifications_read_at })
      void queryClient.invalidateQueries({ queryKey: ['sync-feed'] })
      void queryClient.invalidateQueries({ queryKey: ['sync-unread'] })
      toast('Все уведомления отмечены прочитанными')
    },
  })

  const findPendingInvitation = (ev: ActivityLog): Invitation | undefined => {
    if (ev.action !== 'invitation.created') return undefined
    const invId = readNumber(ev.details, 'invitation_id')
    if (invId !== null) {
      return pendingInvitations.find((inv) => inv.id === invId)
    }
    if (ev.project_id) {
      return pendingInvitations.find(
        (inv) => inv.project_id === ev.project_id && (inv.node_id ?? null) === (ev.file_id ?? null),
      )
    }
    return undefined
  }

  const findPendingTransfer = (ev: ActivityLog): OwnershipTransfer | undefined => {
    if (ev.action !== 'project.ownership_transfer_created') return undefined
    const trId = readNumber(ev.details, 'transfer_id')
    if (trId !== null) {
      return pendingTransfers.find((tr) => tr.id === trId)
    }
    if (ev.project_id) {
      return pendingTransfers.find((tr) => tr.project_id === ev.project_id)
    }
    return undefined
  }

  const readAtMs = me?.notifications_read_at ? new Date(me.notifications_read_at).getTime() : 0
  const events = [...(syncQuery.data?.events ?? [])].sort((a, b) => {
    const diff = new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
    return diff !== 0 ? diff : b.id - a.id
  })

  return (
    <Box sx={{ width: '100%' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 2,
          mb: 3,
          flexWrap: 'wrap',
        }}
      >
        <Box>
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.375rem',
              fontWeight: 500,
              letterSpacing: '-0.02em',
            }}
          >
            Входящие
          </Typography>
          <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
            Уведомления по проектам, файлам и приглашениям
          </Typography>
        </Box>
        {(syncQuery.data?.unread_count ?? 0) > 0 && (
          <Button
            startIcon={<DoneAllIcon />}
            variant="outlined"
            disabled={markRead.isPending}
            onClick={() => markRead.mutate(syncQuery.data!.server_time)}
          >
            Прочитать все ({syncQuery.data!.unread_count})
          </Button>
        )}
      </Box>

      {syncQuery.isLoading && <LoadingState />}
      {syncQuery.isError && (
        <ErrorState message={errorMessage(syncQuery.error)} onRetry={() => void syncQuery.refetch()} />
      )}

      {syncQuery.data && syncQuery.data.events.length === 0 && (
        <EmptyState
          icon={<InboxOutlinedIcon sx={{ fontSize: 28 }} />}
          title="Событий пока нет"
          description="Здесь появятся уведомления о файлах, комментариях и приглашениях."
        />
      )}

      {syncQuery.data && events.length > 0 && (
        <Box
          sx={{
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
            overflow: 'hidden',
          }}
        >
          {events.map((ev, idx, arr) => {
            const isTargeted = Boolean(me && ev.target_user_ids?.includes(me.id))
            const isUnread = isTargeted && new Date(ev.created_at).getTime() > readAtMs
            const pendingInv = findPendingInvitation(ev)
            const pendingTr = findPendingTransfer(ev)
            const projectLabel = resolveProjectName(ev)
            const fileLabel = resolveFileName(ev)
            const detailLine = buildEventDetailLine(ev)
            const isFolder = ev.node_type === 'folder'

            const isRecipientInvitation =
              isTargeted &&
              ev.user_id !== me?.id &&
              (ev.action === 'invitation.created' ||
                ev.action === 'invitation.revoked' ||
                ev.action === 'invitation.declined')

            const projectLinkTo = (() => {
              if (!ev.project_id || isRecipientInvitation) return null
              if (ev.action === 'access_request.created') return `/projects/${ev.project_id}/settings`
              if (ev.action.startsWith('abuse_report.')) return '/moderation'
              return `/projects/${ev.project_id}`
            })()

            const fileLinkTo = (() => {
              if (!ev.file_id || isRecipientInvitation) return null
              if (isFolder && ev.project_id) return `/projects/${ev.project_id}?folder=${ev.file_id}`
              return `/files/${ev.file_id}`
            })()

            return (
              <Box
                key={ev.id}
                sx={{
                  px: 2.25,
                  py: 1.5,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 1.5,
                  bgcolor: isUnread ? 'var(--md-surface)' : 'transparent',
                  borderBottom: idx < arr.length - 1 ? '1px solid var(--md-outline-variant)' : 'none',
                }}
              >
                <Box
                  sx={{
                    width: 8,
                    height: 8,
                    borderRadius: '50%',
                    bgcolor: isUnread ? 'var(--md-primary)' : 'var(--md-outline-variant)',
                    flexShrink: 0,
                  }}
                />
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                    {ev.actor_username && (
                      <Chip
                        size="small"
                        label={`@${ev.actor_username}`}
                        sx={{
                          height: 22,
                          borderRadius: '11px',
                          fontSize: '0.73rem',
                          bgcolor: 'var(--md-surface-container)',
                          color: 'var(--md-on-surface)',
                        }}
                      />
                    )}
                    <Typography sx={{ fontSize: '0.855rem', fontWeight: isUnread ? 600 : 500 }}>
                      {resolveInboxActionLabel(ev, me?.id)}
                    </Typography>
                    {fileLabel && fileLinkTo && (
                      <Typography
                        component={RouterLink}
                        to={fileLinkTo}
                        sx={{
                          fontSize: '0.82rem',
                          fontWeight: 500,
                          color: 'var(--md-primary)',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline' },
                        }}
                      >
                        {isFolder ? `папка «${fileLabel}»` : `файл «${fileLabel}»`}
                      </Typography>
                    )}
                    {fileLabel && !fileLinkTo && (
                      <Chip
                        size="small"
                        variant="outlined"
                        label={fileLabel}
                        sx={{
                          height: 22,
                          borderRadius: '11px',
                          fontSize: '0.75rem',
                          fontWeight: 500,
                          borderColor: 'var(--md-outline)',
                          color: 'var(--md-on-surface)',
                        }}
                      />
                    )}
                    {projectLabel && projectLinkTo && (
                      <Typography
                        component={RouterLink}
                        to={projectLinkTo}
                        sx={{
                          fontSize: '0.82rem',
                          color: 'var(--md-primary)',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline' },
                        }}
                      >
                        {fileLabel ? `в проекте «${projectLabel}»` : `проект «${projectLabel}»`}
                      </Typography>
                    )}
                    {projectLabel && !projectLinkTo && (
                      <Chip
                        size="small"
                        variant="outlined"
                        label={projectLabel}
                        sx={{
                          height: 22,
                          borderRadius: '11px',
                          fontSize: '0.75rem',
                          fontWeight: 500,
                          borderColor: 'var(--md-outline)',
                          color: 'var(--md-on-surface)',
                        }}
                      />
                    )}
                  </Box>
                  {detailLine && (
                    <Typography
                      sx={{
                        fontSize: '0.77rem',
                        color: 'var(--md-on-surface-muted)',
                        mt: 0.35,
                        wordBreak: 'break-word',
                      }}
                    >
                      {detailLine}
                    </Typography>
                  )}
                </Box>

                {pendingInv && (
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexShrink: 0 }}>
                    <Button
                      size="small"
                      variant="contained"
                      startIcon={<CheckRoundedIcon sx={{ fontSize: 15 }} />}
                      disabled={acceptInvitation.isPending || declineInvitation.isPending}
                      onClick={() => acceptInvitation.mutate(pendingInv)}
                    >
                      Принять
                    </Button>
                    <Button
                      size="small"
                      variant="outlined"
                      color="inherit"
                      startIcon={<CloseRoundedIcon sx={{ fontSize: 15 }} />}
                      disabled={acceptInvitation.isPending || declineInvitation.isPending}
                      onClick={() => declineInvitation.mutate(pendingInv)}
                    >
                      Отклонить
                    </Button>
                  </Box>
                )}

                {pendingTr && (
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexShrink: 0 }}>
                    <Button
                      size="small"
                      variant="contained"
                      startIcon={<CheckRoundedIcon sx={{ fontSize: 15 }} />}
                      disabled={acceptTransfer.isPending || declineTransfer.isPending}
                      onClick={() => acceptTransfer.mutate(pendingTr)}
                    >
                      Принять
                    </Button>
                    <Button
                      size="small"
                      variant="outlined"
                      color="inherit"
                      startIcon={<CloseRoundedIcon sx={{ fontSize: 15 }} />}
                      disabled={acceptTransfer.isPending || declineTransfer.isPending}
                      onClick={() => declineTransfer.mutate(pendingTr)}
                    >
                      Отклонить
                    </Button>
                  </Box>
                )}

                <Typography
                  sx={{
                    fontSize: '0.75rem',
                    color: 'var(--md-on-surface-muted)',
                    whiteSpace: 'nowrap',
                    flexShrink: 0,
                  }}
                >
                  {formatRelative(ev.created_at)}
                </Typography>
              </Box>
            )
          })}
        </Box>
      )}
    </Box>
  )
}
