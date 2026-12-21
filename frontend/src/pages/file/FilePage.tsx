import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  List,
  ListItem,
  ListItemText,
  MenuItem,
  Snackbar,
  Stack,
  Tab,
  Tabs,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import { useTheme } from '@mui/material/styles'
import { useNavigate, useParams } from 'react-router'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import ChevronRightIcon from '@mui/icons-material/ChevronRight'
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import LockOpenOutlinedIcon from '@mui/icons-material/LockOpenOutlined'
import RestoreIcon from '@mui/icons-material/Restore'
import SendIcon from '@mui/icons-material/Send'
import FlagOutlinedIcon from '@mui/icons-material/FlagOutlined'
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline'
import HistoryOutlinedIcon from '@mui/icons-material/HistoryOutlined'
import { filesApi, nodesApi, collabApi, activityApi, moderationApi, uploadsApi } from '@/shared/api/endpoints'
import { ApiError, errorMessage } from '@/shared/api/client'
import { ErrorState, LoadingState } from '@/shared/ui/states'
import { FileIcon } from '@/shared/ui/FileIcon'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { UserAvatar } from '@/shared/ui/users'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'
import { formatBytes, formatDateTime, formatRelative } from '@/shared/lib/format'
import { KIND_LABELS, PROCESSING_LABELS, REASON_LABELS, actionLabel } from '@/shared/lib/labels'
import type { FileKind, ReasonType } from '@/shared/api/types'

const REASONS: ReasonType[] = ['spam', 'harassment', 'inappropriate', 'illegal', 'violence', 'other']
const IMAGE_EXTS = new Set(['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'bmp', 'avif'])

function isImageFile(name: string, kind?: FileKind | null): boolean {
  if (kind === 'image') return true
  const ext = name.includes('.') ? name.split('.').pop()!.toLowerCase() : ''
  return IMAGE_EXTS.has(ext)
}

function isPdfFile(name: string, mime?: string | null): boolean {
  if (mime === 'application/pdf') return true
  return name.toLowerCase().endsWith('.pdf')
}

export default function FilePage() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const { fileId: fileIdParam } = useParams()
  const fileId = Number(fileIdParam)
  const me = useAuthStore((st) => st.user)
  const selectNode = useUiStore((st) => st.selectNode)
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const [tab, setTab] = useState<'view' | 'versions' | 'comments' | 'activity'>('view')
  const [commentText, setCommentText] = useState('')
  const [editingComment, setEditingComment] = useState<{ id: number; content: string } | null>(null)
  const [reportOpen, setReportOpen] = useState(false)
  const [reportReason, setReportReason] = useState<ReasonType>('other')
  const [restoreSnapshotId, setRestoreSnapshotId] = useState<number | null>(null)
  const [snack, setSnack] = useState<string | null>(null)
  const [lockBusy, setLockBusy] = useState(false)

  useEffect(() => {
    if (!Number.isNaN(fileId)) selectNode(fileId)
  }, [fileId, selectNode])

  const nodeQuery = useQuery({ queryKey: ['node', fileId], queryFn: () => nodesApi.getNode(fileId) })
  const versionsQuery = useQuery({ queryKey: ['versions', fileId], queryFn: () => filesApi.listVersions(fileId), enabled: tab === 'versions' })
  const commentsQuery = useQuery({ queryKey: ['comments', fileId], queryFn: () => collabApi.listFileComments(fileId) })
  const activityQuery = useQuery({ queryKey: ['file-activity', fileId], queryFn: () => activityApi.listFileActivity(fileId), enabled: tab === 'activity' })

  const node = nodeQuery.data
  const snapshotId = node?.latest_snapshot?.id
  const canEdit = node ? ['redactor', 'admin'].includes(node.effective_role) : false
  const canComment = node ? ['comment', 'redactor', 'admin'].includes(node.effective_role) : false
  const lock = node?.active_lock ?? null
  const myLock = Boolean(lock && me && lock.locked_by === me.id)

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ['node', fileId] })
    void queryClient.invalidateQueries({ queryKey: ['versions', fileId] })
    void queryClient.invalidateQueries({ queryKey: ['comments', fileId] })
    void queryClient.invalidateQueries({ queryKey: ['file-activity', fileId] })
  }

  const downloadMutation = useMutation({
    mutationFn: async () => {
      const res = await filesApi.getDownloadUrl(fileId, snapshotId)
      window.open(res.url, '_blank')
    },
  })

  const lockMutation = useMutation({
    mutationFn: async (release: boolean) => {
      if (release) return filesApi.releaseLock(fileId)
      return filesApi.acquireLock(fileId)
    },
    onSuccess: () => {
      invalidateAll()
      setSnack(lock ? 'Блокировка снята' : 'Файл заблокирован для редактирования')
    },
    onError: (e) => setSnack(errorMessage(e)),
    onSettled: () => setLockBusy(false),
  })

  const restoreMutation = useMutation({
    mutationFn: (snapId: number) => filesApi.restoreVersion(fileId, snapId),
    onSuccess: () => {
      invalidateAll()
      setRestoreSnapshotId(null)
      setSnack('Восстановлена предыдущая версия')
    },
  })

  const newVersionMutation = useMutation({
    mutationFn: async (file: File) => {
      const ticket = await uploadsApi.init(node!.project_id, {
        file_name: file.name,
        size: file.size,
        target_file_id: fileId,
      })
      await fetch(ticket.upload_url, {
        method: 'PUT',
        body: file,
        headers: { 'Content-Type': file.type || 'application/octet-stream' },
      })
      return uploadsApi.complete(ticket.ticket_id)
    },
    onSuccess: () => {
      invalidateAll()
      setSnack('Новая версия загружена')
    },
  })

  const addComment = useMutation({
    mutationFn: (content: string) => collabApi.createComment(snapshotId!, content),
    onSuccess: () => {
      setCommentText('')
      void queryClient.invalidateQueries({ queryKey: ['comments', fileId] })
    },
  })

  const updateComment = useMutation({
    mutationFn: ({ id, content }: { id: number; content: string }) => collabApi.updateComment(id, content),
    onSuccess: () => {
      setEditingComment(null)
      void queryClient.invalidateQueries({ queryKey: ['comments', fileId] })
    },
  })

  const deleteComment = useMutation({
    mutationFn: (id: number) => collabApi.deleteComment(id),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['comments', fileId] }),
  })

  const reportMutation = useMutation({
    mutationFn: () =>
      moderationApi.createReport({
        file_id: fileId,
        snapshot_id: snapshotId ?? null,
        reason: reportReason,
      }),
    onSuccess: () => {
      setReportOpen(false)
      setSnack('Жалоба отправлена модераторам')
    },
  })

  if (nodeQuery.isLoading) return <LoadingState />
  if (nodeQuery.isError || !node) return <ErrorState message={errorMessage(nodeQuery.error)} onRetry={() => void nodeQuery.refetch()} />

  const pathParts = node.path ? node.path.split('/').filter(Boolean) : []
  const commentCount = commentsQuery.data?.length ?? 0
  const isImage = isImageFile(node.name, node.file_kind)
  const isPdf = isPdfFile(node.name, node.mime_type)

  return (
    <Box sx={{ width: '100%', display: 'flex', flexDirection: 'column', gap: 2 }}>
      {/* Breadcrumb bar */}
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5, flexWrap: 'wrap' }}>
        <Button
          size="small"
          color="inherit"
          startIcon={<ArrowBackIcon sx={{ fontSize: 16 }} />}
          onClick={() => navigate(`/projects/${node.project_id}`)}
          sx={{ px: 1.25, height: 30, color: 'text.secondary' }}
        >
          К проекту
        </Button>
        {pathParts.map((part, i) => (
          <Box key={`${part}-${i}`} sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
            <ChevronRightIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
            <Typography
              variant="body2"
              sx={{
                color: i === pathParts.length - 1 ? 'text.primary' : 'text.secondary',
                fontWeight: i === pathParts.length - 1 ? 500 : 400,
              }}
            >
              {part}
            </Typography>
          </Box>
        ))}
      </Box>

      {/* Header */}
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 2, flexWrap: 'wrap' }}>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.75, minWidth: 0, flex: 1 }}>
          <Box
            sx={{
              width: 46,
              height: 46,
              borderRadius: '14px',
              bgcolor: isImage ? s.tertiaryContainer : s.primaryContainer,
              display: 'grid',
              placeItems: 'center',
              flexShrink: 0,
            }}
          >
            <FileIcon node={node} size={24} color={isImage ? s.onTertiaryContainer : s.onPrimaryContainer} />
          </Box>
          <Box sx={{ minWidth: 0 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
              <Typography variant="h5" noWrap>
                {node.name}
              </Typography>
              {node.processing_status && node.processing_status !== 'done' && (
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
              {lock && (
                <Tooltip title={`Заблокирован: @${lock.locked_by_username ?? lock.locked_by} до ${formatDateTime(lock.expires_at)}`}>
                  <Chip
                    size="small"
                    icon={<LockOutlinedIcon />}
                    label={myLock ? 'Заблокировано вами' : `@${lock.locked_by_username ?? lock.locked_by}`}
                    sx={{
                      borderRadius: 9999,
                      bgcolor: myLock ? s.primaryContainer : s.warnContainer,
                      color: myLock ? s.onPrimaryContainer : s.onWarnContainer,
                      '& .MuiChip-icon': { color: 'inherit' },
                    }}
                  />
                </Tooltip>
              )}
            </Box>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25 }}>
              {node.file_kind ? KIND_LABELS[node.file_kind] : 'Файл'}
              {node.latest_snapshot ? ` · v${node.latest_snapshot.version}` : ''}
              {node.latest_snapshot?.size ? ` · ${formatBytes(node.latest_snapshot.size)}` : ''}
            </Typography>
          </Box>
        </Box>

        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
          {canEdit && !lock && (
            <Button
              variant="outlined"
              startIcon={<LockOutlinedIcon fontSize="small" />}
              disabled={lockBusy}
              onClick={() => {
                setLockBusy(true)
                lockMutation.mutate(false)
              }}
            >
              Заблокировать
            </Button>
          )}
          {myLock && (
            <Button
              variant="outlined"
              startIcon={<LockOpenOutlinedIcon fontSize="small" />}
              disabled={lockBusy}
              onClick={() => {
                setLockBusy(true)
                lockMutation.mutate(true)
              }}
            >
              Снять блокировку
            </Button>
          )}
          {canEdit && !lock && (
            <Button variant="outlined" component="label" startIcon={<UploadFileOutlinedIcon fontSize="small" />}>
              Новая версия
              <input
                type="file"
                hidden
                onChange={(e) => {
                  const f = e.target.files?.[0]
                  if (f) newVersionMutation.mutate(f)
                  e.target.value = ''
                }}
              />
            </Button>
          )}
          <Button
            variant="contained"
            startIcon={<DownloadOutlinedIcon fontSize="small" />}
            disabled={downloadMutation.isPending}
            onClick={() => downloadMutation.mutate()}
          >
            Скачать
          </Button>
          <Tooltip title="Пожаловаться на файл">
            <IconButton onClick={() => setReportOpen(true)} sx={{ color: 'text.secondary' }}>
              <FlagOutlinedIcon fontSize="small" />
            </IconButton>
          </Tooltip>
        </Box>
      </Box>

      {newVersionMutation.isError && (
        <Alert severity="error">
          {newVersionMutation.error instanceof ApiError && newVersionMutation.error.code === 'FILE_LOCKED'
            ? 'Файл заблокирован другим пользователем'
            : errorMessage(newVersionMutation.error)}
        </Alert>
      )}

      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ borderBottom: 1, borderColor: 'divider' }}>
        <Tab value="view" label="Просмотр" />
        <Tab value="versions" label={`Версии (${node.latest_snapshot?.version ?? 1})`} />
        <Tab value="comments" label={commentCount > 0 ? `Комментарии (${commentCount})` : 'Комментарии'} />
        <Tab value="activity" label="Активность" />
      </Tabs>

      {tab === 'view' && (
        <Box
          sx={{
            width: '100%',
            minHeight: 420,
            p: 3,
            borderRadius: '16px',
            bgcolor: s.surfaceDim,
            border: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          {isImage && snapshotId ? (
            <ImageViewer
              fileId={fileId}
              snapshotId={snapshotId}
              hasPreview={Boolean(node.latest_snapshot?.has_preview)}
              name={node.name}
            />
          ) : isPdf && snapshotId ? (
            <PdfViewer fileId={fileId} snapshotId={snapshotId} name={node.name} />
          ) : node.content?.snippet_text ? (
            <Box sx={{ width: '100%', alignSelf: 'stretch' }}>
              <Typography variant="subtitle2" color="text.secondary" sx={{ mb: 1.5 }}>
                Извлечённый текст
              </Typography>
              <Typography
                component="pre"
                sx={{
                  whiteSpace: 'pre-wrap',
                  fontFamily: 'inherit',
                  fontSize: '0.9rem',
                  lineHeight: 1.6,
                  maxHeight: 520,
                  overflowY: 'auto',
                  bgcolor: 'background.paper',
                  border: '1px solid',
                  borderColor: 'divider',
                  p: 2.5,
                  borderRadius: '14px',
                  m: 0,
                }}
              >
                {node.content.snippet_text}
              </Typography>
            </Box>
          ) : (
            <Box sx={{ textAlign: 'center', maxWidth: 360 }}>
              <Box
                sx={{
                  width: 72,
                  height: 72,
                  mx: 'auto',
                  mb: 2,
                  borderRadius: '20px',
                  bgcolor: s.primaryContainer,
                  display: 'grid',
                  placeItems: 'center',
                }}
              >
                <FileIcon node={node} size={38} color={s.onPrimaryContainer} />
              </Box>
              <Typography variant="subtitle1" sx={{ mb: 0.5 }}>
                {node.name}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                Предпросмотр для этого формата недоступен. Вы можете скачать файл на устройство.
              </Typography>
              <Button variant="contained" startIcon={<DownloadOutlinedIcon fontSize="small" />} onClick={() => downloadMutation.mutate()}>
                Скачать файл
              </Button>
            </Box>
          )}
        </Box>
      )}

      {tab === 'versions' && (
        <Box sx={{ borderRadius: '16px', bgcolor: s.surfaceDim, overflow: 'hidden', border: '1px solid', borderColor: 'divider' }}>
          {versionsQuery.isLoading ? (
            <Box sx={{ p: 4, display: 'grid', placeItems: 'center' }}>
              <CircularProgress size={24} />
            </Box>
          ) : (
            <List dense disablePadding>
              {(versionsQuery.data ?? []).map((snap, idx, arr) => {
                const isCurrent = snap.id === snapshotId
                return (
                  <ListItem
                    key={snap.id}
                    divider={idx < arr.length - 1}
                    sx={{ px: 2.5, py: 1.5 }}
                    secondaryAction={
                      !isCurrent && canEdit ? (
                        <Button size="small" variant="outlined" startIcon={<RestoreIcon fontSize="small" />} onClick={() => setRestoreSnapshotId(snap.id)}>
                          Восстановить
                        </Button>
                      ) : undefined
                    }
                  >
                    <ListItemText
                      primary={
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                          <Typography variant="body2" fontWeight={600}>
                            Версия {snap.version}
                          </Typography>
                          {isCurrent && (
                            <Chip
                              size="small"
                              label="Текущая"
                              sx={{ borderRadius: 9999, bgcolor: s.secondaryContainer, color: s.onSecondaryContainer }}
                            />
                          )}
                        </Box>
                      }
                      secondary={`${formatDateTime(snap.modified_at)}${snap.modified_by_username ? ` · @${snap.modified_by_username}` : ''}${snap.size ? ` · ${formatBytes(snap.size)}` : ''}`}
                    />
                  </ListItem>
                )
              })}
            </List>
          )}
        </Box>
      )}

      {tab === 'comments' && (
        <Stack spacing={2} sx={{ width: '100%' }}>
          <Box sx={{ p: 2.5, borderRadius: '16px', bgcolor: s.surfaceDim, border: '1px solid', borderColor: 'divider' }}>
            {commentCount === 0 && (
              <Box sx={{ py: 4, textAlign: 'center', color: 'text.secondary' }}>
                <ChatBubbleOutlineIcon sx={{ fontSize: 36, opacity: 0.5, mb: 1 }} />
                <Typography variant="body2">Комментариев пока нет</Typography>
              </Box>
            )}
            <Stack spacing={1.5}>
              {(commentsQuery.data ?? []).map((c) => {
                const canManage = Boolean(me && (c.author_id === me.id || node.effective_role === 'admin'))
                return (
                  <Box
                    key={c.id}
                    sx={{
                      p: 2,
                      borderRadius: '14px',
                      bgcolor: 'background.paper',
                      border: '1px solid',
                      borderColor: 'divider',
                    }}
                  >
                    <Box sx={{ display: 'flex', gap: 1.5 }}>
                      <UserAvatar user={{ username: c.author_username ?? '?', first_name: null, second_name: null }} size={32} />
                      <Box sx={{ flex: 1, minWidth: 0 }}>
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                          <Typography variant="subtitle2">@{c.author_username ?? '—'}</Typography>
                          <Typography variant="caption" color="text.secondary">
                            {formatRelative(c.created_at)}
                            {c.snapshot_version ? ` · v${c.snapshot_version}` : ''}
                          </Typography>
                        </Box>
                        {editingComment?.id === c.id ? (
                          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1, mt: 1 }}>
                            <TextField
                              size="small"
                              fullWidth
                              multiline
                              minRows={2}
                              value={editingComment.content}
                              onChange={(e) => setEditingComment({ ...editingComment, content: e.target.value })}
                            />
                            <Box sx={{ display: 'flex', justifyContent: 'flex-end', gap: 1 }}>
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
                          <Typography variant="body2" sx={{ mt: 0.75, whiteSpace: 'pre-wrap' }}>
                            {c.content}
                          </Typography>
                        )}
                      </Box>
                      {canManage && editingComment?.id !== c.id && (
                        <Box>
                          <IconButton size="small" onClick={() => setEditingComment({ id: c.id, content: c.content })}>
                            <EditOutlinedIcon fontSize="small" />
                          </IconButton>
                          <IconButton size="small" color="error" onClick={() => deleteComment.mutate(c.id)}>
                            <DeleteOutlineIcon fontSize="small" />
                          </IconButton>
                        </Box>
                      )}
                    </Box>
                  </Box>
                )
              })}
            </Stack>
          </Box>

          {canComment && snapshotId && (
            <Box
              component="form"
              onSubmit={(e) => {
                e.preventDefault()
                if (commentText.trim()) addComment.mutate(commentText.trim())
              }}
              sx={{ display: 'flex', gap: 1.25, alignItems: 'flex-end' }}
            >
              <TextField
                fullWidth
                size="small"
                multiline
                minRows={2}
                placeholder="Написать комментарий…"
                value={commentText}
                onChange={(e) => setCommentText(e.target.value)}
              />
              <Button
                type="submit"
                variant="contained"
                endIcon={<SendIcon fontSize="small" />}
                disabled={!commentText.trim() || addComment.isPending}
              >
                Отправить
              </Button>
            </Box>
          )}
        </Stack>
      )}

      {tab === 'activity' && (
        <Box sx={{ borderRadius: '16px', bgcolor: s.surfaceDim, overflow: 'hidden', border: '1px solid', borderColor: 'divider' }}>
          {activityQuery.isLoading ? (
            <Box sx={{ p: 4, display: 'grid', placeItems: 'center' }}>
              <CircularProgress size={24} />
            </Box>
          ) : (activityQuery.data?.length ?? 0) === 0 ? (
            <Box sx={{ py: 5, textAlign: 'center', color: 'text.secondary' }}>
              <HistoryOutlinedIcon sx={{ fontSize: 36, opacity: 0.5, mb: 1 }} />
              <Typography variant="body2">Событий пока нет</Typography>
            </Box>
          ) : (
            <List dense disablePadding>
              {(activityQuery.data ?? []).map((ev, idx, arr) => (
                <ListItem key={ev.id} divider={idx < arr.length - 1} sx={{ px: 2.5, py: 1.25 }}>
                  <ListItemText
                    primary={actionLabel(ev.action)}
                    secondary={`${formatDateTime(ev.created_at)}${ev.actor_username ? ` · @${ev.actor_username}` : ''}`}
                    primaryTypographyProps={{ variant: 'body2', fontWeight: 500 }}
                  />
                </ListItem>
              ))}
            </List>
          )}
        </Box>
      )}

      <ConfirmDialog
        open={restoreSnapshotId !== null}
        title="Восстановить версию?"
        description="Будет создана новая версия файла с содержимым выбранной."
        confirmLabel="Восстановить"
        confirmColor="primary"
        busy={restoreMutation.isPending}
        onConfirm={() => restoreSnapshotId && restoreMutation.mutate(restoreSnapshotId)}
        onClose={() => setRestoreSnapshotId(null)}
      />

      <Dialog open={reportOpen} onClose={() => setReportOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>Пожаловаться на файл</DialogTitle>
        <DialogContent sx={{ pt: '12px !important', display: 'flex', flexDirection: 'column', gap: 2 }}>
          {reportMutation.isError && <Alert severity="error">{errorMessage(reportMutation.error)}</Alert>}
          <TextField select label="Причина" value={reportReason} onChange={(e) => setReportReason(e.target.value as ReasonType)}>
            {REASONS.map((r) => (
              <MenuItem key={r} value={r}>
                {REASON_LABELS[r]}
              </MenuItem>
            ))}
          </TextField>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button onClick={() => setReportOpen(false)} color="inherit">
            Отмена
          </Button>
          <Button variant="contained" color="error" disabled={reportMutation.isPending} onClick={() => reportMutation.mutate()}>
            Отправить
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar open={Boolean(snack)} autoHideDuration={3000} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}

function ImageViewer({
  fileId,
  snapshotId,
  hasPreview,
  name,
}: {
  fileId: number
  snapshotId: number
  hasPreview: boolean
  name: string
}) {
  const { data, isLoading, isError } = useQuery({
    queryKey: ['file-image-src', fileId, snapshotId, hasPreview],
    queryFn: async () => {
      if (hasPreview) {
        try {
          return await filesApi.getPreviewUrl(fileId, snapshotId)
        } catch {
          return filesApi.getDownloadUrl(fileId, snapshotId)
        }
      }
      return filesApi.getDownloadUrl(fileId, snapshotId)
    },
    staleTime: 10 * 60 * 1000,
  })

  if (isLoading) return <CircularProgress size={28} />
  if (isError || !data) {
    return (
      <Typography variant="body2" color="text.secondary">
        Не удалось загрузить изображение
      </Typography>
    )
  }

  return (
    <Box
      component="img"
      src={data.url}
      alt={name}
      sx={{
        maxWidth: '100%',
        maxHeight: '62vh',
        borderRadius: '12px',
        objectFit: 'contain',
        display: 'block',
      }}
    />
  )
}

function PdfViewer({ fileId, snapshotId, name }: { fileId: number; snapshotId: number; name: string }) {
  const { data, isLoading, isError } = useQuery({
    queryKey: ['file-pdf-src', fileId, snapshotId],
    queryFn: () => filesApi.getDownloadUrl(fileId, snapshotId),
    staleTime: 10 * 60 * 1000,
  })

  if (isLoading) return <CircularProgress size={28} />
  if (isError || !data) {
    return (
      <Typography variant="body2" color="text.secondary">
        Не удалось открыть PDF
      </Typography>
    )
  }

  return (
    <Box
      component="iframe"
      title={name}
      src={data.url}
      sx={{
        width: '100%',
        height: '62vh',
        border: 'none',
        borderRadius: '12px',
        bgcolor: 'background.paper',
      }}
    />
  )
}
