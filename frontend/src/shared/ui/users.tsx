import { Avatar, AvatarGroup, Box, IconButton, Menu, MenuItem, Tooltip, Typography } from '@mui/material'
import { useState, type ReactNode } from 'react'
import { useNavigate } from 'react-router'
import { avatarColor, fullName, initials } from '@/shared/lib/format'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import type { ThemeType, User } from '@/shared/api/types'
import DarkModeIcon from '@mui/icons-material/DarkMode'
import LightModeIcon from '@mui/icons-material/LightMode'
import BrightnessAutoIcon from '@mui/icons-material/BrightnessAuto'
import LogoutIcon from '@mui/icons-material/Logout'
import PersonIcon from '@mui/icons-material/Person'

export function UserAvatar({
  user,
  size = 32,
  useThemeColor = false,
}: {
  user?: Pick<User, 'username' | 'first_name' | 'second_name'> | null
  size?: number
  useThemeColor?: boolean
}) {
  const name = fullName(user)
  return (
    <Tooltip title={name}>
      <Avatar
        sx={{
          width: size,
          height: size,
          fontSize: size * 0.4,
          fontWeight: 600,
          bgcolor: useThemeColor ? 'primary.main' : avatarColor(user?.username ?? name),
          color: useThemeColor ? 'primary.contrastText' : '#FFFFFF',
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
    { value: 'light', label: 'Светлая', icon: <LightModeIcon fontSize="small" /> },
    { value: 'dark', label: 'Тёмная', icon: <DarkModeIcon fontSize="small" /> },
    { value: 'system', label: 'Системная', icon: <BrightnessAutoIcon fontSize="small" /> },
  ]

  return (
    <>
      <IconButton onClick={(e) => setAnchor(e.currentTarget)} sx={{ p: 0.5 }}>
        <UserAvatar user={user} size={34} useThemeColor />
      </IconButton>
      <Menu anchorEl={anchor} open={Boolean(anchor)} onClose={() => setAnchor(null)}>
        <MenuItem
          onClick={() => {
            setAnchor(null)
            navigate('/profile')
          }}
        >
          <PersonIcon fontSize="small" sx={{ mr: 1.25 }} />
          Профиль и настройки
        </MenuItem>
        <Box sx={{ px: 2, pt: 1 }}>
          <Box sx={{ fontSize: '0.7rem', textTransform: 'uppercase', color: 'text.secondary', mb: 0.5 }}>
            Тема оформления
          </Box>
        </Box>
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
        <MenuItem
          divider
          onClick={() => {
            setAnchor(null)
            void logout().then(() => navigate('/login'))
          }}
        >
          <LogoutIcon fontSize="small" sx={{ mr: 1.25 }} />
          Выйти
        </MenuItem>
      </Menu>
    </>
  )
}

export function AvatarStack({ users, max = 3 }: { users: Array<Pick<User, 'username' | 'first_name' | 'second_name'>>; max?: number }) {
  return (
    <AvatarGroup max={max} sx={{ '& .MuiAvatar-root': { width: 28, height: 28, fontSize: '0.7rem' } }}>
      {users.map((u, i) => (
        <UserAvatar key={i} user={u} size={28} />
      ))}
    </AvatarGroup>
  )
}