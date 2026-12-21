import { useQuery } from '@tanstack/react-query'
import { Box, Chip, Paper, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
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
    <Box>
      <Typography variant="h5" sx={{ mb: 2 }}>
        Глобальная активность
      </Typography>

      {activityQuery.isLoading && <LoadingState />}
      {activityQuery.isError && <ErrorState message={errorMessage(activityQuery.error)} onRetry={() => void activityQuery.refetch()} />}

      {activityQuery.data?.length === 0 && <EmptyState title="Событий нет" />}

      {(activityQuery.data?.length ?? 0) > 0 && (
        <Paper>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 170 }}>Время</TableCell>
                <TableCell>Действие</TableCell>
                <TableCell sx={{ width: 140 }}>Актор</TableCell>
                <TableCell sx={{ width: 120 }}>Проект</TableCell>
                <TableCell sx={{ width: 120 }}>Файл</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {activityQuery.data!.map((ev) => (
                <TableRow key={ev.id} hover>
                  <TableCell>{formatDateTime(ev.created_at)}</TableCell>
                  <TableCell>
                    <Chip size="small" label={actionLabel(ev.action)} variant="outlined" />
                  </TableCell>
                  <TableCell>@{ev.actor_username ?? '—'}</TableCell>
                  <TableCell>{ev.project_id ? `#${ev.project_id}` : '—'}</TableCell>
                  <TableCell>{ev.file_id ? `#${ev.file_id}` : '—'}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Paper>
      )}
    </Box>
  )
}