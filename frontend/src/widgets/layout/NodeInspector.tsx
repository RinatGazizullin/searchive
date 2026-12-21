import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Drawer,
  IconButton,
  Stack,
  TextField,
  Typography,
  useMediaQuery,
} from '@mui/material'
import { useTheme } from '@mui/material/styles'
import CloseIcon from '@mui/icons-material/Close'
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined'
import OpenInNewOutlinedIcon from '@mui/icons-material/OpenInNewOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import AutoAwesomeOutlinedIcon from '@mui/icons-material/AutoAwesomeOutlined'
import AddIcon from '@mui/icons-material/Add'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import RestoreIcon from '@mui/icons-material/Restore'
import SendIcon from '@mui/icons-material/Send'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline'
import { useNavigate } from 'react-router'
import { collabApi, filesApi, nodesApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useUiStore } from '@/app/store/ui'
import { useAuthStore } from '@/app/store/auth'
import { getSurfaceTokens } from '@/app/theme'
import { FileIcon } from '@/shared/ui/FileIcon'
import { UserAvatar } from '@/shared/ui/users'
import { formatBytes, formatDateTime, formatRelative } from '@/shared/lib/format'
import { KIND_LABELS, PROCESSING_LABELS, ROLE_LABELS } from '@/shared/lib/labels'

export default function NodeInspector() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const isCompactViewport = useMediaQuery(theme.breakpoints.down('md'))
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const me = useAuthStore((st) => st.user)
  const selectedNodeId = useUiStore((st) => st.selectedNodeId)
  const setInspectorOpen = useUiStore((st) => st.setInspectorOpen)

  const [tab, setTab] = useState<'details' | 'comments' | 'history'>('details')
  const [tagInput, setTagInput] = useState('')
  const [commentText, setCommentText] = useState('')
  const [editingComment, setEditingComment] = useState<{ id: number; content: string } | null>(null)

  useEffect(() => {
    setTab('details')
    setTagInput('')
    setCommentText('')
    setEditingComment(null)
  }, [selectedNodeId])

  const nodeQuery = useQuery({
    queryKey: ['node', selectedNodeId],
    queryFn: () => nodesApi.getNode(selectedNodeId!),
    enabled: Boolean(selectedNodeId),
  })

  const node = nodeQuery.data
  const isFile = node?.node_type === 'file'
  const canWrite = node ? ['redactor', 'admin'].includes(node.effective_role) : false
  const canComment = node ? ['comment', 'redactor', 'admin'].includes(node.effective_role) : false
  const snapshotId = node?.latest_snapshot?.id

  const isImage =
    isFile &&
    (node?.file_kind === 'image' ||
      /\.(png|jpe?g|gif|webp|svg|bmp|avif)$/i.test(node?.name ?? ''))

  const previewQuery = useQuery({
    queryKey: ['node-preview', selectedNodeId, snapshotId, Boolean(node?.latest_snapshot?.has_preview), isImage],
    queryFn: async () => {
      if (node?.latest_snapshot?.has_preview) {
        try {
          return await filesApi.getPreviewUrl(selectedNodeId!, snapshotId)
        } catch {
          if (isImage) return filesApi.getDownloadUrl(selectedNodeId!, snapshotId)
          throw new Error('preview unavailable')
        }
      }
      return filesApi.getDownloadUrl(selectedNodeId!, snapshotId)
    },
    enabled: Boolean(selectedNodeId && isFile && snapshotId && (node?.latest_snapshot?.has_preview || isImage)),
    staleTime: 10 * 60 * 1000,
  })

  const commentsQuery = useQuery({
    queryKey: ['comments', selectedNodeId],
    queryFn: () => collabApi.listFileComments(selectedNodeId!),
    enabled: Boolean(selectedNodeId && isFile),
  })

  const versionsQuery = useQuery({
    queryKey: ['versions', selectedNodeId],
    queryFn: () => filesApi.listVersions(selectedNodeId!),
    enabled: Boolean(selectedNodeId && isFile && tab === 'history'),
  })

  const addTag = useMutation({
    mutationFn: (tag: string) => nodesApi.addTag(selectedNodeId!, tag),
    onSuccess: () => {
      setTagInput('')
      void queryClient.invalidateQueries({ queryKey: ['node', selectedNodeId] })
    },
  })

  const removeTag = useMutation({
    mutationFn: (tag: string) => nodesApi.removeTag(selectedNodeId!, tag),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['node', selectedNodeId] })
    },
  })

  const downloadFile = useMutation({
    mutationFn: async () => {
      if (!selectedNodeId) return
      const res = await filesApi.getDownloadUrl(selectedNodeId, snapshotId)
      window.open(res.url, '_blank')
    },
  })

  const restoreVersion = useMutation({
    mutationFn: (snapId: number) => filesApi.restoreVersion(selectedNodeId!, snapId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['node', selectedNodeId] })
      void queryClient.invalidateQueries({ queryKey: ['versions', selectedNodeId] })
    },
  })

  const addComment = useMutation({
    mutationFn: (content: string) => collabApi.createComment(snapshotId!, content),
    onSuccess: () => {
      setCommentText('')
      void queryClient.invalidateQueries({ queryKey: ['comments', selectedNodeId] })
    },
  })

  const updateComment = useMutation({
    mutationFn: ({ id, content }: { id: number; content: string }) => collabApi.updateComment(id, content),
    onSuccess: () => {
      setEditingComment(null)
      void queryClient.invalidateQueries({ queryKey: ['comments', selectedNodeId] })
    },
  })

  const deleteComment = useMutation({
    mutationFn: (id: number) => collabApi.deleteComment(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['comments', selectedNodeId] })
    },
  })

  const commentCount = commentsQuery.data?.length ?? 0

  const tabButton = (id: 'details' | 'comments' | 'history', label: string) => {
    const active = tab === id
    return (
      <Box
        key={id}
        component="button"
        onClick={() => setTab(id)}
        sx={{
          py: 1.1,
          px: 0.5,
          border: 'none',
          bgcolor: 'transparent',
          cursor: 'pointer',
          font: 'inherit',
          fontSize: '0.84rem',
          fontWeight: active ? 600 : 500,
          color: active ? 'primary.main' : 'text.secondary',
          borderBottom: '3px solid',
          borderBottomColor: active ? 'primary.main' : 'transparent',
          whiteSpace: 'nowrap',
        }}
      >
        {label}
      </Box>
    )
  }

  const content = (
    <Box
      sx={{
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',
      }}
    >
      <Box
        sx={{
          px: 2.25,
          pt: 2,
          pb: 1.25,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, minWidth: 0 }}>
          {node ? (
            <FileIcon node={node} size={20} />
          ) : (
            <InfoOutlinedIcon sx={{ fontSize: 20, color: 'text.secondary' }} />
          )}
          <Typography
            sx={{
              fontWeight: 600,
              fontSize: '0.94rem',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
            }}
            title={node?.name}
          >
            {node ? node.name : 'Сведения'}
          </Typography>
        </Box>
        <IconButton size="small" onClick={() => setInspectorOpen(false)} aria-label="Скрыть панель сведений">
          <CloseIcon fontSize="small" />
        </IconButton>
      </Box>

      {!selectedNodeId ? (
        <Box
          sx={{
            flex: 1,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            textAlign: 'center',
            px: 3.5,
            gap: 1.5,
          }}
        >
          <Box
            sx={{
              width: 56,
              height: 56,
              borderRadius: '16px',
              bgcolor: s.surfaceContainer,
              color: 'primary.main',
              display: 'grid',
              placeItems: 'center',
            }}
          >
            <InfoOutlinedIcon sx={{ fontSize: 26 }} />
          </Box>
          <Typography variant="subtitle2">Ничего не выбрано</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ fontSize: '0.82rem', lineHeight: 1.5 }}>
            Нажмите один раз на файл или папку, чтобы увидеть свойства, теги, комментарии и историю версий. Двойной
            клик откроет элемент.
          </Typography>
        </Box>
      ) : nodeQuery.isLoading ? (
        <Box sx={{ flex: 1, display: 'grid', placeItems: 'center' }}>
          <CircularProgress size={26} />
        </Box>
      ) : !node ? (
        <Box sx={{ p: 3, textAlign: 'center', color: 'text.secondary', fontSize: '0.85rem' }}>
          Не удалось загрузить сведения об элементе
        </Box>
      ) : (
        <>
          <Box
            sx={{
              display: 'flex',
              borderBottom: '1px solid',
              borderColor: 'divider',
              px: 2.25,
              gap: 2.25,
            }}
          >
            {tabButton('details', 'Сведения')}
            {isFile && tabButton('comments', commentCount > 0 ? `Комментарии (${commentCount})` : 'Комментарии')}
            {isFile && tabButton('history', 'История')}
          </Box>

          {tab === 'comments' && isFile ? (
            <Box sx={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}>
              <Box sx={{ flex: 1, overflowY: 'auto', p: 2, display: 'flex', flexDirection: 'column', gap: 1.25 }}>
                {commentsQuery.isLoading && (
                  <Box sx={{ py: 4, display: 'grid', placeItems: 'center' }}>
                    <CircularProgress size={22} />
                  </Box>
                )}
                {addComment.isError && <Alert severity="error">{errorMessage(addComment.error)}</Alert>}
                {!commentsQuery.isLoading && commentCount === 0 && (
                  <Box sx={{ py: 5, px: 2, textAlign: 'center', color: 'text.secondary' }}>
                    <ChatBubbleOutlineIcon sx={{ fontSize: 34, opacity: 0.5, mb: 1 }} />
                    <Typography variant="body2">Комментариев пока нет</Typography>
                  </Box>
                )}
                {(commentsQuery.data ?? []).map((c) => {
                  const canManage = Boolean(me && (c.author_id === me.id || node.effective_role === 'admin'))
                  return (
                    <Box
                      key={c.id}
                      sx={{
                        p: 1.5,
                        borderRadius: '14px',
                        bgcolor: s.surfaceDim,
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 0.75,
                      }}
                    >
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        <UserAvatar
                          user={{ username: c.author_username ?? '?', first_name: null, second_name: null }}
                          size={26}
                        />
                        <Box sx={{ flex: 1, minWidth: 0 }}>
                          <Typography sx={{ fontSize: '0.82rem', fontWeight: 600 }} noWrap>
                            @{c.author_username ?? '—'}
                          </Typography>
                          <Typography sx={{ fontSize: '0.72rem', color: 'text.secondary' }} noWrap>
                            {formatRelative(c.created_at)}
                            {c.snapshot_version ? ` · v${c.snapshot_version}` : ''}
                          </Typography>
                        </Box>
                        {canManage && editingComment?.id !== c.id && (
                          <Box sx={{ display: 'flex', gap: 0.25 }}>
                            <IconButton
                              size="small"
                              onClick={() => setEditingComment({ id: c.id, content: c.content })}
                              sx={{ width: 28, height: 28 }}
                            >
                              <EditOutlinedIcon sx={{ fontSize: 15 }} />
                            </IconButton>
                            <IconButton
                              size="small"
                              color="error"
                              onClick={() => deleteComment.mutate(c.id)}
                              sx={{ width: 28, height: 28 }}
                            >
                              <DeleteOutlineIcon sx={{ fontSize: 15 }} />
                            </IconButton>
                          </Box>
                        )}
                      </Box>

                      {editingComment?.id === c.id ? (
                        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1, mt: 0.5 }}>
                          <TextField
                            size="small"
                            fullWidth
                            multiline
                            minRows={2}
                            value={editingComment.content}
                            onChange={(e) => setEditingComment({ ...editingComment, content: e.target.value })}
                          />
                          <Box sx={{ display: 'flex', justifyContent: 'flex-end', gap: 0.75 }}>
                            <Button size="small" color="inherit" onClick={() => setEditingComment(null)}>
                              Отмена
                            </Button>
                            <Button
                              size="small"
                              variant="contained"
                              disabled={!editingComment.content.trim() || updateComment.isPending}
                              onClick={() => updateComment.mutate({ id: c.id, content: editingComment.content.trim() })}
                            >
                              Сохранить
                            </Button>
                          </Box>
                        </Box>
                      ) : (
                        <Typography sx={{ fontSize: '0.83rem', whiteSpace: 'pre-wrap', wordBreak: 'break-word', lineHeight: 1.45 }}>
                          {c.content}
                        </Typography>
                      )}
                    </Box>
                  )
                })}
              </Box>

              {canComment && snapshotId && (
                <Box
                  component="form"
                  onSubmit={(e) => {
                    e.preventDefault()
                    if (commentText.trim()) addComment.mutate(commentText.trim())
                  }}
                  sx={{
                    p: 1.5,
                    borderTop: '1px solid',
                    borderColor: 'divider',
                    display: 'flex',
                    alignItems: 'flex-end',
                    gap: 1,
                  }}
                >
                  <TextField
                    size="small"
                    fullWidth
                    multiline
                    maxRows={4}
                    placeholder="Написать комментарий…"
                    value={commentText}
                    onChange={(e) => setCommentText(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && !e.shiftKey && commentText.trim()) {
                        e.preventDefault()
                        addComment.mutate(commentText.trim())
                      }
                    }}
                  />
                  <IconButton
                    type="submit"
                    disabled={!commentText.trim() || addComment.isPending}
                    aria-label="Отправить комментарий"
                    sx={{
                      width: 40,
                      height: 40,
                      flexShrink: 0,
                      bgcolor: 'primary.main',
                      color: 'primary.contrastText',
                      '&:hover': { bgcolor: 'primary.dark' },
                      '&.Mui-disabled': { bgcolor: s.surfaceContainer, color: 'text.disabled' },
                    }}
                  >
                    <SendIcon sx={{ fontSize: 18 }} />
                  </IconButton>
                </Box>
              )}
            </Box>
          ) : (
            <Box sx={{ flex: 1, overflowY: 'auto', p: 2.25, display: 'flex', flexDirection: 'column', gap: 2.25 }}>
              {tab === 'details' ? (
                <>
                  <Box
                    sx={{
                      aspectRatio: '16 / 10',
                      borderRadius: '14px',
                      bgcolor: s.surfaceDim,
                      overflow: 'hidden',
                      display: 'grid',
                      placeItems: 'center',
                      border: '1px solid',
                      borderColor: 'divider',
                    }}
                  >
                    {previewQuery.data?.url ? (
                      <Box
                        component="img"
                        src={previewQuery.data.url}
                        alt={node.name}
                        sx={{ width: '100%', height: '100%', objectFit: 'cover' }}
                      />
                    ) : (
                      <FileIcon node={node} size={46} />
                    )}
                  </Box>

                  {isFile && (
                    <Box sx={{ display: 'flex', gap: 1 }}>
                      <Button
                        variant="contained"
                        size="small"
                        fullWidth
                        startIcon={<OpenInNewOutlinedIcon fontSize="small" />}
                        onClick={() => navigate(`/files/${node.id}`)}
                      >
                        Открыть
                      </Button>
                      <Button
                        variant="outlined"
                        size="small"
                        fullWidth
                        startIcon={<DownloadOutlinedIcon fontSize="small" />}
                        disabled={downloadFile.isPending}
                        onClick={() => downloadFile.mutate()}
                      >
                        Скачать
                      </Button>
                    </Box>
                  )}

                  {(node.active_lock || node.processing_status) && (
                    <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75 }}>
                      {node.active_lock && (
                        <Chip
                          size="small"
                          icon={<LockOutlinedIcon sx={{ fontSize: 14 }} />}
                          label={
                            me && node.active_lock.locked_by === me.id
                              ? 'Заблокировано вами'
                              : `Заблокировано: @${node.active_lock.locked_by_username ?? node.active_lock.locked_by}`
                          }
                          sx={{
                            borderRadius: 9999,
                            bgcolor:
                              me && node.active_lock.locked_by === me.id ? s.primaryContainer : s.warnContainer,
                            color:
                              me && node.active_lock.locked_by === me.id ? s.onPrimaryContainer : s.onWarnContainer,
                            '& .MuiChip-icon': { color: 'inherit' },
                          }}
                        />
                      )}
                      {node.processing_status && (
                        <Chip
                          size="small"
                          label={PROCESSING_LABELS[node.processing_status]}
                          sx={{
                            borderRadius: 9999,
                            bgcolor: s.tertiaryContainer,
                            color: s.onTertiaryContainer,
                          }}
                        />
                      )}
                    </Box>
                  )}

                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                    <Typography sx={{ fontSize: '0.82rem', fontWeight: 600 }}>Теги</Typography>
                    <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75 }}>
                      {node.user_tags.map((t) => (
                        <Chip
                          key={t.tag}
                          size="small"
                          label={`#${t.tag}`}
                          onDelete={canWrite ? () => removeTag.mutate(t.tag) : undefined}
                          sx={{
                            borderRadius: 9999,
                            bgcolor: s.surfaceContainer,
                            color: 'text.primary',
                          }}
                        />
                      ))}
                      {(node.content?.auto_tags ?? []).map((t) => (
                        <Chip
                          key={`auto-${t}`}
                          size="small"
                          icon={<AutoAwesomeOutlinedIcon sx={{ fontSize: 13 }} />}
                          label={t}
                          sx={{
                            borderRadius: 9999,
                            bgcolor: s.tertiaryContainer,
                            color: s.onTertiaryContainer,
                            '& .MuiChip-icon': { color: 'inherit' },
                          }}
                        />
                      ))}
                      {node.user_tags.length === 0 && (node.content?.auto_tags?.length ?? 0) === 0 && (
                        <Typography variant="caption" color="text.secondary">
                          Тегов пока нет
                        </Typography>
                      )}
                    </Box>
                    {canWrite && (
                      <Box
                        component="form"
                        onSubmit={(e) => {
                          e.preventDefault()
                          if (tagInput.trim()) addTag.mutate(tagInput.trim())
                        }}
                        sx={{ display: 'flex', gap: 0.75, mt: 0.5 }}
                      >
                        <TextField
                          size="small"
                          fullWidth
                          placeholder="Добавить тег…"
                          value={tagInput}
                          onChange={(e) => setTagInput(e.target.value)}
                        />
                        <IconButton
                          type="submit"
                          disabled={!tagInput.trim() || addTag.isPending}
                          aria-label="Добавить тег"
                          sx={{
                            width: 40,
                            height: 40,
                            flexShrink: 0,
                            bgcolor: s.secondaryContainer,
                            color: s.onSecondaryContainer,
                            '&:hover': { bgcolor: s.primaryContainer },
                          }}
                        >
                          <AddIcon fontSize="small" />
                        </IconButton>
                      </Box>
                    )}
                  </Box>

                  <Stack spacing={1.4}>
                    <Typography sx={{ fontSize: '0.82rem', fontWeight: 600 }}>Свойства</Typography>
                    <PropRow
                      label="Тип"
                      value={
                        isFile
                          ? `${node.file_kind ? KIND_LABELS[node.file_kind] : 'Файл'}${node.mime_type ? ` (${node.mime_type})` : ''}`
                          : 'Папка'
                      }
                    />
                    {node.path && <PropRow label="Путь" value={node.path} mono />}
                    {node.latest_snapshot && (
                      <>
                        <PropRow label="Версия" value={`v${node.latest_snapshot.version}`} mono />
                        <PropRow label="Размер" value={formatBytes(node.latest_snapshot.size)} />
                      </>
                    )}
                    <PropRow label="Права доступа" value={ROLE_LABELS[node.effective_role]} />
                    <PropRow label="Создан" value={formatDateTime(node.created_at)} />
                    <PropRow label="Изменён" value={formatDateTime(node.updated_at)} />
                    {node.content?.taken_at && <PropRow label="Дата съёмки" value={formatDateTime(node.content.taken_at)} />}
                    {node.content?.camera_model && <PropRow label="Камера" value={node.content.camera_model} />}
                    {node.content?.latitude != null && node.content?.longitude != null && (
                      <PropRow
                        label="Координаты"
                        value={`${node.content.latitude.toFixed(5)}, ${node.content.longitude.toFixed(5)}`}
                        mono
                      />
                    )}
                  </Stack>

                  {node.content?.snippet_text && (
                    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.75 }}>
                      <Typography sx={{ fontSize: '0.82rem', fontWeight: 600 }}>Извлечённый текст</Typography>
                      <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{
                          p: 1.5,
                          borderRadius: '12px',
                          bgcolor: s.surfaceDim,
                          fontSize: '0.8rem',
                          lineHeight: 1.5,
                          display: '-webkit-box',
                          WebkitLineClamp: 5,
                          WebkitBoxOrient: 'vertical',
                          overflow: 'hidden',
                        }}
                      >
                        {node.content.snippet_text}
                      </Typography>
                    </Box>
                  )}
                </>
              ) : (
                <Stack spacing={1.25}>
                  {versionsQuery.isLoading && (
                    <Box sx={{ py: 4, display: 'grid', placeItems: 'center' }}>
                      <CircularProgress size={22} />
                    </Box>
                  )}
                  {(versionsQuery.data ?? []).map((snap, idx) => {
                    const isCurrent = idx === 0 || snap.id === node.latest_snapshot?.id
                    return (
                      <Box
                        key={snap.id}
                        sx={{
                          p: 1.5,
                          borderRadius: '12px',
                          bgcolor: s.surfaceDim,
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-between',
                          gap: 1,
                        }}
                      >
                        <Box sx={{ minWidth: 0 }}>
                          <Typography sx={{ fontWeight: 600, fontSize: '0.86rem' }}>
                            v{snap.version}
                            {isCurrent ? ' · Текущая' : ''}
                          </Typography>
                          <Typography variant="caption" color="text.secondary" display="block" noWrap>
                            {snap.modified_by_username ? `@${snap.modified_by_username} · ` : ''}
                            {formatDateTime(snap.modified_at)} · {formatBytes(snap.size)}
                          </Typography>
                        </Box>
                        {!isCurrent && canWrite && (
                          <Button
                            size="small"
                            variant="outlined"
                            startIcon={<RestoreIcon fontSize="small" />}
                            disabled={restoreVersion.isPending}
                            onClick={() => restoreVersion.mutate(snap.id)}
                            sx={{ flexShrink: 0 }}
                          >
                            Вернуть
                          </Button>
                        )}
                      </Box>
                    )
                  })}
                  {!versionsQuery.isLoading && (versionsQuery.data?.length ?? 0) === 0 && (
                    <Typography variant="body2" color="text.secondary" sx={{ textAlign: 'center', py: 3 }}>
                      История версий пуста
                    </Typography>
                  )}
                </Stack>
              )}
            </Box>
          )}
        </>
      )}
    </Box>
  )

  if (isCompactViewport) {
    return (
      <Drawer
        anchor="right"
        open
        onClose={() => setInspectorOpen(false)}
        slotProps={{
          paper: {
            sx: {
              width: 320,
              maxWidth: '90vw',
              bgcolor: 'background.paper',
              borderLeft: '1px solid',
              borderColor: 'divider',
            },
          },
        }}
      >
        {content}
      </Drawer>
    )
  }

  return (
    <Box
      component="aside"
      sx={{
        width: { md: 296, lg: 336 },
        flexShrink: 0,
        bgcolor: 'background.paper',
        borderRadius: '20px',
        border: '1px solid',
        borderColor: 'divider',
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',
      }}
    >
      {content}
    </Box>
  )
}

function PropRow({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) {
  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.25 }}>
      <Typography sx={{ fontSize: '0.75rem', color: 'text.secondary' }}>{label}</Typography>
      <Typography
        sx={{
          fontSize: '0.84rem',
          color: 'text.primary',
          fontFamily: mono ? '"JetBrains Mono", monospace' : 'inherit',
          wordBreak: 'break-word',
        }}
      >
        {value}
      </Typography>
    </Box>
  )
}
