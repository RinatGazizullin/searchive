import { Box, Typography } from '@mui/material'
import SearchOffIcon from '@mui/icons-material/SearchOff'
import { Link as RouterLink } from 'react-router'
import { BrandMark } from '@/widgets/layout/Topbar'

export default function NotFoundPage() {
  return (
    <Box sx={{ textAlign: 'center', py: 12 }}>
      <BrandMark size={56} />
      <Typography variant="h4" sx={{ mt: 3, mb: 1 }}>
        404
      </Typography>
      <SearchOffIcon sx={{ fontSize: 48, color: 'text.disabled', mb: 2 }} />
      <Typography color="text.secondary" sx={{ mb: 3 }}>
        Страница не найдена
      </Typography>
      <Typography component={RouterLink} to="/" color="primary">
        Вернуться на главную
      </Typography>
    </Box>
  )
}