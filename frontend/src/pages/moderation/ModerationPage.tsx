import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  MenuItem,
  Paper,
  Snackbar,
  Stack,
  Tab,
  Tabs,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import GavelIcon from '@mui/icons-material/Gavel'
import { Link as RouterLink } from 'react-router'
import { moderationApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { formatDateTime } from '@/shared/lib/format'
import { DECISION_LABELS, MODERATION_ACTION_LABELS, REASON_LABELS, REPORT_STATUS_LABELS } from '@/shared/lib/labels'
import type { AbuseReport, ModerationAction, ReportDecision } from '@/shared/api/types'

const ALL_ACTIONS: ModerationAction[] = ['content_removed', 'content_restored', 'author_warned', 'author_banned', 'reporter_warned']

export default function ModerationPage() {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<'pending' | 'reviewing' | 'closed'>('pending')
  const [resolveTarget, setResolveTarget] = useState<AbuseReport | null>(null)
  const [decision, setDecision] = useState<ReportDecision>('dismissed')
  const [actions, setActions] = useState<ModerationAction[]>([])
  const [resolution, setResolution] = useState('')
  const [snack, setSnack] = useState<string | null>(null)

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
      setSnack('Репорт взят в работу')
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
      setSnack('Репорт закрыт')
    },
  })

  const openResolve = (report: AbuseReport) => {
    setResolveTarget(report)
    setDecision(report.reason === 'spam' ? 'action_taken' : 'dismissed')
    setActions([])
    setResolution('')
  }

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
        <Typography variant="h5" sx={{ flex: 1 }}>
          Модерация
        </Typography>
      </Box>

      <Tabs value={status} onChange={(_, v) => setStatus(v)} sx={{ mb: 2 }}>
        <Tab value="pending" label={REPORT_STATUS_LABELS.pending} />
        <Tab value="reviewing" label={REPORT_STATUS_LABELS.reviewing} />
        <Tab value="closed" label={REPORT_STATUS_LABELS.closed} />
      </Tabs>

      {reportsQuery.isLoading && <LoadingState />}
      {reportsQuery.isError && <ErrorState message={errorMessage(reportsQuery.error)} onRetry={() => void reportsQuery.refetch()} />}

      {reportsQuery.data?.length === 0 && (
        <EmptyState icon={<GavelIcon sx={{ fontSize: 56 }} />} title="Очередь пуста" description="Жалоб в этой категории нет." />
      )}

      {(reportsQuery.data?.length ?? 0) > 0 && (
        <Paper>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Причина</TableCell>
                <TableCell>Файл</TableCell>
                <TableCell>Заявитель</TableCell>
                <TableCell>Создан</TableCell>
                <TableCell>Статус</TableCell>
                <TableCell sx={{ width: 220 }} />
              </TableRow>
            </TableHead>
            <TableBody>
              {reportsQuery.data!.map((report) => (
                <TableRow key={report.id} hover>
                  <TableCell>
                    <Chip size="small" label={REASON_LABELS[report.reason]} color="warning" variant="outlined" />
                  </TableCell>
                  <TableCell>
                    {report.file_id ? (
                      <Typography component={RouterLink} to={`/files/${report.file_id}`} color="primary">
                        {report.file_name ?? `Файл #${report.file_id}`}
                      </Typography>
                    ) : (
                      <Typography color="text.secondary">—</Typography>
                    )}
                    {report.project_id && (
                      <Typography variant="caption" display="block" color="text.secondary">
                        проект: {report.project_name ?? `#${report.project_id}`}
                      </Typography>
                    )}
                  </TableCell>
                  <TableCell>@{report.reporter_username ?? '—'}</TableCell>
                  <TableCell>{formatDateTime(report.created_at)}</TableCell>
                  <TableCell>
                    <Chip size="small" label={REPORT_STATUS_LABELS[report.status]} variant="outlined" />
                    {report.status === 'closed' && report.decision && (
                      <Typography variant="caption" display="block" color="text.secondary">
                        {DECISION_LABELS[report.decision]}
                        {report.moderator_username ? ` · ${report.moderator_username}` : ''}
                      </Typography>
                    )}
                  </TableCell>
                  <TableCell>
                    <Stack direction="row" spacing={1}>
                      {report.status === 'pending' && (
                        <Button size="small" variant="outlined" onClick={() => claimMutation.mutate(report.id)} disabled={claimMutation.isPending}>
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
        </Paper>
      )}

      <Dialog open={Boolean(resolveTarget)} onClose={() => setResolveTarget(null)} maxWidth="sm" fullWidth>
        <DialogTitle>Закрыть репорт</DialogTitle>
        <DialogContent sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: '8px !important' }}>
          {resolveMutation.isError && <Alert severity="error">{errorMessage(resolveMutation.error)}</Alert>}
          <Typography variant="body2" color="text.secondary">
            Причина: {REASON_LABELS[resolveTarget?.reason ?? 'other']} · заявитель @{resolveTarget?.reporter_username}
          </Typography>
          <TextField select label="Решение" value={decision} onChange={(e) => setDecision(e.target.value as ReportDecision)}>
            <MenuItem value="dismissed">{DECISION_LABELS.dismissed}</MenuItem>
            <MenuItem value="action_taken">{DECISION_LABELS.action_taken}</MenuItem>
          </TextField>
          {decision === 'action_taken' && (
            <Box>
              <Typography variant="subtitle2" gutterBottom>
                Принятые меры
              </Typography>
              <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 1 }}>
                {ALL_ACTIONS.map((a) => (
                  <Chip
                    key={a}
                    label={MODERATION_ACTION_LABELS[a]}
                    color={actions.includes(a) ? 'primary' : 'default'}
                    variant={actions.includes(a) ? 'filled' : 'outlined'}
                    onClick={() => setActions((prev) => (prev.includes(a) ? prev.filter((x) => x !== a) : [...prev, a]))}
                  />
                ))}
              </Stack>
            </Box>
          )}
          <TextField label="Комментарий решения" multiline minRows={2} value={resolution} onChange={(e) => setResolution(e.target.value)} />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={() => setResolveTarget(null)} color="inherit">
            Отмена
          </Button>
          <Button variant="contained" disabled={resolveMutation.isPending} onClick={() => resolveMutation.mutate()}>
            Подтвердить
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar open={Boolean(snack)} autoHideDuration={2500} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}