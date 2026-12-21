import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  TextField,
  Typography,
} from '@mui/material'
import AutoAwesomeOutlinedIcon from '@mui/icons-material/AutoAwesomeOutlined'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { filesApi, nodesApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { toast } from '@/shared/ui/toast'
import type { UserTag } from '@/shared/api/types'

interface TagsSectionProps {
  nodeId: number
  isFile: boolean
  canWrite: boolean
  userTags: UserTag[]
  autoTags: string[]
}

export function TagsSection({ nodeId, isFile, canWrite, userTags, autoTags }: TagsSectionProps) {
  const queryClient = useQueryClient()
  const [open, setOpen] = useState(false)
  const [tagInput, setTagInput] = useState('')
  const [tagError, setTagError] = useState<string | null>(null)

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['node', nodeId] })
  }

  const addTag = useMutation({
    mutationFn: (tag: string) => nodesApi.addTag(nodeId, tag),
    onSuccess: (_, tag) => {
      invalidate()
      setOpen(false)
      setTagInput('')
      setTagError(null)
      toast(`Тег #${tag} добавлен`)
    },
  })

  const removeUserTag = useMutation({
    mutationFn: (tag: string) => nodesApi.removeTag(nodeId, tag),
    onSuccess: (_, tag) => {
      invalidate()
      toast(`Тег #${tag} удалён`)
    },
  })

  const removeAutoTag = useMutation({
    mutationFn: (tag: string) => filesApi.deleteAutoTag(nodeId, tag),
    onSuccess: (_, tag) => {
      invalidate()
      toast(`Автотег «${tag}» удалён`)
    },
  })

  const submitTag = () => {
    const cleaned = tagInput.trim().replace(/^#/, '')
    if (!cleaned) {
      setTagError('Введите название тега')
      return
    }
    setTagError(null)
    addTag.mutate(cleaned)
  }

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
        <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600, color: 'var(--md-on-surface)' }}>Теги</Typography>
        {canWrite && (
          <ButtonBase
            onClick={() => {
              setTagInput('')
              setTagError(null)
              setOpen(true)
            }}
            sx={{
              px: 1,
              py: 0.35,
              borderRadius: '10px',
              fontSize: '0.78rem',
              fontWeight: 500,
              color: 'var(--md-primary)',
              '&:hover': { bgcolor: 'var(--md-surface-container)' },
            }}
          >
            + Тег
          </ButtonBase>
        )}
      </Box>

      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75 }}>
        {userTags.map((t) => (
          <Box
            key={t.tag}
            sx={{
              height: 26,
              pl: 1.25,
              pr: canWrite ? 0.65 : 1.25,
              borderRadius: '13px',
              bgcolor: 'var(--md-surface-container)',
              color: 'var(--md-on-surface)',
              fontSize: '0.76rem',
              fontWeight: 500,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 0.5,
            }}
          >
            <span>#{t.tag}</span>
            {canWrite && (
              <ButtonBase
                onClick={() => removeUserTag.mutate(t.tag)}
                aria-label={`Удалить тег ${t.tag}`}
                sx={{
                  width: 18,
                  height: 18,
                  borderRadius: '9px',
                  color: 'var(--md-on-surface-muted)',
                  display: 'grid',
                  placeItems: 'center',
                  '&:hover': { bgcolor: 'var(--md-surface-container-high)', color: 'var(--md-on-surface)' },
                }}
              >
                <CloseRoundedIcon sx={{ fontSize: 13 }} />
              </ButtonBase>
            )}
          </Box>
        ))}

        {autoTags.map((t) => (
          <Box
            key={`auto-${t}`}
            sx={{
              height: 26,
              pl: 1,
              pr: canWrite && isFile ? 0.65 : 1.15,
              borderRadius: '13px',
              bgcolor: 'var(--md-tertiary-container)',
              color: 'var(--md-on-tertiary-container)',
              fontSize: '0.76rem',
              fontWeight: 500,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 0.5,
            }}
          >
            <AutoAwesomeOutlinedIcon sx={{ fontSize: 13 }} />
            <span>{t}</span>
            {canWrite && isFile && (
              <ButtonBase
                onClick={() => removeAutoTag.mutate(t)}
                aria-label={`Удалить автотег ${t}`}
                sx={{
                  width: 18,
                  height: 18,
                  borderRadius: '9px',
                  color: 'inherit',
                  opacity: 0.72,
                  display: 'grid',
                  placeItems: 'center',
                  '&:hover': { opacity: 1, bgcolor: 'rgba(0,0,0,0.08)' },
                }}
              >
                <CloseRoundedIcon sx={{ fontSize: 13 }} />
              </ButtonBase>
            )}
          </Box>
        ))}

        {userTags.length === 0 && autoTags.length === 0 && (
          <Typography sx={{ fontSize: '0.76rem', color: 'var(--md-on-surface-muted)' }}>Тегов пока нет</Typography>
        )}
      </Box>

      <Dialog
        open={open}
        onClose={() => {
          setOpen(false)
          setTagError(null)
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Добавить тег</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          {addTag.isError && (
            <Alert severity="error" sx={{ mb: 1.5 }}>
              {errorMessage(addTag.error)}
            </Alert>
          )}
          <TextField
            autoFocus
            fullWidth
            size="small"
            label="Название тега"
            placeholder="Например: отчёт"
            value={tagInput}
            onChange={(e) => {
              setTagInput(e.target.value)
              if (tagError) setTagError(null)
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                submitTag()
              }
            }}
            error={Boolean(tagError)}
            helperText={tagError ?? undefined}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button
            onClick={() => {
              setOpen(false)
              setTagError(null)
            }}
            color="inherit"
          >
            Отмена
          </Button>
          <Button variant="contained" disabled={addTag.isPending} onClick={submitTag}>
            Добавить
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}
