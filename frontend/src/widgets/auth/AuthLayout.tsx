import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Box, ButtonBase, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import { NavLink, Outlet, useLocation } from 'react-router'
import { getSurfaceTokens } from '@/app/theme'
import { useUiStore } from '@/app/store/ui'
import { M3CookieBrand, M3MorphLoader, M3VectorShape, bumpM3MorphPhase } from '@/shared/ui/expressive'

export default function AuthLayout() {
  const theme = useTheme()
  const palette = useUiStore((st) => st.palette)
  const s = getSurfaceTokens(theme.palette.mode, palette)
  const isDark = theme.palette.mode === 'dark'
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
      const nextHeight = Math.ceil(el.offsetHeight)
      if (nextHeight <= 0) return
      setContentHeight((prev) => (prev === nextHeight ? prev : nextHeight))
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
        position: 'relative',
        minHeight: '100vh',
        display: 'flex',
        bgcolor: s.surfaceDim,
        overflow: 'hidden',
      }}
    >
      <Box
        data-auth-curtain="true"
        aria-hidden="true"
        sx={{
          display: { xs: 'none', md: 'block' },
          position: 'absolute',
          top: 0,
          bottom: 0,
          left: 0,
          width: '100%',
          zIndex: 1,
          bgcolor: s.authPanelBg,
          borderRight: `1px solid ${s.outlineVariant}`,
          overflow: 'hidden',
          pointerEvents: 'none',
          willChange: 'transform',
          animation: 'm3AuthCurtain 920ms cubic-bezier(0.22, 1.06, 0.36, 1) both',
        }}
      >
        <Box
          sx={{
            position: 'absolute',
            right: -110,
            top: -115,
            width: 310,
            height: 310,
            transform: mode === 'register' ? 'rotate(-20deg) scale(1.04)' : 'rotate(0deg) scale(1)',
            transition: 'transform 760ms cubic-bezier(0.22, 1.12, 0.36, 1)',
          }}
        >
          <Box
            sx={{
              width: '100%',
              height: '100%',
              color: s.tertiaryContainer,
              opacity: isDark ? 0.36 : 0.78,
              animation: 'm3SlowSpinRev 115s linear infinite',
            }}
          >
            <M3VectorShape kind="cookie" />
          </Box>
        </Box>

        <Box
          data-auth-giant-star="true"
          sx={{
            position: 'absolute',
            right: -145,
            bottom: -155,
            width: 520,
            height: 520,
            display: 'grid',
            placeItems: 'center',
            transform: mode === 'register' ? 'rotate(24deg) scale(1.04)' : 'rotate(0deg) scale(1)',
            transition: 'transform 760ms cubic-bezier(0.22, 1.12, 0.36, 1)',
          }}
        >
          <Box
            sx={{
              position: 'absolute',
              inset: 0,
              color: isDark ? s.primaryContainer : s.secondaryContainer,
              opacity: isDark ? 0.44 : 0.92,
              animation: 'm3SlowSpin 92s linear infinite',
            }}
          >
            <M3VectorShape kind="cookie" />
          </Box>
          <Box
            sx={{
              width: 320,
              height: 320,
              color: isDark ? s.secondaryContainer : s.surface,
              opacity: isDark ? 0.55 : 0.65,
              animation: 'm3SlowSpinRev 136s linear infinite',
            }}
          >
            <M3VectorShape kind="cookie" />
          </Box>
        </Box>

        <Box
          sx={{
            position: 'absolute',
            right: 268,
            bottom: 84,
            width: 82,
            height: 82,
            color: isDark ? s.primaryContainer : s.surface,
            opacity: isDark ? 0.52 : 0.72,
            animation: 'm3FloatSpin 18s ease-in-out infinite',
          }}
        >
          <M3VectorShape kind="clover" />
        </Box>
      </Box>

      <Box
        sx={{
          display: { xs: 'none', md: 'flex' },
          flexDirection: 'column',
          width: '48%',
          p: { md: 5, lg: 7 },
          position: 'relative',
          zIndex: 2,
        }}
      >
        <Box
          onClick={() => bumpM3MorphPhase()}
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1.4,
            width: 'fit-content',
            cursor: 'pointer',
            userSelect: 'none',
            animation: 'm3AuthHeroIn 520ms cubic-bezier(0.2, 0, 0, 1) 140ms both',
            '& .m3-brand-cookie': {
              color: isDark ? s.onPrimaryContainer : theme.palette.primary.main,
            },
            '& .m3-brand-cookie-shape': {
              color: isDark ? s.primaryContainer : s.surface,
            },
            '&:hover .m3-brand-cookie-shape': { transform: 'rotate(22.5deg) scale(1.08)' },
            '&:active .m3-brand-cookie-shape': { transform: 'rotate(45deg) scale(0.94)' },
          }}
        >
          <M3CookieBrand size={42} />
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.35rem',
              fontWeight: 700,
              letterSpacing: '-0.025em',
              color: isDark ? 'text.primary' : s.onPrimaryContainer,
            }}
          >
            Searchive
          </Typography>
        </Box>

        <Box sx={{ maxWidth: 460, my: 'auto' }}>
          <Box
            sx={{
              mb: 3,
              display: 'inline-flex',
              animation: 'm3AuthHeroIn 560ms cubic-bezier(0.2, 0, 0, 1) 220ms both',
              '& > div': {
                bgcolor: isDark ? s.primaryContainer : s.surface,
                color: isDark ? s.onPrimaryContainer : theme.palette.primary.main,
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
              color: isDark ? 'text.primary' : s.onPrimaryContainer,
              animation: 'm3AuthHeroIn 580ms cubic-bezier(0.2, 0, 0, 1) 280ms both',
            }}
          >
            Облачное хранилище с поиском по содержимому
          </Typography>
          <Typography
            sx={{
              fontSize: '0.98rem',
              lineHeight: 1.65,
              color: isDark ? 'text.secondary' : s.onPrimaryContainer,
              opacity: isDark ? 0.92 : 0.82,
              animation: 'm3AuthHeroIn 600ms cubic-bezier(0.2, 0, 0, 1) 350ms both',
            }}
          >
            Загружайте документы и фотографии — система распознает текст, извлечёт EXIF и авто-теги, а вы найдёте любой
            файл за секунду.
          </Typography>
        </Box>
      </Box>

      <Box
        sx={{
          flex: 1,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          p: 3,
          position: 'relative',
          zIndex: 2,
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
            animation: 'm3AuthCardIn 620ms cubic-bezier(0.22, 1.08, 0.36, 1) 320ms both',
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
