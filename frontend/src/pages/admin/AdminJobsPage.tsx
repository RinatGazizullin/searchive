import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Box, Button, Chip, MenuItem, Paper, Table, TableBody, TableCell, TableHead, TableRow, TextField, Typography } from '@mui/material'
import RefreshIcon from '@mui/icons-material/Refresh'
import { adminApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { formatDateTime } from '@/shared/lib/format'
import { JOB_TYPE_LABELS } from '@/shared/lib/labels'
import type { JobStatus } from '@/shared/api/types'

const STATUS_COLORS: Record<JobStatus, 'default' | 'info' | 'success' | 'error'> = {
  pending: 'default',
  acquired: 'info',
  done: 'success',
  failed: 'error',
}

const STATUSES: JobStatus[] = ['pending', 'acquired', 'failed', 'done']

export default function AdminJobsPage() {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<JobStatus | ''>('failed')

  const jobsQuery = useQuery({
    queryKey: ['admin-jobs', status],
    queryFn: () => adminApi.listJobs({ status: status || undefined, limit: 100 }),
  })

  const retry = useMutation({
    mutationFn: (id: number) => adminApi.retryJob(id),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['admin-jobs'] }),
  })

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
        <Typography variant="h5" sx={{ flex: 1 }}>
          Задачи обработки
        </Typography>
        <TextField select size="small" label="Статус" value={status} onChange={(e) => setStatus(e.target.value as JobStatus | '')} sx={{ minWidth: 160 }}>
          <MenuItem value="">Все</MenuItem>
          {STATUSES.map((s) => (
            <MenuItem key={s} value={s}>
              {s}
            </MenuItem>
          ))}
        </TextField>
        <Button startIcon={<RefreshIcon />} onClick={() => void jobsQuery.refetch()}>
          Обновить
        </Button>
      </Box>

      {jobsQuery.isLoading && <LoadingState />}
      {jobsQuery.isError && <ErrorState message={errorMessage(jobsQuery.error)} onRetry={() => void jobsQuery.refetch()} />}

      {jobsQuery.data?.length === 0 && <EmptyState title="Задач нет" description="В выбранной категории задач не найдено." />}

      {(jobsQuery.data?.length ?? 0) > 0 && (
        <Paper>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>ID</TableCell>
                <TableCell>Тип</TableCell>
                <TableCell>Статус</TableCell>
                <TableCell>Попытки</TableCell>
                <TableCell>Следующая попытка</TableCell>
                <TableCell>Ошибка</TableCell>
                <TableCell sx={{ width: 100 }} />
              </TableRow>
            </TableHead>
            <TableBody>
              {jobsQuery.data!.map((job) => (
                <TableRow key={job.id} hover>
                  <TableCell>{job.id}</TableCell>
                  <TableCell>{JOB_TYPE_LABELS[job.job_type] ?? job.job_type}</TableCell>
                  <TableCell>
                    <Chip size="small" label={job.status} color={STATUS_COLORS[job.status]} variant="outlined" />
                  </TableCell>
                  <TableCell>
                    {job.attempts}/{job.max_attempts}
                  </TableCell>
                  <TableCell>{formatDateTime(job.next_retry_at)}</TableCell>
                  <TableCell sx={{ maxWidth: 260 }}>
                    <Typography variant="caption" color="error" noWrap display="block">
                      {job.error_message ?? ''}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    {(job.status === 'failed' || job.status === 'pending') && (
                      <Button size="small" onClick={() => retry.mutate(job.id)} disabled={retry.isPending}>
                        Повторить
                      </Button>
                    )}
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