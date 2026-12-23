import { create } from 'zustand'
import { Box, Button, Typography } from '@mui/material'

export interface ToastItem {
  id: number
  title: string
  description?: string
  warn?: boolean
  actionLabel?: string
  onAction?: () => void
}

interface ToastState {
  items: ToastItem[]
  push: (item: Omit<ToastItem, 'id'> & { duration?: number }) => void
  dismiss: (id: number) => void
}

let nextToastId = 1

export const useToastStore = create<ToastState>((set, get) => ({
  items: [],
  push: ({ duration, ...rest }) => {
    const id = nextToastId++
    set((s) => ({ items: [...s.items.slice(-2), { id, ...rest }] }))
    const ms = duration ?? (rest.actionLabel ? 4500 : 2800)
    window.setTimeout(() => get().dismiss(id), ms)
  },
  dismiss: (id) => set((s) => ({ items: s.items.filter((t) => t.id !== id) })),
}))

export function toast(
  title: string,
  opts?: { description?: string; warn?: boolean; actionLabel?: string; onAction?: () => void; duration?: number },
) {
  useToastStore.getState().push({ title, ...opts })
}

export function SonnerToaster() {
  const items = useToastStore((s) => s.items)
  const dismiss = useToastStore((s) => s.dismiss)

  if (items.length === 0) return null

  return (
    <Box
      aria-live="polite"
      sx={{
        position: 'fixed',
        right: 22,
        bottom: 22,
        width: 356,
        maxWidth: 'calc(100vw - 32px)',
        display: 'flex',
        flexDirection: 'column-reverse',
        gap: 1,
        zIndex: 1600,
        pointerEvents: 'none',
      }}
    >
      {items.map((item) => (
        <Box
          key={item.id}
          sx={{
            pointerEvents: 'auto',
            bgcolor: 'var(--md-surface-container-high)',
            color: 'var(--md-on-surface)',
            borderRadius: '14px',
            px: 1.75,
            py: 1.5,
            border: '1px solid',
            borderColor: item.warn ? 'var(--md-error)' : 'var(--md-outline-variant)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 1.5,
            animation: 'm3ToastUp 200ms cubic-bezier(0.21, 1.02, 0.73, 1)',
          }}
        >
          <Box sx={{ minWidth: 0 }}>
            <Typography sx={{ fontSize: '0.825rem', fontWeight: 500, lineHeight: 1.35 }}>{item.title}</Typography>
            {item.description && (
              <Typography sx={{ fontSize: '0.75rem', color: 'var(--md-on-surface-variant)', mt: 0.25 }}>
                {item.description}
              </Typography>
            )}
          </Box>
          {item.actionLabel && item.onAction && (
            <Button
              size="small"
              variant="contained"
              color="secondary"
              onClick={() => {
                item.onAction?.()
                dismiss(item.id)
              }}
              sx={{ flexShrink: 0, height: 28, px: 1.5, fontSize: '0.75rem' }}
            >
              {item.actionLabel}
            </Button>
          )}
        </Box>
      ))}
    </Box>
  )
}
