import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Box, Button, Chip, List, ListItem, ListItemText, Paper, Typography } from '@mui/material'
import InboxIcon from '@mui/icons-material/Inbox'
import DoneAllIcon from '@mui/icons-material/DoneAll'
import { Link as RouterLink } from 'react-router'
import { activityApi, meApi } from '@/shared/api/endpoints'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { formatRelative } from '@/shared/lib/format'
import { actionLabel } from '@/shared/lib/labels'

export default function InboxPage() {
  const queryClient = useQueryClient()

  const syncQuery = useQuery({
    queryKey: ['sync-feed'],
    queryFn: () => activityApi.syncFeed(new Date(0).toISOString(), 100),
  })

  const markRead = useMutation({
    mutationFn: (readAt: string) => meApi.markNotificationsRead(readAt),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['sync-feed'] })
      void queryClient.invalidateQueries({ queryKey: ['sync-unread'] })
    },
  })

  return (
    <Box sx={{ width: '100%' }}>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 3 }}>
        <Typography variant="h5" sx={{ flex: 1 }}>
          Входящие
        </Typography>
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
      {syncQuery.isError && <ErrorState message={String(syncQuery.error)} onRetry={() => void syncQuery.refetch()} />}

      {syncQuery.data && syncQuery.data.events.length === 0 && (
        <EmptyState icon={<InboxIcon sx={{ fontSize: 56 }} />} title="Событий нет" description="Здесь появятся уведомления о файлах, проектах и приглашениях." />
      )}

      {syncQuery.data && syncQuery.data.events.length > 0 && (
        <Paper>
          <List dense>
            {syncQuery.data.events.map((ev) => (
              <ListItem key={ev.id} divider>
                  <ListItemText
                    primary={
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        {ev.actor_username && <Chip size="small" label={ev.actor_username} variant="outlined" />}
                        <Typography variant="body2">{actionLabel(ev.action)}</Typography>
                        {ev.project_id && (
                          <Typography component={RouterLink} to={`/projects/${ev.project_id}`} variant="caption" color="primary">
                            проект #{ev.project_id}
                          </Typography>
                        )}
                        {ev.file_id && (
                          <Typography component={RouterLink} to={`/files/${ev.file_id}`} variant="caption" color="primary">
                            файл #{ev.file_id}
                          </Typography>
                        )}
                      </Box>
                    }
                    secondary={formatRelative(ev.created_at)}
                  />
                </ListItem>
            ))}
          </List>
        </Paper>
      )}
    </Box>
  )
}