import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, Box, Button, IconButton, TextField, Tooltip, Typography } from '@mui/material'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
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
  project: 'Этот проект приватный. Отправьте заявку, чтобы администратор смог выдать вам доступ.',
  file: 'Этот файл в приватном проекте. Отправьте заявку, чтобы получить доступ к нему.',
  folder: 'Эта папка в приватном проекте. Отправьте заявку, чтобы получить доступ к её содержимому.',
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

  const handleBack = () => {
    if (window.history.length > 1) {
      navigate(-1)
    } else {
      navigate('/')
    }
  }

  const isApproved = Boolean(approvedRequest && onRetryAccess)
  const isPending = Boolean(pendingRequest)

  const title = isApproved
    ? 'Доступ одобрен'
    : isPending
      ? 'Заявка на рассмотрении'
      : DEFAULT_TITLES[resourceType]

  const subtitle = isApproved
    ? 'Администратор одобрил вашу заявку, теперь можно открыть этот ресурс.'
    : isPending
      ? `Отправлена ${formatDateTime(pendingRequest!.created_at)}. Как только администратор одобрит заявку, вы получите уведомление.`
      : DEFAULT_DESCRIPTIONS[resourceType]

  return (
    <Box
      sx={{
        position: 'relative',
        flex: 1,
        width: '100%',
        minHeight: '100%',
        overflow: 'auto',
        display: 'flex',
        flexDirection: 'column',
        p: { xs: 2, md: 3 },
      }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center' }}>
        <Tooltip title="Назад">
          <IconButton
            onClick={handleBack}
            aria-label="Назад"
            sx={{
              color: 'var(--md-on-surface-variant)',
              '&:hover': { bgcolor: 'var(--md-surface-container)' },
            }}
          >
            <ArrowBackIcon fontSize="small" />
          </IconButton>
        </Tooltip>
      </Box>

      <Box
        sx={{
          flex: 1,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          px: 1,
          pb: { xs: 4, md: 8 },
        }}
      >
        <Box
          sx={{
            width: '100%',
            maxWidth: 460,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            textAlign: 'center',
          }}
        >
          <Box
            sx={{
              width: 52,
              height: 52,
              borderRadius: '50%',
              border: '1px solid var(--md-outline-variant)',
              bgcolor: isApproved ? 'var(--md-ok-container)' : 'transparent',
              color: isApproved ? 'var(--md-on-ok-container)' : 'var(--md-on-surface-variant)',
              display: 'grid',
              placeItems: 'center',
              mb: 2.5,
            }}
          >
            {isApproved ? (
              <CheckCircleOutlineIcon sx={{ fontSize: 24 }} />
            ) : isPending ? (
              <ScheduleOutlinedIcon sx={{ fontSize: 24 }} />
            ) : (
              <LockOutlinedIcon sx={{ fontSize: 22 }} />
            )}
          </Box>

          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: { xs: '1.4rem', sm: '1.6rem' },
              fontWeight: 600,
              letterSpacing: '-0.025em',
              lineHeight: 1.25,
              color: 'var(--md-on-surface)',
            }}
          >
            {title}
          </Typography>

          <Typography
            sx={{
              fontSize: '0.9rem',
              color: 'var(--md-on-surface-muted)',
              lineHeight: 1.55,
              mt: 1,
              maxWidth: 400,
            }}
          >
            {subtitle}
          </Typography>

          {isPending ? (
            <Box
              sx={{
                mt: 3,
                width: '100%',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                gap: 2,
              }}
            >
              {pendingRequest?.message && (
                <Typography
                  sx={{
                    width: '100%',
                    px: 2,
                    py: 1.5,
                    borderRadius: '14px',
                    border: '1px solid var(--md-outline-variant)',
                    fontSize: '0.85rem',
                    color: 'var(--md-on-surface-variant)',
                    lineHeight: 1.5,
                    textAlign: 'left',
                  }}
                >
                  {pendingRequest.message}
                </Typography>
              )}
              {onRetryAccess && (
                <Button variant="outlined" onClick={onRetryAccess} sx={{ px: 3, height: 42 }}>
                  Проверить доступ
                </Button>
              )}
            </Box>
          ) : isApproved ? (
            <Button variant="contained" onClick={onRetryAccess} sx={{ mt: 3, px: 3.5, height: 44 }}>
              Открыть ресурс
            </Button>
          ) : canRequest ? (
            <Box
              sx={{
                mt: 3.5,
                width: '100%',
                display: 'flex',
                flexDirection: 'column',
                gap: 1.75,
                textAlign: 'left',
              }}
            >
              {latestDeclined && (
                <Alert severity="warning" sx={{ borderRadius: '14px' }}>
                  Предыдущая заявка была отклонена {formatDateTime(latestDeclined.reviewed_at)}.
                </Alert>
              )}
              {createRequest.isError && (
                <Alert severity="error" sx={{ borderRadius: '14px' }}>
                  {formatRequestError(createRequest.error)}
                </Alert>
              )}
              <TextField
                placeholder="Сообщение администратору (необязательно)"
                value={message}
                onChange={(e) => setMessage(e.target.value)}
                multiline
                minRows={3}
                fullWidth
                slotProps={{ htmlInput: { maxLength: 1000 } }}
                sx={{
                  '& .MuiOutlinedInput-root': {
                    borderRadius: '16px',
                  },
                }}
              />
              <Button
                variant="contained"
                fullWidth
                startIcon={<SendOutlinedIcon sx={{ fontSize: 17 }} />}
                disabled={createRequest.isPending}
                onClick={() => createRequest.mutate()}
                sx={{ height: 44, fontSize: '0.9rem' }}
              >
                Запросить доступ
              </Button>
            </Box>
          ) : null}
        </Box>
      </Box>
    </Box>
  )
}
