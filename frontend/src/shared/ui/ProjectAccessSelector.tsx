import { Box, ButtonBase, Checkbox, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import PublicOutlinedIcon from '@mui/icons-material/PublicOutlined'
import { getSurfaceTokens } from '@/app/theme'
import type { ProjectType } from '@/shared/api/types'

export function ProjectAccessSelector({
  value,
  onChange,
}: {
  value: ProjectType
  onChange: (value: ProjectType) => void
}) {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)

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
      icon: <LockOutlinedIcon fontSize="small" />,
    },
    {
      value: 'public',
      title: 'Публичный',
      description: 'Доступен всем гостям на чтение',
      icon: <PublicOutlinedIcon fontSize="small" />,
    },
  ]

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
      <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 500, pl: 0.25 }}>
        Тип доступа
      </Typography>
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1.25 }}>
        {options.map((opt) => {
          const checked = value === opt.value
          return (
            <ButtonBase
              key={opt.value}
              onClick={() => onChange(opt.value)}
              sx={{
                p: 1.5,
                borderRadius: '14px',
                textAlign: 'left',
                display: 'flex',
                alignItems: 'flex-start',
                gap: 1,
                bgcolor: checked ? s.secondaryContainer : s.surfaceDim,
                color: checked ? s.onSecondaryContainer : 'text.primary',
                border: '1.5px solid',
                borderColor: checked ? 'primary.main' : 'divider',
                transition: 'background-color 0.14s ease, border-color 0.14s ease',
                '&:hover': {
                  bgcolor: checked ? s.secondaryContainer : s.surfaceContainer,
                },
              }}
            >
              <Checkbox
                checked={checked}
                size="small"
                tabIndex={-1}
                disableRipple
                sx={{ p: 0.25, mt: -0.1 }}
              />
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75 }}>
                  {opt.icon}
                  <Typography variant="body2" fontWeight={600}>
                    {opt.title}
                  </Typography>
                </Box>
                <Typography
                  variant="caption"
                  sx={{
                    display: 'block',
                    mt: 0.35,
                    color: checked ? s.onSecondaryContainer : 'text.secondary',
                    opacity: checked ? 0.85 : 1,
                    lineHeight: 1.35,
                  }}
                >
                  {opt.description}
                </Typography>
              </Box>
            </ButtonBase>
          )
        })}
      </Box>
    </Box>
  )
}
