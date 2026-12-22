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
import type { AbuseReport, ModerationAction, ReasonType, ReportDecision } from '@/shared/api/types'

const ALL_ACTIONS: ModerationAction[] = [
  'content_removed',
  'content_restored',
  'author_warned',
  'author_banned',
  'reporter_warned',
]

const ALL_REASONS: ReasonType[] = ['spam', 'harassment', 'inappropriate', 'illegal', 'violence', 'other']

const EXCLUSIVE_ACTION_PAIR: Partial<Record<ModerationAction, ModerationAction>> = {
  author_warned: 'author_banned',
  author_banned: 'author_warned',
  content_removed: 'content_restored',
  content_restored: 'content_removed',
}

type ReportTab = 'pending' | 'reviewing' | 'closed'

export default function ModerationPage() {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<ReportTab>('pending')
  const [reasonFilter, setReasonFilter] = useState<ReasonType | ''>('')
  const [resolveTarget, setResolveTarget] = useState<AbuseReport | null>(null)
  const [decision, setDecision] = useState<ReportDecision>('dismissed')
  const [actions, setActions] = useState<ModerationAction[]>([])
  const [resolution, setResolution] = useState('')
  const tabGlideRef = useTabGlide(status, 'underline')

  const reportsQuery = useQuery({
    queryKey: ['moderation-reports', status, reasonFilter],
    queryFn: () => moderationApi.listReports(status, reasonFilter || undefined),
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
    onError: (err) => {
      toast(errorMessage(err), { warn: true })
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
    resolveMutation.reset()
    setResolveTarget(report)
    setDecision(report.reason === 'spam' ? 'action_taken' : 'dismissed')
    setActions([])
    setResolution('')
  }

  const closeResolve = () => {
    setResolveTarget(null)
    resolveMutation.reset()
  }

  const toggleAction = (action: ModerationAction) => {
    setActions((prev) => {
      if (prev.includes(action)) {
        return prev.filter((item) => item !== action)
      }
      const opposite = EXCLUSIVE_ACTION_PAIR[action]
      const cleaned = opposite ? prev.filter((item) => item !== opposite) : prev
      return [...cleaned, action]
    })
  }

  const canConfirmResolve = decision === 'dismissed' || actions.length > 0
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
          Очередь жалоб на публичные и общие проекты и файлы
        </Typography>
      </Box>

      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 2,
          flexWrap: 'wrap',
          borderBottom: '1px solid var(--md-outline-variant)',
          mb: 2.5,
        }}
      >
        <Box
          ref={tabGlideRef}
          sx={{
            position: 'relative',
            display: 'flex',
            alignItems: 'center',
            gap: 0.5,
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

        <TextField
          select
          size="small"
          label="Причина"
          value={reasonFilter}
          onChange={(e) => setReasonFilter(e.target.value as ReasonType | '')}
          sx={{ minWidth: 210, mb: 1 }}
        >
          <MenuItem value="">Все причины</MenuItem>
          {ALL_REASONS.map((r) => (
            <MenuItem key={r} value={r}>
              {REASON_LABELS[r]}
            </MenuItem>
          ))}
        </TextField>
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
                <TableCell>Объект</TableCell>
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
                    ) : !report.project_id ? (
                      <Typography color="text.secondary">−</Typography>
                    ) : null}
                    {report.project_id && (
                      <Typography
                        component={RouterLink}
                        to={`/projects/${report.project_id}`}
                        sx={{
                          fontSize: report.file_id ? '0.74rem' : '0.845rem',
                          fontWeight: report.file_id ? 400 : 500,
                          color: report.file_id ? 'var(--md-on-surface-muted)' : 'var(--md-primary)',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline', color: 'var(--md-primary)' },
                        }}
                        display="block"
                      >
                        проект: {report.project_name ?? `#${report.project_id}`}
                      </Typography>
                    )}
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.83rem' }}>
                    {report.reporter_username ? `@${report.reporter_username}` : 'Гость'}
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
                    {report.status === 'reviewing' && report.moderator_username && (
                      <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)', mt: 0.35 }} display="block">
                        модератор: @{report.moderator_username}
                      </Typography>
                    )}
                    {report.status === 'closed' && (
                      <Box sx={{ mt: 0.4, display: 'flex', flexDirection: 'column', gap: 0.4 }}>
                        {report.decision && (
                          <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)' }} display="block">
                            {DECISION_LABELS[report.decision]}
                            {report.moderator_username ? ` · @${report.moderator_username}` : ''}
                          </Typography>
                        )}
                        {report.resolution_actions.length > 0 && (
                          <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.5 }}>
                            {report.resolution_actions.map((action) => (
                              <Chip
                                key={action}
                                size="small"
                                label={MODERATION_ACTION_LABELS[action]}
                                sx={{
                                  height: 20,
                                  fontSize: '0.68rem',
                                  borderRadius: '10px',
                                  bgcolor: 'var(--md-surface-container-high)',
                                  color: 'var(--md-on-surface-variant)',
                                }}
                              />
                            ))}
                          </Stack>
                        )}
                        {report.resolution && (
                          <Typography
                            sx={{
                              fontSize: '0.73rem',
                              color: 'var(--md-on-surface-variant)',
                              whiteSpace: 'pre-wrap',
                              wordBreak: 'break-word',
                            }}
                            display="block"
                          >
                            {report.resolution}
                          </Typography>
                        )}
                      </Box>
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

      <Dialog open={Boolean(resolveTarget)} onClose={closeResolve} maxWidth="sm" fullWidth>
        <DialogTitle>Закрыть репорт</DialogTitle>
        <DialogContent sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: '12px !important' }}>
          {resolveMutation.isError && <Alert severity="error">{errorMessage(resolveMutation.error)}</Alert>}
          <Typography variant="body2" color="text.secondary">
            Причина: {REASON_LABELS[resolveTarget?.reason ?? 'other']} ·{' '}
            {resolveTarget?.reporter_username ? `заявитель @${resolveTarget.reporter_username}` : 'заявитель: гость'}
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
                {ALL_ACTIONS.filter((a) => a !== 'content_restored' || Boolean(resolveTarget?.file_id)).map((a) => {
                  const active = actions.includes(a)
                  return (
                    <Chip
                      key={a}
                      label={MODERATION_ACTION_LABELS[a]}
                      onClick={() => toggleAction(a)}
                      sx={{
                        borderRadius: '14px',
                        bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                        color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                      }}
                    />
                  )
                })}
              </Stack>
              {actions.length === 0 && (
                <Typography sx={{ fontSize: '0.75rem', color: 'var(--md-on-surface-muted)', mt: 0.75 }}>
                  Выберите хотя бы одну меру
                </Typography>
              )}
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
          <Button onClick={closeResolve} color="inherit">
            Отмена
          </Button>
          <Button
            variant="contained"
            disabled={resolveMutation.isPending || !canConfirmResolve}
            onClick={() => resolveMutation.mutate()}
          >
            Подтвердить
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}
