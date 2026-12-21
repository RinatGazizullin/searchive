import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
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
  Paper,
  Snackbar,
  Tab,
  Tabs,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useNavigate, useParams } from 'react-router'
import AddIcon from '@mui/icons-material/Add'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import CheckIcon from '@mui/icons-material/Check'
import CloseIcon from '@mui/icons-material/Close'
import { collabApi, projectsApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { ErrorState, LoadingState } from '@/shared/ui/states'
import { UserCell } from '@/shared/ui/users'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { ProjectAccessSelector } from '@/shared/ui/ProjectAccessSelector'
import { formatDateTime } from '@/shared/lib/format'
import { INVITATION_STATUS_LABELS, REQUEST_STATUS_LABELS, ROLE_LABELS, TRANSFER_STATUS_LABELS } from '@/shared/lib/labels'
import type { ProjectType, RoleType } from '@/shared/api/types'

const ROLES: RoleType[] = ['viewer', 'comment', 'redactor', 'admin']

export default function ProjectSettingsPage() {
  const { projectId: projectIdParam } = useParams()
  const projectId = Number(projectIdParam)
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const [tab, setTab] = useState<'members' | 'invitations' | 'requests' | 'transfers' | 'general'>('members')
  const [inviteOpen, setInviteOpen] = useState(false)
  const [inviteUserId, setInviteUserId] = useState('')
  const [inviteRole, setInviteRole] = useState<RoleType>('viewer')
  const [approveTarget, setApproveTarget] = useState<{ id: number; username: string } | null>(null)
  const [approveRole, setApproveRole] = useState<RoleType>('viewer')
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [snack, setSnack] = useState<string | null>(null)

  const projectQuery = useQuery({ queryKey: ['project', projectId], queryFn: () => projectsApi.get(projectId) })
  const membersQuery = useQuery({ queryKey: ['members', projectId], queryFn: () => projectsApi.listMembers(projectId) })
  const invitationsQuery = useQuery({ queryKey: ['project-invitations', projectId], queryFn: () => collabApi.listProjectInvitations(projectId) })
  const requestsQuery = useQuery({ queryKey: ['project-requests', projectId], queryFn: () => collabApi.listProjectAccessRequests(projectId) })
  const transfersQuery = useQuery({ queryKey: ['project-transfers', projectId], queryFn: () => projectsApi.listIncomingTransfers() })

  const me = useAuthStore((s) => s.user)
  const isOwner = projectQuery.data?.owner_id === me?.id

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ['members', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['project-invitations', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['project-requests', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['project-transfers', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['projects'] })
  }

  const updateRole = useMutation({
    mutationFn: ({ userId, role }: { userId: number; role: RoleType }) => projectsApi.updateMemberRole(projectId, userId, role),
    onSuccess: invalidateAll,
  })
  const removeMember = useMutation({
    mutationFn: (userId: number) => projectsApi.removeMember(projectId, userId),
    onSuccess: () => {
      invalidateAll()
      setSnack('Участник исключён')
    },
  })
  const createInvitation = useMutation({
    mutationFn: () => collabApi.createInvitation(projectId, { invitee_id: Number(inviteUserId), role: inviteRole }),
    onSuccess: () => {
      invalidateAll()
      setInviteOpen(false)
      setInviteUserId('')
      setSnack('Приглашение создано')
    },
  })
  const revokeInvitation = useMutation({
    mutationFn: (id: number) => collabApi.revokeInvitation(id),
    onSuccess: invalidateAll,
  })
  const approveRequest = useMutation({
    mutationFn: ({ id, role }: { id: number; role: RoleType }) => collabApi.approveAccessRequest(id, role),
    onSuccess: () => {
      invalidateAll()
      setApproveTarget(null)
      setSnack('Заявка одобрена')
    },
  })
  const declineRequest = useMutation({
    mutationFn: (id: number) => collabApi.declineAccessRequest(id),
    onSuccess: () => {
      invalidateAll()
      setSnack('Заявка отклонена')
    },
  })
  const createTransfer = useMutation({
    mutationFn: (toUserId: number) => projectsApi.createTransfer(projectId, toUserId),
    onSuccess: () => {
      invalidateAll()
      setSnack('Запрос на передачу владения отправлен')
    },
  })
  const revokeTransfer = useMutation({
    mutationFn: (id: number) => projectsApi.revokeTransfer(id),
    onSuccess: invalidateAll,
  })
  const deleteProject = useMutation({
    mutationFn: () => projectsApi.remove(projectId),
    onSuccess: () => navigate('/'),
  })

  if (projectQuery.isLoading) return <LoadingState />
  if (projectQuery.isError || !projectQuery.data) return <ErrorState message={errorMessage(projectQuery.error)} onRetry={() => void projectQuery.refetch()} />

  const pendingInvitations = (invitationsQuery.data ?? []).filter((i) => i.status === 'pending')
  const otherInvitations = (invitationsQuery.data ?? []).filter((i) => i.status !== 'pending')
  const pendingRequests = (requestsQuery.data ?? []).filter((r) => r.status === 'pending')
  const otherRequests = (requestsQuery.data ?? []).filter((r) => r.status !== 'pending')

  return (
    <Box>
      <Typography variant="h5" gutterBottom>
        Настройки проекта {projectQuery.data.name}
      </Typography>

      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 2 }}>
        <Tab value="members" label="Участники" />
        <Tab value="invitations" label={`Приглашения (${pendingInvitations.length})`} />
        <Tab value="requests" label={`Заявки (${pendingRequests.length})`} />
        <Tab value="transfers" label="Владение" />
        <Tab value="general" label="Общее" />
      </Tabs>

      {tab === 'members' && (
        <Paper>
          <Box sx={{ p: 2, display: 'flex', justifyContent: 'flex-end' }}>
            <Button startIcon={<AddIcon />} variant="contained" onClick={() => setInviteOpen(true)}>
              Пригласить
            </Button>
          </Box>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Участник</TableCell>
                <TableCell sx={{ width: 240 }}>Роль</TableCell>
                <TableCell sx={{ width: 160 }}>В проекте с</TableCell>
                <TableCell sx={{ width: 60 }} />
              </TableRow>
            </TableHead>
            <TableBody>
              {(membersQuery.data ?? []).map((m) => (
                <TableRow key={m.user_id} hover>
                  <TableCell>
                    <UserCell user={{ id: m.user_id, username: m.username, first_name: m.first_name, second_name: m.second_name }} />
                  </TableCell>
                  <TableCell>
                    {isOwner && m.role_type !== 'admin' ? (
                      <TextField
                        select
                        size="small"
                        value={m.role_type}
                        onChange={(e) => updateRole.mutate({ userId: m.user_id, role: e.target.value as RoleType })}
                        sx={{ minWidth: 180 }}
                      >
                        {ROLES.map((r) => (
                          <MenuItem key={r} value={r}>
                            {ROLE_LABELS[r]}
                          </MenuItem>
                        ))}
                      </TextField>
                    ) : (
                      <Chip size="small" label={ROLE_LABELS[m.role_type]} variant="outlined" />
                    )}
                  </TableCell>
                  <TableCell>{formatDateTime(m.joined_at)}</TableCell>
                  <TableCell>
                    {isOwner && (
                      <IconButton size="small" color="error" onClick={() => removeMember.mutate(m.user_id)}>
                        <DeleteOutlineIcon fontSize="small" />
                      </IconButton>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Paper>
      )}

      {tab === 'invitations' && (
        <Box>
          <Box sx={{ display: 'flex', justifyContent: 'flex-end', mb: 2 }}>
            <Button startIcon={<AddIcon />} variant="contained" onClick={() => setInviteOpen(true)}>
              Новое приглашение
            </Button>
          </Box>
          <Paper>
            <List dense>
              {pendingInvitations.map((inv) => (
                <ListItem
                  key={inv.id}
                  divider
                  secondaryAction={
                    <Button size="small" color="error" onClick={() => revokeInvitation.mutate(inv.id)}>
                      Отозвать
                    </Button>
                  }
                >
                  <ListItemText
                    primary={`@${inv.invitee_username} — ${ROLE_LABELS[inv.role]}`}
                    secondary={`Создано ${formatDateTime(inv.created_at)} · действует до ${formatDateTime(inv.expires_at)}`}
                  />
                </ListItem>
              ))}
              {pendingInvitations.length === 0 && (
                <ListItem>
                  <ListItemText primary="Активных приглашений нет" primaryTypographyProps={{ color: 'text.secondary' }} />
                </ListItem>
              )}
              {otherInvitations.map((inv) => (
                <ListItem key={inv.id} divider sx={{ opacity: 0.6 }}>
                  <ListItemText
                    primary={`@${inv.invitee_username} — ${ROLE_LABELS[inv.role]}`}
                    secondary={`${INVITATION_STATUS_LABELS[inv.status]} · ${formatDateTime(inv.created_at)}`}
                  />
                </ListItem>
              ))}
            </List>
          </Paper>
        </Box>
      )}

      {tab === 'requests' && (
        <Box>
          <Paper sx={{ mb: 2 }}>
            <List dense>
              {pendingRequests.map((req) => (
                <ListItem
                  key={req.id}
                  divider
                  secondaryAction={
                    <Box sx={{ display: 'flex', gap: 1 }}>
                      <Button
                        size="small"
                        variant="contained"
                        color="success"
                        startIcon={<CheckIcon />}
                        onClick={() => {
                          setApproveTarget({ id: req.id, username: req.requester_username })
                          setApproveRole('viewer')
                        }}
                      >
                        Одобрить
                      </Button>
                      <Button size="small" color="error" startIcon={<CloseIcon />} onClick={() => declineRequest.mutate(req.id)}>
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
                        {req.node_name ? ` · доступ к ${req.node_name}` : ' · доступ ко всему проекту'}
                        {req.message ? ` · ${req.message}` : ''}
                      </>
                    }
                  />
                </ListItem>
              ))}
              {pendingRequests.length === 0 && (
                <ListItem>
                  <ListItemText primary="Заявок на доступ нет" primaryTypographyProps={{ color: 'text.secondary' }} />
                </ListItem>
              )}
            </List>
          </Paper>
          {otherRequests.length > 0 && (
            <Paper>
              <List dense>
                {otherRequests.map((req) => (
                  <ListItem key={req.id} divider sx={{ opacity: 0.6 }}>
                    <ListItemText
                      primary={`@${req.requester_username}`}
                      secondary={`${REQUEST_STATUS_LABELS[req.status]}${req.granted_role ? ` · роль ${ROLE_LABELS[req.granted_role]}` : ''} · ${formatDateTime(req.reviewed_at)}`}
                    />
                  </ListItem>
                ))}
              </List>
            </Paper>
          )}
        </Box>
      )}

      {tab === 'transfers' && (
        <Box>
          <Alert severity="info" sx={{ mb: 2 }}>
            Передача владения проектом другому пользователю. Требуется подтверждение получателя. Квота владельца
            проверяется при принятии.
          </Alert>
          <Paper sx={{ p: 2, mb: 2 }}>
            <Typography variant="subtitle2" gutterBottom>
              Создать запрос
            </Typography>
            <Box sx={{ display: 'flex', gap: 1 }}>
              <TextField
                size="small"
                label="ID пользователя-получателя"
                value={inviteUserId}
                onChange={(e) => setInviteUserId(e.target.value.replace(/\D/g, ''))}
                slotProps={{ htmlInput: { inputMode: 'numeric' } }}
                sx={{ maxWidth: 240 }}
              />
              <Button
                variant="outlined"
                disabled={!inviteUserId || createTransfer.isPending}
                onClick={() => createTransfer.mutate(Number(inviteUserId))}
              >
                Отправить запрос
              </Button>
            </Box>
          </Paper>
          <Paper>
            <List dense>
              {(transfersQuery.data ?? []).map((t) => (
                <ListItem
                  key={t.id}
                  divider
                  secondaryAction={
                    t.status === 'pending' && isOwner ? (
                      <Button size="small" color="warning" onClick={() => revokeTransfer.mutate(t.id)}>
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
                <ListItem>
                  <ListItemText primary="Запросов на передачу нет" primaryTypographyProps={{ color: 'text.secondary' }} />
                </ListItem>
              )}
            </List>
          </Paper>
        </Box>
      )}

      {tab === 'general' && (
        <Paper sx={{ p: 3, width: '100%' }}>
          <GeneralSettings projectId={projectId} />
          <Divider sx={{ my: 3 }} />
          <Typography variant="subtitle1" color="error" gutterBottom>
            Опасная зона
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
            Удаление проекта необратимо: будут удалены все файлы, версии и комментарии.
          </Typography>
          <Button variant="outlined" color="error" startIcon={<DeleteOutlineIcon />} onClick={() => setDeleteOpen(true)}>
            Удалить проект
          </Button>
        </Paper>
      )}

      <Dialog open={inviteOpen} onClose={() => setInviteOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>Пригласить участника</DialogTitle>
        <DialogContent sx={{ pt: '8px !important', display: 'flex', flexDirection: 'column', gap: 2 }}>
          {createInvitation.isError && <Alert severity="error">{errorMessage(createInvitation.error)}</Alert>}
          <TextField
            label="ID пользователя"
            value={inviteUserId}
            onChange={(e) => setInviteUserId(e.target.value.replace(/\D/g, ''))}
            slotProps={{ htmlInput: { inputMode: 'numeric' } }}
            helperText="Пользователь должен существовать в системе"
          />
          <TextField select label="Роль" value={inviteRole} onChange={(e) => setInviteRole(e.target.value as RoleType)}>
            {ROLES.map((r) => (
              <MenuItem key={r} value={r}>
                {ROLE_LABELS[r]}
              </MenuItem>
            ))}
          </TextField>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={() => setInviteOpen(false)} color="inherit">
            Отмена
          </Button>
          <Button variant="contained" disabled={!inviteUserId || createInvitation.isPending} onClick={() => createInvitation.mutate()}>
            Пригласить
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={Boolean(approveTarget)} onClose={() => setApproveTarget(null)} maxWidth="xs" fullWidth>
        <DialogTitle>Одобрить заявку @{approveTarget?.username}</DialogTitle>
        <DialogContent sx={{ pt: '8px !important' }}>
          {approveRequest.isError && <Alert severity="error">{errorMessage(approveRequest.error)}</Alert>}
          <TextField select label="Выдать роль" value={approveRole} onChange={(e) => setApproveRole(e.target.value as RoleType)} fullWidth sx={{ mt: 1 }}>
            {ROLES.map((r) => (
              <MenuItem key={r} value={r}>
                {ROLE_LABELS[r]}
              </MenuItem>
            ))}
          </TextField>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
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
        open={deleteOpen}
        title="Удалить проект?"
        description={`Проект ${projectQuery.data.name} и все его файлы будут удалены безвозвратно.`}
        confirmLabel="Удалить"
        busy={deleteProject.isPending}
        onConfirm={() => deleteProject.mutate()}
        onClose={() => setDeleteOpen(false)}
      />

      <Snackbar open={Boolean(snack)} autoHideDuration={2500} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}

function GeneralSettings({ projectId }: { projectId: number }) {
  const queryClient = useQueryClient()
  const project = queryClient.getQueryData<{ name: string; description?: string | null; project_type: ProjectType }>(['project', projectId])
  const [name, setName] = useState(project?.name ?? '')
  const [description, setDescription] = useState(project?.description ?? '')
  const [projectType, setProjectType] = useState<ProjectType>(project?.project_type ?? 'private')

  const update = useMutation({
    mutationFn: () =>
      projectsApi.update(projectId, {
        name: name.trim() || undefined,
        update_description: true,
        description: description.trim() || null,
        project_type: projectType,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['project', projectId] })
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
    },
  })

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      {update.isError && <Alert severity="error">{errorMessage(update.error)}</Alert>}
      <TextField label="Название" value={name} onChange={(e) => setName(e.target.value)} />
      <TextField label="Описание" multiline minRows={2} value={description} onChange={(e) => setDescription(e.target.value)} />
      <ProjectAccessSelector value={projectType} onChange={setProjectType} />
      <Box>
        <Button variant="contained" disabled={update.isPending} onClick={() => update.mutate()}>
          Сохранить
        </Button>
      </Box>
    </Box>
  )
}