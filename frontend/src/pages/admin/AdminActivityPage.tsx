import { useQuery } from '@tanstack/react-query'
import { Box, Chip, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { adminApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { formatDateTime } from '@/shared/lib/format'
import { actionLabel } from '@/shared/lib/labels'

export default function AdminActivityPage() {
  const activityQuery = useQuery({
    queryKey: ['admin-activity'],
    queryFn: () => adminApi.listGlobalActivity({ limit: 200 }),
  })

  return (
    <Box sx={{ width: '100%' }}>
      <Box sx={{ mb: 2.5 }}>
        <Typography
          sx={{
            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
            fontSize: '1.375rem',
            fontWeight: 500,
            letterSpacing: '-0.02em',
          }}
        >
          Глобальная активность
        </Typography>
        <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
          Последние 200 событий во всех пространствах
        </Typography>
      </Box>

      {activityQuery.isLoading && <LoadingState />}
      {activityQuery.isError && (
        <ErrorState message={errorMessage(activityQuery.error)} onRetry={() => void activityQuery.refetch()} />
      )}

      {activityQuery.data?.length === 0 && <EmptyState title="Событий нет" />}

      {(activityQuery.data?.length ?? 0) > 0 && (
        <Box
          sx={{
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
            overflow: 'hidden',
          }}
        >
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 170 }}>Время</TableCell>
                <TableCell>Действие</TableCell>
                <TableCell sx={{ width: 150 }}>Актор</TableCell>
                <TableCell sx={{ width: 110 }}>Проект</TableCell>
                <TableCell sx={{ width: 110 }}>Файл</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {activityQuery.data!.map((ev) => (
                <TableRow key={ev.id} hover>
                  <TableCell sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                    {formatDateTime(ev.created_at)}
                  </TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      label={actionLabel(ev.action)}
                      sx={{
                        height: 24,
                        borderRadius: '12px',
                        fontSize: '0.74rem',
                        bgcolor: 'var(--md-secondary-container)',
                        color: 'var(--md-on-secondary-container)',
                      }}
                    />
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.83rem' }}>
                    {ev.actor_username ? `@${ev.actor_username}` : '—'}
                  </TableCell>
                  <TableCell sx={{ fontFamily: '"JetBrains Mono", monospace', fontSize: '0.8rem' }}>
                    {ev.project_id ? `#${ev.project_id}` : '—'}
                  </TableCell>
                  <TableCell sx={{ fontFamily: '"JetBrains Mono", monospace', fontSize: '0.8rem' }}>
                    {ev.file_id ? `#${ev.file_id}` : '—'}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      )}
    </Box>
  )
}
