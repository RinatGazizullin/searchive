import { Box, ButtonBase, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import type { ReactNode } from 'react'
import { NavLink } from 'react-router'
import { getSurfaceTokens } from '@/app/theme'
import { useUiStore } from '@/app/store/ui'
import { M3CookieBrand, M3MorphLoader, useTabGlide } from '@/shared/ui/expressive'

export default function AuthLayout({
  mode,
  title,
  subtitle,
  children,
}: {
  mode: 'login' | 'register'
  title: string
  subtitle: ReactNode
  children: ReactNode
}) {
  const theme = useTheme()
  const palette = useUiStore((st) => st.palette)
  const s = getSurfaceTokens(theme.palette.mode, palette)
  const glideRef = useTabGlide(mode, 'pill')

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
          justifyContent: 'space-between',
          width: '48%',
          p: { md: 5, lg: 7 },
          position: 'relative',
          overflow: 'hidden',
          bgcolor: s.authPanelBg,
          borderRight: `1px solid ${s.outlineVariant}`,
        }}
      >
        <Box
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1.4,
            position: 'relative',
            zIndex: 1,
            '& .m3-brand-cookie': {
              color: theme.palette.mode === 'dark' ? s.onPrimaryContainer : theme.palette.primary.main,
            },
            '& .m3-brand-cookie::before': {
              bgcolor: theme.palette.mode === 'dark' ? s.primaryContainer : s.surface,
            },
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
            Серчи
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
            <M3MorphLoader size={28} contained />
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

        <Typography
          sx={{
            position: 'relative',
            zIndex: 1,
            fontSize: '0.78rem',
            color: theme.palette.mode === 'dark' ? s.textMuted : s.onPrimaryContainer,
            opacity: 0.7,
          }}
        >
          Линейная история версий · Блокировки · Совместные проекты
        </Typography>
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
            ref={glideRef}
            sx={{
              position: 'relative',
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              p: 0.5,
              mb: 3,
              borderRadius: '20px',
              bgcolor: s.surfaceContainer,
            }}
          >
            <ButtonBase
              component={NavLink}
              to="/login"
              data-glide-active={mode === 'login' ? 'true' : undefined}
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
                bgcolor: mode === 'login' ? s.secondaryContainer : 'transparent',
                color: mode === 'login' ? s.onSecondaryContainer : 'text.secondary',
                transition: 'color 180ms cubic-bezier(0.2, 0, 0, 1)',
              }}
            >
              Вход
            </ButtonBase>
            <ButtonBase
              component={NavLink}
              to="/register"
              data-glide-active={mode === 'register' ? 'true' : undefined}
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
                bgcolor: mode === 'register' ? s.secondaryContainer : 'transparent',
                color: mode === 'register' ? s.onSecondaryContainer : 'text.secondary',
                transition: 'color 180ms cubic-bezier(0.2, 0, 0, 1)',
              }}
            >
              Регистрация
            </ButtonBase>
          </Box>

          <Typography variant="h5" sx={{ mb: 0.75 }}>
            {title}
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
            {subtitle}
          </Typography>
          {children}
        </Box>
      </Box>
    </Box>
  )
}
