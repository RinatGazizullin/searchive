import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  Card,
  CardActionArea,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Grid,
  Link,
  Snackbar,
  TextField,
  Typography,
} from '@mui/material'
import { useTheme } from '@mui/material/styles'
import AddIcon from '@mui/icons-material/Add'
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined'
import PublicOutlinedIcon from '@mui/icons-material/PublicOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import { Link as RouterLink } from 'react-router'
import { projectsApi, collabApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { ProjectAccessSelector } from '@/shared/ui/ProjectAccessSelector'
import { ROLE_LABELS } from '@/shared/lib/labels'
import { formatRelative } from '@/shared/lib/format'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'
import type { CreateProjectRequest, ProjectType } from '@/shared/api/types'

export default function ProjectsPage() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const queryClient = useQueryClient()
  const selectNode = useUiStore((st) => st.selectNode)
  const [createOpen, setCreateOpen] = useState(false)
  const [form, setForm] = useState<{ name: string; description: string; project_type: ProjectType }>({
    name: '',
    description: '',
    project_type: 'private',
  })
  const [snack, setSnack] = useState<string | null>(null)

  useEffect(() => {
    selectNode(null, null)
  }, [selectNode])

  const projectsQuery = useQuery({ queryKey: ['projects'], queryFn: projectsApi.list })
  const invitationsQuery = useQuery({ queryKey: ['invitations'], queryFn: collabApi.listInvitations })
  const transfersQuery = useQuery({ queryKey: ['transfers-incoming'], queryFn: () => projectsApi.listIncomingTransfers('pending') })

  const createMutation = useMutation({
    mutationFn: (body: CreateProjectRequest) => projectsApi.create(body),
    onSuccess: (project) => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      setCreateOpen(false)
      setForm({ name: '', description: '', project_type: 'private' })
      setSnack(`Проект ${project.name} создан`)
    },
  })

  const acceptInvitation = useMutation({
    mutationFn: (id: number) => collabApi.acceptInvitation(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      void queryClient.invalidateQueries({ queryKey: ['invitations'] })
    },
  })

  const declineInvitation = useMutation({
    mutationFn: (id: number) => collabApi.declineInvitation(id),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['invitations'] }),
  })

  const acceptTransfer = useMutation({
    mutationFn: (id: number) => projectsApi.acceptTransfer(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      void queryClient.invalidateQueries({ queryKey: ['transfers-incoming'] })
    },
  })

  const declineTransfer = useMutation({
    mutationFn: (id: number) => projectsApi.declineTransfer(id),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['transfers-incoming'] }),
  })

  const pendingInvitations = (invitationsQuery.data ?? []).filter((i) => i.status === 'pending')
  const pendingTransfers = (transfersQuery.data ?? []).filter((t) => t.status === 'pending')
  const projects = projectsQuery.data ?? []

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 2, mb: 3 }}>
        <Typography variant="h5">Мои проекты</Typography>
        <Button variant="contained" startIcon={<AddIcon />} onClick={() => setCreateOpen(true)}>
          Новый проект
        </Button>
      </Box>

      {pendingInvitations.length > 0 && (
        <Card sx={{ mb: 3, p: 2, bgcolor: s.surfaceDim, border: 'none' }}>
          <Typography variant="subtitle2" gutterBottom>
            Входящие приглашения
          </Typography>
          {pendingInvitations.map((inv) => (
            <Box key={inv.id} sx={{ display: 'flex', alignItems: 'center', gap: 1.5, py: 1, flexWrap: 'wrap' }}>
              <FolderOutlinedIcon fontSize="small" color="action" />
              <Typography sx={{ flex: 1, minWidth: 200 }}>
                <Link component={RouterLink} to={`/projects/${inv.project_id}`} fontWeight={600}>
                  {inv.project_name ?? `Проект #${inv.project_id}`}
                </Link>
                {' — '}
                <Chip size="small" label={ROLE_LABELS[inv.role]} variant="outlined" />
                {inv.node_name && (
                  <Typography component="span" color="text.secondary">
                    {' '}
                    · папка {inv.node_name}
                  </Typography>
                )}
              </Typography>
              <Button size="small" variant="contained" onClick={() => acceptInvitation.mutate(inv.id)} disabled={acceptInvitation.isPending}>
                Принять
              </Button>
              <Button size="small" color="inherit" onClick={() => declineInvitation.mutate(inv.id)} disabled={declineInvitation.isPending}>
                Отклонить
              </Button>
            </Box>
          ))}
        </Card>
      )}

      {pendingTransfers.length > 0 && (
        <Card sx={{ mb: 3, p: 2, bgcolor: s.surfaceDim, border: 'none' }}>
          <Typography variant="subtitle2" gutterBottom>
            Запросы передачи владения
          </Typography>
          {pendingTransfers.map((t) => (
            <Box key={t.id} sx={{ display: 'flex', alignItems: 'center', gap: 1.5, py: 1, flexWrap: 'wrap' }}>
              <Typography sx={{ flex: 1, minWidth: 240 }}>
                Проект {t.project_name ?? `#${t.project_id}`} от @{t.from_username ?? t.from_user_id}, до {formatRelative(t.expires_at)}
              </Typography>
              <Button size="small" variant="contained" onClick={() => acceptTransfer.mutate(t.id)} disabled={acceptTransfer.isPending}>
                Принять
              </Button>
              <Button size="small" color="inherit" onClick={() => declineTransfer.mutate(t.id)} disabled={declineTransfer.isPending}>
                Отклонить
              </Button>
            </Box>
          ))}
        </Card>
      )}

      {projectsQuery.isLoading && <LoadingState />}
      {projectsQuery.isError && <ErrorState message={errorMessage(projectsQuery.error)} onRetry={() => void projectsQuery.refetch()} />}

      {!projectsQuery.isLoading && projects.length === 0 && (
        <EmptyState
          icon={<FolderOutlinedIcon sx={{ fontSize: 56 }} />}
          title="Проектов пока нет"
          description="Создайте первый проект, чтобы загружать файлы и делиться ими с командой."
        />
      )}

      <Grid container spacing={2}>
        {projects.map((project) => (
          <Grid key={project.id} size={{ xs: 12, sm: 6, lg: 4 }}>
            <Box
              sx={{
                height: '100%',
                borderRadius: '16px',
                bgcolor: s.surfaceDim,
                overflow: 'hidden',
                transition: 'background-color 0.14s ease',
                '&:hover': { bgcolor: s.surfaceContainer },
              }}
            >
              <CardActionArea component={RouterLink} to={`/projects/${project.id}`} sx={{ height: '100%', p: 2.25 }}>
                <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1.5 }}>
                  <Box
                    sx={{
                      width: 38,
                      height: 38,
                      borderRadius: '12px',
                      bgcolor: project.project_type === 'public' ? s.secondaryContainer : s.primaryContainer,
                      color: project.project_type === 'public' ? s.onSecondaryContainer : s.onPrimaryContainer,
                      display: 'grid',
                      placeItems: 'center',
                      flexShrink: 0,
                    }}
                  >
                    {project.project_type === 'public' ? <PublicOutlinedIcon fontSize="small" /> : <FolderOutlinedIcon fontSize="small" />}
                  </Box>
                  <Box sx={{ minWidth: 0, flex: 1 }}>
                    <Typography fontWeight={600} noWrap>
                      {project.name}
                    </Typography>
                    <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, minHeight: 22 }} noWrap>
                      {project.description || 'Без описания'}
                    </Typography>
                  </Box>
                </Box>
                <Box sx={{ display: 'flex', gap: 1, mt: 2, flexWrap: 'wrap' }}>
                  <Chip
                    size="small"
                    icon={project.project_type === 'public' ? <PublicOutlinedIcon /> : <LockOutlinedIcon />}
                    label={project.project_type === 'public' ? 'Публичный' : 'Приватный'}
                    sx={{ borderRadius: 9999, bgcolor: s.surface, border: '1px solid', borderColor: 'divider' }}
                  />
                  {project.role_type && (
                    <Chip
                      size="small"
                      label={ROLE_LABELS[project.role_type]}
                      sx={{ borderRadius: 9999, bgcolor: s.tertiaryContainer, color: s.onTertiaryContainer }}
                    />
                  )}
                </Box>
              </CardActionArea>
            </Box>
          </Grid>
        ))}
      </Grid>

      <Dialog open={createOpen} onClose={() => setCreateOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Новый проект</DialogTitle>
        <DialogContent sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: '12px !important' }}>
          {createMutation.isError && <Alert severity="error">{errorMessage(createMutation.error)}</Alert>}
          <TextField
            label="Название"
            value={form.name}
            onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
            required
            autoFocus
          />
          <TextField
            label="Описание"
            value={form.description}
            onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
            multiline
            minRows={2}
          />
          <ProjectAccessSelector
            value={form.project_type}
            onChange={(project_type) => setForm((f) => ({ ...f, project_type }))}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button onClick={() => setCreateOpen(false)} color="inherit">
            Отмена
          </Button>
          <Button
            variant="contained"
            disabled={!form.name.trim() || createMutation.isPending}
            onClick={() =>
              createMutation.mutate({
                name: form.name.trim(),
                description: form.description.trim() || null,
                project_type: form.project_type,
              })
            }
          >
            Создать
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar open={Boolean(snack)} autoHideDuration={3000} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}
