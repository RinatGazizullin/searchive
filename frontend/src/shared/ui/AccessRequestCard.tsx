import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, Box, Button, Chip, TextField, Typography } from '@mui/material'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import SendOutlinedIcon from '@mui/icons-material/SendOutlined'
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline'
import ScheduleOutlinedIcon from '@mui/icons-material/ScheduleOutlined'
import { useNavigate } from 'react-router'
import { collabApi } from '@/shared/api/endpoints'
import { ApiError, errorMessage } from '@/shared/api/client'
import { toast } from '@/shared/ui/toast'
import { formatDateTime } from '@/shared/lib/format'

export interface AccessRequestCardProps {
  resourceType: 'project' | 'file' | 'folder'
  projectId?: number | null
  nodeId?: number | null
  onRetryAccess?: () => void
}

const DEFAULT_TITLES: Record<AccessRequestCardProps['resourceType'], string> = {
  project: 'Нет доступа к проекту',
  file: 'Нет доступа к файлу',
  folder: 'Нет доступа к папке',
}

const DEFAULT_DESCRIPTIONS: Record<AccessRequestCardProps['resourceType'], string> = {
  project: 'Этот проект приватный. Отправьте заявку — администратор проекта сможет выдать вам доступ.',
  file: 'Этот файл находится в приватном проекте. Отправьте заявку, чтобы получить доступ именно к нему.',
  folder: 'Эта папка находится в приватном проекте. Отправьте заявку, чтобы получить доступ к ней и её содержимому.',
}

export function AccessRequestCard({
  resourceType,
  projectId,
  nodeId,
  onRetryAccess,
}: AccessRequestCardProps) {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [message, setMessage] = useState('')

  const canRequest = typeof projectId === 'number' && projectId > 0
  const targetNodeId = nodeId ?? null

  const myRequestsQuery = useQuery({
    queryKey: ['my-access-requests'],
    queryFn: collabApi.listMyAccessRequests,
    enabled: canRequest,
  })

  const matchingRequests = useMemo(() => {
    if (!canRequest) return []
    return (myRequestsQuery.data ?? []).filter(
      (r) => r.project_id === projectId && (r.node_id ?? null) === targetNodeId,
    )
  }, [canRequest, myRequestsQuery.data, projectId, targetNodeId])

  const pendingRequest = matchingRequests.find((r) => r.status === 'pending')
  const approvedRequest = matchingRequests.find((r) => r.status === 'approved')
  const latestDeclined = matchingRequests.find((r) => r.status === 'declined')

  const createRequest = useMutation({
    mutationFn: () =>
      collabApi.createAccessRequest(projectId!, {
        node_id: targetNodeId,
        message: message.trim() || null,
      }),
    onSuccess: () => {
      setMessage('')
      void queryClient.invalidateQueries({ queryKey: ['my-access-requests'] })
      toast('Заявка на доступ отправлена')
    },
  })

  const formatRequestError = (err: unknown): string => {
    if (err instanceof ApiError && err.code === 'COOLDOWN_ACTIVE') {
      const until = typeof err.details?.until === 'string' ? err.details.until : null
      if (until) {
        return `Повторно запросить доступ можно после ${formatDateTime(until)}`
      }
      return 'Повторная заявка временно недоступна (ограничение 24 часа после отклонения)'
    }
    return errorMessage(err)
  }

  return (
    <Box
      sx={{
        minHeight: '55vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        p: 2,
      }}
    >
      <Box
        sx={{
          width: '100%',
          maxWidth: 460,
          p: 3.5,
          borderRadius: '20px',
          bgcolor: 'var(--md-surface-container-low)',
          border: '1px solid var(--md-outline-variant)',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          textAlign: 'center',
          gap: 1.75,
        }}
      >
        <Box
          sx={{
            width: 56,
            height: 56,
            borderRadius: '18px',
            bgcolor: 'var(--md-primary-container)',
            color: 'var(--md-on-primary-container)',
            display: 'grid',
            placeItems: 'center',
          }}
        >
          <LockOutlinedIcon sx={{ fontSize: 27 }} />
        </Box>

        <Box>
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.15rem',
              fontWeight: 600,
              letterSpacing: '-0.015em',
            }}
          >
            {DEFAULT_TITLES[resourceType]}
          </Typography>
          <Typography sx={{ fontSize: '0.845rem', color: 'var(--md-on-surface-variant)', mt: 0.75, lineHeight: 1.5 }}>
            {DEFAULT_DESCRIPTIONS[resourceType]}
          </Typography>
        </Box>

        {pendingRequest ? (
          <Box
            sx={{
              width: '100%',
              p: 2,
              borderRadius: '14px',
              bgcolor: 'var(--md-surface)',
              border: '1px solid var(--md-outline-variant)',
              textAlign: 'left',
              display: 'flex',
              flexDirection: 'column',
              gap: 0.85,
            }}
          >
            <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1, flexWrap: 'wrap' }}>
              <Chip
                size="small"
                icon={<ScheduleOutlinedIcon sx={{ fontSize: '15px !important' }} />}
                label="Заявка на рассмотрении"
                sx={{
                  bgcolor: 'var(--md-secondary-container)',
                  color: 'var(--md-on-secondary-container)',
                  fontSize: '0.75rem',
                  fontWeight: 500,
                }}
              />
              <Typography sx={{ fontSize: '0.74rem', color: 'var(--md-on-surface-muted)' }}>
                {formatDateTime(pendingRequest.created_at)}
              </Typography>
            </Box>
            {pendingRequest.message && (
              <Typography sx={{ fontSize: '0.82rem', color: 'var(--md-on-surface-variant)' }}>
                «{pendingRequest.message}»
              </Typography>
            )}
            <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-muted)', lineHeight: 1.45 }}>
              Как только администратор проекта одобрит заявку, вы сможете открыть этот ресурс.
            </Typography>
          </Box>
        ) : approvedRequest && onRetryAccess ? (
          <Box
            sx={{
              width: '100%',
              p: 2,
              borderRadius: '14px',
              bgcolor: 'var(--md-ok-container)',
              color: 'var(--md-on-ok-container)',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              gap: 1.25,
            }}
          >
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75 }}>
              <CheckCircleOutlineIcon fontSize="small" />
              <Typography sx={{ fontSize: '0.86rem', fontWeight: 600 }}>Заявка одобрена</Typography>
            </Box>
            <Button size="small" variant="contained" onClick={onRetryAccess}>
              Открыть ресурс
            </Button>
          </Box>
        ) : canRequest ? (
          <Box sx={{ width: '100%', display: 'flex', flexDirection: 'column', gap: 1.5, textAlign: 'left' }}>
            {latestDeclined && (
              <Alert severity="warning" sx={{ borderRadius: '12px' }}>
                Предыдущая заявка была отклонена {formatDateTime(latestDeclined.reviewed_at)}.
              </Alert>
            )}
            {createRequest.isError && (
              <Alert severity="error" sx={{ borderRadius: '12px' }}>
                {formatRequestError(createRequest.error)}
              </Alert>
            )}
            <TextField
              label="Сообщение администратору (необязательно)"
              placeholder="Например: нужен доступ для проверки документа"
              value={message}
              onChange={(e) => setMessage(e.target.value)}
              multiline
              minRows={2}
              fullWidth
              slotProps={{ htmlInput: { maxLength: 1000 } }}
            />
            <Button
              variant="contained"
              fullWidth
              startIcon={<SendOutlinedIcon sx={{ fontSize: 17 }} />}
              disabled={createRequest.isPending}
              onClick={() => createRequest.mutate()}
              sx={{ height: 42 }}
            >
              Запросить доступ
            </Button>
          </Box>
        ) : null}

        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mt: 0.5 }}>
          {onRetryAccess && pendingRequest && (
            <Button size="small" variant="outlined" onClick={onRetryAccess}>
              Проверить доступ
            </Button>
          )}
          <Button size="small" color="inherit" onClick={() => navigate('/')}>
            К проектам
          </Button>
        </Box>
      </Box>
    </Box>
  )
}
