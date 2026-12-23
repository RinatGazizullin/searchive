import { Box, ButtonBase, Typography } from '@mui/material'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import PublicOutlinedIcon from '@mui/icons-material/PublicOutlined'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import type { ProjectType } from '@/shared/api/types'

export function ProjectAccessSelector({
  value,
  onChange,
}: {
  value: ProjectType
  onChange: (value: ProjectType) => void
}) {
  const options: Array<{
    value: ProjectType
    title: string
    description: string
    icon: React.ReactNode
  }> = [
    {
      value: 'private',
      title: 'Приватный',
      description: 'Только приглашённые участники',
      icon: <LockOutlinedIcon sx={{ fontSize: 18 }} />,
    },
    {
      value: 'public',
      title: 'Публичный',
      description: 'Доступен всем на чтение',
      icon: <PublicOutlinedIcon sx={{ fontSize: 18 }} />,
    },
  ]

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
      <Typography sx={{ fontSize: '0.78rem', fontWeight: 500, color: 'var(--md-on-surface-variant)', pl: 0.25 }}>
        Тип доступа
      </Typography>
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1.25 }}>
        {options.map((opt) => {
          const checked = value === opt.value
          return (
            <ButtonBase
              key={opt.value}
              type="button"
              onClick={() => onChange(opt.value)}
              aria-pressed={checked}
              sx={{
                p: 1.75,
                borderRadius: '16px',
                textAlign: 'left',
                display: 'flex',
                alignItems: 'flex-start',
                gap: 1.25,
                bgcolor: checked ? 'var(--md-secondary-container)' : 'var(--md-surface-dim)',
                color: checked ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface)',
                border: '1.5px solid',
                borderColor: checked ? 'var(--md-primary)' : 'var(--md-outline-variant)',
                transition:
                  'background-color 180ms cubic-bezier(0.2, 0, 0, 1), border-color 180ms cubic-bezier(0.2, 0, 0, 1), border-radius 200ms cubic-bezier(0.2, 0, 0, 1), transform 220ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                '&:hover': {
                  bgcolor: checked ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                },
                '&:active': {
                  transform: 'scale(0.985)',
                  borderRadius: '12px',
                },
              }}
            >
              <Box
                sx={{
                  width: 34,
                  height: 34,
                  borderRadius: '11px',
                  bgcolor: checked ? 'var(--md-primary)' : 'var(--md-surface-container)',
                  color: checked ? 'var(--md-on-primary)' : 'var(--md-on-surface-variant)',
                  display: 'grid',
                  placeItems: 'center',
                  flexShrink: 0,
                  transition: 'background-color 180ms ease, color 180ms ease',
                }}
              >
                {opt.icon}
              </Box>
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Typography sx={{ fontSize: '0.875rem', fontWeight: 600, lineHeight: 1.3 }}>
                  {opt.title}
                </Typography>
                <Typography
                  sx={{
                    display: 'block',
                    mt: 0.35,
                    fontSize: '0.75rem',
                    color: checked ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                    opacity: checked ? 0.85 : 1,
                    lineHeight: 1.35,
                  }}
                >
                  {opt.description}
                </Typography>
              </Box>
              <Box
                sx={{
                  width: 20,
                  height: 20,
                  borderRadius: '10px',
                  border: '1.5px solid',
                  borderColor: checked ? 'var(--md-primary)' : 'var(--md-outline)',
                  bgcolor: checked ? 'var(--md-primary)' : 'transparent',
                  color: 'var(--md-on-primary)',
                  display: 'grid',
                  placeItems: 'center',
                  flexShrink: 0,
                  mt: 0.15,
                  transition: 'background-color 180ms ease, border-color 180ms ease',
                }}
              >
                {checked && (
                  <CheckRoundedIcon
                    sx={{ fontSize: 14, animation: 'm3CheckPop 260ms cubic-bezier(0.34, 1.4, 0.64, 1)' }}
                  />
                )}
              </Box>
            </ButtonBase>
          )
        })}
      </Box>
    </Box>
  )
}
