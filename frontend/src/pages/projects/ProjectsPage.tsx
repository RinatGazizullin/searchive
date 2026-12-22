import { useEffect, useState } from 'react'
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
  IconButton,
  Link,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined'
import PublicOutlinedIcon from '@mui/icons-material/PublicOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import PeopleOutlineIcon from '@mui/icons-material/PeopleOutline'
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined'
import MailOutlineIcon from '@mui/icons-material/MailOutline'
import SwapHorizOutlinedIcon from '@mui/icons-material/SwapHorizOutlined'
import VpnKeyOutlinedIcon from '@mui/icons-material/VpnKeyOutlined'
import OpenInNewOutlinedIcon from '@mui/icons-material/OpenInNewOutlined'
import { Link as RouterLink, useNavigate, useSearchParams } from 'react-router'
import { projectsApi, collabApi, nodesApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { FileIcon } from '@/shared/ui/FileIcon'
import { ProjectAccessSelector } from '@/shared/ui/ProjectAccessSelector'
import { useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { REQUEST_STATUS_LABELS, ROLE_LABELS } from '@/shared/lib/labels'
import { formatDateTime, formatRelative } from '@/shared/lib/format'
import { useUiStore } from '@/app/store/ui'
import { useAuthStore } from '@/app/store/auth'
import type { CreateProjectRequest, ProjectType } from '@/shared/api/types'

type ProjectFilter = 'all' | 'mine' | 'shared' | 'public'

const FILTER_META: Record<ProjectFilter, { title: string; emptyTitle: string; emptyDescription: string }> = {
  all: {
    title: 'Все проекты',
    emptyTitle: 'Проектов пока нет',
    emptyDescription: 'Нажмите «Создать проект» справа, чтобы создать первое пространство.',
  },
  mine: {
    title: 'Мои проекты',
    emptyTitle: 'Собственных проектов нет',
    emptyDescription: 'Создайте пространство для своих документов, фото и архивов с помощью кнопки «Создать проект» справа.',
  },
  shared: {
    title: 'Доступные мне',
    emptyTitle: 'Нет общих проектов',
    emptyDescription: 'Здесь появятся проекты, в которые вас пригласили другие пользователи.',
  },
  public: {
    title: 'Публичные проекты',
    emptyTitle: 'Публичных проектов нет',
    emptyDescription: 'Проекты с открытым доступом на чтение появятся здесь.',
  },
}

export default function ProjectsPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const queryClient = useQueryClient()
  const selectNode = useUiStore((st) => st.selectNode)
  const me = useAuthStore((st) => st.user)

  const rawFilter = searchParams.get('filter')
  const filter: ProjectFilter =
    rawFilter === 'shared' || rawFilter === 'public' || rawFilter === 'mine' ? rawFilter : 'all'

  const [createOpen, setCreateOpen] = useState(false)
  const [form, setForm] = useState<{ name: string; description: string; project_type: ProjectType }>({
    name: '',
    description: '',
    project_type: 'private',
  })
  const [nameError, setNameError] = useState<string | null>(null)
  const filterGlideRef = useTabGlide(filter, 'pill')

  useEffect(() => {
    selectNode(null, null)
  }, [selectNode])

  useEffect(() => {
    if (searchParams.get('create') === '1') {
      setCreateOpen(true)
      setNameError(null)
      const next = new URLSearchParams(searchParams)
      next.delete('create')
      setSearchParams(next, { replace: true })
    }
  }, [searchParams, setSearchParams])

  const setFilter = (nextFilter: ProjectFilter) => {
    const next = new URLSearchParams(searchParams)
    if (nextFilter === 'all') next.delete('filter')
    else next.set('filter', nextFilter)
    setSearchParams(next, { replace: true })
  }

  const projectsQuery = useQuery({
    queryKey: ['projects', filter],
    queryFn: () => {
      if (filter === 'mine') return projectsApi.list('owned')
      if (filter === 'shared') return projectsApi.list('member')
      if (filter === 'public') return projectsApi.list('public')
      return projectsApi.list('all')
    },
  })
  const invitationsQuery = useQuery({ queryKey: ['invitations'], queryFn: collabApi.listInvitations })
  const sharedNodesQuery = useQuery({ queryKey: ['shared-nodes'], queryFn: nodesApi.listSharedWithMe })
  const myRequestsQuery = useQuery({ queryKey: ['my-access-requests'], queryFn: collabApi.listMyAccessRequests })
  const transfersQuery = useQuery({
    queryKey: ['transfers-incoming'],
    queryFn: () => projectsApi.listIncomingTransfers('pending'),
  })

  const createMutation = useMutation({
    mutationFn: (body: CreateProjectRequest) => projectsApi.create(body),
    onSuccess: (project) => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      setCreateOpen(false)
      setForm({ name: '', description: '', project_type: 'private' })
      setNameError(null)
      toast('Проект создан', { description: project.name })
    },
  })

  const acceptInvitation = useMutation({
    mutationFn: (id: number) => collabApi.acceptInvitation(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      void queryClient.invalidateQueries({ queryKey: ['invitations'] })
      void queryClient.invalidateQueries({ queryKey: ['shared-nodes'] })
      toast('Приглашение принято')
    },
  })

  const declineInvitation = useMutation({
    mutationFn: (id: number) => collabApi.declineInvitation(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['invitations'] })
      toast('Приглашение отклонено')
    },
  })

  const acceptTransfer = useMutation({
    mutationFn: (id: number) => projectsApi.acceptTransfer(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      void queryClient.invalidateQueries({ queryKey: ['transfers-incoming'] })
      toast('Владение проектом передано вам')
    },
  })

  const declineTransfer = useMutation({
    mutationFn: (id: number) => projectsApi.declineTransfer(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['transfers-incoming'] })
      toast('Запрос передачи отклонён')
    },
  })

  const pendingInvitations = (invitationsQuery.data ?? []).filter((i) => i.status === 'pending')
  const pendingTransfers = (transfersQuery.data ?? []).filter((t) => t.status === 'pending')
  const sharedNodes = sharedNodesQuery.data ?? []
  const myRequests = myRequestsQuery.data ?? []
  const projects = projectsQuery.data ?? []
  const showSharedExtras = filter === 'all' || filter === 'shared'

  const submitCreate = () => {
    const trimmed = form.name.trim()
    if (!trimmed) {
      setNameError('Введите название проекта')
      return
    }
    setNameError(null)
    createMutation.mutate({
      name: trimmed,
      description: form.description.trim() || null,
      project_type: form.project_type,
    })
  }

  const meta = FILTER_META[filter]

  return (
    <Box sx={{ width: '100%' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 2,
          flexWrap: 'wrap',
          mb: 2,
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
            {meta.title}
          </Typography>
          <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
            {projects.length === 0 ? 'Нет отображаемых пространств' : `Пространств: ${projects.length}`}
          </Typography>
        </Box>

        <Button
          variant="contained"
          size="large"
          startIcon={<AddIcon sx={{ fontSize: 22 }} />}
          onClick={() => {
            setNameError(null)
            setCreateOpen(true)
          }}
          sx={{
            height: 48,
            px: 3,
            borderRadius: '18px',
            fontSize: '0.95rem',
            fontWeight: 600,
            boxShadow: 'none',
            transition:
              'background-color 160ms ease, transform 200ms cubic-bezier(0.34, 1.4, 0.64, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
            '&:hover': {
              boxShadow: 'none',
              transform: 'translateY(-1px)',
            },
            '&:active': {
              transform: 'scale(0.97)',
              borderRadius: '12px',
            },
          }}
        >
          Создать проект
        </Button>
      </Box>

      <Box sx={{ mb: 2.5 }}>
        <Box
          ref={filterGlideRef}
          sx={{
            position: 'relative',
            display: 'inline-flex',
            alignItems: 'center',
            gap: 0.5,
            p: 0.5,
            borderRadius: '22px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
            flexWrap: 'wrap',
          }}
        >
          {(
            [
              { id: 'all', label: 'Все' },
              { id: 'mine', label: 'Мои' },
              { id: 'shared', label: 'Доступные мне' },
              { id: 'public', label: 'Публичные' },
            ] as const
          ).map((item) => {
            const active = filter === item.id
            return (
              <ButtonBase
                key={item.id}
                data-glide-active={active ? 'true' : undefined}
                onClick={() => setFilter(item.id)}
                sx={{
                  position: 'relative',
                  zIndex: 1,
                  height: 32,
                  px: 1.75,
                  borderRadius: '16px',
                  fontSize: '0.8125rem',
                  fontWeight: 500,
                  bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                  color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                  transition: 'color 180ms ease, background-color 180ms ease, border-radius 220ms cubic-bezier(0.2, 0, 0, 1)',
                  '&:hover': {
                    bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                  },
                  '&:active': { borderRadius: '10px' },
                }}
              >
                {item.label}
              </ButtonBase>
            )
          })}
        </Box>
      </Box>

      {pendingInvitations.length > 0 && (
        <Box
          sx={{
            mb: 2.5,
            p: 2,
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1.25 }}>
            <MailOutlineIcon sx={{ fontSize: 18, color: 'var(--md-primary)' }} />
            <Typography sx={{ fontSize: '0.875rem', fontWeight: 600 }}>Входящие приглашения</Typography>
          </Box>
          {pendingInvitations.map((inv) => (
            <Box
              key={inv.id}
              sx={{
                display: 'flex',
                alignItems: 'center',
                gap: 1.5,
                py: 1,
                flexWrap: 'wrap',
                borderTop: '1px solid var(--md-outline-variant)',
                '&:first-of-type': { borderTop: 'none', pt: 0.25 },
              }}
            >
              <Typography sx={{ flex: 1, minWidth: 200, fontSize: '0.845rem' }}>
                <Link component={RouterLink} to={`/projects/${inv.project_id}`} fontWeight={600} underline="hover">
                  {inv.project_name ?? `Проект #${inv.project_id}`}
                </Link>
                {' · '}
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
                {inv.node_name && (
                  <Typography component="span" sx={{ color: 'var(--md-on-surface-variant)', fontSize: '0.82rem' }}>
                    {' '}
                    · {inv.node_type === 'folder' ? 'папка' : 'файл'} «{inv.node_name}»
                  </Typography>
                )}
              </Typography>
              <Button
                size="small"
                variant="contained"
                onClick={() => acceptInvitation.mutate(inv.id)}
                disabled={acceptInvitation.isPending}
              >
                Принять
              </Button>
              <Button
                size="small"
                color="inherit"
                onClick={() => declineInvitation.mutate(inv.id)}
                disabled={declineInvitation.isPending}
              >
                Отклонить
              </Button>
            </Box>
          ))}
        </Box>
      )}

      {pendingTransfers.length > 0 && (
        <Box
          sx={{
            mb: 2.5,
            p: 2,
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1.25 }}>
            <SwapHorizOutlinedIcon sx={{ fontSize: 18, color: 'var(--md-primary)' }} />
            <Typography sx={{ fontSize: '0.875rem', fontWeight: 600 }}>Запросы передачи владения</Typography>
          </Box>
          {pendingTransfers.map((t) => (
            <Box
              key={t.id}
              sx={{
                display: 'flex',
                alignItems: 'center',
                gap: 1.5,
                py: 1,
                flexWrap: 'wrap',
                borderTop: '1px solid var(--md-outline-variant)',
                '&:first-of-type': { borderTop: 'none', pt: 0.25 },
              }}
            >
              <Typography sx={{ flex: 1, minWidth: 240, fontSize: '0.845rem' }}>
                Проект <strong>{t.project_name ?? `#${t.project_id}`}</strong> от @{t.from_username ?? t.from_user_id}, до{' '}
                {formatRelative(t.expires_at)}
              </Typography>
              <Button
                size="small"
                variant="contained"
                onClick={() => acceptTransfer.mutate(t.id)}
                disabled={acceptTransfer.isPending}
              >
                Принять
              </Button>
              <Button
                size="small"
                color="inherit"
                onClick={() => declineTransfer.mutate(t.id)}
                disabled={declineTransfer.isPending}
              >
                Отклонить
              </Button>
            </Box>
          ))}
        </Box>
      )}

      {projectsQuery.isLoading && <LoadingState />}
      {projectsQuery.isError && (
        <ErrorState message={errorMessage(projectsQuery.error)} onRetry={() => void projectsQuery.refetch()} />
      )}

      {!projectsQuery.isLoading &&
        !projectsQuery.isError &&
        projects.length === 0 &&
        !(showSharedExtras && sharedNodes.length > 0) && (
        <EmptyState
          icon={
            filter === 'public' ? (
              <PublicOutlinedIcon sx={{ fontSize: 28 }} />
            ) : filter === 'shared' ? (
              <PeopleOutlineIcon sx={{ fontSize: 28 }} />
            ) : (
              <FolderOutlinedIcon sx={{ fontSize: 28 }} />
            )
          }
          title={meta.emptyTitle}
          description={meta.emptyDescription}
        />
      )}

      {projects.length > 0 && (
        <Box
          key={filter}
          sx={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fill, minmax(290px, 1fr))',
            gap: 2,
            animation: 'm3PaneIn 220ms cubic-bezier(0.2, 0, 0, 1)',
          }}
        >
          {projects.map((project) => {
            const canManage = project.owner_id === me?.id || project.role_type === 'admin'
            return (
              <Box
                key={project.id}
                sx={{
                  position: 'relative',
                  minHeight: 138,
                  borderRadius: '18px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                  overflow: 'hidden',
                  transition:
                    'background-color 160ms ease, border-color 160ms ease, border-radius 200ms cubic-bezier(0.2, 0, 0, 1)',
                  '&:hover': {
                    bgcolor: 'var(--md-surface-container)',
                    borderColor: 'var(--md-outline)',
                  },
                  '&:hover .proj-settings-btn': { opacity: 1 },
                }}
              >
                <ButtonBase
                  component={RouterLink}
                  to={`/projects/${project.id}`}
                  sx={{
                    width: '100%',
                    height: '100%',
                    p: 2.25,
                    display: 'flex',
                    flexDirection: 'column',
                    alignItems: 'stretch',
                    justifyContent: 'space-between',
                    textAlign: 'left',
                  }}
                >
                  <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1.5, pr: canManage ? 4 : 0 }}>
                    <Box
                      sx={{
                        width: 42,
                        height: 42,
                        borderRadius: '13px',
                        bgcolor:
                          project.project_type === 'public'
                            ? 'var(--md-secondary-container)'
                            : 'var(--md-primary-container)',
                        color:
                          project.project_type === 'public'
                            ? 'var(--md-on-secondary-container)'
                            : 'var(--md-on-primary-container)',
                        display: 'grid',
                        placeItems: 'center',
                        flexShrink: 0,
                      }}
                    >
                      {project.project_type === 'public' ? (
                        <PublicOutlinedIcon sx={{ fontSize: 20 }} />
                      ) : (
                        <FolderOutlinedIcon sx={{ fontSize: 20 }} />
                      )}
                    </Box>
                    <Box sx={{ minWidth: 0, flex: 1 }}>
                      <Typography sx={{ fontSize: '0.96rem', fontWeight: 600 }} noWrap>
                        {project.name}
                      </Typography>
                      <Typography
                        sx={{
                          fontSize: '0.8125rem',
                          color: 'var(--md-on-surface-variant)',
                          mt: 0.4,
                          minHeight: 20,
                        }}
                        noWrap
                      >
                        {project.description || 'Без описания'}
                      </Typography>
                    </Box>
                  </Box>

                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, mt: 2.25, flexWrap: 'wrap' }}>
                    <Chip
                      size="small"
                      icon={
                        project.project_type === 'public' ? (
                          <PublicOutlinedIcon sx={{ fontSize: '14px !important' }} />
                        ) : (
                          <LockOutlinedIcon sx={{ fontSize: '14px !important' }} />
                        )
                      }
                      label={project.project_type === 'public' ? 'Публичный' : 'Приватный'}
                      sx={{
                        height: 24,
                        borderRadius: '12px',
                        fontSize: '0.73rem',
                        bgcolor: 'var(--md-surface)',
                        color: 'var(--md-on-surface-variant)',
                        border: '1px solid var(--md-outline-variant)',
                      }}
                    />
                    {project.role_type && (
                      <Chip
                        size="small"
                        label={ROLE_LABELS[project.role_type]}
                        sx={{
                          height: 24,
                          borderRadius: '12px',
                          fontSize: '0.73rem',
                          bgcolor: 'var(--md-tertiary-container)',
                          color: 'var(--md-on-tertiary-container)',
                        }}
                      />
                    )}
                    {project.owner_username && project.owner_id !== me?.id && (
                      <Typography
                        sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)', ml: 'auto' }}
                        noWrap
                      >
                        @{project.owner_username}
                      </Typography>
                    )}
                  </Box>
                </ButtonBase>

                {canManage && (
                  <Tooltip title="Настройки проекта">
                    <IconButton
                      size="small"
                      className="proj-settings-btn"
                      onClick={(e) => {
                        e.stopPropagation()
                        navigate(`/projects/${project.id}/settings`)
                      }}
                      aria-label="Настройки проекта"
                      sx={{
                        position: 'absolute',
                        top: 12,
                        right: 12,
                        width: 32,
                        height: 32,
                        opacity: 0.7,
                        transition: 'opacity 140ms ease',
                      }}
                    >
                      <SettingsOutlinedIcon sx={{ fontSize: 17 }} />
                    </IconButton>
                  </Tooltip>
                )}
              </Box>
            )
          })}
        </Box>
      )}

      {showSharedExtras && sharedNodes.length > 0 && (
        <Box sx={{ mt: projects.length > 0 ? 3.5 : 0 }}>
          <Box sx={{ mb: 1.5 }}>
            <Typography
              sx={{
                fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                fontSize: '1.05rem',
                fontWeight: 500,
                letterSpacing: '-0.015em',
              }}
            >
              Отдельные файлы и папки
            </Typography>
            <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-muted)', mt: 0.2 }}>
              Элементы, к которым вам выдан индивидуальный доступ
            </Typography>
          </Box>
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(290px, 1fr))',
              gap: 2,
            }}
          >
            {sharedNodes.map((item) => {
              const targetUrl =
                item.node_type === 'file'
                  ? `/files/${item.node_id}`
                  : `/projects/${item.project_id}?folder=${item.node_id}`
              return (
                <Box
                  key={item.node_id}
                  sx={{
                    minHeight: 122,
                    borderRadius: '18px',
                    bgcolor: 'var(--md-surface-container-low)',
                    border: '1px solid var(--md-outline-variant)',
                    overflow: 'hidden',
                    transition: 'background-color 160ms ease, border-color 160ms ease',
                    '&:hover': {
                      bgcolor: 'var(--md-surface-container)',
                      borderColor: 'var(--md-outline)',
                    },
                  }}
                >
                  <ButtonBase
                    component={RouterLink}
                    to={targetUrl}
                    sx={{
                      width: '100%',
                      height: '100%',
                      p: 2.25,
                      display: 'flex',
                      flexDirection: 'column',
                      alignItems: 'stretch',
                      justifyContent: 'space-between',
                      textAlign: 'left',
                    }}
                  >
                    <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1.5 }}>
                      <Box
                        sx={{
                          width: 42,
                          height: 42,
                          borderRadius: '13px',
                          bgcolor:
                            item.node_type === 'folder'
                              ? 'var(--md-primary-container)'
                              : item.file_kind === 'image'
                                ? 'var(--md-tertiary-container)'
                                : 'var(--md-secondary-container)',
                          display: 'grid',
                          placeItems: 'center',
                          flexShrink: 0,
                        }}
                      >
                        <FileIcon
                          node={{ node_type: item.node_type, file_kind: item.file_kind, name: item.node_name }}
                          size={20}
                          color={
                            item.node_type === 'folder'
                              ? 'var(--md-on-primary-container)'
                              : item.file_kind === 'image'
                                ? 'var(--md-on-tertiary-container)'
                                : 'var(--md-on-secondary-container)'
                          }
                        />
                      </Box>
                      <Box sx={{ minWidth: 0, flex: 1 }}>
                        <Typography sx={{ fontSize: '0.94rem', fontWeight: 600 }} noWrap title={item.node_name}>
                          {item.node_name}
                        </Typography>
                        <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)', mt: 0.35 }} noWrap>
                          Проект «{item.project_name}»
                        </Typography>
                      </Box>
                    </Box>

                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, mt: 2, flexWrap: 'wrap' }}>
                      <Chip
                        size="small"
                        label={item.node_type === 'folder' ? 'Папка' : 'Файл'}
                        sx={{
                          height: 24,
                          borderRadius: '12px',
                          fontSize: '0.73rem',
                          bgcolor: 'var(--md-surface)',
                          color: 'var(--md-on-surface-variant)',
                          border: '1px solid var(--md-outline-variant)',
                        }}
                      />
                      <Chip
                        size="small"
                        label={ROLE_LABELS[item.role_type]}
                        sx={{
                          height: 24,
                          borderRadius: '12px',
                          fontSize: '0.73rem',
                          bgcolor: 'var(--md-tertiary-container)',
                          color: 'var(--md-on-tertiary-container)',
                        }}
                      />
                      <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)', ml: 'auto' }} noWrap>
                        @{item.owner_username}
                      </Typography>
                    </Box>
                  </ButtonBase>
                </Box>
              )
            })}
          </Box>
        </Box>
      )}

      {showSharedExtras && myRequests.length > 0 && (
        <Box
          sx={{
            mt: 3.5,
            p: 2,
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1.25 }}>
            <VpnKeyOutlinedIcon sx={{ fontSize: 18, color: 'var(--md-primary)' }} />
            <Typography sx={{ fontSize: '0.875rem', fontWeight: 600 }}>Мои заявки на доступ</Typography>
          </Box>
          {myRequests.slice(0, 10).map((req) => {
            const openUrl = req.node_id
              ? req.node_type === 'folder'
                ? `/projects/${req.project_id}?folder=${req.node_id}`
                : `/files/${req.node_id}`
              : `/projects/${req.project_id}`
            const statusBg =
              req.status === 'approved'
                ? 'var(--md-ok-container)'
                : req.status === 'declined'
                  ? 'var(--md-error-container)'
                  : 'var(--md-secondary-container)'
            const statusFg =
              req.status === 'approved'
                ? 'var(--md-on-ok-container)'
                : req.status === 'declined'
                  ? 'var(--md-on-error-container)'
                  : 'var(--md-on-secondary-container)'
            return (
              <Box
                key={req.id}
                sx={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 1.5,
                  py: 1,
                  flexWrap: 'wrap',
                  borderTop: '1px solid var(--md-outline-variant)',
                  '&:first-of-type': { borderTop: 'none', pt: 0.25 },
                }}
              >
                <Box sx={{ flex: 1, minWidth: 220 }}>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.85, flexWrap: 'wrap' }}>
                    <Typography sx={{ fontSize: '0.85rem', fontWeight: 600 }}>
                      {req.project_name ?? `Проект #${req.project_id}`}
                    </Typography>
                    {req.node_name && (
                      <Typography component="span" sx={{ fontSize: '0.82rem', color: 'var(--md-on-surface-variant)' }}>
                        · {req.node_type === 'folder' ? 'папка' : 'файл'} «{req.node_name}»
                      </Typography>
                    )}
                    <Chip
                      size="small"
                      label={REQUEST_STATUS_LABELS[req.status]}
                      sx={{ height: 22, fontSize: '0.72rem', bgcolor: statusBg, color: statusFg }}
                    />
                    {req.granted_role && (
                      <Chip
                        size="small"
                        label={ROLE_LABELS[req.granted_role]}
                        sx={{
                          height: 22,
                          fontSize: '0.72rem',
                          bgcolor: 'var(--md-tertiary-container)',
                          color: 'var(--md-on-tertiary-container)',
                        }}
                      />
                    )}
                  </Box>
                  <Typography sx={{ fontSize: '0.74rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
                    {formatDateTime(req.created_at)}
                    {req.message ? ` · «${req.message}»` : ''}
                  </Typography>
                </Box>
                {req.status === 'approved' && (
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<OpenInNewOutlinedIcon sx={{ fontSize: 15 }} />}
                    onClick={() => navigate(openUrl)}
                  >
                    Открыть
                  </Button>
                )}
              </Box>
            )
          })}
        </Box>
      )}

      <Dialog
        open={createOpen}
        onClose={() => {
          setCreateOpen(false)
          setNameError(null)
        }}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>Новый проект</DialogTitle>
        <DialogContent sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: '12px !important' }}>
          {createMutation.isError && <Alert severity="error">{errorMessage(createMutation.error)}</Alert>}
          <TextField
            label="Название проекта"
            value={form.name}
            onChange={(e) => {
              setForm((f) => ({ ...f, name: e.target.value }))
              if (nameError) setNameError(null)
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                submitCreate()
              }
            }}
            error={Boolean(nameError)}
            helperText={nameError ?? undefined}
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
          <Button
            onClick={() => {
              setCreateOpen(false)
              setNameError(null)
            }}
            color="inherit"
          >
            Отмена
          </Button>
          <Button variant="contained" disabled={createMutation.isPending} onClick={submitCreate}>
            Создать
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}
