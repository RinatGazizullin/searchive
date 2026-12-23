import { Box, Button, Typography } from '@mui/material'
import SearchOffIcon from '@mui/icons-material/SearchOff'
import { Link as RouterLink } from 'react-router'
import { M3EmptyEmblem } from '@/shared/ui/expressive'

export default function NotFoundPage() {
  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'grid',
        placeItems: 'center',
        bgcolor: 'var(--md-surface-dim)',
        p: 3,
      }}
    >
      <Box
        sx={{
          maxWidth: 420,
          width: '100%',
          p: 4,
          borderRadius: '24px',
          bgcolor: 'var(--md-surface)',
          border: '1px solid var(--md-outline-variant)',
          textAlign: 'center',
        }}
      >
        <Typography
          sx={{
            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
            fontSize: '2.4rem',
            fontWeight: 600,
            color: 'var(--md-primary)',
            letterSpacing: '-0.03em',
          }}
        >
          404
        </Typography>
        <M3EmptyEmblem
          icon={<SearchOffIcon sx={{ fontSize: 28 }} />}
          title="Страница не найдена"
          description="Возможно, файл был удалён или ссылка устарела."
          action={
            <Button component={RouterLink} to="/" variant="contained">
              Вернуться на главную
            </Button>
          }
        />
      </Box>
    </Box>
  )
}
