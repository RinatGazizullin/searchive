import { useQuery } from '@tanstack/react-query'
import { Box, Chip, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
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
    <Box sx={{ maxWidth: 1120, mx: 'auto' }}>
      <Box sx={{ mb: 2.5 }}>
        <Typography
          sx={{
            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
            fontSize: '1.375rem',
            fontWeight: 500,
            letterSpacing: '-0.02em',
          }}
        >
          Аудит входов администраторов
        </Typography>
        <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
          Журнал административных сеансов и авторизаций
        </Typography>
      </Box>

      {auditQuery.isLoading && <LoadingState />}
      {auditQuery.isError && (
        <ErrorState message={errorMessage(auditQuery.error)} onRetry={() => void auditQuery.refetch()} />
      )}

      {auditQuery.data?.length === 0 && <EmptyState title="Записей нет" />}

      {(auditQuery.data?.length ?? 0) > 0 && (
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
                <TableCell sx={{ width: 200 }}>Пользователь</TableCell>
                <TableCell>Детали</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {auditQuery.data!.map((entry) => (
                <TableRow key={entry.id} hover>
                  <TableCell sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                    {formatDateTime(entry.created_at)}
                  </TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      label={`@${entry.actor_username ?? entry.user_id ?? '—'}`}
                      sx={{
                        height: 24,
                        borderRadius: '12px',
                        fontSize: '0.75rem',
                        bgcolor: 'var(--md-primary-container)',
                        color: 'var(--md-on-primary-container)',
                      }}
                    />
                  </TableCell>
                  <TableCell sx={{ maxWidth: 460 }}>
                    <Typography
                      sx={{ fontSize: '0.76rem', fontFamily: '"JetBrains Mono", monospace', color: 'var(--md-on-surface-variant)' }}
                      noWrap
                      display="block"
                    >
                      {entry.details ? JSON.stringify(entry.details) : '—'}
                    </Typography>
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
