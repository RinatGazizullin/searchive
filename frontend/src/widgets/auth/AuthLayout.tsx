import { Box, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import type { ReactNode } from 'react'
import { NavLink } from 'react-router'
import { getSurfaceTokens } from '@/app/theme'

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
  const s = getSurfaceTokens(theme.palette.mode)

  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'flex',
        bgcolor: 'background.default',
      }}
    >
      <Box
        sx={{
          display: { xs: 'none', md: 'flex' },
          flexDirection: 'column',
          justifyContent: 'center',
          alignItems: 'center',
          width: '50%',
          p: { md: 6, lg: 8 },
          color: '#FFFFFF',
          background: 'linear-gradient(150deg, #3d63dd 0%, #6a4dff 55%, #8e3bd8 100%)',
        }}
      >
        <Box sx={{ maxWidth: 460 }}>
          <Typography
            variant="h3"
            sx={{
              fontWeight: 800,
              lineHeight: 1.15,
              mb: 2.5,
              color: '#FFFFFF',
            }}
          >
            Облачное хранилище с поиском по содержимому
          </Typography>
          <Typography
            sx={{
              opacity: 0.88,
              fontSize: '1.05rem',
              lineHeight: 1.6,
              color: '#FFFFFF',
            }}
          >
            Загружайте документы и изображения — система автоматически извлечёт текст, теги и метаданные, а вы найдёте
            любой файл по одному слову.
          </Typography>
        </Box>
      </Box>

      <Box
        sx={{
          width: { xs: '100%', md: '50%' },
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          p: 3,
        }}
      >
        <Box
          sx={{
            width: '100%',
            maxWidth: 420,
            bgcolor: 'background.paper',
            borderRadius: '20px',
            border: '1px solid',
            borderColor: 'divider',
            p: { xs: 3, sm: 4 },
          }}
        >
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              p: 0.5,
              mb: 3,
              borderRadius: 9999,
              bgcolor: s.surfaceContainer,
            }}
          >
            <Box
              component={NavLink}
              to="/login"
              sx={{
                height: 36,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                borderRadius: 9999,
                textDecoration: 'none',
                fontSize: '0.875rem',
                fontWeight: mode === 'login' ? 600 : 500,
                bgcolor: mode === 'login' ? s.surface : 'transparent',
                color: mode === 'login' ? 'text.primary' : 'text.secondary',
                transition: 'background-color 0.14s ease, color 0.14s ease',
              }}
            >
              Вход
            </Box>
            <Box
              component={NavLink}
              to="/register"
              sx={{
                height: 36,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                borderRadius: 9999,
                textDecoration: 'none',
                fontSize: '0.875rem',
                fontWeight: mode === 'register' ? 600 : 500,
                bgcolor: mode === 'register' ? s.surface : 'transparent',
                color: mode === 'register' ? 'text.primary' : 'text.secondary',
                transition: 'background-color 0.14s ease, color 0.14s ease',
              }}
            >
              Регистрация
            </Box>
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
