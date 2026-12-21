import { useCallback, useEffect, useRef, useState } from 'react'
import { Box, IconButton, Tooltip, Typography } from '@mui/material'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseIcon from '@mui/icons-material/Close'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { errorMessage } from '@/shared/api/client'
import { uploadsApi } from '@/shared/api/endpoints'
import { M3MorphLoader, M3WavyProgress } from '@/shared/ui/expressive'

export interface UploadItem {
  id: string
  file: File
  progress: number
  status: 'uploading' | 'processing' | 'done' | 'error'
  error?: string
}

interface UploadManagerProps {
  projectId: number
  parentId: number | null
  items: UploadItem[]
  onItemsChange: (updater: (items: UploadItem[]) => UploadItem[]) => void
  onCompleted: () => void
}

function putWithProgress(url: string, file: File, onProgress: (percent: number) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('PUT', url)
    xhr.setRequestHeader('Content-Type', file.type || 'application/octet-stream')
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100))
    }
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve()
      else reject(new Error(`Ошибка загрузки (${xhr.status})`))
    }
    xhr.onerror = () => reject(new Error('Сетевая ошибка при загрузке'))
    xhr.send(file)
  })
}

export default function UploadManager({ projectId, parentId, items, onItemsChange, onCompleted }: UploadManagerProps) {
  const started = useRef(new Set<string>())
  const prevCount = useRef(items.length)
  const [dismissed, setDismissed] = useState(false)
  const [closing, setClosing] = useState(false)

  useEffect(() => {
    if (items.length > prevCount.current) {
      setDismissed(false)
      setClosing(false)
    }
    prevCount.current = items.length
  }, [items.length])

  const startUpload = useCallback(
    async (item: UploadItem) => {
      if (started.current.has(item.id)) return
      started.current.add(item.id)
      try {
        const ticket = await uploadsApi.init(projectId, {
          file_name: item.file.name,
          size: item.file.size,
          parent_id: parentId,
        })
        onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, progress: 0 } : i)))
        await putWithProgress(ticket.upload_url, item.file, (percent) => {
          onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, progress: percent } : i)))
        })
        onItemsChange((prev) =>
          prev.map((i) => (i.id === item.id ? { ...i, status: 'processing', progress: 100 } : i)),
        )
        await uploadsApi.complete(ticket.ticket_id)
        onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, status: 'done' } : i)))
        onCompleted()
      } catch (e) {
        const message = errorMessage(e)
        onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, status: 'error', error: message } : i)))
      }
    },
    [projectId, parentId, onItemsChange, onCompleted],
  )

  const pending = items.filter((i) => i.status === 'uploading' || i.status === 'processing')
  for (const item of pending) void startUpload(item)

  if (!items.length || dismissed) return null
  const activeCount = pending.length

  const handleClose = () => {
    setClosing(true)
  }

  return (
    <Box
      onAnimationEnd={() => {
        if (closing) {
          setDismissed(true)
          setClosing(false)
        }
      }}
      sx={{
        position: 'fixed',
        bottom: 22,
        right: 22,
        width: 372,
        maxWidth: 'calc(100vw - 32px)',
        zIndex: 1300,
        p: 2,
        borderRadius: '20px',
        bgcolor: 'var(--md-surface-container-high)',
        border: '1px solid var(--md-outline-variant)',
        animation: closing
          ? 'm3DockOut 200ms cubic-bezier(0.4, 0, 1, 1) forwards'
          : 'm3DockIn 260ms cubic-bezier(0.22, 1.12, 0.36, 1) both',
      }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, mb: 1.25 }}>
        {activeCount > 0 && <M3MorphLoader size={15} contained />}
        <Typography sx={{ flex: 1, fontSize: '0.875rem', fontWeight: 600 }}>
          {activeCount > 0 ? `Загрузка файлов (${activeCount})` : 'Загрузка завершена'}
        </Typography>
        <IconButton size="small" onClick={handleClose} aria-label="Закрыть панель загрузок">
          <CloseIcon fontSize="small" />
        </IconButton>
      </Box>

      <Box sx={{ maxHeight: 240, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: 1 }}>
        {items.map((item) => (
          <Box
            key={item.id}
            sx={{
              p: 1.25,
              borderRadius: '14px',
              bgcolor: 'var(--md-surface)',
              border: '1px solid var(--md-outline-variant)',
              animation: 'm3ToastUp 200ms cubic-bezier(0.2, 0, 0, 1)',
            }}
          >
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: item.status === 'error' ? 0.5 : 0.75 }}>
              <Typography sx={{ flex: 1, fontSize: '0.82rem', fontWeight: 500 }} noWrap title={item.file.name}>
                {item.file.name}
              </Typography>
              {item.status === 'done' ? (
                <Tooltip title="Готово">
                  <Box
                    aria-label="Готово"
                    sx={{
                      width: 22,
                      height: 22,
                      borderRadius: '50%',
                      bgcolor: 'var(--md-ok-container)',
                      color: 'var(--md-on-ok-container)',
                      display: 'grid',
                      placeItems: 'center',
                      flexShrink: 0,
                      animation: 'm3CheckPop 280ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                    }}
                  >
                    <CheckRoundedIcon sx={{ fontSize: 15 }} />
                  </Box>
                </Tooltip>
              ) : item.status === 'error' ? (
                <Tooltip title="Ошибка">
                  <Box
                    aria-label="Ошибка"
                    sx={{
                      width: 22,
                      height: 22,
                      borderRadius: '50%',
                      bgcolor: 'var(--md-error-container)',
                      color: 'var(--md-error)',
                      display: 'grid',
                      placeItems: 'center',
                      flexShrink: 0,
                      animation: 'm3CheckPop 280ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                    }}
                  >
                    <CloseRoundedIcon sx={{ fontSize: 15 }} />
                  </Box>
                </Tooltip>
              ) : (
                <Typography
                  sx={{
                    fontSize: '0.73rem',
                    fontWeight: 400,
                    color: 'var(--md-on-surface-muted)',
                    fontVariantNumeric: 'tabular-nums',
                    flexShrink: 0,
                  }}
                >
                  {item.status === 'processing' ? 'индексация…' : `${item.progress}%`}
                </Typography>
              )}
            </Box>
            {item.status === 'error' ? (
              <Typography sx={{ fontSize: '0.74rem', color: 'var(--md-error)' }}>{item.error}</Typography>
            ) : (
              <M3WavyProgress value={item.progress} done={item.status === 'done'} />
            )}
          </Box>
        ))}
      </Box>
    </Box>
  )
}
