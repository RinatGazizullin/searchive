import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  MenuItem,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import GavelOutlinedIcon from '@mui/icons-material/GavelOutlined'
import { Link as RouterLink } from 'react-router'
import { moderationApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatDateTime } from '@/shared/lib/format'
import { DECISION_LABELS, MODERATION_ACTION_LABELS, REASON_LABELS, REPORT_STATUS_LABELS } from '@/shared/lib/labels'
import type { AbuseReport, ModerationAction, ReportDecision } from '@/shared/api/types'

const ALL_ACTIONS: ModerationAction[] = [
  'content_removed',
  'content_restored',
  'author_warned',
  'author_banned',
  'reporter_warned',
]

type ReportTab = 'pending' | 'reviewing' | 'closed'

export default function ModerationPage() {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<ReportTab>('pending')
  const [resolveTarget, setResolveTarget] = useState<AbuseReport | null>(null)
  const [decision, setDecision] = useState<ReportDecision>('dismissed')
  const [actions, setActions] = useState<ModerationAction[]>([])
  const [resolution, setResolution] = useState('')
  const tabGlideRef = useTabGlide(status, 'underline')

  const reportsQuery = useQuery({
    queryKey: ['moderation-reports', status],
    queryFn: () => moderationApi.listReports(status),
  })

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['moderation-reports'] })
  }

  const claimMutation = useMutation({
    mutationFn: (id: number) => moderationApi.claimReport(id),
    onSuccess: () => {
      invalidate()
      toast('Репорт взят в работу')
    },
  })

  const resolveMutation = useMutation({
    mutationFn: () =>
      moderationApi.resolveReport(resolveTarget!.id, {
        decision,
        resolution_actions: decision === 'action_taken' ? actions : [],
        resolution: resolution.trim() || null,
      }),
    onSuccess: () => {
      invalidate()
      setResolveTarget(null)
      toast('Репорт закрыт')
    },
  })

  const openResolve = (report: AbuseReport) => {
    setResolveTarget(report)
    setDecision(report.reason === 'spam' ? 'action_taken' : 'dismissed')
    setActions([])
    setResolution('')
  }

  const statusTabs: ReportTab[] = ['pending', 'reviewing', 'closed']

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
          Модерация
        </Typography>
        <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
          Очередь жалоб на публичные и общие файлы
        </Typography>
      </Box>

      <Box
        ref={tabGlideRef}
        sx={{
          position: 'relative',
          display: 'flex',
          alignItems: 'center',
          gap: 0.5,
          borderBottom: '1px solid var(--md-outline-variant)',
          mb: 2.5,
        }}
      >
        {statusTabs.map((item) => {
          const active = status === item
          return (
            <ButtonBase
              key={item}
              data-glide-active={active ? 'true' : undefined}
              onClick={() => setStatus(item)}
              sx={{
                px: 2,
                py: 1.25,
                borderBottom: '3px solid',
                borderBottomColor: active ? 'var(--md-primary)' : 'transparent',
                color: active ? 'var(--md-primary)' : 'var(--md-on-surface-variant)',
                fontSize: '0.845rem',
                fontWeight: active ? 600 : 500,
                transition: 'color 160ms ease',
                '&:hover': { color: 'var(--md-on-surface)' },
              }}
            >
              {REPORT_STATUS_LABELS[item]}
            </ButtonBase>
          )
        })}
      </Box>

      {reportsQuery.isLoading && <LoadingState />}
      {reportsQuery.isError && (
        <ErrorState message={errorMessage(reportsQuery.error)} onRetry={() => void reportsQuery.refetch()} />
      )}

      {reportsQuery.data?.length === 0 && (
        <EmptyState
          icon={<GavelOutlinedIcon sx={{ fontSize: 28 }} />}
          title="Очередь пуста"
          description="Жалоб в этой категории нет."
        />
      )}

      {(reportsQuery.data?.length ?? 0) > 0 && (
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
                <TableCell>Причина</TableCell>
                <TableCell>Файл</TableCell>
                <TableCell>Заявитель</TableCell>
                <TableCell>Создан</TableCell>
                <TableCell>Статус</TableCell>
                <TableCell sx={{ width: 200 }} align="right" />
              </TableRow>
            </TableHead>
            <TableBody>
              {reportsQuery.data!.map((report) => (
                <TableRow key={report.id} hover>
                  <TableCell>
                    <Chip
                      size="small"
                      label={REASON_LABELS[report.reason]}
                      sx={{
                        height: 24,
                        borderRadius: '12px',
                        fontSize: '0.74rem',
                        bgcolor: 'var(--md-warn-container)',
                        color: 'var(--md-on-warn-container)',
                      }}
                    />
                  </TableCell>
                  <TableCell>
                    {report.file_id ? (
                      <Typography
                        component={RouterLink}
                        to={`/files/${report.file_id}`}
                        sx={{
                          fontSize: '0.845rem',
                          fontWeight: 500,
                          color: 'var(--md-primary)',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline' },
                        }}
                      >
                        {report.file_name ?? `Файл #${report.file_id}`}
                      </Typography>
                    ) : (
                      <Typography color="text.secondary">−</Typography>
                    )}
                    {report.project_id && (
                      <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)' }} display="block">
                        проект: {report.project_name ?? `#${report.project_id}`}
                      </Typography>
                    )}
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.83rem' }}>
                    {report.reporter_username ? `@${report.reporter_username}` : '−'}
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                    {formatDateTime(report.created_at)}
                  </TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      label={REPORT_STATUS_LABELS[report.status]}
                      sx={{
                        height: 24,
                        borderRadius: '12px',
                        fontSize: '0.74rem',
                        bgcolor:
                          report.status === 'closed'
                            ? 'var(--md-ok-container)'
                            : report.status === 'reviewing'
                              ? 'var(--md-secondary-container)'
                              : 'var(--md-surface-container)',
                        color:
                          report.status === 'closed'
                            ? 'var(--md-on-ok-container)'
                            : report.status === 'reviewing'
                              ? 'var(--md-on-secondary-container)'
                              : 'var(--md-on-surface-variant)',
                      }}
                    />
                    {report.status === 'closed' && report.decision && (
                      <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)', mt: 0.35 }} display="block">
                        {DECISION_LABELS[report.decision]}
                        {report.moderator_username ? ` · @${report.moderator_username}` : ''}
                      </Typography>
                    )}
                  </TableCell>
                  <TableCell align="right">
                    <Stack direction="row" spacing={1} justifyContent="flex-end">
                      {report.status === 'pending' && (
                        <Button
                          size="small"
                          variant="outlined"
                          onClick={() => claimMutation.mutate(report.id)}
                          disabled={claimMutation.isPending}
                        >
                          Взять
                        </Button>
                      )}
                      {report.status !== 'closed' && (
                        <Button size="small" variant="contained" onClick={() => openResolve(report)}>
                          Закрыть
                        </Button>
                      )}
                    </Stack>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      )}

      <Dialog open={Boolean(resolveTarget)} onClose={() => setResolveTarget(null)} maxWidth="sm" fullWidth>
        <DialogTitle>Закрыть репорт</DialogTitle>
        <DialogContent sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: '12px !important' }}>
          {resolveMutation.isError && <Alert severity="error">{errorMessage(resolveMutation.error)}</Alert>}
          <Typography variant="body2" color="text.secondary">
            Причина: {REASON_LABELS[resolveTarget?.reason ?? 'other']} · заявитель @{resolveTarget?.reporter_username}
          </Typography>
          <TextField
            select
            label="Решение"
            value={decision}
            onChange={(e) => setDecision(e.target.value as ReportDecision)}
          >
            <MenuItem value="dismissed">{DECISION_LABELS.dismissed}</MenuItem>
            <MenuItem value="action_taken">{DECISION_LABELS.action_taken}</MenuItem>
          </TextField>
          {decision === 'action_taken' && (
            <Box>
              <Typography sx={{ fontSize: '0.82rem', fontWeight: 600, mb: 1 }}>Принятые меры</Typography>
              <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 1 }}>
                {ALL_ACTIONS.map((a) => {
                  const active = actions.includes(a)
                  return (
                    <Chip
                      key={a}
                      label={MODERATION_ACTION_LABELS[a]}
                      onClick={() =>
                        setActions((prev) => (prev.includes(a) ? prev.filter((x) => x !== a) : [...prev, a]))
                      }
                      sx={{
                        borderRadius: '14px',
                        bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                        color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                      }}
                    />
                  )
                })}
              </Stack>
            </Box>
          )}
          <TextField
            label="Комментарий решения"
            multiline
            minRows={2}
            value={resolution}
            onChange={(e) => setResolution(e.target.value)}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button onClick={() => setResolveTarget(null)} color="inherit">
            Отмена
          </Button>
          <Button variant="contained" disabled={resolveMutation.isPending} onClick={() => resolveMutation.mutate()}>
            Подтвердить
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}
