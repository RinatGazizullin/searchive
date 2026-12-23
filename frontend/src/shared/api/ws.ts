import { useEffect } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useAuthStore } from '@/app/store/auth'

interface RealtimeEventMessage {
  type: string
  action?: string
  project_id?: number
  file_id?: number
  user_id?: number
  target_user_ids?: number[]
  timestamp?: string
}

const MIN_RECONNECT_MS = 1_000
const MAX_RECONNECT_MS = 15_000
const CLIENT_PING_MS = 25_000

export function useRealtimeSync() {
  const status = useAuthStore((st) => st.status)
  const queryClient = useQueryClient()

  useEffect(() => {
    if (status !== 'authenticated') {
      return
    }

    let ws: WebSocket | null = null
    let closed = false
    let retryMs = MIN_RECONNECT_MS
    let reconnectTimer: number | null = null
    let pingTimer: number | null = null

    const clearTimers = () => {
      if (reconnectTimer !== null) {
        window.clearTimeout(reconnectTimer)
        reconnectTimer = null
      }
      if (pingTimer !== null) {
        window.clearInterval(pingTimer)
        pingTimer = null
      }
    }

    const invalidateForEvent = (msg: RealtimeEventMessage) => {
      const action = msg.action ?? ''
      const projectId = msg.project_id
      const fileId = msg.file_id

      void queryClient.invalidateQueries({ queryKey: ['sync-unread'] })
      void queryClient.invalidateQueries({ queryKey: ['sync-feed'] })

      if (projectId) {
        void queryClient.invalidateQueries({ queryKey: ['nodes', projectId] })
        void queryClient.invalidateQueries({ queryKey: ['project', projectId] })
        void queryClient.invalidateQueries({ queryKey: ['project-trash', projectId] })
        void queryClient.invalidateQueries({ queryKey: ['project-activity', projectId] })
        void queryClient.invalidateQueries({ queryKey: ['project-members', projectId] })
        void queryClient.invalidateQueries({ queryKey: ['projects'] })
        void queryClient.invalidateQueries({ queryKey: ['shared-nodes'] })
      }

      if (fileId) {
        void queryClient.invalidateQueries({ queryKey: ['node', fileId] })
        void queryClient.invalidateQueries({ queryKey: ['file-versions', fileId] })
        void queryClient.invalidateQueries({ queryKey: ['file-comments', fileId] })
        void queryClient.invalidateQueries({ queryKey: ['file-activity', fileId] })
        void queryClient.invalidateQueries({ queryKey: ['node-roles', fileId] })
      }

      if (action.startsWith('file.processed') || action.startsWith('file.processing_failed') || action === 'snapshot.created') {
        void queryClient.invalidateQueries({ queryKey: ['admin-jobs'] })
        void queryClient.invalidateQueries({ queryKey: ['search'] })
      } else if (action.startsWith('invitation.')) {
        void queryClient.invalidateQueries({ queryKey: ['my-invitations'] })
        void queryClient.invalidateQueries({ queryKey: ['project-invitations'] })
        void queryClient.invalidateQueries({ queryKey: ['projects'] })
        void queryClient.invalidateQueries({ queryKey: ['shared-nodes'] })
      } else if (action.startsWith('access_request.')) {
        void queryClient.invalidateQueries({ queryKey: ['my-access-requests'] })
        void queryClient.invalidateQueries({ queryKey: ['project-access-requests'] })
        void queryClient.invalidateQueries({ queryKey: ['projects'] })
        void queryClient.invalidateQueries({ queryKey: ['project-members'] })
      } else if (action.startsWith('ownership_transfer.')) {
        void queryClient.invalidateQueries({ queryKey: ['my-transfers'] })
        void queryClient.invalidateQueries({ queryKey: ['projects'] })
        void queryClient.invalidateQueries({ queryKey: ['project'] })
      } else if (action.startsWith('abuse_report.') || action.startsWith('moderation.')) {
        void queryClient.invalidateQueries({ queryKey: ['moderation-reports'] })
      } else if (action.startsWith('quota.')) {
        void queryClient.invalidateQueries({ queryKey: ['me-quota'] })
        void queryClient.invalidateQueries({ queryKey: ['admin-users'] })
      } else if (action.startsWith('comment.')) {
        void queryClient.invalidateQueries({ queryKey: ['file-comments'] })
      } else if (action.startsWith('admin.')) {
        void queryClient.invalidateQueries({ queryKey: ['admin-audit'] })
        void queryClient.invalidateQueries({ queryKey: ['admin-activity'] })
      }
    }

    const scheduleReconnect = () => {
      if (closed || reconnectTimer !== null) return
      const delay = retryMs
      retryMs = Math.min(retryMs * 2, MAX_RECONNECT_MS)
      reconnectTimer = window.setTimeout(() => {
        reconnectTimer = null
        connect()
      }, delay)
    }

    const connect = () => {
      if (closed) return
      clearTimers()

      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const url = `${protocol}//${window.location.host}/api/ws`

      try {
        ws = new WebSocket(url)
      } catch {
        scheduleReconnect()
        return
      }

      ws.onopen = () => {
        retryMs = MIN_RECONNECT_MS
        pingTimer = window.setInterval(() => {
          if (ws && ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({ type: 'ping' }))
          }
        }, CLIENT_PING_MS)
      }

      ws.onmessage = (ev) => {
        try {
          const parsed = JSON.parse(String(ev.data)) as RealtimeEventMessage
          if (parsed.type === 'event') {
            invalidateForEvent(parsed)
          }
        } catch {
          // ignore malformed frames
        }
      }

      ws.onerror = () => {
        ws?.close()
      }

      ws.onclose = () => {
        if (pingTimer !== null) {
          window.clearInterval(pingTimer)
          pingTimer = null
        }
        ws = null
        scheduleReconnect()
      }
    }

    const onOnline = () => {
      if (!closed && (!ws || ws.readyState === WebSocket.CLOSED)) {
        retryMs = MIN_RECONNECT_MS
        connect()
      }
    }

    window.addEventListener('online', onOnline)
    connect()

    return () => {
      closed = true
      window.removeEventListener('online', onOnline)
      clearTimers()
      if (ws) {
        ws.onclose = null
        ws.onerror = null
        ws.onmessage = null
        ws.close()
        ws = null
      }
    }
  }, [status, queryClient])
}
