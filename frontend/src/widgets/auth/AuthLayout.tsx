import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Box, ButtonBase, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import { NavLink, Outlet, useLocation } from 'react-router'
import { getSurfaceTokens } from '@/app/theme'
import { useUiStore } from '@/app/store/ui'
import { M3CookieBrand, M3MorphLoader, bumpM3MorphPhase } from '@/shared/ui/expressive'

export default function AuthLayout() {
  const theme = useTheme()
  const palette = useUiStore((st) => st.palette)
  const s = getSurfaceTokens(theme.palette.mode, palette)
  const location = useLocation()
  const mode: 'login' | 'register' = location.pathname === '/register' ? 'register' : 'login'

  const innerRef = useRef<HTMLDivElement | null>(null)
  const hasMeasuredRef = useRef(false)
  const [contentHeight, setContentHeight] = useState<number | undefined>(undefined)
  const [enableHeightTransition, setEnableHeightTransition] = useState(false)

  useLayoutEffect(() => {
    const el = innerRef.current
    if (!el) return
    const measure = () => {
      const nextHeight = Math.ceil(el.getBoundingClientRect().height)
      if (nextHeight <= 0) return
      setContentHeight((prev) => {
        if (prev === nextHeight) return prev
        return nextHeight
      })
      if (!hasMeasuredRef.current) {
        hasMeasuredRef.current = true
      } else {
        setEnableHeightTransition(true)
      }
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  useEffect(() => {
    if (hasMeasuredRef.current) setEnableHeightTransition(true)
  }, [mode])

  const title = mode === 'login' ? 'Добро пожаловать' : 'Создать аккаунт'
  const subtitle =
    mode === 'login' ? 'Войдите в свой аккаунт Searchive' : 'Заполните данные для работы в Searchive'

  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'flex',
        bgcolor: s.surfaceDim,
      }}
    >
      <Box
        sx={{
          display: { xs: 'none', md: 'flex' },
          flexDirection: 'column',
          width: '48%',
          p: { md: 5, lg: 7 },
          position: 'relative',
          overflow: 'hidden',
          bgcolor: s.authPanelBg,
          borderRight: `1px solid ${s.outlineVariant}`,
        }}
      >
        <Box
          onClick={() => bumpM3MorphPhase()}
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1.4,
            width: 'fit-content',
            position: 'relative',
            zIndex: 1,
            cursor: 'pointer',
            userSelect: 'none',
            '& .m3-brand-cookie': {
              color: theme.palette.mode === 'dark' ? s.onPrimaryContainer : theme.palette.primary.main,
            },
            '& .m3-brand-cookie::before': {
              bgcolor: theme.palette.mode === 'dark' ? s.primaryContainer : s.surface,
            },
            '&:hover .m3-brand-cookie::before': { transform: 'rotate(22.5deg) scale(1.08)' },
            '&:active .m3-brand-cookie::before': { transform: 'rotate(45deg) scale(0.94)' },
          }}
        >
          <M3CookieBrand size={42} />
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.35rem',
              fontWeight: 700,
              letterSpacing: '-0.025em',
              color: theme.palette.mode === 'dark' ? 'text.primary' : s.onPrimaryContainer,
            }}
          >
            Searchive
          </Typography>
        </Box>

        <Box sx={{ maxWidth: 460, position: 'relative', zIndex: 1, my: 'auto' }}>
          <Box
            sx={{
              mb: 3,
              display: 'inline-flex',
              '& > div': {
                bgcolor: theme.palette.mode === 'dark' ? s.primaryContainer : s.surface,
                color: theme.palette.mode === 'dark' ? s.onPrimaryContainer : theme.palette.primary.main,
              },
            }}
          >
            <M3MorphLoader
              size={28}
              contained
              onClick={() => bumpM3MorphPhase()}
              title="Нажмите, чтобы сменить фигуру"
            />
          </Box>
          <Typography
            variant="h3"
            sx={{
              fontWeight: 700,
              lineHeight: 1.15,
              mb: 2,
              color: theme.palette.mode === 'dark' ? 'text.primary' : s.onPrimaryContainer,
            }}
          >
            Облачное хранилище с поиском по содержимому
          </Typography>
          <Typography
            sx={{
              fontSize: '0.98rem',
              lineHeight: 1.65,
              color: theme.palette.mode === 'dark' ? 'text.secondary' : s.onPrimaryContainer,
              opacity: theme.palette.mode === 'dark' ? 0.92 : 0.82,
            }}
          >
            Загружайте документы и фотографии — система распознает текст, извлечёт EXIF и авто-теги, а вы найдёте любой
            файл за секунду.
          </Typography>
        </Box>

        <Box
          aria-hidden="true"
          sx={{
            position: 'absolute',
            right: -36,
            bottom: -56,
            width: 320,
            height: 220,
            pointerEvents: 'none',
          }}
        >
          <Box
            sx={{
              position: 'absolute',
              left: 10,
              top: 0,
              width: 82,
              height: 82,
              bgcolor: s.tertiaryContainer,
              clipPath: 'url(#m3-cookie-clip)',
              animation: 'm3FloatSpin 16s ease-in-out infinite',
            }}
          />
          <Box
            sx={{
              position: 'absolute',
              right: 0,
              bottom: 0,
              width: 240,
              height: 165,
              borderRadius: '130px 130px 28px 28px',
              bgcolor: s.secondaryContainer,
            }}
          />
          <Box
            sx={{
              position: 'absolute',
              right: 28,
              bottom: 0,
              width: 185,
              height: 112,
              borderRadius: '110px 110px 22px 22px',
              bgcolor: theme.palette.mode === 'dark' ? s.primaryContainer : s.surface,
              opacity: theme.palette.mode === 'dark' ? 0.72 : 0.65,
            }}
          />
        </Box>
      </Box>

      <Box
        sx={{
          flex: 1,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          p: 3,
        }}
      >
        <Box
          sx={{
            width: '100%',
            maxWidth: 430,
            bgcolor: 'background.paper',
            borderRadius: '24px',
            border: '1px solid',
            borderColor: 'divider',
            p: { xs: 3, sm: 4 },
          }}
        >
          <Box
            sx={{
              position: 'relative',
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              p: '4px',
              mb: 3,
              borderRadius: '22px',
              bgcolor: s.surfaceContainer,
            }}
          >
            <Box
              aria-hidden="true"
              sx={{
                position: 'absolute',
                top: 4,
                bottom: 4,
                left: 4,
                width: 'calc(50% - 4px)',
                borderRadius: '18px',
                bgcolor: s.secondaryContainer,
                transform: mode === 'register' ? 'translateX(100%)' : 'translateX(0%)',
                transition: 'transform 320ms cubic-bezier(0.22, 1.15, 0.36, 1)',
                pointerEvents: 'none',
              }}
            />
            <ButtonBase
              component={NavLink}
              to="/login"
              sx={{
                position: 'relative',
                zIndex: 1,
                height: 36,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                borderRadius: '18px',
                textDecoration: 'none',
                fontSize: '0.86rem',
                fontWeight: mode === 'login' ? 600 : 500,
                color: mode === 'login' ? s.onSecondaryContainer : 'text.secondary',
                transition:
                  'color 200ms cubic-bezier(0.2, 0, 0, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
                '&:active': { borderRadius: '12px' },
              }}
            >
              Вход
            </ButtonBase>
            <ButtonBase
              component={NavLink}
              to="/register"
              sx={{
                position: 'relative',
                zIndex: 1,
                height: 36,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                borderRadius: '18px',
                textDecoration: 'none',
                fontSize: '0.86rem',
                fontWeight: mode === 'register' ? 600 : 500,
                color: mode === 'register' ? s.onSecondaryContainer : 'text.secondary',
                transition:
                  'color 200ms cubic-bezier(0.2, 0, 0, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
                '&:active': { borderRadius: '12px' },
              }}
            >
              Регистрация
            </ButtonBase>
          </Box>

          <Box
            data-auth-resize="true"
            sx={{
              overflow: 'hidden',
              mx: -0.75,
              px: 0.75,
              height: contentHeight !== undefined ? `${contentHeight}px` : 'auto',
              transition: enableHeightTransition
                ? 'height 340ms cubic-bezier(0.22, 1.06, 0.36, 1)'
                : 'none',
            }}
          >
            <Box ref={innerRef} sx={{ pt: 0.25, pb: 0.25 }}>
              <Box key={mode} sx={{ animation: 'm3ToastUp 240ms cubic-bezier(0.2, 0, 0, 1)' }}>
                <Typography variant="h5" sx={{ mb: 0.75 }}>
                  {title}
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
                  {subtitle}
                </Typography>
                <Outlet />
              </Box>
            </Box>
          </Box>
        </Box>
      </Box>
    </Box>
  )
}
