import { useQuery } from '@tanstack/react-query'
import { Box, Chip, Paper, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { adminApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { formatDateTime } from '@/shared/lib/format'

export default function AdminAuditPage() {
  const auditQuery = useQuery({
    queryKey: ['admin-audit'],
    queryFn: adminApi.listAdminLogins,
  })

  return (
    <Box>
      <Typography variant="h5" sx={{ mb: 2 }}>
        Аудит входов администраторов
      </Typography>

      {auditQuery.isLoading && <LoadingState />}
      {auditQuery.isError && <ErrorState message={errorMessage(auditQuery.error)} onRetry={() => void auditQuery.refetch()} />}

      {auditQuery.data?.length === 0 && <EmptyState title="Записей нет" />}

      {(auditQuery.data?.length ?? 0) > 0 && (
        <Paper>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 170 }}>Время</TableCell>
                <TableCell sx={{ width: 200 }}>Пользователь</TableCell>
                <TableCell>Детали</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {auditQuery.data!.map((entry) => (
                <TableRow key={entry.id} hover>
                  <TableCell>{formatDateTime(entry.created_at)}</TableCell>
                  <TableCell>
                    <Chip size="small" label={`@${entry.actor_username ?? entry.user_id ?? '—'}`} variant="outlined" />
                  </TableCell>
                  <TableCell sx={{ maxWidth: 400 }}>
                    <Typography variant="caption" noWrap display="block">
                      {entry.details ? JSON.stringify(entry.details) : '—'}
                    </Typography>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Paper>
      )}
    </Box>
  )
}