import { useQuery } from '@tanstack/react-query'
import { Box, Chip, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { adminApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { formatDateTime } from '@/shared/lib/format'

const REASON_LABELS: Record<string, string> = {
  ok: 'Успешный вход',
  invalid_credentials: 'Неверный пароль',
  user_disabled: 'Учётная запись заблокирована',
  insufficient_role: 'Недостаточно прав',
}

interface LoginAuditDetails {
  username?: string
  success?: boolean
  reason?: string
  ip_address?: string
  user_agent?: string
}

export default function AdminAuditPage() {
  const auditQuery = useQuery({
    queryKey: ['admin-audit'],
    queryFn: adminApi.listAdminLogins,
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
                <TableCell sx={{ width: 190 }}>Пользователь</TableCell>
                <TableCell sx={{ width: 140 }}>Результат</TableCell>
                <TableCell sx={{ width: 170 }}>Причина</TableCell>
                <TableCell>IP / Клиент</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {auditQuery.data!.map((entry) => {
                const details = (entry.details ?? {}) as LoginAuditDetails
                const success = details.success !== false
                const reason = details.reason ? (REASON_LABELS[details.reason] ?? details.reason) : '−'
                const username = entry.actor_username ?? details.username ?? (entry.user_id ? String(entry.user_id) : '−')
                return (
                  <TableRow key={entry.id} hover>
                    <TableCell sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                      {formatDateTime(entry.created_at)}
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        label={`@${username}`}
                        sx={{
                          height: 24,
                          borderRadius: '12px',
                          fontSize: '0.75rem',
                          bgcolor: 'var(--md-primary-container)',
                          color: 'var(--md-on-primary-container)',
                        }}
                      />
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        label={success ? 'Успешно' : 'Отказ'}
                        sx={{
                          height: 24,
                          borderRadius: '12px',
                          fontSize: '0.74rem',
                          fontWeight: 500,
                          bgcolor: success ? 'var(--md-ok-container)' : 'var(--md-error-container)',
                          color: success ? 'var(--md-on-ok-container)' : 'var(--md-on-error-container)',
                        }}
                      />
                    </TableCell>
                    <TableCell sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface)' }}>{reason}</TableCell>
                    <TableCell sx={{ maxWidth: 360 }}>
                      <Typography
                        sx={{
                          fontSize: '0.76rem',
                          fontFamily: '"JetBrains Mono", monospace',
                          color: 'var(--md-on-surface-variant)',
                        }}
                        noWrap
                        display="block"
                        title={[details.ip_address, details.user_agent].filter(Boolean).join(' · ')}
                      >
                        {[details.ip_address, details.user_agent].filter(Boolean).join(' · ') || '−'}
                      </Typography>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </Box>
      )}
    </Box>
  )
}
