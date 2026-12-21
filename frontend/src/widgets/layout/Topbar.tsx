import { Box, IconButton, Tooltip, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import SearchIcon from '@mui/icons-material/Search'
import CloseIcon from '@mui/icons-material/Close'
import TuneOutlinedIcon from '@mui/icons-material/TuneOutlined'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined'
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { NavLink, useLocation, useMatch, useNavigate } from 'react-router'
import { ProfileMenu } from '@/shared/ui/users'
import { M3CookieBrand } from '@/shared/ui/expressive'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'

export default function Topbar() {
  const theme = useTheme()
  const palette = useUiStore((st) => st.palette)
  const s = getSurfaceTokens(theme.palette.mode, palette)
  const navigate = useNavigate()
  const location = useLocation()
  const setTheme = useUiStore((st) => st.setTheme)
  const inspectorOpen = useUiStore((st) => st.inspectorOpen)
  const toggleInspector = useUiStore((st) => st.toggleInspector)
  const searchFiltersOpen = useUiStore((st) => st.searchFiltersOpen)
  const setSearchFiltersOpen = useUiStore((st) => st.setSearchFiltersOpen)
  const isFileRoute = Boolean(useMatch('/files/:fileId'))
  const isProjectRoute = Boolean(useMatch('/projects/:projectId'))
  const isSearchRoute = location.pathname === '/search'
  const showInspectorBtn = isProjectRoute || isFileRoute || isSearchRoute
  const [query, setQuery] = useState('')
  const inputRef = useRef<HTMLInputElement | null>(null)

  useEffect(() => {
    const params = new URLSearchParams(location.search)
    setQuery(location.pathname === '/search' ? (params.get('q') ?? '') : '')
  }, [location.pathname, location.search])

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        inputRef.current?.focus()
        inputRef.current?.select()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    const trimmed = query.trim()
    const params = new URLSearchParams(location.pathname === '/search' ? location.search : '')
    if (trimmed) params.set('q', trimmed)
    else params.delete('q')
    const qs = params.toString()
    navigate(qs ? `/search?${qs}` : '/search')
  }

  const clearQuery = () => {
    setQuery('')
    if (location.pathname === '/search') {
      const params = new URLSearchParams(location.search)
      params.delete('q')
      const qs = params.toString()
      navigate(qs ? `/search?${qs}` : '/search')
    }
  }

  const toggleSearchFilters = () => {
    const next = !searchFiltersOpen
    setSearchFiltersOpen(next)
    if (next && location.pathname !== '/search') {
      const trimmed = query.trim()
      navigate(trimmed ? `/search?q=${encodeURIComponent(trimmed)}` : '/search')
    }
  }

  const toggleThemeMode = () => {
    setTheme(theme.palette.mode === 'light' ? 'dark' : 'light')
  }

  const hasFiltersActive =
    searchFiltersOpen ||
    (isSearchRoute &&
      Boolean(
        new URLSearchParams(location.search).get('tags') ||
          new URLSearchParams(location.search).get('taken_from') ||
          new URLSearchParams(location.search).get('taken_to'),
      ))

  return (
    <Box
      component="header"
      sx={{
        height: 64,
        flexShrink: 0,
        display: 'grid',
        gridTemplateColumns: { xs: 'auto 1fr auto', md: '240px 1fr auto' },
        alignItems: 'center',
        px: 2,
        gap: 2,
      }}
    >
      <Box
        component={NavLink}
        to="/"
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: 1.35,
          textDecoration: 'none',
          color: 'text.primary',
          width: 'fit-content',
          userSelect: 'none',
          pl: { md: 0.5 },
          '&:hover .m3-brand-cookie::before': { transform: 'rotate(22.5deg) scale(1.08)' },
          '&:active .m3-brand-cookie::before': { transform: 'rotate(45deg) scale(0.94)' },
        }}
      >
        <M3CookieBrand size={38} />
        <Typography
          sx={{
            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
            fontSize: '1.22rem',
            fontWeight: 600,
            letterSpacing: '-0.02em',
            lineHeight: 1,
          }}
        >
          Searchive
        </Typography>
      </Box>

      <Box
        component="form"
        onSubmit={submit}
        sx={{
          width: '100%',
          maxWidth: 660,
          height: 46,
          borderRadius: '23px',
          bgcolor: s.surfaceContainer,
          border: '1px solid transparent',
          display: 'flex',
          alignItems: 'center',
          pl: 2,
          pr: 1,
          gap: 1,
          transition: 'background-color 160ms cubic-bezier(0.2, 0, 0, 1), border-color 160ms cubic-bezier(0.2, 0, 0, 1)',
          '&:focus-within': {
            bgcolor: s.surface,
            borderColor: 'primary.main',
          },
        }}
      >
        <SearchIcon sx={{ fontSize: 19, color: 'text.secondary', flexShrink: 0 }} />
        <Box
          ref={inputRef}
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
            fontSize: '0.89rem',
            '&::placeholder': {
              color: 'text.secondary',
              opacity: 1,
            },
          }}
        />
        {query ? (
          <IconButton size="small" onClick={clearQuery} aria-label="Очистить поиск" sx={{ width: 30, height: 30 }}>
            <CloseIcon sx={{ fontSize: 16 }} />
          </IconButton>
        ) : (
          <Box
            component="span"
            sx={{
              display: { xs: 'none', sm: 'inline-flex' },
              fontFamily: '"JetBrains Mono", monospace',
              fontSize: '0.68rem',
              px: 0.9,
              py: 0.2,
              borderRadius: '12px',
              bgcolor: s.surface,
              color: s.textMuted,
              border: `1px solid ${s.outlineVariant}`,
              userSelect: 'none',
            }}
          >
            Ctrl+K
          </Box>
        )}
        <Tooltip title="Фильтры поиска (EXIF и теги)">
          <IconButton
            size="small"
            onClick={toggleSearchFilters}
            aria-label="Фильтры поиска"
            sx={{
              width: 32,
              height: 32,
              bgcolor: hasFiltersActive ? s.secondaryContainer : 'transparent',
              color: hasFiltersActive ? s.onSecondaryContainer : 'text.secondary',
              '&:hover': { bgcolor: hasFiltersActive ? s.secondaryContainer : s.surfaceContainerHigh },
            }}
          >
            <TuneOutlinedIcon sx={{ fontSize: 17 }} />
          </IconButton>
        </Tooltip>
      </Box>

      <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexShrink: 0 }}>
        <Tooltip title={theme.palette.mode === 'light' ? 'Тёмная тема' : 'Светлая тема'}>
          <IconButton
            onClick={toggleThemeMode}
            sx={{
              width: 40,
              height: 40,
              color: 'text.secondary',
              '& svg': { transition: 'transform 360ms cubic-bezier(0.34, 1.4, 0.64, 1)' },
              '&:hover svg': { transform: 'rotate(-20deg) scale(1.08)' },
            }}
          >
            {theme.palette.mode === 'light' ? (
              <DarkModeOutlinedIcon fontSize="small" />
            ) : (
              <LightModeOutlinedIcon fontSize="small" />
            )}
          </IconButton>
        </Tooltip>
        {showInspectorBtn && (
          <Tooltip title={inspectorOpen ? 'Скрыть сведения' : 'Показать сведения'}>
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
        )}
        <ProfileMenu />
      </Box>
    </Box>
  )
}

export function BrandMark({ size = 36 }: { size?: number }) {
  return <M3CookieBrand size={size} />
}
