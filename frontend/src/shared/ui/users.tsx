import { Avatar, AvatarGroup, Box, Divider, IconButton, Menu, MenuItem, Tooltip, Typography } from '@mui/material'
import { useState, type ReactNode } from 'react'
import { useNavigate } from 'react-router'
import { fullName, initials } from '@/shared/lib/format'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import type { ThemeType, User } from '@/shared/api/types'
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined'
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined'
import BrightnessAutoOutlinedIcon from '@mui/icons-material/BrightnessAutoOutlined'
import LogoutIcon from '@mui/icons-material/Logout'
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined'

const AVATAR_TONES = [
  { bg: 'var(--md-primary-container)', fg: 'var(--md-on-primary-container)' },
  { bg: 'var(--md-secondary-container)', fg: 'var(--md-on-secondary-container)' },
  { bg: 'var(--md-tertiary-container)', fg: 'var(--md-on-tertiary-container)' },
] as const

function pickAvatarTone(seed: string) {
  let hash = 0
  for (let i = 0; i < seed.length; i++) {
    hash = (hash * 31 + seed.charCodeAt(i)) >>> 0
  }
  return AVATAR_TONES[hash % AVATAR_TONES.length]
}

export function UserAvatar({
  user,
  size = 32,
  useThemeColor = false,
  interactive = false,
}: {
  user?: Pick<User, 'username' | 'first_name' | 'second_name'> | null
  size?: number
  useThemeColor?: boolean
  interactive?: boolean
}) {
  const name = fullName(user)
  const radius = Math.round(size / 2)
  const tone = pickAvatarTone(user?.username ?? name)
  return (
    <Tooltip title={name}>
      <Avatar
        sx={{
          width: size,
          height: size,
          borderRadius: `${radius}px`,
          fontSize: size * 0.39,
          fontWeight: 600,
          bgcolor: useThemeColor ? 'var(--md-primary)' : tone.bg,
          color: useThemeColor ? 'var(--md-on-primary)' : tone.fg,
          transition:
            'border-radius 220ms cubic-bezier(0.2, 0, 0, 1), transform 220ms cubic-bezier(0.34, 1.4, 0.64, 1)',
          ...(interactive
            ? {
                '&:hover': { borderRadius: `${Math.round(size * 0.32)}px`, transform: 'scale(1.05)' },
              }
            : {}),
        }}
      >
        {initials(user)}
      </Avatar>
    </Tooltip>
  )
}

export function UserCell({ user }: { user?: Pick<User, 'id' | 'username' | 'first_name' | 'second_name'> | null }) {
  if (!user) return <Box sx={{ color: 'text.secondary' }}>—</Box>
  return (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, minWidth: 0 }}>
      <UserAvatar user={user} size={30} />
      <Box sx={{ minWidth: 0 }}>
        <Typography variant="body2" fontWeight={500} lineHeight={1.2} noWrap>
          {fullName(user)}
        </Typography>
        <Typography variant="caption" color="text.secondary" noWrap display="block">
          @{user.username}
        </Typography>
      </Box>
    </Box>
  )
}

export function ProfileMenu() {
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const theme = useUiStore((s) => s.theme)
  const setTheme = useUiStore((s) => s.setTheme)
  const navigate = useNavigate()
  const [anchor, setAnchor] = useState<HTMLElement | null>(null)

  const themeOptions: Array<{ value: ThemeType; label: string; icon: ReactNode }> = [
    { value: 'light', label: 'Светлая', icon: <LightModeOutlinedIcon fontSize="small" /> },
    { value: 'dark', label: 'Тёмная', icon: <DarkModeOutlinedIcon fontSize="small" /> },
    { value: 'system', label: 'Системная', icon: <BrightnessAutoOutlinedIcon fontSize="small" /> },
  ]

  return (
    <>
      <IconButton onClick={(e) => setAnchor(e.currentTarget)} sx={{ p: 0.4 }} aria-label="Аккаунт">
        <UserAvatar user={user} size={34} useThemeColor interactive />
      </IconButton>
      <Menu
        anchorEl={anchor}
        open={Boolean(anchor)}
        onClose={() => setAnchor(null)}
        slotProps={{ paper: { sx: { minWidth: 236 } } }}
      >
        <Box sx={{ px: 1.5, py: 1 }}>
          <Typography variant="body2" fontWeight={600} noWrap>
            {fullName(user)}
          </Typography>
          <Typography variant="caption" color="text.secondary" noWrap display="block">
            @{user?.username}
          </Typography>
        </Box>
        <Divider sx={{ my: 0.5 }} />
        <MenuItem
          onClick={() => {
            setAnchor(null)
            navigate('/profile')
          }}
        >
          <SettingsOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} />
          Настройки
        </MenuItem>
        <Divider sx={{ my: 0.5 }} />
        <Typography
          sx={{
            px: 1.5,
            pt: 0.5,
            pb: 0.25,
            fontSize: '0.68rem',
            fontWeight: 600,
            textTransform: 'uppercase',
            letterSpacing: '0.04em',
            color: 'var(--md-on-surface-muted)',
          }}
        >
          Тема
        </Typography>
        {themeOptions.map((opt) => (
          <MenuItem
            key={opt.value}
            selected={theme === opt.value}
            onClick={() => {
              setTheme(opt.value)
              setAnchor(null)
            }}
          >
            <Box sx={{ mr: 1.25, display: 'flex' }}>{opt.icon}</Box>
            {opt.label}
          </MenuItem>
        ))}
        <Divider sx={{ my: 0.5 }} />
        <MenuItem
          onClick={() => {
            setAnchor(null)
            void logout().then(() => navigate('/login'))
          }}
          sx={{ color: 'var(--md-error)' }}
        >
          <LogoutIcon fontSize="small" sx={{ mr: 1.25 }} />
          Выйти
        </MenuItem>
      </Menu>
    </>
  )
}

export function AvatarStack({
  users,
  max = 4,
}: {
  users: Array<Pick<User, 'username' | 'first_name' | 'second_name'>>
  max?: number
}) {
  return (
    <AvatarGroup max={max} sx={{ '& .MuiAvatar-root': { width: 28, height: 28, fontSize: '0.7rem', borderColor: 'var(--md-surface)' } }}>
      {users.map((u, i) => (
        <UserAvatar key={i} user={u} size={28} />
      ))}
    </AvatarGroup>
  )
}
