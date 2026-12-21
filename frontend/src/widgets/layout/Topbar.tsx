import { Box, IconButton, Tooltip, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import SearchIcon from '@mui/icons-material/Search'
import CloseIcon from '@mui/icons-material/Close'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined'
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined'
import { useEffect, useState, type FormEvent } from 'react'
import { NavLink, useLocation, useNavigate } from 'react-router'
import { ProfileMenu } from '@/shared/ui/users'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'

export default function Topbar() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const navigate = useNavigate()
  const location = useLocation()
  const setTheme = useUiStore((st) => st.setTheme)
  const inspectorOpen = useUiStore((st) => st.inspectorOpen)
  const toggleInspector = useUiStore((st) => st.toggleInspector)
  const [query, setQuery] = useState('')

  useEffect(() => {
    const params = new URLSearchParams(location.search)
    setQuery(location.pathname === '/search' ? (params.get('q') ?? '') : '')
  }, [location.pathname, location.search])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    const trimmed = query.trim()
    if (trimmed) {
      navigate(`/search?q=${encodeURIComponent(trimmed)}`)
    } else if (location.pathname === '/search') {
      navigate('/search')
    }
  }

  const clearQuery = () => {
    setQuery('')
    if (location.pathname === '/search') {
      navigate('/search')
    }
  }

  const toggleThemeMode = () => {
    setTheme(theme.palette.mode === 'light' ? 'dark' : 'light')
  }

  const actions = (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexShrink: 0 }}>
      <Tooltip title={theme.palette.mode === 'light' ? 'Тёмная тема' : 'Светлая тема'}>
        <IconButton onClick={toggleThemeMode} sx={{ width: 40, height: 40, color: 'text.secondary' }}>
          {theme.palette.mode === 'light' ? <DarkModeOutlinedIcon fontSize="small" /> : <LightModeOutlinedIcon fontSize="small" />}
        </IconButton>
      </Tooltip>
      <Tooltip title={inspectorOpen ? 'Скрыть панель сведений' : 'Показать панель сведений'}>
        <IconButton
          onClick={toggleInspector}
          sx={{
            width: 40,
            height: 40,
            bgcolor: inspectorOpen ? s.secondaryContainer : 'transparent',
            color: inspectorOpen ? s.onSecondaryContainer : 'text.secondary',
            '&:hover': {
              bgcolor: inspectorOpen ? s.secondaryContainer : s.surfaceContainerHigh,
            },
          }}
        >
          <InfoOutlinedIcon fontSize="small" />
        </IconButton>
      </Tooltip>
      <ProfileMenu />
    </Box>
  )

  return (
    <Box
      component="header"
      sx={{
        height: 64,
        flexShrink: 0,
        display: 'flex',
        alignItems: 'center',
        px: 2,
        gap: 2,
      }}
    >
      <Box
        sx={{
          width: { xs: 'auto', md: 240 },
          flexShrink: 0,
          display: 'flex',
          alignItems: 'center',
          pl: { md: 0.5 },
        }}
      >
        <Box
          component={NavLink}
          to="/"
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1.4,
            textDecoration: 'none',
            color: 'text.primary',
            width: 'fit-content',
          }}
        >
          <BrandMark size={36} />
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.22rem',
              fontWeight: 700,
              letterSpacing: '-0.025em',
              lineHeight: 1,
            }}
          >
            Searchive
          </Typography>
        </Box>
      </Box>

      <Box
        sx={{
          flex: 1,
          minWidth: 0,
          position: 'relative',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Box
          component="form"
          onSubmit={submit}
          sx={{
            width: '100%',
            maxWidth: 620,
            mx: { md: inspectorOpen ? 0 : '140px' },
            height: 44,
            borderRadius: 9999,
            bgcolor: 'background.paper',
            border: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            alignItems: 'center',
            px: 2,
            gap: 1.25,
            transition: 'border-color 0.15s ease',
            '&:focus-within': {
              borderColor: 'primary.main',
            },
          }}
        >
          <SearchIcon sx={{ fontSize: 20, color: 'text.secondary', flexShrink: 0 }} />
          <Box
            component="input"
            value={query}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) => setQuery(e.target.value)}
            placeholder="Поиск по содержимому файлов, тексту на фото и тегам"
            aria-label="Поиск по файлам"
            sx={{
              flex: 1,
              minWidth: 0,
              border: 'none',
              outline: 'none',
              bgcolor: 'transparent',
              color: 'text.primary',
              font: 'inherit',
              fontSize: '0.9rem',
              '&::placeholder': {
                color: 'text.secondary',
                opacity: 1,
              },
            }}
          />
          {query && (
            <IconButton size="small" onClick={clearQuery} aria-label="Очистить поиск" sx={{ width: 28, height: 28 }}>
              <CloseIcon sx={{ fontSize: 16 }} />
            </IconButton>
          )}
        </Box>

        {!inspectorOpen && (
          <Box
            sx={{
              display: { xs: 'none', md: 'flex' },
              position: 'absolute',
              right: 0,
              alignItems: 'center',
            }}
          >
            {actions}
          </Box>
        )}
      </Box>

      {inspectorOpen ? (
        <Box
          sx={{
            width: { xs: 'auto', md: 296, lg: 336 },
            flexShrink: 0,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'flex-end',
          }}
        >
          {actions}
        </Box>
      ) : (
        <Box sx={{ display: { xs: 'flex', md: 'none' }, alignItems: 'center', flexShrink: 0 }}>{actions}</Box>
      )}
    </Box>
  )
}

export function BrandMark({ size = 36 }: { size?: number }) {
  const theme = useTheme()

  return (
    <Box
      component="svg"
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 64 64"
      fill="none"
      sx={{ width: size, height: size, flexShrink: 0, display: 'block' }}
    >
      <rect width="64" height="64" rx="18" fill={theme.palette.primary.main} />
      <path
        d="M16 23C16 19.6863 18.6863 17 22 17H28.5L32.5 21H42C45.3137 21 48 23.6863 48 27V41C48 44.3137 45.3137 47 42 47H22C18.6863 47 16 44.3137 16 41V23Z"
        fill={theme.palette.primary.light}
      />
      <circle cx="31" cy="34" r="7.5" stroke={theme.palette.primary.contrastText} strokeWidth="3.2" />
      <path d="M36.5 39.5L42.5 45.5" stroke={theme.palette.primary.contrastText} strokeWidth="3.6" strokeLinecap="round" />
    </Box>
  )
}
