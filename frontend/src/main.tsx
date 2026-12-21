import { StrictMode, useEffect, useMemo, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { QueryClientProvider } from '@tanstack/react-query'
import CssBaseline from '@mui/material/CssBaseline'
import { ThemeProvider } from '@mui/material/styles'
import { buildTheme, getSurfaceTokens } from '@/app/theme'
import { queryClient } from '@/app/queryClient'
import { triggerThemeTransition, useUiStore } from '@/app/store/ui'
import { M3_COOKIE_PATH, M3ClipDefs } from '@/shared/ui/expressive'
import { SonnerToaster } from '@/shared/ui/toast'
import { GambleBanSplash } from '@/widgets/gambling/StorageCasinoModal'
import App from '@/app/App'

function ThemedApp() {
  const themeType = useUiStore((s) => s.theme)
  const palette = useUiStore((s) => s.palette)
  const [prefersDark, setPrefersDark] = useState(() => window.matchMedia('(prefers-color-scheme: dark)').matches)

  useEffect(() => {
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const onChange = (e: MediaQueryListEvent) => {
      triggerThemeTransition()
      setPrefersDark(e.matches)
    }
    mq.addEventListener('change', onChange)
    return () => mq.removeEventListener('change', onChange)
  }, [])

  const mode = themeType === 'system' ? (prefersDark ? 'dark' : 'light') : themeType
  const theme = useMemo(() => buildTheme(mode, palette), [mode, palette])

  useEffect(() => {
    const s = getSurfaceTokens(mode, palette)
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" fill="none"><path d="${M3_COOKIE_PATH}" fill="${s.primaryContainer}"/><circle cx="46" cy="46" r="15" stroke="${s.onPrimaryContainer}" stroke-width="6.5"/><path d="M57 57L70 70" stroke="${s.onPrimaryContainer}" stroke-width="7" stroke-linecap="round"/></svg>`
    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    if (link) {
      link.href = `data:image/svg+xml,${encodeURIComponent(svg)}`
    }
  }, [mode, palette])

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <M3ClipDefs />
      <BrowserRouter>
        <App />
        <GambleBanSplash />
      </BrowserRouter>
      <SonnerToaster />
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
