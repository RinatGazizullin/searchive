import { Box, ButtonBase, IconButton, Tooltip, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import InboxOutlinedIcon from '@mui/icons-material/InboxOutlined'
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined'
import PublicOutlinedIcon from '@mui/icons-material/PublicOutlined'
import PeopleOutlineIcon from '@mui/icons-material/PeopleOutline'
import WorkspacesOutlinedIcon from '@mui/icons-material/WorkspacesOutlined'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined'
import GavelOutlinedIcon from '@mui/icons-material/GavelOutlined'
import AdminPanelSettingsOutlinedIcon from '@mui/icons-material/AdminPanelSettingsOutlined'
import PlaylistAddCheckCircleOutlinedIcon from '@mui/icons-material/PlaylistAddCheckCircleOutlined'
import HistoryOutlinedIcon from '@mui/icons-material/HistoryOutlined'
import SecurityOutlinedIcon from '@mui/icons-material/SecurityOutlined'
import AddIcon from '@mui/icons-material/Add'
import { NavLink, useLocation, useMatch, useNavigate } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import { activityApi, meApi, projectsApi } from '@/shared/api/endpoints'
import { formatBytes } from '@/shared/lib/format'
import { getSurfaceTokens } from '@/app/theme'
import { useTabGlide } from '@/shared/ui/expressive'

const SIDEBAR_WIDTH = 240

interface NavItem {
  key: string
  to: string
  label: string
  icon: ReactNode
  active?: boolean
  badge?: number
}

export default function Sidebar() {
  const theme = useTheme()
  const palette = useUiStore((st) => st.palette)
  const s = getSurfaceTokens(theme.palette.mode, palette)
  const location = useLocation()
  const navigate = useNavigate()
  const projectMatch = useMatch('/projects/:projectId')
  const activeProjectId = projectMatch?.params.projectId
  const searchParams = new URLSearchParams(location.search)
  const isTrashView = searchParams.get('view') === 'trash'
  const rootFilter = location.pathname === '/' ? searchParams.get('filter') : null

  const user = useAuthStore((st) => st.user)
  const isAdmin = user?.system_role === 'admin'
  const isModerator = user?.system_role === 'moderator' || isAdmin

  const { data: sync } = useQuery({
    queryKey: ['sync-unread'],
    queryFn: () => activityApi.syncFeed(new Date(0).toISOString(), 1),
    refetchInterval: 30_000,
  })

  const { data: projects } = useQuery({
    queryKey: ['projects'],
    queryFn: projectsApi.list,
  })

  const { data: quota } = useQuery({
    queryKey: ['quota'],
    queryFn: meApi.getQuota,
  })

  const activeNavKey = `${location.pathname}|${rootFilter ?? ''}|${isTrashView ? 'trash' : ''}`
  const glideRef = useTabGlide(activeNavKey, 'pill')

  const renderPill = (item: NavItem) => {
    const active = Boolean(item.active)
    return (
      <ButtonBase
        key={item.key}
        component={NavLink}
        to={item.to}
        data-glide-active={active ? 'true' : undefined}
        data-glide-radius="20px"
        sx={{
          position: 'relative',
          zIndex: 1,
          height: 40,
          px: 1.75,
          borderRadius: '20px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1.25,
          width: '100%',
          textAlign: 'left',
          textDecoration: 'none',
          fontSize: '0.845rem',
          fontWeight: active ? 600 : 500,
          color: active ? s.onSecondaryContainer : 'text.secondary',
          bgcolor: active ? s.secondaryContainer : 'transparent',
          userSelect: 'none',
          transition:
            'background-color 180ms cubic-bezier(0.2, 0, 0, 1), color 180ms cubic-bezier(0.2, 0, 0, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1), transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1)',
          '&:hover': {
            bgcolor: active ? s.secondaryContainer : s.surfaceContainerHigh,
            color: active ? s.onSecondaryContainer : 'text.primary',
          },
          '&:active': {
            borderRadius: '12px',
            transform: 'scale(0.98)',
          },
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.4, minWidth: 0 }}>
          <Box sx={{ display: 'grid', placeItems: 'center', flexShrink: 0, '& svg': { fontSize: 18 } }}>{item.icon}</Box>
          <Box component="span" sx={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            {item.label}
          </Box>
        </Box>
        {item.badge !== undefined && item.badge > 0 && (
          <Box
            component="span"
            sx={{
              fontSize: '0.71rem',
              fontWeight: 600,
              bgcolor: 'primary.main',
              color: 'primary.contrastText',
              px: 0.85,
              py: 0.12,
              borderRadius: '10px',
              lineHeight: 1.4,
              flexShrink: 0,
            }}
          >
            {item.badge > 99 ? '99+' : item.badge}
          </Box>
        )}
      </ButtonBase>
    )
  }

  const sectionLabel = (text: string, action?: ReactNode) => (
    <Box
      sx={{
        position: 'relative',
        zIndex: 1,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        pl: 2,
        pr: 0.75,
        pt: 1.75,
        pb: 0.5,
      }}
    >
      <Typography
        sx={{
          fontSize: '0.72rem',
          fontWeight: 600,
          color: 'text.secondary',
          letterSpacing: '0.02em',
        }}
      >
        {text}
      </Typography>
      {action}
    </Box>
  )

  const usedPct =
    quota && quota.total_capacity > 0
      ? Math.min(100, Math.round((quota.used_bytes / quota.total_capacity) * 100))
      : 0
  const reservedPct =
    quota && quota.total_capacity > 0
      ? Math.min(100 - usedPct, Math.round((quota.reserved_bytes / quota.total_capacity) * 100))
      : 0

  const trashTargetId = activeProjectId ?? (projects?.[0] ? String(projects[0].id) : null)

  return (
    <Box
      component="aside"
      sx={{
        width: SIDEBAR_WIDTH,
        flexShrink: 0,
        display: { xs: 'none', md: 'flex' },
        flexDirection: 'column',
        minHeight: 0,
        pt: 0.5,
      }}
    >
      <Box
        ref={glideRef}
        sx={{
          position: 'relative',
          flex: 1,
          overflowY: 'auto',
          display: 'flex',
          flexDirection: 'column',
          gap: 0.35,
          pr: 0.5,
        }}
      >
        {renderPill({
          key: 'inbox',
          to: '/inbox',
          label: 'Входящие',
          icon: <InboxOutlinedIcon />,
          active: location.pathname.startsWith('/inbox'),
          badge: sync?.unread_count ?? 0,
        })}

        {sectionLabel(
          'Проекты',
          <Tooltip title="Создать проект">
            <IconButton
              size="small"
              onClick={() => navigate('/?create=1')}
              aria-label="Создать проект"
              sx={{ width: 24, height: 24, borderRadius: '12px', color: 'text.secondary' }}
            >
              <AddIcon sx={{ fontSize: 16 }} />
            </IconButton>
          </Tooltip>,
        )}
        {renderPill({
          key: 'projects-all',
          to: '/',
          label: 'Все проекты',
          icon: <WorkspacesOutlinedIcon />,
          active: location.pathname === '/' && !rootFilter,
        })}
        {(projects ?? []).slice(0, 12).map((p) =>
          renderPill({
            key: `proj-${p.id}`,
            to: `/projects/${p.id}`,
            label: p.name,
            icon: p.project_type === 'public' ? <PublicOutlinedIcon /> : <FolderOutlinedIcon />,
            active: location.pathname === `/projects/${p.id}` && !isTrashView,
          }),
        )}

        {sectionLabel('Разделы')}
        {renderPill({
          key: 'shared',
          to: '/?filter=shared',
          label: 'Доступные мне',
          icon: <PeopleOutlineIcon />,
          active: rootFilter === 'shared',
        })}
        {renderPill({
          key: 'public',
          to: '/?filter=public',
          label: 'Публичные',
          icon: <PublicOutlinedIcon />,
          active: rootFilter === 'public',
        })}
        {trashTargetId &&
          renderPill({
            key: 'trash',
            to: `/projects/${trashTargetId}?view=trash`,
            label: 'Корзина',
            icon: <DeleteOutlinedIcon />,
            active: isTrashView,
          })}
        {renderPill({
          key: 'settings',
          to: '/profile',
          label: 'Настройки',
          icon: <SettingsOutlinedIcon />,
          active: location.pathname.startsWith('/profile'),
        })}

        {isModerator && (
          <>
            {sectionLabel('Модерация')}
            {renderPill({
              key: 'moderation',
              to: '/moderation',
              label: 'Жалобы',
              icon: <GavelOutlinedIcon />,
              active: location.pathname.startsWith('/moderation'),
            })}
          </>
        )}

        {isAdmin && (
          <>
            {sectionLabel('Администрирование')}
            {renderPill({
              key: 'admin-users',
              to: '/admin/users',
              label: 'Пользователи',
              icon: <AdminPanelSettingsOutlinedIcon />,
              active: location.pathname.startsWith('/admin/users'),
            })}
            {renderPill({
              key: 'admin-jobs',
              to: '/admin/jobs',
              label: 'Задачи обработки',
              icon: <PlaylistAddCheckCircleOutlinedIcon />,
              active: location.pathname.startsWith('/admin/jobs'),
            })}
            {renderPill({
              key: 'admin-activity',
              to: '/admin/activity',
              label: 'Активность',
              icon: <HistoryOutlinedIcon />,
              active: location.pathname.startsWith('/admin/activity'),
            })}
            {renderPill({
              key: 'admin-audit',
              to: '/admin/audit',
              label: 'Аудит входов',
              icon: <SecurityOutlinedIcon />,
              active: location.pathname.startsWith('/admin/audit'),
            })}
          </>
        )}
      </Box>

      {quota && (
        <ButtonBase
          onClick={() => navigate('/profile?tab=storage')}
          sx={{
            mt: 1.25,
            p: 1.75,
            borderRadius: '16px',
            bgcolor: 'background.paper',
            border: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'stretch',
            textAlign: 'left',
            gap: 1,
            transition: 'border-color 180ms cubic-bezier(0.2, 0, 0, 1), transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            '&:hover': { borderColor: s.outline },
            '&:active': { transform: 'scale(0.98)' },
          }}
        >
          <Box sx={{ display: 'flex', justifyContent: 'space-between', fontSize: '0.75rem', color: 'text.secondary' }}>
            <span>Хранилище</span>
            <Box component="span" sx={{ fontVariantNumeric: 'tabular-nums' }}>
              {formatBytes(quota.used_bytes)} / {formatBytes(quota.total_capacity)}
            </Box>
          </Box>
          <Box sx={{ height: 6, borderRadius: 9999, bgcolor: s.surfaceContainerHigh, overflow: 'hidden', display: 'flex' }}>
            <Box sx={{ height: '100%', width: `${usedPct}%`, bgcolor: 'primary.main', transition: 'width 0.3s ease' }} />
            {reservedPct > 0 && (
              <Box sx={{ height: '100%', width: `${reservedPct}%`, bgcolor: s.onWarnContainer, transition: 'width 0.3s ease' }} />
            )}
          </Box>
          {quota.reserved_bytes > 0 && (
            <Typography sx={{ fontSize: '0.7rem', color: s.onWarnContainer }}>
              Резерв: {formatBytes(quota.reserved_bytes)}
            </Typography>
          )}
        </ButtonBase>
      )}
    </Box>
  )
}

export { SIDEBAR_WIDTH }
