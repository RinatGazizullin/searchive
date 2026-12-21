import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Box, Button, ButtonBase, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import RefreshIcon from '@mui/icons-material/Refresh'
import { adminApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { M3MorphLoader, useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatDateTime } from '@/shared/lib/format'
import { JOB_TYPE_LABELS, PROCESSING_LABELS } from '@/shared/lib/labels'
import type { JobStatus } from '@/shared/api/types'

const STATUS_TABS: Array<{ id: JobStatus | ''; label: string }> = [
  { id: '', label: 'Все' },
  { id: 'failed', label: 'С ошибкой' },
  { id: 'acquired', label: 'В работе' },
  { id: 'pending', label: 'В очереди' },
  { id: 'done', label: 'Выполнены' },
]

export default function AdminJobsPage() {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<JobStatus | ''>('failed')
  const tabGlideRef = useTabGlide(status || 'all', 'pill')

  const jobsQuery = useQuery({
    queryKey: ['admin-jobs', status],
    queryFn: () => adminApi.listJobs({ status: status || undefined, limit: 100 }),
  })

  const retry = useMutation({
    mutationFn: (id: number) => adminApi.retryJob(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['admin-jobs'] })
      toast('Задача возвращена в очередь')
    },
  })

  return (
    <Box sx={{ maxWidth: 1120, mx: 'auto' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 2,
          mb: 2,
          flexWrap: 'wrap',
        }}
      >
        <Box>
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.375rem',
              fontWeight: 500,
              letterSpacing: '-0.02em',
            }}
          >
            Задачи обработки
          </Typography>
          <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
            Фоновая индексация снимков, EXIF, OCR и очистка S3
          </Typography>
        </Box>
        <Button variant="outlined" startIcon={<RefreshIcon />} onClick={() => void jobsQuery.refetch()}>
          Обновить
        </Button>
      </Box>

      <Box
        ref={tabGlideRef}
        sx={{
          position: 'relative',
          display: 'inline-flex',
          alignItems: 'center',
          gap: 0.5,
          p: 0.5,
          mb: 2.5,
          borderRadius: '22px',
          bgcolor: 'var(--md-surface-container-low)',
          border: '1px solid var(--md-outline-variant)',
          flexWrap: 'wrap',
        }}
      >
        {STATUS_TABS.map((item) => {
          const active = status === item.id
          return (
            <ButtonBase
              key={item.id || 'all'}
              data-glide-active={active ? 'true' : undefined}
              onClick={() => setStatus(item.id)}
              sx={{
                position: 'relative',
                zIndex: 1,
                height: 30,
                px: 1.6,
                borderRadius: '15px',
                fontSize: '0.8rem',
                fontWeight: 500,
                bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                transition: 'color 150ms ease, background-color 150ms ease',
              }}
            >
              {item.label}
            </ButtonBase>
          )
        })}
      </Box>

      {jobsQuery.isLoading && <LoadingState />}
      {jobsQuery.isError && (
        <ErrorState message={errorMessage(jobsQuery.error)} onRetry={() => void jobsQuery.refetch()} />
      )}

      {jobsQuery.data?.length === 0 && (
        <EmptyState title="Задач нет" description="В выбранной категории фоновых задач не найдено." />
      )}

      {(jobsQuery.data?.length ?? 0) > 0 && (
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
                <TableCell sx={{ width: 72 }}>ID</TableCell>
                <TableCell>Тип</TableCell>
                <TableCell>Статус</TableCell>
                <TableCell>Попытки</TableCell>
                <TableCell>Следующая попытка</TableCell>
                <TableCell>Ошибка</TableCell>
                <TableCell sx={{ width: 120 }} align="right" />
              </TableRow>
            </TableHead>
            <TableBody>
              {jobsQuery.data!.map((job) => (
                <TableRow key={job.id} hover>
                  <TableCell sx={{ fontFamily: '"JetBrains Mono", monospace', fontSize: '0.8rem' }}>
                    #{job.id}
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.84rem', fontWeight: 500 }}>
                    {JOB_TYPE_LABELS[job.job_type] ?? job.job_type}
                  </TableCell>
                  <TableCell>
                    <JobStatusBadge status={job.status} />
                  </TableCell>
                  <TableCell sx={{ fontVariantNumeric: 'tabular-nums', fontSize: '0.82rem' }}>
                    {job.attempts}/{job.max_attempts}
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                    {formatDateTime(job.next_retry_at)}
                  </TableCell>
                  <TableCell sx={{ maxWidth: 260 }}>
                    <Typography sx={{ fontSize: '0.75rem', color: 'var(--md-error)' }} noWrap display="block">
                      {job.error_message ?? '—'}
                    </Typography>
                  </TableCell>
                  <TableCell align="right">
                    {(job.status === 'failed' || job.status === 'pending') && (
                      <Button
                        size="small"
                        variant="outlined"
                        onClick={() => retry.mutate(job.id)}
                        disabled={retry.isPending}
                      >
                        Повторить
                      </Button>
                    )}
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

function JobStatusBadge({ status }: { status: JobStatus }) {
  const styles: Record<JobStatus, { bg: string; fg: string }> = {
    pending: { bg: 'var(--md-surface-container)', fg: 'var(--md-on-surface-variant)' },
    acquired: { bg: 'var(--md-primary-container)', fg: 'var(--md-on-primary-container)' },
    done: { bg: 'var(--md-ok-container)', fg: 'var(--md-on-ok-container)' },
    failed: { bg: 'var(--md-error-container)', fg: 'var(--md-on-error-container)' },
  }
  const st = styles[status]
  return (
    <Box
      component="span"
      sx={{
        display: 'inline-flex',
        alignItems: 'center',
        gap: 0.65,
        px: 1.15,
        py: 0.35,
        borderRadius: '12px',
        bgcolor: st.bg,
        color: st.fg,
        fontSize: '0.74rem',
        fontWeight: 500,
      }}
    >
      {status === 'acquired' && <M3MorphLoader size={12} />}
      <span>{PROCESSING_LABELS[status]}</span>
    </Box>
  )
}
