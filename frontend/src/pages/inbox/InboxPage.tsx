import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Box, Button, Chip, Typography } from '@mui/material'
import InboxOutlinedIcon from '@mui/icons-material/InboxOutlined'
import DoneAllIcon from '@mui/icons-material/DoneAll'
import { Link as RouterLink } from 'react-router'
import { activityApi, meApi } from '@/shared/api/endpoints'
import { useAuthStore } from '@/app/store/auth'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { toast } from '@/shared/ui/toast'
import { formatRelative } from '@/shared/lib/format'
import { actionLabel } from '@/shared/lib/labels'

export default function InboxPage() {
  const queryClient = useQueryClient()
  const me = useAuthStore((st) => st.user)
  const setUser = useAuthStore((st) => st.setUser)

  const syncQuery = useQuery({
    queryKey: ['sync-feed'],
    queryFn: () => activityApi.syncFeed(new Date(0).toISOString(), 100),
  })

  const markRead = useMutation({
    mutationFn: (readAt: string) => meApi.markNotificationsRead(readAt),
    onSuccess: (res) => {
      if (me) setUser({ ...me, notifications_read_at: res.notifications_read_at })
      void queryClient.invalidateQueries({ queryKey: ['sync-feed'] })
      void queryClient.invalidateQueries({ queryKey: ['sync-unread'] })
      toast('Все уведомления отмечены прочитанными')
    },
  })

  const readAtMs = me?.notifications_read_at ? new Date(me.notifications_read_at).getTime() : 0
  const events = [...(syncQuery.data?.events ?? [])].sort((a, b) => {
    const diff = new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
    return diff !== 0 ? diff : b.id - a.id
  })

  return (
    <Box sx={{ width: '100%' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 2,
          mb: 3,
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
            Входящие
          </Typography>
          <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
            Уведомления по проектам, файлам и приглашениям
          </Typography>
        </Box>
        {(syncQuery.data?.unread_count ?? 0) > 0 && (
          <Button
            startIcon={<DoneAllIcon />}
            variant="outlined"
            disabled={markRead.isPending}
            onClick={() => markRead.mutate(syncQuery.data!.server_time)}
          >
            Прочитать все ({syncQuery.data!.unread_count})
          </Button>
        )}
      </Box>

      {syncQuery.isLoading && <LoadingState />}
      {syncQuery.isError && (
        <ErrorState message={String(syncQuery.error)} onRetry={() => void syncQuery.refetch()} />
      )}

      {syncQuery.data && syncQuery.data.events.length === 0 && (
        <EmptyState
          icon={<InboxOutlinedIcon sx={{ fontSize: 28 }} />}
          title="Событий пока нет"
          description="Здесь появятся уведомления о файлах, комментариях и приглашениях."
        />
      )}

      {syncQuery.data && events.length > 0 && (
        <Box
          sx={{
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
            overflow: 'hidden',
          }}
        >
          {events.map((ev, idx, arr) => {
            const isTargeted = Boolean(me && ev.target_user_ids?.includes(me.id))
            const isUnread = isTargeted && new Date(ev.created_at).getTime() > readAtMs
            return (
              <Box
                key={ev.id}
                sx={{
                  px: 2.25,
                  py: 1.5,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 1.5,
                  bgcolor: isUnread ? 'var(--md-surface)' : 'transparent',
                  borderBottom: idx < arr.length - 1 ? '1px solid var(--md-outline-variant)' : 'none',
                }}
              >
                <Box
                  sx={{
                    width: 8,
                    height: 8,
                    borderRadius: '50%',
                    bgcolor: isUnread ? 'var(--md-primary)' : 'var(--md-outline-variant)',
                    flexShrink: 0,
                  }}
                />
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                    {ev.actor_username && (
                      <Chip
                        size="small"
                        label={`@${ev.actor_username}`}
                        sx={{
                          height: 22,
                          borderRadius: '11px',
                          fontSize: '0.73rem',
                          bgcolor: 'var(--md-surface-container)',
                          color: 'var(--md-on-surface)',
                        }}
                      />
                    )}
                    <Typography sx={{ fontSize: '0.855rem', fontWeight: isUnread ? 600 : 400 }}>
                      {actionLabel(ev.action)}
                    </Typography>
                    {ev.project_id && (
                      <Typography
                        component={RouterLink}
                        to={`/projects/${ev.project_id}`}
                        sx={{
                          fontSize: '0.78rem',
                          color: 'var(--md-primary)',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline' },
                        }}
                      >
                        проект #{ev.project_id}
                      </Typography>
                    )}
                    {ev.file_id && (
                      <Typography
                        component={RouterLink}
                        to={`/files/${ev.file_id}`}
                        sx={{
                          fontSize: '0.78rem',
                          color: 'var(--md-primary)',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline' },
                        }}
                      >
                        файл #{ev.file_id}
                      </Typography>
                    )}
                  </Box>
                </Box>
                <Typography
                  sx={{
                    fontSize: '0.75rem',
                    color: 'var(--md-on-surface-muted)',
                    whiteSpace: 'nowrap',
                    flexShrink: 0,
                  }}
                >
                  {formatRelative(ev.created_at)}
                </Typography>
              </Box>
            )
          })}
        </Box>
      )}
    </Box>
  )
}
