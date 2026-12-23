import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Box,
  Button,
  ButtonBase,
  Chip,
  Divider,
  Drawer,
  IconButton,
  Stack,
  Typography,
  useMediaQuery,
} from '@mui/material'
import CloseIcon from '@mui/icons-material/Close'
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined'
import OpenInNewOutlinedIcon from '@mui/icons-material/OpenInNewOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import RestoreIcon from '@mui/icons-material/Restore'
import HistoryOutlinedIcon from '@mui/icons-material/HistoryOutlined'
import { useNavigate } from 'react-router'
import { activityApi, collabApi, filesApi, nodesApi, projectsApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useUiStore } from '@/app/store/ui'
import { useAuthStore } from '@/app/store/auth'
import { FileIcon } from '@/shared/ui/FileIcon'
import { UserAvatar } from '@/shared/ui/users'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { CommentsThread } from '@/shared/ui/CommentsThread'
import { TagsSection } from '@/shared/ui/TagsSection'
import { NodeShareDialog } from '@/shared/ui/NodeShareDialog'
import { M3MorphLoader, M3WorkerStatusBadge, useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatBytes, formatDateTime } from '@/shared/lib/format'
import { KIND_LABELS, ROLE_LABELS, actionLabel } from '@/shared/lib/labels'

type InspectorTab = 'details' | 'comments' | 'history'

export default function NodeInspector({ open = true }: { open?: boolean }) {
  const isCompactViewport = useMediaQuery('(max-width:1260px)')
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const me = useAuthStore((st) => st.user)
  const selectedNodeId = useUiStore((st) => st.selectedNodeId)
  const setInspectorOpen = useUiStore((st) => st.setInspectorOpen)

  const [tab, setTab] = useState<InspectorTab>('details')
  const [restoreTarget, setRestoreTarget] = useState<number | null>(null)
  const [forceUnlockOpen, setForceUnlockOpen] = useState(false)
  const [shareOpen, setShareOpen] = useState(false)
  const tabGlideRef = useTabGlide(tab, 'underline')

  useEffect(() => {
    setTab('details')
  }, [selectedNodeId])

  const nodeQuery = useQuery({
    queryKey: ['node', selectedNodeId],
    queryFn: () => nodesApi.getNode(selectedNodeId!),
    enabled: open && Boolean(selectedNodeId),
    refetchInterval: (query) => {
      const st = query.state.data?.processing_status
      return st === 'pending' || st === 'acquired' ? 2000 : false
    },
  })

  const node = nodeQuery.data
  const isFile = node?.node_type === 'file'
  const canWrite = node ? ['redactor', 'admin'].includes(node.effective_role) : false
  const isAdmin = node?.effective_role === 'admin'
  const snapshotId = node?.latest_snapshot?.id
  const lock = node?.active_lock ?? null
  const myLock = Boolean(lock && me && lock.locked_by === me.id)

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
    enabled: open && Boolean(selectedNodeId && isFile && snapshotId && (node?.latest_snapshot?.has_preview || isImage)),
    staleTime: 10 * 60 * 1000,
    retry: false,
  })

  const membersQuery = useQuery({
    queryKey: ['members', node?.project_id],
    queryFn: () => projectsApi.listMembers(node!.project_id),
    enabled: open && Boolean(node?.project_id),
    staleTime: 60 * 1000,
    retry: false,
  })

  const nodeRolesQuery = useQuery({
    queryKey: ['node-roles', node?.id],
    queryFn: () => nodesApi.listRoles(node!.id),
    enabled: open && Boolean(node?.id) && isAdmin,
    staleTime: 60 * 1000,
    retry: false,
  })

  const commentsQuery = useQuery({
    queryKey: ['comments', selectedNodeId],
    queryFn: () => collabApi.listFileComments(selectedNodeId!),
    enabled: open && Boolean(selectedNodeId && isFile),
  })

  const versionsQuery = useQuery({
    queryKey: ['versions', selectedNodeId],
    queryFn: () => filesApi.listVersions(selectedNodeId!),
    enabled: open && Boolean(selectedNodeId && isFile && (tab === 'history' || tab === 'comments')),
  })

  const activityQuery = useQuery({
    queryKey: ['file-activity', selectedNodeId],
    queryFn: () => activityApi.listFileActivity(selectedNodeId!),
    enabled: open && Boolean(selectedNodeId && isFile && tab === 'history'),
  })

  const invalidateNode = () => {
    void queryClient.invalidateQueries({ queryKey: ['node', selectedNodeId] })
    void queryClient.invalidateQueries({ queryKey: ['versions', selectedNodeId] })
    void queryClient.invalidateQueries({ queryKey: ['file-activity', selectedNodeId] })
  }

  const downloadFile = useMutation({
    mutationFn: async () => {
      if (!selectedNodeId) return
      const res = await filesApi.getDownloadUrl(selectedNodeId, snapshotId)
      window.open(res.url, '_blank')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const lockMutation = useMutation({
    mutationFn: async ({ release, force }: { release: boolean; force?: boolean }) => {
      if (!selectedNodeId) return
      if (release) return filesApi.releaseLock(selectedNodeId, Boolean(force))
      return filesApi.acquireLock(selectedNodeId)
    },
    onSuccess: (_, vars) => {
      invalidateNode()
      setForceUnlockOpen(false)
      toast(vars.release ? 'Блокировка снята' : 'Файл заблокирован для редактирования')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const restoreVersion = useMutation({
    mutationFn: (snapId: number) => filesApi.restoreVersion(selectedNodeId!, snapId),
    onSuccess: () => {
      invalidateNode()
      setRestoreTarget(null)
      toast('Восстановлена предыдущая версия')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const commentCount = commentsQuery.data?.length ?? 0
  const members = membersQuery.data ?? []
  const nodeRolesCount = nodeRolesQuery.data?.length ?? 0

  const tabs: Array<{ id: InspectorTab; label: string; show: boolean }> = [
    { id: 'details', label: 'Сведения', show: true },
    { id: 'comments', label: commentCount > 0 ? `Комментарии (${commentCount})` : 'Комментарии', show: Boolean(isFile) },
    { id: 'history', label: 'История', show: Boolean(isFile) },
  ]

  const content = (
    <Box sx={{ height: '100%', display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
      <Box
        sx={{
          px: 2.25,
          pt: 2,
          pb: 1.25,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1,
          flexShrink: 0,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, minWidth: 0 }}>
          {node ? (
            <FileIcon node={node} size={20} />
          ) : (
            <InfoOutlinedIcon sx={{ fontSize: 20, color: 'var(--md-on-surface-variant)' }} />
          )}
          <Typography
            sx={{
              fontWeight: 600,
              fontSize: '0.92rem',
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
            gap: 1.25,
          }}
        >
          <Box
            sx={{
              width: 54,
              height: 54,
              borderRadius: '16px',
              bgcolor: 'var(--md-surface-container)',
              color: 'var(--md-primary)',
              display: 'grid',
              placeItems: 'center',
            }}
          >
            <InfoOutlinedIcon sx={{ fontSize: 25 }} />
          </Box>
          <Typography sx={{ fontSize: '0.9rem', fontWeight: 600 }}>Ничего не выбрано</Typography>
          <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)', lineHeight: 1.5 }}>
            Выберите файл или папку, чтобы посмотреть свойства, теги, комментарии и историю версий.
          </Typography>
        </Box>
      ) : nodeQuery.isLoading ? (
        <Box sx={{ flex: 1, display: 'grid', placeItems: 'center' }}>
          <M3MorphLoader size={24} contained />
        </Box>
      ) : !node ? (
        <Box sx={{ p: 3, textAlign: 'center', color: 'var(--md-on-surface-variant)', fontSize: '0.84rem' }}>
          Не удалось загрузить сведения об элементе
        </Box>
      ) : (
        <>
          <Box
            ref={tabGlideRef}
            sx={{
              position: 'relative',
              display: 'flex',
              alignItems: 'center',
              borderBottom: '1px solid var(--md-outline-variant)',
              px: 2,
              gap: 1.75,
              flexShrink: 0,
            }}
          >
            {tabs
              .filter((t) => t.show)
              .map((t) => {
                const active = tab === t.id
                return (
                  <ButtonBase
                    key={t.id}
                    data-glide-active={active ? 'true' : undefined}
                    onClick={() => setTab(t.id)}
                    sx={{
                      py: 1.1,
                      px: 0.25,
                      borderBottom: '3px solid',
                      borderBottomColor: active ? 'var(--md-primary)' : 'transparent',
                      color: active ? 'var(--md-primary)' : 'var(--md-on-surface-variant)',
                      fontSize: '0.8125rem',
                      fontWeight: active ? 600 : 500,
                      whiteSpace: 'nowrap',
                      transition: 'color 160ms ease',
                      '&:hover': { color: 'var(--md-on-surface)' },
                    }}
                  >
                    {t.label}
                  </ButtonBase>
                )
              })}
          </Box>

          {tab === 'comments' && isFile ? (
            <CommentsThread
              fileId={node.id}
              snapshotId={snapshotId}
              effectiveRole={node.effective_role}
              versions={versionsQuery.data}
            />
          ) : (
            <Box sx={{ flex: 1, overflowY: 'auto', p: 2.25, display: 'flex', flexDirection: 'column', gap: 2 }}>
              {tab === 'details' ? (
                <>
                  <Box
                    onClick={() => isFile && navigate(`/files/${node.id}`)}
                    sx={{
                      width: '100%',
                      aspectRatio: '16 / 10',
                      flexShrink: 0,
                      borderRadius: '14px',
                      bgcolor: 'var(--md-surface-dim)',
                      overflow: 'hidden',
                      display: 'grid',
                      placeItems: 'center',
                      border: '1px solid var(--md-outline-variant)',
                      cursor: isFile ? 'pointer' : 'default',
                      transition: 'border-color 140ms ease',
                      ...(isFile ? { '&:hover': { borderColor: 'var(--md-outline)' } } : {}),
                    }}
                  >
                    {previewQuery.data?.url ? (
                      <Box
                        component="img"
                        src={previewQuery.data.url}
                        alt={node.name}
                        sx={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                      />
                    ) : (
                      <FileIcon node={node} size={44} />
                    )}
                  </Box>

                  {isFile && (
                    <Box sx={{ display: 'flex', gap: 1 }}>
                      <Button
                        variant="contained"
                        size="small"
                        fullWidth
                        startIcon={<OpenInNewOutlinedIcon sx={{ fontSize: 16 }} />}
                        onClick={() => navigate(`/files/${node.id}`)}
                      >
                        Открыть
                      </Button>
                      <Button
                        variant="outlined"
                        size="small"
                        fullWidth
                        startIcon={<DownloadOutlinedIcon sx={{ fontSize: 16 }} />}
                        disabled={downloadFile.isPending}
                        onClick={() => downloadFile.mutate()}
                      >
                        Скачать
                      </Button>
                    </Box>
                  )}

                  {(members.length > 0 || isAdmin) && (
                    <>
                      <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                        <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                          <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600 }}>Доступ</Typography>
                          <ButtonBase
                            onClick={() => setShareOpen(true)}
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
                            {isAdmin ? 'Настроить' : 'Ссылка'}
                          </ButtonBase>
                        </Box>
                        {members.length > 0 ? (
                          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                            <Box sx={{ display: 'flex', alignItems: 'center' }}>
                              {members.slice(0, 4).map((m, idx) => (
                                <Box
                                  key={m.user_id}
                                  sx={{
                                    ml: idx === 0 ? 0 : -0.75,
                                    borderRadius: '50%',
                                    border: '2px solid var(--md-surface)',
                                  }}
                                >
                                  <UserAvatar
                                    user={{
                                      username: m.username,
                                      first_name: m.first_name,
                                      second_name: m.second_name,
                                    }}
                                    size={26}
                                  />
                                </Box>
                              ))}
                            </Box>
                            <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-variant)' }}>
                              {formatMembersCount(members.length)}
                              {nodeRolesCount > 0 ? ` · +${nodeRolesCount} на элементе` : ''}
                            </Typography>
                          </Box>
                        ) : (
                          <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-muted)' }}>
                            {nodeRolesCount > 0
                              ? `Точечный доступ: ${formatMembersCount(nodeRolesCount)}`
                              : 'Только вы (можно выдать доступ по элементу)'}
                          </Typography>
                        )}
                      </Box>
                      <Divider />
                    </>
                  )}

                  {isFile && (
                    <>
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
                          ) : canWrite ? (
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

                        {node.processing_status && (
                          <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                            <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-variant)' }}>
                              Индексация
                            </Typography>
                            <M3WorkerStatusBadge status={node.processing_status} />
                          </Box>
                        )}
                      </Box>
                      <Divider />
                    </>
                  )}

                  <TagsSection
                    nodeId={node.id}
                    isFile={Boolean(isFile)}
                    canWrite={canWrite}
                    userTags={node.user_tags}
                    autoTags={node.content?.auto_tags ?? []}
                  />

                  <Divider />

                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.25 }}>
                    <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600 }}>Свойства</Typography>
                    <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1.5 }}>
                      <PropCell
                        label="Тип"
                        value={isFile ? (node.file_kind ? KIND_LABELS[node.file_kind] : 'Файл') : 'Папка'}
                      />
                      {node.latest_snapshot && <PropCell label="Версия" value={`v${node.latest_snapshot.version}`} mono />}
                      {node.latest_snapshot && <PropCell label="Размер" value={formatBytes(node.latest_snapshot.size)} />}
                      <PropCell label="Права" value={ROLE_LABELS[node.effective_role]} />
                      <PropCell label="Создан" value={formatDateTime(node.created_at)} />
                      <PropCell label="Изменён" value={formatDateTime(node.updated_at)} />
                    </Box>
                    {node.path && <PropCell label="Путь" value={node.path} mono />}
                    {node.content?.taken_at && (
                      <PropCell label="Дата съёмки" value={formatDateTime(node.content.taken_at)} />
                    )}
                    {node.content?.camera_model && <PropCell label="Камера" value={node.content.camera_model} />}
                    {node.content?.latitude != null && node.content?.longitude != null && (
                      <PropCell
                        label="Координаты"
                        value={`${node.content.latitude.toFixed(5)}, ${node.content.longitude.toFixed(5)}`}
                        mono
                      />
                    )}
                  </Box>
                </>
              ) : (
                <Stack spacing={2}>
                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                    <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600 }}>Версии</Typography>
                    {versionsQuery.isLoading && (
                      <Box sx={{ py: 3, display: 'grid', placeItems: 'center' }}>
                        <M3MorphLoader size={20} contained />
                      </Box>
                    )}
                    {(versionsQuery.data ?? []).map((snap, idx) => {
                      const isCurrent = idx === 0 || snap.id === node.latest_snapshot?.id
                      return (
                        <Box
                          key={snap.id}
                          sx={{
                            p: 1.4,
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
                                sx={{
                                  fontWeight: 600,
                                  fontSize: '0.84rem',
                                  fontFamily: '"JetBrains Mono", monospace',
                                }}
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
                            <Typography
                              sx={{ fontSize: '0.73rem', color: 'var(--md-on-surface-variant)', mt: 0.35 }}
                              noWrap
                            >
                              {snap.modified_by_username ? `@${snap.modified_by_username} · ` : ''}
                              {formatDateTime(snap.modified_at)}
                              {snap.size ? ` · ${formatBytes(snap.size)}` : ''}
                            </Typography>
                          </Box>
                          {!isCurrent && canWrite && (
                            <Button
                              size="small"
                              variant="outlined"
                              startIcon={<RestoreIcon sx={{ fontSize: 15 }} />}
                              disabled={restoreVersion.isPending}
                              onClick={() => setRestoreTarget(snap.id)}
                              sx={{ flexShrink: 0, height: 30, px: 1.25, fontSize: '0.75rem' }}
                            >
                              Вернуть
                            </Button>
                          )}
                        </Box>
                      )
                    })}
                    {!versionsQuery.isLoading && (versionsQuery.data?.length ?? 0) === 0 && (
                      <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-muted)' }}>
                        История версий пуста
                      </Typography>
                    )}
                  </Box>

                  <Divider />

                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                    <Typography sx={{ fontSize: '0.8125rem', fontWeight: 600 }}>Журнал действий</Typography>
                    {activityQuery.isLoading ? (
                      <Box sx={{ py: 2, display: 'grid', placeItems: 'center' }}>
                        <M3MorphLoader size={18} contained />
                      </Box>
                    ) : (activityQuery.data?.length ?? 0) === 0 ? (
                      <Box sx={{ py: 2, display: 'flex', alignItems: 'center', gap: 1, color: 'var(--md-on-surface-muted)' }}>
                        <HistoryOutlinedIcon sx={{ fontSize: 18 }} />
                        <Typography sx={{ fontSize: '0.8rem' }}>Событий пока нет</Typography>
                      </Box>
                    ) : (
                      <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.1 }}>
                        {(activityQuery.data ?? []).slice(0, 12).map((ev) => (
                          <Box key={ev.id} sx={{ display: 'flex', alignItems: 'flex-start', gap: 1.25 }}>
                            <Box
                              sx={{
                                width: 7,
                                height: 7,
                                borderRadius: '50%',
                                bgcolor: 'var(--md-primary)',
                                mt: '6px',
                                flexShrink: 0,
                              }}
                            />
                            <Box sx={{ minWidth: 0 }}>
                              <Typography sx={{ fontSize: '0.8rem', fontWeight: 500, lineHeight: 1.35 }}>
                                {actionLabel(ev.action)}
                              </Typography>
                              <Typography sx={{ fontSize: '0.72rem', color: 'var(--md-on-surface-muted)' }}>
                                {formatDateTime(ev.created_at)}
                                {ev.actor_username ? ` · @${ev.actor_username}` : ''}
                              </Typography>
                            </Box>
                          </Box>
                        ))}
                      </Box>
                    )}
                  </Box>
                </Stack>
              )}
            </Box>
          )}
        </>
      )}

      <ConfirmDialog
        open={restoreTarget !== null}
        title="Восстановить версию?"
        description="Будет создана новая текущая версия файла с содержимым выбранного снимка."
        confirmLabel="Восстановить"
        confirmColor="primary"
        busy={restoreVersion.isPending}
        onConfirm={() => restoreTarget !== null && restoreVersion.mutate(restoreTarget)}
        onClose={() => setRestoreTarget(null)}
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

      {node && (
        <NodeShareDialog
          open={shareOpen}
          onClose={() => setShareOpen(false)}
          projectId={node.project_id}
          node={{ id: node.id, name: node.name, node_type: node.node_type }}
          canManageAccess={isAdmin}
        />
      )}
    </Box>
  )

  if (isCompactViewport) {
    return (
      <Drawer
        anchor="right"
        open={open}
        onClose={() => setInspectorOpen(false)}
        slotProps={{
          paper: {
            sx: {
              width: 344,
              maxWidth: '92vw',
              bgcolor: 'var(--md-surface)',
              borderLeft: '1px solid var(--md-outline-variant)',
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
      aria-hidden={!open}
      sx={{
        width: open ? 344 : 0,
        ml: open ? 2 : 0,
        flexShrink: 0,
        overflow: 'hidden',
        opacity: open ? 1 : 0,
        pointerEvents: open ? 'auto' : 'none',
        transition:
          'width 300ms cubic-bezier(0.2, 0, 0, 1), margin-left 300ms cubic-bezier(0.2, 0, 0, 1), opacity 220ms cubic-bezier(0.2, 0, 0, 1)',
      }}
    >
      <Box
        sx={{
          width: 344,
          height: '100%',
          bgcolor: 'var(--md-surface)',
          borderRadius: '20px',
          border: '1px solid var(--md-outline-variant)',
          display: 'flex',
          flexDirection: 'column',
          overflow: 'hidden',
          transform: open ? 'translateX(0) scale(1)' : 'translateX(28px) scale(0.985)',
          transition: 'transform 300ms cubic-bezier(0.2, 0, 0, 1)',
        }}
      >
        {content}
      </Box>
    </Box>
  )
}

function formatMembersCount(n: number): string {
  const mod100 = n % 100
  const mod10 = n % 10
  if (mod100 >= 11 && mod100 <= 14) return `${n} участников`
  if (mod10 === 1) return `${n} участник`
  if (mod10 >= 2 && mod10 <= 4) return `${n} участника`
  return `${n} участников`
}

function PropCell({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) {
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
