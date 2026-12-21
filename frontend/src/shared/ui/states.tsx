import { Box, Button, Paper, Typography } from '@mui/material'
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined'
import type { ReactNode } from 'react'
import { M3EmptyEmblem, M3MorphLoader } from '@/shared/ui/expressive'

export function LoadingState({ label }: { label?: string }) {
  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 2, py: 8 }}>
      <M3MorphLoader size={24} contained />
      {label && (
        <Typography variant="body2" color="text.secondary">
          {label}
        </Typography>
      )}
    </Box>
  )
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <Paper sx={{ p: 4, textAlign: 'center', maxWidth: 480, mx: 'auto', mt: 6, bgcolor: 'var(--md-surface-dim)' }}>
      <Typography variant="h6" gutterBottom>
        Не удалось загрузить данные
      </Typography>
      <Typography color="text.secondary" sx={{ mb: 2, fontSize: '0.875rem' }}>
        {message}
      </Typography>
      {onRetry && (
        <Button variant="outlined" onClick={onRetry}>
          Повторить
        </Button>
      )}
    </Paper>
  )
}

export function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon?: ReactNode
  title: string
  description?: string
  action?: ReactNode
}) {
  return (
    <M3EmptyEmblem
      icon={icon ?? <FolderOutlinedIcon />}
      title={title}
      description={description}
      action={action}
    />
  )
}
