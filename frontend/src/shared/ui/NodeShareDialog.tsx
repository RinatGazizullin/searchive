import { useEffect, useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  IconButton,
  MenuItem,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import ContentCopyOutlinedIcon from '@mui/icons-material/ContentCopyOutlined'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import PersonAddAlt1OutlinedIcon from '@mui/icons-material/PersonAddAlt1Outlined'
import MailOutlineIcon from '@mui/icons-material/MailOutline'
import { useNavigate } from 'react-router'
import { collabApi, nodesApi, projectsApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { UserCell } from '@/shared/ui/users'
import { UserPicker } from '@/shared/ui/UserPicker'
import { M3MorphLoader } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatDateTime } from '@/shared/lib/format'
import { ROLE_LABELS } from '@/shared/lib/labels'
import type { NodeType, ProjectType, RoleType, UserDirectoryItem } from '@/shared/api/types'

const NODE_ROLES: RoleType[] = ['viewer', 'comment', 'redactor']

type ShareMode = 'direct' | 'invite'

export interface NodeShareDialogProps {
  open: boolean
  onClose: () => void
  projectId: number
  projectType?: ProjectType
  node: {
    id: number
    name: string
    node_type: NodeType
  } | null
  canManageAccess: boolean
}

export function NodeShareDialog({
  open,
  onClose,
  projectId,
  projectType,
  node,
  canManageAccess,
}: NodeShareDialogProps) {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const me = useAuthStore((s) => s.user)

  const [mode, setMode] = useState<ShareMode>('direct')
  const [selectedUser, setSelectedUser] = useState<UserDirectoryItem | null>(null)
  const [selectedRole, setSelectedRole] = useState<RoleType>('viewer')
  const [userError, setUserError] = useState<string | null>(null)

  useEffect(() => {
    if (open) {
      setMode('direct')
      setSelectedUser(null)
      setSelectedRole('viewer')
      setUserError(null)
    }
  }, [open, node?.id])

  const projectQuery = useQuery({
    queryKey: ['project', projectId],
    queryFn: () => projectsApi.get(projectId),
    enabled: open && canManageAccess && projectId > 0,
    staleTime: 60_000,
  })

  const rolesQuery = useQuery({
    queryKey: ['node-roles', node?.id],
    queryFn: () => nodesApi.listRoles(node!.id),
    enabled: open && canManageAccess && Boolean(node),
  })

  const invitationsQuery = useQuery({
    queryKey: ['project-invitations', projectId],
    queryFn: () => collabApi.listProjectInvitations(projectId),
    enabled: open && canManageAccess && Boolean(node) && projectId > 0,
  })

  const invalidate = () => {
    if (node) void queryClient.invalidateQueries({ queryKey: ['node-roles', node.id] })
    void queryClient.invalidateQueries({ queryKey: ['project-invitations', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['shared-nodes'] })
  }

  const upsertRole = useMutation({
    mutationFn: ({ userId, role }: { userId: number; role: RoleType }) =>
      nodesApi.upsertRole(node!.id, userId, role),
    onSuccess: (_, vars) => {
      invalidate()
      if (selectedUser?.id === vars.userId) {
        setSelectedUser(null)
        setUserError(null)
      }
      toast('Доступ к элементу обновлён')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const deleteRole = useMutation({
    mutationFn: (userId: number) => nodesApi.deleteRole(node!.id, userId),
    onSuccess: () => {
      invalidate()
      toast('Доступ отозван')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const createInvitation = useMutation({
    mutationFn: (inviteeId: number) =>
      collabApi.createInvitation(projectId, {
        node_id: node!.id,
        invitee_id: inviteeId,
        role: selectedRole,
      }),
    onSuccess: () => {
      invalidate()
      setSelectedUser(null)
      setUserError(null)
      toast('Приглашение отправлено')
    },
  })

  const revokeInvitation = useMutation({
    mutationFn: (invitationId: number) => collabApi.revokeInvitation(invitationId),
    onSuccess: () => {
      invalidate()
      toast('Приглашение отозвано')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const nodeRoles = rolesQuery.data ?? []
  const pendingNodeInvitations = useMemo(
    () => (invitationsQuery.data ?? []).filter((inv) => inv.node_id === node?.id && inv.status === 'pending'),
    [invitationsQuery.data, node?.id],
  )

  const excludeIds = useMemo(() => {
    const ids = new Set<number>()
    if (projectQuery.data?.owner_id) ids.add(projectQuery.data.owner_id)
    if (me?.id) ids.add(me.id)
    if (mode === 'direct') {
      for (const r of nodeRoles) ids.add(r.user_id)
    } else {
      for (const inv of pendingNodeInvitations) ids.add(inv.invitee_id)
    }
    return Array.from(ids)
  }, [me?.id, mode, nodeRoles, pendingNodeInvitations, projectQuery.data?.owner_id])

  if (!node) return null

  const shareUrl =
    node.node_type === 'file'
      ? `${window.location.origin}/files/${node.id}`
      : `${window.location.origin}/projects/${projectId}?folder=${node.id}`

  const resolvedProjectType = projectType ?? projectQuery.data?.project_type
  const isFolder = node.node_type === 'folder'

  const handleGrantSubmit = () => {
    if (!selectedUser) {
      setUserError('Выберите пользователя из списка')
      return
    }
    setUserError(null)
    if (mode === 'direct') {
      upsertRole.mutate({ userId: selectedUser.id, role: selectedRole })
    } else {
      createInvitation.mutate(selectedUser.id)
    }
  }

  const actionError =
    mode === 'direct'
      ? upsertRole.isError
        ? errorMessage(upsertRole.error)
        : null
      : createInvitation.isError
        ? errorMessage(createInvitation.error)
        : null

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle sx={{ pb: 0.75 }}>
        <Typography component="span" sx={{ fontSize: '1.15rem', fontWeight: 600, display: 'block' }}>
          {isFolder ? 'Доступ к папке' : 'Доступ к файлу'}
        </Typography>
        <Typography
          sx={{ fontSize: '0.8rem', fontWeight: 400, color: 'var(--md-on-surface-muted)', mt: 0.25 }}
          noWrap
          title={node.name}
        >
          {node.name}
        </Typography>
      </DialogTitle>
      <DialogContent sx={{ pt: '8px !important', display: 'flex', flexDirection: 'column', gap: 2 }}>
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
          <Typography sx={{ fontSize: '0.83rem', color: 'var(--md-on-surface-variant)' }}>
            {resolvedProjectType === 'public'
              ? canManageAccess
                ? 'Проект публичный, поэтому ссылка открыта всем для чтения. Ниже можно выдать расширенные права на этот элемент.'
                : 'Проект публичный, поэтому ссылка открыта всем для чтения.'
              : isFolder && canManageAccess
                ? 'Права, выданные на папку, автоматически действуют на все вложенные файлы и подпапки.'
                : 'Скопируйте прямую ссылку, чтобы пользователи без доступа смогли отправить заявку на открытие.'}
          </Typography>
          <Box
            sx={{
              display: 'flex',
              alignItems: 'center',
              gap: 1,
              p: 1.15,
              borderRadius: '12px',
              bgcolor: 'var(--md-surface-dim)',
              border: '1px solid var(--md-outline-variant)',
            }}
          >
            <Typography
              sx={{
                fontSize: '0.78rem',
                flex: 1,
                color: 'var(--md-on-surface-variant)',
                fontFamily: '"JetBrains Mono", monospace',
              }}
              noWrap
            >
              {shareUrl}
            </Typography>
            <Button
              size="small"
              variant="contained"
              startIcon={<ContentCopyOutlinedIcon sx={{ fontSize: 15 }} />}
              onClick={() => {
                void navigator.clipboard?.writeText(shareUrl)
                toast('Ссылка скопирована')
              }}
              sx={{ flexShrink: 0 }}
            >
              Копировать
            </Button>
          </Box>
        </Box>

        {canManageAccess && (
          <>
            <Divider />

            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1, flexWrap: 'wrap' }}>
                <Typography sx={{ fontSize: '0.86rem', fontWeight: 600 }}>
                  Поделиться {isFolder ? 'папкой' : 'файлом'}
                </Typography>
                <Box
                  sx={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    p: '3px',
                    borderRadius: '14px',
                    bgcolor: 'var(--md-surface-container-low)',
                    border: '1px solid var(--md-outline-variant)',
                  }}
                >
                  {(
                    [
                      { id: 'direct', label: 'Выдать сразу' },
                      { id: 'invite', label: 'Пригласить' },
                    ] as const
                  ).map((opt) => {
                    const active = mode === opt.id
                    return (
                      <ButtonBase
                        key={opt.id}
                        onClick={() => {
                          setMode(opt.id)
                          setUserError(null)
                        }}
                        sx={{
                          height: 26,
                          px: 1.25,
                          borderRadius: '11px',
                          fontSize: '0.74rem',
                          fontWeight: 500,
                          bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                          color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                          transition: 'background-color 150ms ease, color 150ms ease',
                        }}
                      >
                        {opt.label}
                      </ButtonBase>
                    )
                  })}
                </Box>
              </Box>

              {actionError && <Alert severity="error">{actionError}</Alert>}

              <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1, flexWrap: 'wrap' }}>
                <Box sx={{ flex: '1 1 220px', minWidth: 200 }}>
                  <UserPicker
                    size="small"
                    label="Логин или имя пользователя"
                    value={selectedUser}
                    onChange={(u) => {
                      setSelectedUser(u)
                      if (userError) setUserError(null)
                    }}
                    excludeIds={excludeIds}
                    error={userError}
                  />
                </Box>
                <TextField
                  select
                  size="small"
                  label="Роль"
                  value={selectedRole}
                  onChange={(e) => setSelectedRole(e.target.value as RoleType)}
                  sx={{ minWidth: 148 }}
                >
                  {NODE_ROLES.map((r) => (
                    <MenuItem key={r} value={r}>
                      {ROLE_LABELS[r]}
                    </MenuItem>
                  ))}
                </TextField>
                <Button
                  variant="contained"
                  disabled={upsertRole.isPending || createInvitation.isPending}
                  startIcon={
                    mode === 'direct' ? (
                      <PersonAddAlt1OutlinedIcon sx={{ fontSize: 17 }} />
                    ) : (
                      <MailOutlineIcon sx={{ fontSize: 17 }} />
                    )
                  }
                  onClick={handleGrantSubmit}
                  sx={{ height: 40, flexShrink: 0 }}
                >
                  {mode === 'direct' ? 'Выдать' : 'Отправить'}
                </Button>
              </Box>

              <Typography sx={{ fontSize: '0.74rem', color: 'var(--md-on-surface-muted)' }}>
                {mode === 'direct'
                  ? 'Пользователь сразу получит доступ, и элемент появится у него в разделе «Доступные мне».'
                  : 'Пользователю придёт приглашение, доступ откроется после его подтверждения.'}
              </Typography>
            </Box>

            <Divider />

            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
              <Typography sx={{ fontSize: '0.84rem', fontWeight: 600 }}>
                Индивидуальный доступ {nodeRoles.length > 0 ? `(${nodeRoles.length})` : ''}
              </Typography>

              {rolesQuery.isLoading ? (
                <Box sx={{ py: 2, display: 'grid', placeItems: 'center' }}>
                  <M3MorphLoader size={20} contained />
                </Box>
              ) : rolesQuery.isError ? (
                <Alert severity="error">{errorMessage(rolesQuery.error)}</Alert>
              ) : nodeRoles.length === 0 ? (
                <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-muted)', py: 0.5 }}>
                  Отдельные права на этот элемент пока никому не выданы.
                </Typography>
              ) : (
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.85 }}>
                  {nodeRoles.map((nr) => (
                    <Box
                      key={nr.user_id}
                      sx={{
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        gap: 1.25,
                        px: 1.5,
                        py: 1,
                        borderRadius: '12px',
                        bgcolor: 'var(--md-surface-container-low)',
                        border: '1px solid var(--md-outline-variant)',
                      }}
                    >
                      <Box sx={{ minWidth: 0, flex: 1 }}>
                        <UserCell
                          user={{
                            id: nr.user_id,
                            username: nr.username ?? String(nr.user_id),
                            first_name: nr.first_name,
                            second_name: nr.second_name,
                          }}
                        />
                      </Box>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexShrink: 0 }}>
                        <TextField
                          select
                          size="small"
                          value={nr.role_type}
                          disabled={upsertRole.isPending}
                          onChange={(e) =>
                            upsertRole.mutate({ userId: nr.user_id, role: e.target.value as RoleType })
                          }
                          sx={{ minWidth: 142 }}
                        >
                          {NODE_ROLES.map((r) => (
                            <MenuItem key={r} value={r}>
                              {ROLE_LABELS[r]}
                            </MenuItem>
                          ))}
                        </TextField>
                        <Tooltip title="Отозвать доступ">
                          <IconButton
                            size="small"
                            color="error"
                            disabled={deleteRole.isPending}
                            onClick={() => deleteRole.mutate(nr.user_id)}
                            aria-label="Отозвать доступ"
                          >
                            <DeleteOutlineIcon fontSize="small" />
                          </IconButton>
                        </Tooltip>
                      </Box>
                    </Box>
                  ))}
                </Box>
              )}
            </Box>

            {pendingNodeInvitations.length > 0 && (
              <>
                <Divider />
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                  <Typography sx={{ fontSize: '0.84rem', fontWeight: 600 }}>
                    Ожидают подтверждения ({pendingNodeInvitations.length})
                  </Typography>
                  {pendingNodeInvitations.map((inv) => (
                    <Box
                      key={inv.id}
                      sx={{
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        gap: 1.25,
                        px: 1.5,
                        py: 1,
                        borderRadius: '12px',
                        bgcolor: 'var(--md-surface-dim)',
                        border: '1px solid var(--md-outline-variant)',
                      }}
                    >
                      <Box sx={{ minWidth: 0, flex: 1 }}>
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                          <Typography sx={{ fontSize: '0.84rem', fontWeight: 500 }}>
                            @{inv.invitee_username}
                          </Typography>
                          <Chip
                            size="small"
                            label={ROLE_LABELS[inv.role]}
                            sx={{
                              height: 22,
                              fontSize: '0.72rem',
                              bgcolor: 'var(--md-secondary-container)',
                              color: 'var(--md-on-secondary-container)',
                            }}
                          />
                        </Box>
                        <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
                          Действует до {formatDateTime(inv.expires_at)}
                        </Typography>
                      </Box>
                      <Button
                        size="small"
                        color="error"
                        disabled={revokeInvitation.isPending}
                        onClick={() => revokeInvitation.mutate(inv.id)}
                      >
                        Отозвать
                      </Button>
                    </Box>
                  ))}
                </Box>
              </>
            )}
          </>
        )}
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2.5 }}>
        {canManageAccess && (
          <Button
            onClick={() => {
              onClose()
              navigate(`/projects/${projectId}/settings`)
            }}
          >
            Участники проекта
          </Button>
        )}
        <Button onClick={onClose} color="inherit">
          Готово
        </Button>
      </DialogActions>
    </Dialog>
  )
}
