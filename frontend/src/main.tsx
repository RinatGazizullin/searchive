import { StrictMode, useEffect, useMemo } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { QueryClientProvider } from '@tanstack/react-query'
import CssBaseline from '@mui/material/CssBaseline'
import { ThemeProvider } from '@mui/material/styles'
import { buildTheme } from '@/app/theme'
import { queryClient } from '@/app/queryClient'
import { useUiStore } from '@/app/store/ui'
import App from '@/app/App'

function ThemedApp() {
  const themeType = useUiStore((s) => s.theme)
  const palette = useUiStore((s) => s.palette)
  const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
  const mode = themeType === 'system' ? (prefersDark ? 'dark' : 'light') : themeType
  const theme = useMemo(() => buildTheme(mode, palette), [mode, palette])

  useEffect(() => {
    const fg = theme.palette.primary.contrastText
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none"><rect width="64" height="64" rx="18" fill="${theme.palette.primary.main}"/><path d="M16 23C16 19.6863 18.6863 17 22 17H28.5L32.5 21H42C45.3137 21 48 23.6863 48 27V41C48 44.3137 45.3137 47 42 47H22C18.6863 47 16 44.3137 16 41V23Z" fill="${theme.palette.primary.light}"/><circle cx="31" cy="34" r="7.5" stroke="${fg}" stroke-width="3.2"/><path d="M36.5 39.5L42.5 45.5" stroke="${fg}" stroke-width="3.6" stroke-linecap="round"/></svg>`
    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    if (link) {
      link.href = `data:image/svg+xml,${encodeURIComponent(svg)}`
    }
  }, [theme])

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </ThemeProvider>
  )
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <ThemedApp />
    </QueryClientProvider>
  </StrictMode>,
)
