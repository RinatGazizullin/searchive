import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Drawer,
  IconButton,
  Menu,
  MenuItem,
  Stack,
  TextField,
  Tooltip,
  Typography,
  useMediaQuery,
} from '@mui/material'
import { useNavigate, useParams } from 'react-router'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import CloseIcon from '@mui/icons-material/Close'
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import LockOpenOutlinedIcon from '@mui/icons-material/LockOpenOutlined'
import RestoreIcon from '@mui/icons-material/Restore'
import FlagOutlinedIcon from '@mui/icons-material/FlagOutlined'
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined'
import MoreVertIcon from '@mui/icons-material/MoreVert'
import PersonAddAlt1OutlinedIcon from '@mui/icons-material/PersonAddAlt1Outlined'
import ContentCopyOutlinedIcon from '@mui/icons-material/ContentCopyOutlined'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import HistoryOutlinedIcon from '@mui/icons-material/HistoryOutlined'
import DescriptionOutlinedIcon from '@mui/icons-material/DescriptionOutlined'
import { filesApi, nodesApi, collabApi, activityApi, moderationApi, uploadsApi } from '@/shared/api/endpoints'
import { ApiError, errorMessage } from '@/shared/api/client'
import { ErrorState, LoadingState } from '@/shared/ui/states'
import { FileIcon } from '@/shared/ui/FileIcon'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { CommentsThread } from '@/shared/ui/CommentsThread'
import { TagsSection } from '@/shared/ui/TagsSection'
import { M3MorphLoader, M3WorkerStatusBadge, useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import { formatBytes, formatDateTime } from '@/shared/lib/format'
import { KIND_LABELS, REASON_LABELS, ROLE_LABELS, actionLabel } from '@/shared/lib/labels'
import type { FileKind, ReasonType } from '@/shared/api/types'

const REASONS: ReasonType[] = ['spam', 'harassment', 'inappropriate', 'illegal', 'violence', 'other']
const IMAGE_EXTS = new Set(['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'bmp', 'avif'])

type StageMode = 'preview' | 'text'
type PanelTab = 'details' | 'versions' | 'comments' | 'activity'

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
  const isCompactViewport = useMediaQuery('(max-width:1260px)')
  const { fileId: fileIdParam } = useParams()
  const fileId = Number(fileIdParam)
  const me = useAuthStore((st) => st.user)
  const selectNode = useUiStore((st) => st.selectNode)
  const inspectorOpen = useUiStore((st) => st.inspectorOpen)
  const setInspectorOpen = useUiStore((st) => st.setInspectorOpen)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const versionInputRef = useRef<HTMLInputElement>(null)

  const [stageMode, setStageMode] = useState<StageMode>('preview')
  const [panelTab, setPanelTab] = useState<PanelTab>('comments')
  const [menuAnchor, setMenuAnchor] = useState<HTMLElement | null>(null)
  const [shareOpen, setShareOpen] = useState(false)
  const [renameOpen, setRenameOpen] = useState(false)
  const [renameValue, setRenameValue] = useState('')
  const [renameError, setRenameError] = useState<string | null>(null)
  const [reportOpen, setReportOpen] = useState(false)
  const [reportReason, setReportReason] = useState<ReasonType>('other')
  const [restoreSnapshotId, setRestoreSnapshotId] = useState<number | null>(null)
  const [forceUnlockOpen, setForceUnlockOpen] = useState(false)
  const [trashConfirmOpen, setTrashConfirmOpen] = useState(false)

  const stageGlideRef = useTabGlide(stageMode, 'pill')
  const panelGlideRef = useTabGlide(panelTab, 'underline')

  useEffect(() => {
    if (!Number.isNaN(fileId)) selectNode(fileId)
    setStageMode('preview')
  }, [fileId, selectNode])

  const nodeQuery = useQuery({
    queryKey: ['node', fileId],
    queryFn: () => nodesApi.getNode(fileId),
    refetchInterval: (query) => {
      const st = query.state.data?.processing_status
      return st === 'pending' || st === 'acquired' ? 2000 : false
    },
  })
  const versionsQuery = useQuery({
    queryKey: ['versions', fileId],
    queryFn: () => filesApi.listVersions(fileId),
    enabled: Boolean(fileId),
  })
  const commentsQuery = useQuery({
    queryKey: ['comments', fileId],
    queryFn: () => collabApi.listFileComments(fileId),
    enabled: Boolean(fileId),
  })
  const activityQuery = useQuery({
    queryKey: ['file-activity', fileId],
    queryFn: () => activityApi.listFileActivity(fileId),
    enabled: panelTab === 'activity',
  })

  const node = nodeQuery.data
  const snapshotId = node?.latest_snapshot?.id
  const canEdit = node ? ['redactor', 'admin'].includes(node.effective_role) : false
  const isAdmin = node?.effective_role === 'admin'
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
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const lockMutation = useMutation({
    mutationFn: async ({ release, force }: { release: boolean; force?: boolean }) => {
      if (release) return filesApi.releaseLock(fileId, Boolean(force))
      return filesApi.acquireLock(fileId)
    },
    onSuccess: (_, vars) => {
      invalidateAll()
      setForceUnlockOpen(false)
      toast(vars.release ? 'Блокировка снята' : 'Файл заблокирован для редактирования')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const restoreMutation = useMutation({
    mutationFn: (snapId: number) => filesApi.restoreVersion(fileId, snapId),
    onSuccess: () => {
      invalidateAll()
      setRestoreSnapshotId(null)
      toast('Восстановлена предыдущая версия')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const renameMutation = useMutation({
    mutationFn: (name: string) => nodesApi.updateNode(fileId, { name }),
    onSuccess: (_, name) => {
      invalidateAll()
      setRenameOpen(false)
      setRenameError(null)
      toast('Файл переименован', { description: name })
    },
  })

  const trashMutation = useMutation({
    mutationFn: () => nodesApi.trash(fileId),
    onSuccess: () => {
      setTrashConfirmOpen(false)
      toast('Файл перемещён в корзину')
      if (node) navigate(`/projects/${node.project_id}`)
      else navigate('/')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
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
      toast('Новая версия загружена')
    },
    onError: (err) => {
      const msg =
        err instanceof ApiError && err.code === 'FILE_LOCKED'
          ? 'Файл заблокирован другим пользователем'
          : errorMessage(err)
      toast(msg, { warn: true })
    },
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
      toast('Жалоба отправлена модераторам')
    },
  })

  if (nodeQuery.isLoading) {
    return (
      <Box sx={{ p: 4 }}>
        <LoadingState />
      </Box>
    )
  }
  if (nodeQuery.isError || !node) {
    return (
      <Box sx={{ p: 4 }}>
        <ErrorState message={errorMessage(nodeQuery.error)} onRetry={() => void nodeQuery.refetch()} />
      </Box>
    )
  }

  const commentCount = commentsQuery.data?.length ?? 0
  const isImage = isImageFile(node.name, node.file_kind)
  const isPdf = isPdfFile(node.name, node.mime_type)
  const metaParts = [
    node.file_kind ? KIND_LABELS[node.file_kind] : 'Файл',
    node.latest_snapshot ? `v${node.latest_snapshot.version}` : null,
    node.latest_snapshot?.size ? formatBytes(node.latest_snapshot.size) : null,
  ].filter(Boolean)

  const submitRename = () => {
    const trimmed = renameValue.trim()
    if (!trimmed) {
      setRenameError('Введите название файла')
      return
    }
    setRenameError(null)
    renameMutation.mutate(trimmed)
  }

  const panelTabs: Array<{ id: PanelTab; label: string }> = [
    { id: 'details', label: 'Сведения' },
    { id: 'versions', label: 'Версии' },
    { id: 'comments', label: commentCount > 0 ? `Комменты (${commentCount})` : 'Комменты' },
    { id: 'activity', label: 'История' },
  ]

  const rightPanelContent = (
    <Box sx={{ height: '100%', display: 'flex', flexDirection: 'column', overflow: 'hidden', bgcolor: 'var(--md-surface)' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          borderBottom: '1px solid var(--md-outline-variant)',
          pr: 0.75,
          flexShrink: 0,
        }}
      >
        <Box
          ref={panelGlideRef}
          sx={{
            position: 'relative',
            flex: 1,
            minWidth: 0,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            px: 1.5,
            gap: 0.5,
          }}
        >
          {panelTabs.map((item) => {
            const active = panelTab === item.id
            return (
              <ButtonBase
                key={item.id}
                data-glide-active={active ? 'true' : undefined}
                onClick={() => setPanelTab(item.id)}
                sx={{
                  flex: '0 0 auto',
                  py: 1.45,
                  px: 0.5,
                  borderBottom: '3px solid',
                  borderBottomColor: active ? 'var(--md-primary)' : 'transparent',
                  color: active ? 'var(--md-primary)' : 'var(--md-on-surface-variant)',
                  fontSize: '0.78rem',
                  fontWeight: active ? 600 : 500,
                  whiteSpace: 'nowrap',
                  transition: 'color 160ms ease',
                  '&:hover': { color: 'var(--md-on-surface)' },
                }}
              >
                {item.label}
              </ButtonBase>
            )
          })}
        </Box>
        {isCompactViewport && (
          <IconButton size="small" onClick={() => setInspectorOpen(false)} aria-label="Закрыть панель">
            <CloseIcon fontSize="small" />
          </IconButton>
        )}
      </Box>

      {panelTab === 'comments' && (
        <CommentsThread
          fileId={fileId}
          snapshotId={snapshotId}
          effectiveRole={node.effective_role}
          versions={versionsQuery.data}
        />
      )}

      {panelTab === 'details' && (
        <Box sx={{ flex: 1, overflowY: 'auto', p: 2.25, display: 'flex', flexDirection: 'column', gap: 2 }}>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
              <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600 }}>Блокировка</Typography>
              {lock ? (
                myLock ? (
                  <ButtonBase
                    disabled={lockMutation.isPending}
                    onClick={() => lockMutation.mutate({ release: true })}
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
                    Снять
                  </ButtonBase>
                ) : isAdmin ? (
                  <ButtonBase
                    disabled={lockMutation.isPending}
                    onClick={() => setForceUnlockOpen(true)}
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
                    Снять принудительно
                  </ButtonBase>
                ) : null
              ) : canEdit ? (
                <ButtonBase
                  disabled={lockMutation.isPending}
                  onClick={() => lockMutation.mutate({ release: false })}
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
                  Заблокировать
                </ButtonBase>
              ) : null}
            </Box>

            {lock ? (
              <Chip
                size="small"
                icon={<LockOutlinedIcon sx={{ fontSize: '14px !important' }} />}
                label={
                  myLock
                    ? `Заблокировано вами до ${formatDateTime(lock.expires_at)}`
                    : `@${lock.locked_by_username ?? lock.locked_by} до ${formatDateTime(lock.expires_at)}`
                }
                sx={{
                  alignSelf: 'flex-start',
                  height: 26,
                  borderRadius: '13px',
                  fontSize: '0.74rem',
                  bgcolor: myLock ? 'var(--md-primary-container)' : 'var(--md-warn-container)',
                  color: myLock ? 'var(--md-on-primary-container)' : 'var(--md-on-warn-container)',
                  '& .MuiChip-icon': { color: 'inherit' },
                }}
              />
            ) : (
              <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-muted)' }}>
                Свободен для редактирования
              </Typography>
            )}
          </Box>

          <Divider />

          <TagsSection
            nodeId={node.id}
            isFile
            canWrite={canEdit}
            userTags={node.user_tags}
            autoTags={node.content?.auto_tags ?? []}
          />

          <Divider />

          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.25 }}>
            <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600 }}>Свойства</Typography>
            <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1.5 }}>
              <DetailCell label="Тип" value={node.file_kind ? KIND_LABELS[node.file_kind] : 'Файл'} />
              {node.latest_snapshot && <DetailCell label="Версия" value={`v${node.latest_snapshot.version}`} mono />}
              {node.latest_snapshot && <DetailCell label="Размер" value={formatBytes(node.latest_snapshot.size)} />}
              <DetailCell label="Права" value={ROLE_LABELS[node.effective_role]} />
              <DetailCell label="Создан" value={formatDateTime(node.created_at)} />
              <DetailCell label="Изменён" value={formatDateTime(node.updated_at)} />
            </Box>
            {node.mime_type && <DetailCell label="MIME-тип" value={node.mime_type} mono />}
            {node.path && <DetailCell label="Путь" value={node.path} mono />}
            {node.content?.taken_at && <DetailCell label="Дата съёмки" value={formatDateTime(node.content.taken_at)} />}
            {node.content?.camera_model && <DetailCell label="Камера" value={node.content.camera_model} />}
            {node.content?.latitude != null && node.content?.longitude != null && (
              <DetailCell
                label="Координаты"
                value={`${node.content.latitude.toFixed(5)}, ${node.content.longitude.toFixed(5)}`}
                mono
              />
            )}
          </Box>
        </Box>
      )}

      {panelTab === 'versions' && (
        <Box sx={{ flex: 1, overflowY: 'auto', p: 2, display: 'flex', flexDirection: 'column', gap: 1.25 }}>
          {canEdit && !lock && (
            <Button
              variant="outlined"
              size="small"
              fullWidth
              startIcon={<UploadFileOutlinedIcon sx={{ fontSize: 16 }} />}
              disabled={newVersionMutation.isPending}
              onClick={() => versionInputRef.current?.click()}
            >
              Загрузить новую версию
            </Button>
          )}
          {versionsQuery.isLoading ? (
            <Box sx={{ py: 5, display: 'grid', placeItems: 'center' }}>
              <M3MorphLoader size={22} contained />
            </Box>
          ) : (
            <Stack spacing={1}>
              {(versionsQuery.data ?? []).map((snap) => {
                const isCurrent = snap.id === snapshotId
                return (
                  <Box
                    key={snap.id}
                    sx={{
                      p: 1.5,
                      borderRadius: '14px',
                      bgcolor: isCurrent ? 'var(--md-surface-container-low)' : 'var(--md-surface-dim)',
                      border: '1px solid',
                      borderColor: isCurrent ? 'var(--md-outline)' : 'var(--md-outline-variant)',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 1,
                    }}
                  >
                    <Box sx={{ minWidth: 0 }}>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75 }}>
                        <Typography
                          sx={{ fontWeight: 600, fontSize: '0.84rem', fontFamily: '"JetBrains Mono", monospace' }}
                        >
                          v{snap.version}
                        </Typography>
                        {isCurrent && (
                          <Box
                            component="span"
                            sx={{
                              px: 0.85,
                              py: 0.15,
                              borderRadius: '10px',
                              bgcolor: 'var(--md-secondary-container)',
                              color: 'var(--md-on-secondary-container)',
                              fontSize: '0.68rem',
                              fontWeight: 600,
                            }}
                          >
                            Текущая
                          </Box>
                        )}
                      </Box>
                      <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-variant)', mt: 0.35 }}>
                        {formatDateTime(snap.modified_at)}
                        {snap.modified_by_username ? ` · @${snap.modified_by_username}` : ''}
                        {snap.size ? ` · ${formatBytes(snap.size)}` : ''}
                      </Typography>
                    </Box>
                    {!isCurrent && canEdit && (
                      <Button
                        size="small"
                        variant="outlined"
                        startIcon={<RestoreIcon sx={{ fontSize: 15 }} />}
                        onClick={() => setRestoreSnapshotId(snap.id)}
                        sx={{ flexShrink: 0, height: 30, px: 1.25, fontSize: '0.75rem' }}
                      >
                        Вернуть
                      </Button>
                    )}
                  </Box>
                )
              })}
            </Stack>
          )}
        </Box>
      )}

      {panelTab === 'activity' && (
        <Box sx={{ flex: 1, overflowY: 'auto', p: 2 }}>
          {activityQuery.isLoading ? (
            <Box sx={{ py: 5, display: 'grid', placeItems: 'center' }}>
              <M3MorphLoader size={22} contained />
            </Box>
          ) : (activityQuery.data?.length ?? 0) === 0 ? (
            <Box
              sx={{
                py: 6,
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                gap: 0.75,
                color: 'var(--md-on-surface-muted)',
              }}
            >
              <HistoryOutlinedIcon sx={{ fontSize: 28, opacity: 0.7 }} />
              <Typography sx={{ fontSize: '0.84rem' }}>Событий пока нет</Typography>
            </Box>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
              {(activityQuery.data ?? []).map((ev) => (
                <Box key={ev.id} sx={{ display: 'flex', alignItems: 'flex-start', gap: 1.25 }}>
                  <Box
                    sx={{
                      width: 8,
                      height: 8,
                      borderRadius: '50%',
                      bgcolor: 'var(--md-primary)',
                      mt: '6px',
                      flexShrink: 0,
                    }}
                  />
                  <Box sx={{ minWidth: 0 }}>
                    <Typography sx={{ fontSize: '0.82rem', fontWeight: 500, lineHeight: 1.35 }}>
                      {actionLabel(ev.action)}
                    </Typography>
                    <Typography sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-muted)', mt: 0.2 }}>
                      {formatDateTime(ev.created_at)}
                      {ev.actor_username ? ` · @${ev.actor_username}` : ''}
                    </Typography>
                  </Box>
                </Box>
              ))}
            </Box>
          )}
        </Box>
      )}
    </Box>
  )

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', flex: 1, minHeight: 0, overflow: 'hidden' }}>
      <Box
        sx={{
          minHeight: 56,
          px: 2,
          py: 0.75,
          borderBottom: '1px solid var(--md-outline-variant)',
          bgcolor: 'var(--md-surface)',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1.5,
          flexWrap: 'wrap',
          flexShrink: 0,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, minWidth: 0, flex: 1 }}>
          <Tooltip title="К проекту">
            <IconButton size="small" onClick={() => navigate(`/projects/${node.project_id}`)} aria-label="Назад к проекту">
              <ArrowBackIcon fontSize="small" />
            </IconButton>
          </Tooltip>
          <Box
            sx={{
              width: 30,
              height: 30,
              borderRadius: '9px',
              bgcolor: isImage ? 'var(--md-tertiary-container)' : 'var(--md-primary-container)',
              display: 'grid',
              placeItems: 'center',
              flexShrink: 0,
            }}
          >
            <FileIcon
              node={node}
              size={17}
              color={isImage ? 'var(--md-on-tertiary-container)' : 'var(--md-on-primary-container)'}
            />
          </Box>
          <Box sx={{ minWidth: 0, display: 'flex', alignItems: 'baseline', gap: 1, flexWrap: 'wrap' }}>
            <Typography sx={{ fontSize: '0.92rem', fontWeight: 600 }} noWrap title={node.name}>
              {node.name}
            </Typography>
            <Typography sx={{ fontSize: '0.76rem', color: 'var(--md-on-surface-muted)' }} noWrap>
              {metaParts.join(' · ')}
            </Typography>
          </Box>
          {lock && (
            <Tooltip title={`Заблокирован: @${lock.locked_by_username ?? lock.locked_by}`}>
              <Chip
                size="small"
                icon={<LockOutlinedIcon sx={{ fontSize: '13px !important' }} />}
                label={myLock ? 'Ваш блок' : `@${lock.locked_by_username ?? lock.locked_by}`}
                sx={{
                  height: 24,
                  borderRadius: '12px',
                  fontSize: '0.72rem',
                  bgcolor: myLock ? 'var(--md-primary-container)' : 'var(--md-warn-container)',
                  color: myLock ? 'var(--md-on-primary-container)' : 'var(--md-on-warn-container)',
                  '& .MuiChip-icon': { color: 'inherit' },
                }}
              />
            </Tooltip>
          )}
          {node.processing_status && <M3WorkerStatusBadge status={node.processing_status} />}
        </Box>

        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexShrink: 0 }}>
          <Box
            ref={stageGlideRef}
            sx={{
              position: 'relative',
              display: 'inline-flex',
              alignItems: 'center',
              p: '3px',
              borderRadius: '18px',
              bgcolor: 'var(--md-surface-container-low)',
              border: '1px solid var(--md-outline-variant)',
            }}
          >
            {(
              [
                { id: 'preview', label: 'Превью' },
                { id: 'text', label: 'Текст' },
              ] as const
            ).map((opt) => {
              const active = stageMode === opt.id
              return (
                <ButtonBase
                  key={opt.id}
                  data-glide-active={active ? 'true' : undefined}
                  onClick={() => setStageMode(opt.id)}
                  sx={{
                    position: 'relative',
                    zIndex: 1,
                    height: 28,
                    px: 1.5,
                    borderRadius: '14px',
                    fontSize: '0.78rem',
                    fontWeight: 500,
                    bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                    color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                    transition: 'color 150ms ease, background-color 150ms ease',
                  }}
                >
                  {opt.label}
                </ButtonBase>
              )
            })}
          </Box>

          <Button
            size="small"
            variant="outlined"
            startIcon={<PersonAddAlt1OutlinedIcon sx={{ fontSize: 16 }} />}
            onClick={() => setShareOpen(true)}
            sx={{ height: 34 }}
          >
            Доступ
          </Button>
          <Button
            size="small"
            variant="contained"
            startIcon={<DownloadOutlinedIcon sx={{ fontSize: 16 }} />}
            disabled={downloadMutation.isPending}
            onClick={() => downloadMutation.mutate()}
            sx={{ height: 34 }}
          >
            Скачать
          </Button>
          <Tooltip title="Ещё действия">
            <IconButton
              size="small"
              aria-label="Ещё действия"
              onClick={(e) => setMenuAnchor(e.currentTarget)}
              sx={{ width: 34, height: 34 }}
            >
              <MoreVertIcon fontSize="small" />
            </IconButton>
          </Tooltip>
        </Box>
      </Box>

      <Box sx={{ flex: 1, minHeight: 0, display: 'flex', overflow: 'hidden' }}>
        <Box
          sx={{
            flex: 1,
            minWidth: 0,
            minHeight: 0,
            bgcolor: 'var(--md-surface-dim)',
            overflowY: 'auto',
            p: 2.5,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: stageMode === 'text' ? 'flex-start' : 'center',
          }}
        >
          {stageMode === 'text' ? (
            node.content?.snippet_text ? (
              <Box
                sx={{
                  width: '100%',
                  maxWidth: 760,
                  bgcolor: 'var(--md-surface)',
                  border: '1px solid var(--md-outline-variant)',
                  borderRadius: '16px',
                  p: 3,
                }}
              >
                <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
                  <Typography sx={{ fontSize: '0.82rem', fontWeight: 600, color: 'var(--md-on-surface-variant)' }}>
                    Извлечённый текст
                  </Typography>
                  <Button
                    size="small"
                    startIcon={<ContentCopyOutlinedIcon sx={{ fontSize: 14 }} />}
                    onClick={() => {
                      void navigator.clipboard?.writeText(node.content?.snippet_text ?? '')
                      toast('Текст скопирован')
                    }}
                  >
                    Копировать
                  </Button>
                </Box>
                <Typography
                  component="pre"
                  sx={{
                    whiteSpace: 'pre-wrap',
                    fontFamily: 'inherit',
                    fontSize: '0.88rem',
                    lineHeight: 1.65,
                    color: 'var(--md-on-surface)',
                    m: 0,
                  }}
                >
                  {node.content.snippet_text}
                </Typography>
              </Box>
            ) : (
              <Box
                sx={{
                  my: 'auto',
                  textAlign: 'center',
                  maxWidth: 320,
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  gap: 1,
                }}
              >
                <DescriptionOutlinedIcon sx={{ fontSize: 34, color: 'var(--md-on-surface-muted)' }} />
                <Typography sx={{ fontSize: '0.9rem', fontWeight: 500 }}>Текст не извлечён</Typography>
                <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                  Для этого файла пока нет распознанного текстового содержимого.
                </Typography>
              </Box>
            )
          ) : isImage && snapshotId ? (
            <ImageViewer
              fileId={fileId}
              snapshotId={snapshotId}
              hasPreview={Boolean(node.latest_snapshot?.has_preview)}
              name={node.name}
            />
          ) : isPdf && snapshotId ? (
            <PdfViewer fileId={fileId} snapshotId={snapshotId} name={node.name} />
          ) : node.content?.snippet_text ? (
            <Box
              sx={{
                width: '100%',
                maxWidth: 740,
                bgcolor: 'var(--md-surface)',
                border: '1px solid var(--md-outline-variant)',
                borderRadius: '16px',
                p: 3,
                my: 'auto',
              }}
            >
              <Typography
                component="pre"
                sx={{
                  whiteSpace: 'pre-wrap',
                  fontFamily: 'inherit',
                  fontSize: '0.88rem',
                  lineHeight: 1.65,
                  color: 'var(--md-on-surface)',
                  m: 0,
                }}
              >
                {node.content.snippet_text}
              </Typography>
            </Box>
          ) : (
            <Box sx={{ textAlign: 'center', maxWidth: 340 }}>
              <Box
                sx={{
                  width: 72,
                  height: 72,
                  mx: 'auto',
                  mb: 2,
                  borderRadius: '20px',
                  bgcolor: 'var(--md-primary-container)',
                  display: 'grid',
                  placeItems: 'center',
                }}
              >
                <FileIcon node={node} size={36} color="var(--md-on-primary-container)" />
              </Box>
              <Typography sx={{ fontSize: '0.96rem', fontWeight: 600, mb: 0.5 }}>{node.name}</Typography>
              <Typography sx={{ fontSize: '0.82rem', color: 'var(--md-on-surface-variant)', mb: 2.5 }}>
                Предпросмотр для этого формата недоступен. Вы можете скачать файл на устройство.
              </Typography>
              <Button
                variant="contained"
                startIcon={<DownloadOutlinedIcon fontSize="small" />}
                onClick={() => downloadMutation.mutate()}
              >
                Скачать файл
              </Button>
            </Box>
          )}
        </Box>

        {isCompactViewport ? (
          <Drawer
            anchor="right"
            open={inspectorOpen}
            onClose={() => setInspectorOpen(false)}
            slotProps={{
              paper: {
                sx: {
                  width: 368,
                  maxWidth: '92vw',
                  bgcolor: 'var(--md-surface)',
                  borderLeft: '1px solid var(--md-outline-variant)',
                },
              },
            }}
          >
            {rightPanelContent}
          </Drawer>
        ) : (
          <Box
            component="aside"
            aria-hidden={!inspectorOpen}
            sx={{
              width: inspectorOpen ? 368 : 0,
              flexShrink: 0,
              overflow: 'hidden',
              opacity: inspectorOpen ? 1 : 0,
              pointerEvents: inspectorOpen ? 'auto' : 'none',
              borderLeft: inspectorOpen ? '1px solid var(--md-outline-variant)' : '0px solid transparent',
              transition:
                'width 300ms cubic-bezier(0.2, 0, 0, 1), opacity 220ms cubic-bezier(0.2, 0, 0, 1), border-color 220ms cubic-bezier(0.2, 0, 0, 1)',
            }}
          >
            <Box
              sx={{
                width: 368,
                height: '100%',
                display: 'flex',
                flexDirection: 'column',
                overflow: 'hidden',
                transform: inspectorOpen ? 'translateX(0) scale(1)' : 'translateX(28px) scale(0.985)',
                transition: 'transform 300ms cubic-bezier(0.2, 0, 0, 1)',
              }}
            >
              {rightPanelContent}
            </Box>
          </Box>
        )}
      </Box>

      <input
        ref={versionInputRef}
        type="file"
        hidden
        onChange={(e) => {
          const f = e.target.files?.[0]
          if (f) newVersionMutation.mutate(f)
          e.target.value = ''
        }}
      />

      <Menu anchorEl={menuAnchor} open={Boolean(menuAnchor)} onClose={() => setMenuAnchor(null)}>
        {canEdit && !lock && (
          <MenuItem
            onClick={() => {
              setMenuAnchor(null)
              versionInputRef.current?.click()
            }}
          >
            <UploadFileOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Загрузить новую версию
          </MenuItem>
        )}
        {canEdit && !lock && (
          <MenuItem
            onClick={() => {
              setMenuAnchor(null)
              lockMutation.mutate({ release: false })
            }}
          >
            <LockOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Заблокировать
          </MenuItem>
        )}
        {myLock && (
          <MenuItem
            onClick={() => {
              setMenuAnchor(null)
              lockMutation.mutate({ release: true })
            }}
          >
            <LockOpenOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Снять блокировку
          </MenuItem>
        )}
        {lock && !myLock && isAdmin && (
          <MenuItem
            onClick={() => {
              setMenuAnchor(null)
              setForceUnlockOpen(true)
            }}
          >
            <LockOpenOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Снять принудительно
          </MenuItem>
        )}
        {canEdit && (
          <MenuItem
            onClick={() => {
              setMenuAnchor(null)
              setRenameValue(node.name)
              setRenameError(null)
              setRenameOpen(true)
            }}
          >
            <EditOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Переименовать
          </MenuItem>
        )}
        <MenuItem
          onClick={() => {
            setMenuAnchor(null)
            setReportOpen(true)
          }}
        >
          <FlagOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Пожаловаться
        </MenuItem>
        {canEdit && (
          <MenuItem
            onClick={() => {
              setMenuAnchor(null)
              setTrashConfirmOpen(true)
            }}
            sx={{ color: 'var(--md-error)' }}
          >
            <DeleteOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> В корзину
          </MenuItem>
        )}
      </Menu>

      <Dialog open={shareOpen} onClose={() => setShareOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>Доступ к файлу</DialogTitle>
        <DialogContent sx={{ pt: '12px !important', display: 'flex', flexDirection: 'column', gap: 1.5 }}>
          <Typography sx={{ fontSize: '0.84rem', color: 'var(--md-on-surface-variant)' }}>
            Скопируйте прямую ссылку на «{node.name}» или управляйте участниками проекта.
          </Typography>
          <Box
            sx={{
              display: 'flex',
              alignItems: 'center',
              gap: 1,
              p: 1.25,
              borderRadius: '12px',
              bgcolor: 'var(--md-surface-dim)',
              border: '1px solid var(--md-outline-variant)',
            }}
          >
            <Typography sx={{ fontSize: '0.78rem', flex: 1, color: 'var(--md-on-surface-variant)' }} noWrap>
              {window.location.href}
            </Typography>
            <Button
              size="small"
              variant="contained"
              startIcon={<ContentCopyOutlinedIcon sx={{ fontSize: 15 }} />}
              onClick={() => {
                void navigator.clipboard?.writeText(window.location.href)
                toast('Ссылка скопирована')
              }}
            >
              Копировать
            </Button>
          </Box>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          {isAdmin && (
            <Button
              onClick={() => {
                setShareOpen(false)
                navigate(`/projects/${node.project_id}/settings`)
              }}
            >
              Участники проекта
            </Button>
          )}
          <Button onClick={() => setShareOpen(false)} color="inherit">
            Готово
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog
        open={renameOpen}
        onClose={() => {
          setRenameOpen(false)
          setRenameError(null)
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Переименовать файл</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          {renameMutation.isError && (
            <Alert severity="error" sx={{ mb: 1.5 }}>
              {errorMessage(renameMutation.error)}
            </Alert>
          )}
          <TextField
            autoFocus
            fullWidth
            label="Название"
            value={renameValue}
            onChange={(e) => {
              setRenameValue(e.target.value)
              if (renameError) setRenameError(null)
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                submitRename()
              }
            }}
            error={Boolean(renameError)}
            helperText={renameError ?? undefined}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button
            onClick={() => {
              setRenameOpen(false)
              setRenameError(null)
            }}
            color="inherit"
          >
            Отмена
          </Button>
          <Button variant="contained" disabled={renameMutation.isPending} onClick={submitRename}>
            Сохранить
          </Button>
        </DialogActions>
      </Dialog>

      <ConfirmDialog
        open={restoreSnapshotId !== null}
        title="Восстановить версию?"
        description="Будет создана новая версия файла с содержимым выбранного снимка."
        confirmLabel="Восстановить"
        confirmColor="primary"
        busy={restoreMutation.isPending}
        onConfirm={() => restoreSnapshotId !== null && restoreMutation.mutate(restoreSnapshotId)}
        onClose={() => setRestoreSnapshotId(null)}
      />

      <ConfirmDialog
        open={forceUnlockOpen}
        title="Снять блокировку принудительно?"
        description="Другой участник может редактировать файл прямо сейчас. Продолжить?"
        confirmLabel="Снять блокировку"
        confirmColor="warning"
        busy={lockMutation.isPending}
        onConfirm={() => lockMutation.mutate({ release: true, force: true })}
        onClose={() => setForceUnlockOpen(false)}
      />

      <ConfirmDialog
        open={trashConfirmOpen}
        title="Переместить в корзину?"
        description={`Файл «${node.name}» будет перемещён в корзину проекта.`}
        confirmLabel="В корзину"
        busy={trashMutation.isPending}
        onConfirm={() => trashMutation.mutate()}
        onClose={() => setTrashConfirmOpen(false)}
      />

      <Dialog open={reportOpen} onClose={() => setReportOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>Пожаловаться на файл</DialogTitle>
        <DialogContent sx={{ pt: '12px !important', display: 'flex', flexDirection: 'column', gap: 2 }}>
          {reportMutation.isError && <Alert severity="error">{errorMessage(reportMutation.error)}</Alert>}
          <TextField
            select
            label="Причина"
            value={reportReason}
            onChange={(e) => setReportReason(e.target.value as ReasonType)}
          >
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
          <Button
            variant="contained"
            color="error"
            disabled={reportMutation.isPending}
            onClick={() => reportMutation.mutate()}
          >
            Отправить
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}

function DetailCell({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) {
  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.2, minWidth: 0 }}>
      <Typography sx={{ fontSize: '0.72rem', color: 'var(--md-on-surface-muted)' }}>{label}</Typography>
      <Typography
        sx={{
          fontSize: '0.8125rem',
          color: 'var(--md-on-surface)',
          fontFamily: mono ? '"JetBrains Mono", monospace' : 'inherit',
          wordBreak: 'break-word',
          lineHeight: 1.35,
        }}
      >
        {value}
      </Typography>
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
    retry: false,
  })

  if (isLoading) return <M3MorphLoader size={28} contained />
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
        maxHeight: '100%',
        borderRadius: '14px',
        border: '1px solid var(--md-outline-variant)',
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
    retry: false,
  })

  if (isLoading) return <M3MorphLoader size={28} contained />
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
        height: '100%',
        minHeight: 520,
        border: '1px solid var(--md-outline-variant)',
        borderRadius: '14px',
        bgcolor: 'var(--md-surface)',
      }}
    />
  )
}
