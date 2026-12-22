import { useState } from 'react'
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
  List,
  ListItem,
  ListItemText,
  MenuItem,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import { useNavigate, useParams } from 'react-router'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import AddIcon from '@mui/icons-material/Add'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import CheckIcon from '@mui/icons-material/Check'
import CloseIcon from '@mui/icons-material/Close'
import PeopleOutlineIcon from '@mui/icons-material/PeopleOutline'
import { collabApi, projectsApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { UserCell } from '@/shared/ui/users'
import { UserPicker } from '@/shared/ui/UserPicker'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { ProjectAccessSelector } from '@/shared/ui/ProjectAccessSelector'
import { useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatDateTime } from '@/shared/lib/format'
import {
  INVITATION_STATUS_LABELS,
  REQUEST_STATUS_LABELS,
  ROLE_LABELS,
  TRANSFER_STATUS_LABELS,
} from '@/shared/lib/labels'
import type { NodeType, ProjectType, RoleType, UserDirectoryItem } from '@/shared/api/types'

const ROLES: RoleType[] = ['viewer', 'comment', 'redactor', 'admin']
const NODE_ROLES: RoleType[] = ['viewer', 'comment', 'redactor']

type SettingsTab = 'members' | 'invitations' | 'requests' | 'transfers' | 'general'

export default function ProjectSettingsPage() {
  const { projectId: projectIdParam } = useParams()
  const projectId = Number(projectIdParam)
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const [tab, setTab] = useState<SettingsTab>('members')
  const [inviteOpen, setInviteOpen] = useState(false)
  const [inviteUser, setInviteUser] = useState<UserDirectoryItem | null>(null)
  const [inviteError, setInviteError] = useState<string | null>(null)
  const [inviteRole, setInviteRole] = useState<RoleType>('viewer')
  const [transferUser, setTransferUser] = useState<UserDirectoryItem | null>(null)
  const [transferError, setTransferError] = useState<string | null>(null)
  const [approveTarget, setApproveTarget] = useState<{
    id: number
    username: string
    nodeId: number | null
    nodeName: string | null
    nodeType: NodeType | null
  } | null>(null)
  const [approveRole, setApproveRole] = useState<RoleType>('viewer')
  const [removeMemberTarget, setRemoveMemberTarget] = useState<{ id: number; username: string } | null>(null)
  const [revokeTransferTarget, setRevokeTransferTarget] = useState<number | null>(null)
  const [deleteOpen, setDeleteOpen] = useState(false)

  const tabGlideRef = useTabGlide(tab, 'underline')

  const projectQuery = useQuery({ queryKey: ['project', projectId], queryFn: () => projectsApi.get(projectId) })
  const membersQuery = useQuery({ queryKey: ['members', projectId], queryFn: () => projectsApi.listMembers(projectId) })
  const invitationsQuery = useQuery({
    queryKey: ['project-invitations', projectId],
    queryFn: () => collabApi.listProjectInvitations(projectId),
  })
  const requestsQuery = useQuery({
    queryKey: ['project-requests', projectId],
    queryFn: () => collabApi.listProjectAccessRequests(projectId),
  })
  const transfersQuery = useQuery({
    queryKey: ['project-transfers', projectId],
    queryFn: () => projectsApi.listIncomingTransfers(),
  })

  const me = useAuthStore((s) => s.user)
  const isOwner = projectQuery.data?.owner_id === me?.id

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ['members', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['project-invitations', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['project-requests', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['project-transfers', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['projects'] })
    void queryClient.invalidateQueries({ queryKey: ['node-roles'] })
    void queryClient.invalidateQueries({ queryKey: ['shared-nodes'] })
  }

  const updateRole = useMutation({
    mutationFn: ({ userId, role }: { userId: number; role: RoleType }) =>
      projectsApi.updateMemberRole(projectId, userId, role),
    onSuccess: () => {
      invalidateAll()
      toast('Роль участника обновлена')
    },
  })
  const removeMember = useMutation({
    mutationFn: (userId: number) => projectsApi.removeMember(projectId, userId),
    onSuccess: () => {
      invalidateAll()
      setRemoveMemberTarget(null)
      toast('Участник исключён из проекта')
    },
  })
  const createInvitation = useMutation({
    mutationFn: (inviteeId: number) => collabApi.createInvitation(projectId, { invitee_id: inviteeId, role: inviteRole }),
    onSuccess: () => {
      invalidateAll()
      setInviteOpen(false)
      setInviteUser(null)
      setInviteError(null)
      toast('Приглашение отправлено')
    },
  })
  const revokeInvitation = useMutation({
    mutationFn: (id: number) => collabApi.revokeInvitation(id),
    onSuccess: () => {
      invalidateAll()
      toast('Приглашение отозвано')
    },
  })
  const approveRequest = useMutation({
    mutationFn: ({ id, role }: { id: number; role: RoleType }) => collabApi.approveAccessRequest(id, role),
    onSuccess: () => {
      invalidateAll()
      setApproveTarget(null)
      toast('Заявка одобрена')
    },
  })
  const declineRequest = useMutation({
    mutationFn: (id: number) => collabApi.declineAccessRequest(id),
    onSuccess: () => {
      invalidateAll()
      toast('Заявка отклонена')
    },
  })
  const createTransfer = useMutation({
    mutationFn: (toUserId: number) => projectsApi.createTransfer(projectId, toUserId),
    onSuccess: () => {
      invalidateAll()
      setTransferUser(null)
      setTransferError(null)
      toast('Запрос на передачу владения отправлен')
    },
  })
  const revokeTransfer = useMutation({
    mutationFn: (id: number) => projectsApi.revokeTransfer(id),
    onSuccess: () => {
      invalidateAll()
      setRevokeTransferTarget(null)
      toast('Запрос передачи отозван')
    },
  })
  const deleteProject = useMutation({
    mutationFn: () => projectsApi.remove(projectId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      toast('Проект удалён')
      navigate('/')
    },
  })

  if (projectQuery.isLoading) return <LoadingState />
  if (projectQuery.isError || !projectQuery.data) {
    return <ErrorState message={errorMessage(projectQuery.error)} onRetry={() => void projectQuery.refetch()} />
  }

  const allMembers = membersQuery.data ?? []
  const otherMembers = allMembers.filter((m) => m.user_id !== me?.id)
  const pendingInvitations = (invitationsQuery.data ?? []).filter((i) => i.status === 'pending')
  const otherInvitations = (invitationsQuery.data ?? []).filter((i) => i.status !== 'pending')
  const pendingRequests = (requestsQuery.data ?? []).filter((r) => r.status === 'pending')
  const otherRequests = (requestsQuery.data ?? []).filter((r) => r.status !== 'pending')

  const tabs: Array<{ id: SettingsTab; label: string; count?: number }> = [
    { id: 'members', label: 'Участники', count: otherMembers.length },
    { id: 'invitations', label: 'Приглашения', count: pendingInvitations.length },
    { id: 'requests', label: 'Заявки', count: pendingRequests.length },
    { id: 'transfers', label: 'Владение' },
    { id: 'general', label: 'Общее' },
  ]

  const openInviteDialog = () => {
    setInviteUser(null)
    setInviteError(null)
    setInviteRole('viewer')
    setInviteOpen(true)
  }

  const submitInvite = () => {
    if (!inviteUser) {
      setInviteError('Выберите пользователя из списка')
      return
    }
    setInviteError(null)
    createInvitation.mutate(inviteUser.id)
  }

  const submitTransfer = () => {
    if (!transferUser) {
      setTransferError('Выберите пользователя-получателя')
      return
    }
    setTransferError(null)
    createTransfer.mutate(transferUser.id)
  }

  const existingMemberIds = allMembers.map((m) => m.user_id)

  return (
    <Box sx={{ width: '100%' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1.5,
          mb: 2.5,
          minHeight: 40,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, minWidth: 0 }}>
          <Tooltip title="Вернуться к проекту">
            <IconButton onClick={() => navigate(`/projects/${projectId}`)} aria-label="Назад к проекту">
              <ArrowBackIcon fontSize="small" />
            </IconButton>
          </Tooltip>
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.35rem',
              fontWeight: 500,
              letterSpacing: '-0.02em',
            }}
            noWrap
          >
            Настройки проекта «{projectQuery.data.name}»
          </Typography>
        </Box>
        <Button startIcon={<AddIcon />} variant="contained" onClick={openInviteDialog} sx={{ flexShrink: 0 }}>
          Пригласить
        </Button>
      </Box>

      <Box
        ref={tabGlideRef}
        sx={{
          position: 'relative',
          display: 'flex',
          alignItems: 'center',
          gap: 0.5,
          borderBottom: '1px solid var(--md-outline-variant)',
          mb: 2.5,
          overflowX: 'auto',
        }}
      >
        {tabs.map((item) => {
          const active = tab === item.id
          return (
            <ButtonBase
              key={item.id}
              data-glide-active={active ? 'true' : undefined}
              onClick={() => setTab(item.id)}
              sx={{
                position: 'relative',
                px: 2,
                py: 1.25,
                gap: 0.85,
                borderBottom: '3px solid',
                borderBottomColor: active ? 'var(--md-primary)' : 'transparent',
                color: active ? 'var(--md-primary)' : 'var(--md-on-surface-variant)',
                fontSize: '0.845rem',
                fontWeight: active ? 600 : 500,
                whiteSpace: 'nowrap',
                flexShrink: 0,
                transition: 'color 180ms ease',
                '&:hover': { color: 'var(--md-on-surface)' },
              }}
            >
              <span>{item.label}</span>
              {typeof item.count === 'number' && item.count > 0 && (
                <Box
                  component="span"
                  sx={{
                    minWidth: 20,
                    height: 20,
                    px: 0.75,
                    borderRadius: '10px',
                    fontSize: '0.7rem',
                    fontWeight: 600,
                    display: 'inline-grid',
                    placeItems: 'center',
                    bgcolor: active ? 'var(--md-primary-container)' : 'var(--md-surface-container)',
                    color: active ? 'var(--md-on-primary-container)' : 'var(--md-on-surface-variant)',
                  }}
                >
                  {item.count}
                </Box>
              )}
            </ButtonBase>
          )
        })}
      </Box>

      <Box key={tab} sx={{ animation: 'm3PaneIn 220ms cubic-bezier(0.2, 0, 0, 1)' }}>
        {tab === 'members' &&
          (otherMembers.length === 0 ? (
            <Box
              sx={{
                borderRadius: '18px',
                bgcolor: 'var(--md-surface-container-low)',
                border: '1px solid var(--md-outline-variant)',
              }}
            >
              <EmptyState
                icon={<PeopleOutlineIcon sx={{ fontSize: 28 }} />}
                title="В проекте пока никого нет"
                description="Кроме вас в этом пространстве нет других участников. Пригласите коллег по логину или имени."
                action={
                  <Button startIcon={<AddIcon />} variant="contained" onClick={openInviteDialog}>
                    Пригласить участника
                  </Button>
                }
              />
            </Box>
          ) : (
            <Box
              sx={{
                borderRadius: '18px',
                bgcolor: 'var(--md-surface-container-low)',
                border: '1px solid var(--md-outline-variant)',
                overflow: 'hidden',
              }}
            >
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Участник</TableCell>
                    <TableCell sx={{ width: 220 }}>Роль</TableCell>
                    <TableCell sx={{ width: 170 }}>В проекте с</TableCell>
                    <TableCell sx={{ width: 56 }} />
                  </TableRow>
                </TableHead>
                <TableBody>
                  {allMembers.map((m) => (
                    <TableRow key={m.user_id} hover>
                      <TableCell>
                        <UserCell
                          user={{
                            id: m.user_id,
                            username: m.username,
                            first_name: m.first_name,
                            second_name: m.second_name,
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        {isOwner && m.user_id !== me?.id && m.role_type !== 'admin' ? (
                          <TextField
                            select
                            size="small"
                            value={m.role_type}
                            onChange={(e) => updateRole.mutate({ userId: m.user_id, role: e.target.value as RoleType })}
                            sx={{ minWidth: 175 }}
                          >
                            {ROLES.map((r) => (
                              <MenuItem key={r} value={r}>
                                {ROLE_LABELS[r]}
                              </MenuItem>
                            ))}
                          </TextField>
                        ) : (
                          <Chip
                            size="small"
                            label={ROLE_LABELS[m.role_type]}
                            sx={{
                              bgcolor: 'var(--md-secondary-container)',
                              color: 'var(--md-on-secondary-container)',
                              fontSize: '0.75rem',
                            }}
                          />
                        )}
                      </TableCell>
                      <TableCell sx={{ color: 'var(--md-on-surface-variant)', fontSize: '0.82rem' }}>
                        {formatDateTime(m.joined_at)}
                      </TableCell>
                      <TableCell align="right">
                        {isOwner && m.user_id !== me?.id && (
                          <Tooltip title="Исключить участника">
                            <IconButton
                              size="small"
                              color="error"
                              onClick={() => setRemoveMemberTarget({ id: m.user_id, username: m.username })}
                            >
                              <DeleteOutlineIcon fontSize="small" />
                            </IconButton>
                          </Tooltip>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Box>
          ))}

        {tab === 'invitations' && (
          <Box
            sx={{
              borderRadius: '18px',
              bgcolor: 'var(--md-surface-container-low)',
              border: '1px solid var(--md-outline-variant)',
              overflow: 'hidden',
            }}
          >
            <List dense disablePadding>
              {pendingInvitations.map((inv) => (
                <ListItem
                  key={inv.id}
                  divider
                  sx={{ py: 1.25, px: 2 }}
                  secondaryAction={
                    <Button size="small" color="error" onClick={() => revokeInvitation.mutate(inv.id)}>
                      Отозвать
                    </Button>
                  }
                >
                  <ListItemText
                    primary={`@${inv.invitee_username} — ${ROLE_LABELS[inv.role]}`}
                    secondary={`${inv.node_name ? `${inv.node_type === 'folder' ? 'Папка' : 'Файл'} «${inv.node_name}»` : 'Весь проект'} · создано ${formatDateTime(inv.created_at)} · действует до ${formatDateTime(inv.expires_at)}`}
                  />
                </ListItem>
              ))}
              {pendingInvitations.length === 0 && (
                <ListItem sx={{ py: 3, px: 2 }}>
                  <ListItemText
                    primary="Активных приглашений нет"
                    primaryTypographyProps={{ color: 'text.secondary', fontSize: '0.85rem' }}
                  />
                </ListItem>
              )}
              {otherInvitations.map((inv) => (
                <ListItem key={inv.id} divider sx={{ py: 1.15, px: 2, opacity: 0.65 }}>
                  <ListItemText
                    primary={`@${inv.invitee_username} — ${ROLE_LABELS[inv.role]}`}
                    secondary={`${inv.node_name ? `${inv.node_type === 'folder' ? 'Папка' : 'Файл'} «${inv.node_name}» · ` : ''}${INVITATION_STATUS_LABELS[inv.status]} · ${formatDateTime(inv.created_at)}`}
                  />
                </ListItem>
              ))}
            </List>
          </Box>
        )}

        {tab === 'requests' && (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
            <Box
              sx={{
                borderRadius: '18px',
                bgcolor: 'var(--md-surface-container-low)',
                border: '1px solid var(--md-outline-variant)',
                overflow: 'hidden',
              }}
            >
              <List dense disablePadding>
                {pendingRequests.map((req) => (
                  <ListItem
                    key={req.id}
                    divider
                    sx={{ py: 1.25, px: 2 }}
                    secondaryAction={
                      <Box sx={{ display: 'flex', gap: 1 }}>
                        <Button
                          size="small"
                          variant="contained"
                          startIcon={<CheckIcon />}
                          onClick={() => {
                            setApproveTarget({
                              id: req.id,
                              username: req.requester_username,
                              nodeId: req.node_id ?? null,
                              nodeName: req.node_name ?? null,
                              nodeType: req.node_type ?? null,
                            })
                            setApproveRole('viewer')
                          }}
                          sx={{
                            bgcolor: 'var(--md-ok-container)',
                            color: 'var(--md-on-ok-container)',
                            '&:hover': { bgcolor: 'var(--md-ok-container)', filter: 'brightness(0.95)' },
                          }}
                        >
                          Одобрить
                        </Button>
                        <Button
                          size="small"
                          color="error"
                          startIcon={<CloseIcon />}
                          onClick={() => declineRequest.mutate(req.id)}
                        >
                          Отклонить
                        </Button>
                      </Box>
                    }
                  >
                    <ListItemText
                      primary={`@${req.requester_username}`}
                      secondary={
                        <>
                          {formatDateTime(req.created_at)}
                          {req.node_name
                            ? ` · ${req.node_type === 'folder' ? 'папка' : 'файл'} «${req.node_name}»`
                            : ' · доступ ко всему проекту'}
                          {req.message ? ` · ${req.message}` : ''}
                        </>
                      }
                    />
                  </ListItem>
                ))}
                {pendingRequests.length === 0 && (
                  <ListItem sx={{ py: 3, px: 2 }}>
                    <ListItemText
                      primary="Заявок на доступ нет"
                      primaryTypographyProps={{ color: 'text.secondary', fontSize: '0.85rem' }}
                    />
                  </ListItem>
                )}
              </List>
            </Box>
            {otherRequests.length > 0 && (
              <Box
                sx={{
                  borderRadius: '18px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                  overflow: 'hidden',
                }}
              >
                <List dense disablePadding>
                  {otherRequests.map((req) => (
                    <ListItem key={req.id} divider sx={{ py: 1.15, px: 2, opacity: 0.65 }}>
                      <ListItemText
                        primary={`@${req.requester_username}`}
                        secondary={`${REQUEST_STATUS_LABELS[req.status]}${req.granted_role ? ` · роль ${ROLE_LABELS[req.granted_role]}` : ''} · ${formatDateTime(req.reviewed_at)}`}
                      />
                    </ListItem>
                  ))}
                </List>
              </Box>
            )}
          </Box>
        )}

        {tab === 'transfers' && (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
            <Alert severity="info">
              Передача владения проектом другому пользователю требует подтверждения получателя. Квота нового владельца
              проверяется при принятии.
            </Alert>
            <Box
              sx={{
                p: 2.5,
                borderRadius: '18px',
                bgcolor: 'var(--md-surface-container-low)',
                border: '1px solid var(--md-outline-variant)',
              }}
            >
              <Typography sx={{ fontSize: '0.9rem', fontWeight: 600, mb: 1.5 }}>Передать владение</Typography>
              {createTransfer.isError && (
                <Alert severity="error" sx={{ mb: 1.5 }}>
                  {errorMessage(createTransfer.error)}
                </Alert>
              )}
              <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1.25, flexWrap: 'wrap' }}>
                <Box sx={{ width: { xs: '100%', sm: 340 } }}>
                  <UserPicker
                    size="small"
                    label="Получатель (логин или имя)"
                    value={transferUser}
                    onChange={(u) => {
                      setTransferUser(u)
                      if (transferError) setTransferError(null)
                    }}
                    excludeIds={me ? [me.id] : []}
                    error={transferError}
                  />
                </Box>
                <Button
                  variant="contained"
                  disabled={createTransfer.isPending}
                  onClick={submitTransfer}
                  sx={{ mt: 0.25 }}
                >
                  Отправить запрос
                </Button>
              </Box>
            </Box>
            <Box
              sx={{
                borderRadius: '18px',
                bgcolor: 'var(--md-surface-container-low)',
                border: '1px solid var(--md-outline-variant)',
                overflow: 'hidden',
              }}
            >
              <List dense disablePadding>
                {(transfersQuery.data ?? []).map((t) => (
                  <ListItem
                    key={t.id}
                    divider
                    sx={{ py: 1.25, px: 2 }}
                    secondaryAction={
                      t.status === 'pending' && isOwner ? (
                        <Button size="small" color="warning" onClick={() => setRevokeTransferTarget(t.id)}>
                          Отозвать
                        </Button>
                      ) : undefined
                    }
                  >
                    <ListItemText
                      primary={`@${t.from_username ?? t.from_user_id} → @${t.to_user_id}`}
                      secondary={`${TRANSFER_STATUS_LABELS[t.status]} · создан ${formatDateTime(t.created_at)} · действует до ${formatDateTime(t.expires_at)}`}
                    />
                  </ListItem>
                ))}
                {(transfersQuery.data ?? []).length === 0 && (
                  <ListItem sx={{ py: 3, px: 2 }}>
                    <ListItemText
                      primary="Запросов на передачу нет"
                      primaryTypographyProps={{ color: 'text.secondary', fontSize: '0.85rem' }}
                    />
                  </ListItem>
                )}
              </List>
            </Box>
          </Box>
        )}

        {tab === 'general' && (
          <Box
            sx={{
              p: 3,
              borderRadius: '18px',
              bgcolor: 'var(--md-surface-container-low)',
              border: '1px solid var(--md-outline-variant)',
            }}
          >
            <GeneralSettings projectId={projectId} />
            <Divider sx={{ my: 3 }} />
            <Box
              sx={{
                p: 2.25,
                borderRadius: '14px',
                bgcolor: 'var(--md-error-container)',
                color: 'var(--md-on-error-container)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 2,
                flexWrap: 'wrap',
              }}
            >
              <Box sx={{ minWidth: 0, flex: 1 }}>
                <Typography sx={{ fontSize: '0.94rem', fontWeight: 600 }}>Опасная зона</Typography>
                <Typography sx={{ fontSize: '0.8125rem', opacity: 0.9, mt: 0.35 }}>
                  Удаление проекта необратимо: будут удалены все файлы, версии и комментарии.
                </Typography>
              </Box>
              <Button
                variant="contained"
                startIcon={<DeleteOutlineIcon />}
                onClick={() => setDeleteOpen(true)}
                sx={{
                  bgcolor: 'var(--md-error)',
                  color: (theme) => (theme.palette.mode === 'dark' ? '#410E0B' : '#FFFFFF'),
                  '&:hover': { bgcolor: 'var(--md-error)', filter: 'brightness(0.92)' },
                }}
              >
                Удалить проект
              </Button>
            </Box>
          </Box>
        )}
      </Box>

      <Dialog
        open={inviteOpen}
        onClose={() => {
          setInviteOpen(false)
          setInviteError(null)
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Пригласить участника</DialogTitle>
        <DialogContent sx={{ pt: '12px !important', display: 'flex', flexDirection: 'column', gap: 2 }}>
          {createInvitation.isError && <Alert severity="error">{errorMessage(createInvitation.error)}</Alert>}
          <UserPicker
            label="Логин или имя пользователя"
            value={inviteUser}
            onChange={(u) => {
              setInviteUser(u)
              if (inviteError) setInviteError(null)
            }}
            excludeIds={existingMemberIds}
            error={inviteError}
            autoFocus
          />
          <TextField select label="Роль" value={inviteRole} onChange={(e) => setInviteRole(e.target.value as RoleType)}>
            {ROLES.map((r) => (
              <MenuItem key={r} value={r}>
                {ROLE_LABELS[r]}
              </MenuItem>
            ))}
          </TextField>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button
            onClick={() => {
              setInviteOpen(false)
              setInviteError(null)
            }}
            color="inherit"
          >
            Отмена
          </Button>
          <Button variant="contained" disabled={createInvitation.isPending} onClick={submitInvite}>
            Пригласить
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={Boolean(approveTarget)} onClose={() => setApproveTarget(null)} maxWidth="xs" fullWidth>
        <DialogTitle>Одобрить заявку @{approveTarget?.username}</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          <Typography sx={{ fontSize: '0.82rem', color: 'var(--md-on-surface-variant)', mb: 1.5 }}>
            {approveTarget?.nodeId != null
              ? `Будет выдан доступ только к ${approveTarget.nodeType === 'folder' ? 'папке' : 'файлу'} «${approveTarget.nodeName ?? `#${approveTarget.nodeId}`}».`
              : 'Пользователь станет участником всего проекта.'}
          </Typography>
          {approveRequest.isError && (
            <Alert severity="error" sx={{ mb: 1.5 }}>
              {errorMessage(approveRequest.error)}
            </Alert>
          )}
          <TextField
            select
            label="Выдать роль"
            value={approveRole}
            onChange={(e) => setApproveRole(e.target.value as RoleType)}
            fullWidth
            sx={{ mt: 0.5 }}
          >
            {(approveTarget?.nodeId != null ? NODE_ROLES : ROLES).map((r) => (
              <MenuItem key={r} value={r}>
                {ROLE_LABELS[r]}
              </MenuItem>
            ))}
          </TextField>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button onClick={() => setApproveTarget(null)} color="inherit">
            Отмена
          </Button>
          <Button
            variant="contained"
            disabled={approveRequest.isPending}
            onClick={() => approveTarget && approveRequest.mutate({ id: approveTarget.id, role: approveRole })}
          >
            Одобрить
          </Button>
        </DialogActions>
      </Dialog>

      <ConfirmDialog
        open={Boolean(removeMemberTarget)}
        title="Исключить участника?"
        description={`Пользователь @${removeMemberTarget?.username ?? ''} потеряет доступ к проекту «${projectQuery.data.name}».`}
        confirmLabel="Исключить"
        busy={removeMember.isPending}
        onConfirm={() => removeMemberTarget && removeMember.mutate(removeMemberTarget.id)}
        onClose={() => setRemoveMemberTarget(null)}
      />

      <ConfirmDialog
        open={revokeTransferTarget !== null}
        title="Отозвать запрос передачи?"
        description="Получатель больше не сможет принять владение этим проектом по текущему запросу."
        confirmLabel="Отозвать"
        confirmColor="warning"
        busy={revokeTransfer.isPending}
        onConfirm={() => revokeTransferTarget !== null && revokeTransfer.mutate(revokeTransferTarget)}
        onClose={() => setRevokeTransferTarget(null)}
      />

      <ConfirmDialog
        open={deleteOpen}
        title="Удалить проект?"
        description={`Проект «${projectQuery.data.name}» и все его файлы будут удалены безвозвратно.`}
        confirmLabel="Удалить"
        busy={deleteProject.isPending}
        onConfirm={() => deleteProject.mutate()}
        onClose={() => setDeleteOpen(false)}
      />
    </Box>
  )
}

function GeneralSettings({ projectId }: { projectId: number }) {
  const queryClient = useQueryClient()
  const project = queryClient.getQueryData<{ name: string; description?: string | null; project_type: ProjectType }>([
    'project',
    projectId,
  ])
  const [name, setName] = useState(project?.name ?? '')
  const [nameError, setNameError] = useState<string | null>(null)
  const [description, setDescription] = useState(project?.description ?? '')
  const [projectType, setProjectType] = useState<ProjectType>(project?.project_type ?? 'private')

  const update = useMutation({
    mutationFn: () =>
      projectsApi.update(projectId, {
        name: name.trim(),
        update_description: true,
        description: description.trim() || null,
        project_type: projectType,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['project', projectId] })
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      toast('Настройки проекта сохранены')
    },
  })

  const submit = () => {
    if (!name.trim()) {
      setNameError('Введите название проекта')
      return
    }
    setNameError(null)
    update.mutate()
  }

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      {update.isError && <Alert severity="error">{errorMessage(update.error)}</Alert>}
      <TextField
        label="Название проекта"
        value={name}
        onChange={(e) => {
          setName(e.target.value)
          if (nameError) setNameError(null)
        }}
        error={Boolean(nameError)}
        helperText={nameError ?? undefined}
      />
      <TextField
        label="Описание"
        multiline
        minRows={2}
        value={description}
        onChange={(e) => setDescription(e.target.value)}
      />
      <ProjectAccessSelector value={projectType} onChange={setProjectType} />
      <Box>
        <Button variant="contained" disabled={update.isPending} onClick={submit}>
          Сохранить изменения
        </Button>
      </Box>
    </Box>
  )
}
