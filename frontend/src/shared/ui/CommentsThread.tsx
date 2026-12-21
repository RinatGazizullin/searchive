import { useEffect, useMemo, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, Box, Button, ButtonBase, IconButton, TextField, Tooltip, Typography } from '@mui/material'
import ArrowUpwardRoundedIcon from '@mui/icons-material/ArrowUpwardRounded'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline'
import { collabApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { UserAvatar } from '@/shared/ui/users'
import { M3MorphLoader, useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatRelative } from '@/shared/lib/format'
import type { RoleType, Snapshot } from '@/shared/api/types'

interface CommentsThreadProps {
  fileId: number
  snapshotId?: number
  effectiveRole: RoleType
  versions?: Snapshot[]
}

export function CommentsThread({ fileId, snapshotId, effectiveRole, versions }: CommentsThreadProps) {
  const queryClient = useQueryClient()
  const me = useAuthStore((st) => st.user)
  const textareaRef = useRef<HTMLTextAreaElement | null>(null)

  const [commentText, setCommentText] = useState('')
  const [composerError, setComposerError] = useState<string | null>(null)
  const [versionFilter, setVersionFilter] = useState<'all' | number>('all')
  const [editing, setEditing] = useState<{ id: number; content: string } | null>(null)
  const [editError, setEditError] = useState<string | null>(null)

  const canComment = ['comment', 'redactor', 'admin'].includes(effectiveRole)
  const versionGlideRef = useTabGlide(String(versionFilter), 'pill')

  useEffect(() => {
    setCommentText('')
    setComposerError(null)
    setVersionFilter('all')
    setEditing(null)
    setEditError(null)
  }, [fileId])

  useEffect(() => {
    const el = textareaRef.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = `${Math.min(el.scrollHeight, 112)}px`
  }, [commentText])

  const commentsQuery = useQuery({
    queryKey: ['comments', fileId],
    queryFn: () => collabApi.listFileComments(fileId),
    enabled: Boolean(fileId),
  })

  const addComment = useMutation({
    mutationFn: (content: string) => collabApi.createComment(snapshotId!, content),
    onSuccess: () => {
      setCommentText('')
      setComposerError(null)
      void queryClient.invalidateQueries({ queryKey: ['comments', fileId] })
      toast('Комментарий добавлен')
    },
  })

  const updateComment = useMutation({
    mutationFn: ({ id, content }: { id: number; content: string }) => collabApi.updateComment(id, content),
    onSuccess: () => {
      setEditing(null)
      setEditError(null)
      void queryClient.invalidateQueries({ queryKey: ['comments', fileId] })
      toast('Комментарий обновлён')
    },
  })

  const deleteComment = useMutation({
    mutationFn: (id: number) => collabApi.deleteComment(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['comments', fileId] })
      toast('Комментарий удалён')
    },
  })

  const allComments = commentsQuery.data ?? []
  const versionNumbers = useMemo(() => {
    const set = new Set<number>()
    versions?.forEach((v) => set.add(v.version))
    allComments.forEach((c) => {
      if (typeof c.snapshot_version === 'number') set.add(c.snapshot_version)
    })
    return Array.from(set).sort((a, b) => b - a)
  }, [allComments, versions])

  const comments = useMemo(() => {
    if (versionFilter === 'all') return allComments
    return allComments.filter((c) => c.snapshot_version === versionFilter)
  }, [allComments, versionFilter])

  const submitNew = () => {
    if (!snapshotId) return
    const trimmed = commentText.trim()
    if (!trimmed) {
      setComposerError('Введите текст комментария')
      return
    }
    setComposerError(null)
    addComment.mutate(trimmed)
  }

  const submitEdit = () => {
    if (!editing) return
    const trimmed = editing.content.trim()
    if (!trimmed) {
      setEditError('Комментарий не может быть пустым')
      return
    }
    setEditError(null)
    updateComment.mutate({ id: editing.id, content: trimmed })
  }

  return (
    <Box sx={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}>
      {versionNumbers.length > 1 && (
        <Box
          sx={{
            px: 2,
            py: 1.25,
            borderBottom: '1px solid var(--md-outline-variant)',
            flexShrink: 0,
          }}
        >
          <Box
            ref={versionGlideRef}
            sx={{ position: 'relative', display: 'flex', alignItems: 'center', gap: 0.5, flexWrap: 'wrap' }}
          >
            <ButtonBase
              data-glide-active={versionFilter === 'all' ? 'true' : undefined}
              onClick={() => setVersionFilter('all')}
              sx={{
                position: 'relative',
                zIndex: 1,
                height: 26,
                px: 1.25,
                borderRadius: '13px',
                fontSize: '0.73rem',
                fontWeight: 500,
                bgcolor: versionFilter === 'all' ? 'var(--md-secondary-container)' : 'transparent',
                color: versionFilter === 'all' ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                transition: 'color 150ms ease, background-color 150ms ease',
              }}
            >
              Все ({allComments.length})
            </ButtonBase>
            {versionNumbers.slice(0, 5).map((ver) => {
              const active = versionFilter === ver
              return (
                <ButtonBase
                  key={ver}
                  data-glide-active={active ? 'true' : undefined}
                  onClick={() => setVersionFilter(ver)}
                  sx={{
                    position: 'relative',
                    zIndex: 1,
                    height: 26,
                    px: 1.25,
                    borderRadius: '13px',
                    fontSize: '0.73rem',
                    fontWeight: 500,
                    fontFamily: '"JetBrains Mono", monospace',
                    bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                    color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                    transition: 'color 150ms ease, background-color 150ms ease',
                  }}
                >
                  v{ver}
                </ButtonBase>
              )
            })}
          </Box>
        </Box>
      )}

      <Box sx={{ flex: 1, overflowY: 'auto', px: 2, py: 1.5, display: 'flex', flexDirection: 'column' }}>
        {commentsQuery.isLoading && (
          <Box sx={{ py: 5, display: 'grid', placeItems: 'center' }}>
            <M3MorphLoader size={22} contained />
          </Box>
        )}

        {addComment.isError && (
          <Alert severity="error" sx={{ mb: 1.5 }}>
            {errorMessage(addComment.error)}
          </Alert>
        )}

        {!commentsQuery.isLoading && comments.length === 0 && (
          <Box
            sx={{
              flex: 1,
              py: 6,
              px: 2,
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              textAlign: 'center',
              gap: 0.75,
            }}
          >
            <Box
              sx={{
                width: 44,
                height: 44,
                borderRadius: '14px',
                bgcolor: 'var(--md-surface-container)',
                color: 'var(--md-on-surface-variant)',
                display: 'grid',
                placeItems: 'center',
                mb: 0.5,
              }}
            >
              <ChatBubbleOutlineIcon sx={{ fontSize: 20 }} />
            </Box>
            <Typography sx={{ fontSize: '0.845rem', fontWeight: 500 }}>Комментариев пока нет</Typography>
            <Typography sx={{ fontSize: '0.76rem', color: 'var(--md-on-surface-muted)' }}>
              {versionFilter === 'all'
                ? 'Оставьте заметку или обсудите правки прямо здесь'
                : `Для версии v${versionFilter} комментариев нет`}
            </Typography>
          </Box>
        )}

        {comments.map((c, idx) => {
          const canManage = Boolean(me && (c.author_id === me.id || effectiveRole === 'admin'))
          const isEditing = editing?.id === c.id
          return (
            <Box
              key={c.id}
              sx={{
                py: 1.5,
                display: 'flex',
                alignItems: 'flex-start',
                gap: 1.25,
                borderBottom: idx < comments.length - 1 ? '1px solid var(--md-outline-variant)' : 'none',
                '& .comment-actions': { opacity: 0.38, transition: 'opacity 140ms ease' },
                '&:hover .comment-actions': { opacity: 1 },
              }}
            >
              <UserAvatar
                user={{ username: c.author_username ?? '?', first_name: null, second_name: null }}
                size={28}
              />
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, minWidth: 0, flexWrap: 'wrap' }}>
                    <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600, color: 'var(--md-on-surface)' }} noWrap>
                      {c.author_username ? `@${c.author_username}` : '−'}
                    </Typography>
                    {typeof c.snapshot_version === 'number' && (
                      <Box
                        component="span"
                        sx={{
                          px: 0.65,
                          py: 0.1,
                          borderRadius: '6px',
                          bgcolor: 'var(--md-surface-container)',
                          color: 'var(--md-on-surface-variant)',
                          fontSize: '0.68rem',
                          fontFamily: '"JetBrains Mono", monospace',
                          fontWeight: 500,
                        }}
                      >
                        v{c.snapshot_version}
                      </Box>
                    )}
                    <Typography sx={{ fontSize: '0.72rem', color: 'var(--md-on-surface-muted)' }} noWrap>
                      {formatRelative(c.created_at)}
                    </Typography>
                  </Box>
                  {canManage && !isEditing && (
                    <Box className="comment-actions" sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.25 }}>
                      <Tooltip title="Редактировать">
                        <IconButton
                          size="small"
                          aria-label="Редактировать комментарий"
                          onClick={() => {
                            setEditError(null)
                            setEditing({ id: c.id, content: c.content })
                          }}
                          sx={{ width: 26, height: 26 }}
                        >
                          <EditOutlinedIcon sx={{ fontSize: 14 }} />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title="Удалить">
                        <IconButton
                          size="small"
                          color="error"
                          aria-label="Удалить комментарий"
                          onClick={() => deleteComment.mutate(c.id)}
                          sx={{ width: 26, height: 26 }}
                        >
                          <DeleteOutlineIcon sx={{ fontSize: 14 }} />
                        </IconButton>
                      </Tooltip>
                    </Box>
                  )}
                </Box>

                {isEditing ? (
                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1, mt: 1 }}>
                    <TextField
                      size="small"
                      fullWidth
                      multiline
                      minRows={2}
                      value={editing.content}
                      onChange={(e) => {
                        setEditing({ ...editing, content: e.target.value })
                        if (editError) setEditError(null)
                      }}
                      error={Boolean(editError)}
                      helperText={editError ?? undefined}
                    />
                    <Box sx={{ display: 'flex', justifyContent: 'flex-end', gap: 0.75 }}>
                      <Button
                        size="small"
                        color="inherit"
                        onClick={() => {
                          setEditing(null)
                          setEditError(null)
                        }}
                      >
                        Отмена
                      </Button>
                      <Button size="small" variant="contained" disabled={updateComment.isPending} onClick={submitEdit}>
                        Сохранить
                      </Button>
                    </Box>
                  </Box>
                ) : (
                  <Typography
                    sx={{
                      mt: 0.55,
                      fontSize: '0.835rem',
                      color: 'var(--md-on-surface)',
                      whiteSpace: 'pre-wrap',
                      wordBreak: 'break-word',
                      lineHeight: 1.5,
                    }}
                  >
                    {c.content}
                  </Typography>
                )}
              </Box>
            </Box>
          )
        })}
      </Box>

      {canComment && snapshotId && (
        <Box
          component="form"
          onSubmit={(e) => {
            e.preventDefault()
            submitNew()
          }}
          sx={{
            p: 1.5,
            borderTop: '1px solid var(--md-outline-variant)',
            flexShrink: 0,
            bgcolor: 'var(--md-surface)',
          }}
        >
          <Box
            sx={{
              display: 'flex',
              alignItems: 'flex-end',
              gap: 1,
              pl: 1.75,
              pr: 0.85,
              py: 0.85,
              borderRadius: '20px',
              bgcolor: 'var(--md-surface-dim)',
              border: '1.5px solid',
              borderColor: composerError ? 'var(--md-error)' : 'var(--md-outline-variant)',
              transition: 'border-color 160ms ease, background-color 160ms ease',
              '&:focus-within': {
                borderColor: composerError ? 'var(--md-error)' : 'var(--md-primary)',
                bgcolor: 'var(--md-surface)',
              },
            }}
          >
            <Box
              component="textarea"
              ref={textareaRef}
              rows={1}
              placeholder="Написать комментарий…"
              value={commentText}
              onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => {
                setCommentText(e.target.value)
                if (composerError) setComposerError(null)
              }}
              onKeyDown={(e: React.KeyboardEvent<HTMLTextAreaElement>) => {
                if (e.key === 'Enter' && !e.shiftKey) {
                  e.preventDefault()
                  submitNew()
                }
              }}
              sx={{
                flex: 1,
                minHeight: 24,
                maxHeight: 112,
                py: '4px',
                border: 'none',
                outline: 'none',
                resize: 'none',
                bgcolor: 'transparent',
                color: 'var(--md-on-surface)',
                fontFamily: 'inherit',
                fontSize: '0.84rem',
                lineHeight: 1.45,
                '&::placeholder': {
                  color: 'var(--md-on-surface-muted)',
                  opacity: 1,
                },
              }}
            />
            <Tooltip title="Отправить (Enter)">
              <ButtonBase
                type="submit"
                disabled={addComment.isPending}
                aria-label="Отправить комментарий"
                sx={{
                  width: 32,
                  height: 32,
                  borderRadius: '16px',
                  flexShrink: 0,
                  bgcolor: commentText.trim() ? 'var(--md-primary)' : 'var(--md-surface-container-high)',
                  color: commentText.trim() ? 'var(--md-on-primary)' : 'var(--md-on-surface-muted)',
                  display: 'grid',
                  placeItems: 'center',
                  transition:
                    'background-color 160ms ease, color 160ms ease, transform 200ms cubic-bezier(0.34, 1.4, 0.64, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
                  '&:hover': {
                    bgcolor: commentText.trim() ? 'var(--md-primary-hover)' : 'var(--md-surface-container-high)',
                  },
                  '&:active': {
                    transform: 'scale(0.9)',
                    borderRadius: '10px',
                  },
                }}
              >
                {addComment.isPending ? <M3MorphLoader size={15} /> : <ArrowUpwardRoundedIcon sx={{ fontSize: 18 }} />}
              </ButtonBase>
            </Tooltip>
          </Box>
          {composerError ? (
            <Typography sx={{ fontSize: '0.72rem', color: 'var(--md-error)', mt: 0.5, px: 1 }}>
              {composerError}
            </Typography>
          ) : (
            <Typography sx={{ fontSize: '0.68rem', color: 'var(--md-on-surface-muted)', mt: 0.5, px: 1 }}>
              Enter — отправить · Shift+Enter — новая строка
            </Typography>
          )}
        </Box>
      )}
    </Box>
  )
}
