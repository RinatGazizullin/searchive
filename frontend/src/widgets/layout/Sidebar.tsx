import { Box, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import InboxOutlinedIcon from '@mui/icons-material/InboxOutlined'
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined'
import PublicOutlinedIcon from '@mui/icons-material/PublicOutlined'
import WorkspacesOutlinedIcon from '@mui/icons-material/WorkspacesOutlined'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import GavelOutlinedIcon from '@mui/icons-material/GavelOutlined'
import AdminPanelSettingsOutlinedIcon from '@mui/icons-material/AdminPanelSettingsOutlined'
import PlaylistAddCheckCircleOutlinedIcon from '@mui/icons-material/PlaylistAddCheckCircleOutlined'
import HistoryOutlinedIcon from '@mui/icons-material/HistoryOutlined'
import SecurityOutlinedIcon from '@mui/icons-material/SecurityOutlined'
import { NavLink, useLocation, useMatch } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useAuthStore } from '@/app/store/auth'
import { activityApi, meApi, projectsApi } from '@/shared/api/endpoints'
import { formatBytes } from '@/shared/lib/format'
import { getSurfaceTokens } from '@/app/theme'

const SIDEBAR_WIDTH = 240

interface NavItem {
  to: string
  label: string
  icon: ReactNode
  active?: boolean
  badge?: number
}

export default function Sidebar() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const location = useLocation()
  const projectMatch = useMatch('/projects/:projectId')
  const activeProjectId = projectMatch?.params.projectId
  const isTrashView = new URLSearchParams(location.search).get('view') === 'trash'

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

  const renderPill = (item: NavItem) => {
    const active = Boolean(item.active)
    return (
      <Box
        key={item.to}
        component={NavLink}
        to={item.to}
        sx={{
          height: 40,
          px: 2,
          borderRadius: 9999,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1.25,
          textDecoration: 'none',
          fontSize: '0.865rem',
          fontWeight: active ? 600 : 500,
          color: active ? s.onSecondaryContainer : 'text.secondary',
          bgcolor: active ? s.secondaryContainer : 'transparent',
          transition: 'background-color 0.12s ease, color 0.12s ease',
          '&:hover': {
            bgcolor: active ? s.secondaryContainer : s.surfaceContainerHigh,
            color: active ? s.onSecondaryContainer : 'text.primary',
          },
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5, minWidth: 0 }}>
          <Box sx={{ display: 'grid', placeItems: 'center', flexShrink: 0, '& svg': { fontSize: 19 } }}>{item.icon}</Box>
          <Box component="span" sx={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            {item.label}
          </Box>
        </Box>
        {item.badge !== undefined && item.badge > 0 && (
          <Box
            component="span"
            sx={{
              fontSize: '0.72rem',
              fontWeight: 600,
              bgcolor: 'primary.main',
              color: 'primary.contrastText',
              px: 0.9,
              py: 0.15,
              borderRadius: 9999,
              lineHeight: 1.4,
              flexShrink: 0,
            }}
          >
            {item.badge > 99 ? '99+' : item.badge}
          </Box>
        )}
      </Box>
    )
  }

  const sectionLabel = (text: string) => (
    <Typography
      sx={{
        fontSize: '0.72rem',
        fontWeight: 600,
        color: 'text.secondary',
        px: 2,
        pt: 2,
        pb: 0.5,
        letterSpacing: '0.02em',
      }}
    >
      {text}
    </Typography>
  )

  const usedPct =
    quota && quota.total_capacity > 0
      ? Math.min(100, Math.round(((quota.used_bytes + quota.reserved_bytes) / quota.total_capacity) * 100))
      : 0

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
        sx={{
          flex: 1,
          overflowY: 'auto',
          display: 'flex',
          flexDirection: 'column',
          gap: 0.75,
          pr: 0.5,
        }}
      >
        {renderPill({
          to: '/inbox',
          label: 'Входящие',
          icon: <InboxOutlinedIcon />,
          active: location.pathname.startsWith('/inbox'),
          badge: sync?.unread_count ?? 0,
        })}

        {sectionLabel('Проекты')}
        {renderPill({
          to: '/',
          label: 'Все проекты',
          icon: <WorkspacesOutlinedIcon />,
          active: location.pathname === '/',
        })}
        {(projects ?? []).slice(0, 12).map((p) =>
          renderPill({
            to: `/projects/${p.id}`,
            label: p.name,
            icon: p.project_type === 'public' ? <PublicOutlinedIcon /> : <FolderOutlinedIcon />,
            active: location.pathname === `/projects/${p.id}` && !isTrashView,
          }),
        )}

        {activeProjectId && (
          <>
            {sectionLabel('Разделы')}
            {renderPill({
              to: `/projects/${activeProjectId}?view=trash`,
              label: 'Корзина',
              icon: <DeleteOutlinedIcon />,
              active: isTrashView,
            })}
          </>
        )}

        {isModerator && (
          <>
            {sectionLabel('Модерация')}
            {renderPill({
              to: '/moderation',
              label: 'Репорты',
              icon: <GavelOutlinedIcon />,
              active: location.pathname.startsWith('/moderation'),
            })}
          </>
        )}

        {isAdmin && (
          <>
            {sectionLabel('Администрирование')}
            {renderPill({
              to: '/admin/users',
              label: 'Пользователи',
              icon: <AdminPanelSettingsOutlinedIcon />,
              active: location.pathname.startsWith('/admin/users'),
            })}
            {renderPill({
              to: '/admin/jobs',
              label: 'Задачи обработки',
              icon: <PlaylistAddCheckCircleOutlinedIcon />,
              active: location.pathname.startsWith('/admin/jobs'),
            })}
            {renderPill({
              to: '/admin/activity',
              label: 'Активность',
              icon: <HistoryOutlinedIcon />,
              active: location.pathname.startsWith('/admin/activity'),
            })}
            {renderPill({
              to: '/admin/audit',
              label: 'Аудит входов',
              icon: <SecurityOutlinedIcon />,
              active: location.pathname.startsWith('/admin/audit'),
            })}
          </>
        )}
      </Box>

      {quota && (
        <Box
          sx={{
            mt: 1.5,
            p: 1.75,
            borderRadius: '20px',
            bgcolor: 'background.paper',
            border: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            flexDirection: 'column',
            gap: 1,
          }}
        >
          <Box sx={{ display: 'flex', justifyContent: 'space-between', fontSize: '0.76rem', color: 'text.secondary' }}>
            <span>Хранилище</span>
            <Box component="span" sx={{ fontVariantNumeric: 'tabular-nums' }}>
              {formatBytes(quota.used_bytes)} / {formatBytes(quota.total_capacity)}
            </Box>
          </Box>
          <Box sx={{ height: 6, borderRadius: 9999, bgcolor: s.surfaceContainerHigh, overflow: 'hidden' }}>
            <Box
              sx={{
                height: '100%',
                width: `${usedPct}%`,
                borderRadius: 9999,
                bgcolor: 'primary.main',
                transition: 'width 0.3s ease',
              }}
            />
          </Box>
        </Box>
      )}
    </Box>
  )
}

export { SIDEBAR_WIDTH }
