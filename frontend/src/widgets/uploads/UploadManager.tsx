import { useCallback, useRef, useState } from 'react'
import { Box, IconButton, LinearProgress, Paper, Typography } from '@mui/material'
import CloseIcon from '@mui/icons-material/Close'
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline'
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline'
import { uploadsApi } from '@/shared/api/endpoints'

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
  const [dismissed, setDismissed] = useState(false)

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
        onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, status: 'processing', progress: 100 } : i)))
        await uploadsApi.complete(ticket.ticket_id)
        onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, status: 'done' } : i)))
        onCompleted()
      } catch (e) {
        const message = e instanceof Error ? e.message : 'Ошибка загрузки'
        onItemsChange((prev) => prev.map((i) => (i.id === item.id ? { ...i, status: 'error', error: message } : i)))
      }
    },
    [projectId, parentId, onItemsChange, onCompleted],
  )

  const pending = items.filter((i) => i.status === 'uploading' || i.status === 'processing')
  for (const item of pending) void startUpload(item)

  if (!items.length || dismissed) return null
  const activeCount = pending.length

  return (
    <Paper
      sx={{
        position: 'fixed',
        bottom: 24,
        right: 24,
        width: 380,
        zIndex: 20,
        p: 2,
        borderRadius: '20px',
        border: 1,
        borderColor: 'divider',
      }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center', mb: 1 }}>
        <Typography variant="subtitle2" sx={{ flex: 1 }}>
          {activeCount > 0 ? `Загрузка: ${activeCount}` : 'Загрузка завершена'}
        </Typography>
        <IconButton size="small" onClick={() => setDismissed(true)} aria-label="Закрыть панель загрузок">
          <CloseIcon fontSize="small" />
        </IconButton>
      </Box>
      <Box sx={{ maxHeight: 260, overflowY: 'auto' }}>
        {items.map((item) => (
          <Box key={item.id} sx={{ py: 1 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
              {item.status === 'done' && <CheckCircleOutlineIcon fontSize="small" color="success" />}
              {item.status === 'error' && <ErrorOutlineIcon fontSize="small" color="error" />}
              <Typography variant="body2" sx={{ flex: 1 }} noWrap>
                {item.file.name}
              </Typography>
              {item.status === 'processing' && (
                <Typography variant="caption" color="text.secondary">
                  обработка…
                </Typography>
              )}
            </Box>
            {item.status === 'error' ? (
              <Typography variant="caption" color="error">
                {item.error}
              </Typography>
            ) : (
              <LinearProgress
                variant={item.status === 'done' ? 'determinate' : 'determinate'}
                value={item.status === 'done' ? 100 : item.progress}
                color={item.status === 'done' ? 'success' : 'primary'}
                sx={{ mt: 0.75, borderRadius: 1 }}
              />
            )}
          </Box>
        ))}
      </Box>
    </Paper>
  )
}