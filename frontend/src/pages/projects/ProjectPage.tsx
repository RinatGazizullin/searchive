import { useEffect, useMemo, useRef, useState } from 'react'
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
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Menu,
  MenuItem,
  Snackbar,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  ToggleButton,
  ToggleButtonGroup,
  Tooltip,
  Typography,
} from '@mui/material'
import { useTheme } from '@mui/material/styles'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined'
import CreateNewFolderOutlinedIcon from '@mui/icons-material/CreateNewFolderOutlined'
import ViewModuleOutlinedIcon from '@mui/icons-material/ViewModuleOutlined'
import ViewListOutlinedIcon from '@mui/icons-material/ViewListOutlined'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import RestoreIcon from '@mui/icons-material/Restore'
import MoreVertIcon from '@mui/icons-material/MoreVert'
import DriveFolderUploadOutlinedIcon from '@mui/icons-material/DriveFolderUploadOutlined'
import FolderOffOutlinedIcon from '@mui/icons-material/FolderOffOutlined'
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined'
import DriveFileMoveOutlinedIcon from '@mui/icons-material/DriveFileMoveOutlined'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import LabelOutlinedIcon from '@mui/icons-material/LabelOutlined'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined'
import ChevronRightIcon from '@mui/icons-material/ChevronRight'
import OpenInNewOutlinedIcon from '@mui/icons-material/OpenInNewOutlined'
import { filesApi, nodesApi, projectsApi } from '@/shared/api/endpoints'
import { ApiError, errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { FileIcon } from '@/shared/ui/FileIcon'
import { formatDateTime, formatRelative } from '@/shared/lib/format'
import { KIND_LABELS } from '@/shared/lib/labels'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'
import UploadManager, { type UploadItem } from '@/widgets/uploads/UploadManager'
import type { FileKind, FileNode } from '@/shared/api/types'

interface Crumb {
  id: number | null
  name: string
}

interface ContextMenuState {
  anchorEl?: HTMLElement
  position?: { top: number; left: number }
  node: { id: number; name: string; node_type: string }
}

let uploadSeq = 0

function fileTypeLabel(node: FileNode): string {
  if (node.node_type === 'folder') return 'Папка'
  const parts = node.name.split('.')
  if (parts.length > 1) {
    const ext = parts[parts.length - 1].toUpperCase()
    if (ext.length <= 5) return ext
  }
  return node.file_kind ? KIND_LABELS[node.file_kind] : 'Файл'
}

export default function ProjectPage() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const { projectId: projectIdParam } = useParams()
  const [searchParams, setSearchParams] = useSearchParams()
  const projectId = Number(projectIdParam)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const fileInputRef = useRef<HTMLInputElement>(null)

  const selectedNodeId = useUiStore((st) => st.selectedNodeId)
  const selectNode = useUiStore((st) => st.selectNode)
  const setInspectorOpen = useUiStore((st) => st.setInspectorOpen)

  const isTrash = searchParams.get('view') === 'trash'
  const [crumbs, setCrumbs] = useState<Crumb[]>([{ id: null, name: '' }])
  const [view, setView] = useState<'grid' | 'list'>('list')
  const [kindFilter, setKindFilter] = useState<'all' | FileKind>('all')
  const [uploads, setUploads] = useState<UploadItem[]>([])
  const [folderDialogOpen, setFolderDialogOpen] = useState(false)
  const [folderName, setFolderName] = useState('')
  const [renameTarget, setRenameTarget] = useState<{ id: number; name: string } | null>(null)
  const [moveTarget, setMoveTarget] = useState<{ id: number; name: string; node_type: string } | null>(null)
  const [tagsTarget, setTagsTarget] = useState<{ id: number; name: string } | null>(null)
  const [tagInput, setTagInput] = useState('')
  const [menu, setMenu] = useState<ContextMenuState | null>(null)
  const [snack, setSnack] = useState<string | null>(null)
  const [draggedNode, setDraggedNode] = useState<{ id: number; name: string; node_type: string } | null>(null)
  const [dropTargetKey, setDropTargetKey] = useState<string | null>(null)

  useEffect(() => {
    setCrumbs([{ id: null, name: '' }])
    setKindFilter('all')
    selectNode(null, projectId)
  }, [projectId, selectNode])

  const parentId = crumbs[crumbs.length - 1].id

  const projectQuery = useQuery({ queryKey: ['project', projectId], queryFn: () => projectsApi.get(projectId) })
  const nodesQuery = useQuery({
    queryKey: ['nodes', projectId, parentId],
    queryFn: () => nodesApi.listChildren(projectId, parentId),
    enabled: !isTrash,
  })
  const trashQuery = useQuery({
    queryKey: ['trash', projectId],
    queryFn: () => nodesApi.listTrash(projectId),
    enabled: isTrash,
  })
  const nodeDetailsQuery = useQuery({
    queryKey: ['node', tagsTarget?.id],
    queryFn: () => nodesApi.getNode(tagsTarget!.id),
    enabled: Boolean(tagsTarget),
  })

  const rawItems = isTrash ? (trashQuery.data ?? []) : (nodesQuery.data ?? [])
  const items = useMemo(() => {
    const filtered =
      !isTrash && kindFilter !== 'all'
        ? rawItems.filter((n) => n.node_type === 'folder' || n.file_kind === kindFilter)
        : rawItems
    return [...filtered].sort((a, b) => (a.node_type === 'folder' ? -1 : 1) - (b.node_type === 'folder' ? -1 : 1))
  }, [rawItems, isTrash, kindFilter])

  useEffect(() => {
    if (isTrash) {
      selectNode(null, projectId)
      return
    }
    if (items.length === 0) {
      selectNode(null, projectId)
      return
    }
    if (!selectedNodeId || !items.some((item) => item.id === selectedNodeId)) {
      selectNode(items[0].id, projectId)
    }
  }, [items, isTrash, projectId, selectedNodeId, selectNode])

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['nodes', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['trash', projectId] })
    if (selectedNodeId) void queryClient.invalidateQueries({ queryKey: ['node', selectedNodeId] })
  }

  const trashMutation = useMutation({ mutationFn: (id: number) => nodesApi.trash(id), onSuccess: invalidate })
  const restoreMutation = useMutation({ mutationFn: (id: number) => nodesApi.restore(id), onSuccess: invalidate })
  const deleteForever = useMutation({ mutationFn: (id: number) => nodesApi.deletePermanently(id), onSuccess: invalidate })
  const renameMutation = useMutation({
    mutationFn: ({ id, name }: { id: number; name: string }) => nodesApi.updateNode(id, { name }),
    onSuccess: () => {
      invalidate()
      setRenameTarget(null)
      setSnack('Переименовано')
    },
  })
  const moveMutation = useMutation({
    mutationFn: ({ id, targetParentId }: { id: number; targetParentId: number | null; targetLabel: string }) =>
      nodesApi.updateNode(id, { move_parent: true, parent_id: targetParentId }),
    onSuccess: (_, vars) => {
      invalidate()
      setMoveTarget(null)
      setSnack(`Перемещено в ${vars.targetLabel}`)
    },
    onError: (err) => {
      setSnack(errorMessage(err))
    },
  })
  const createFolder = useMutation({
    mutationFn: (name: string) => nodesApi.createFolder(projectId, name, parentId),
    onSuccess: () => {
      invalidate()
      setFolderDialogOpen(false)
      setFolderName('')
      setSnack('Папка создана')
    },
  })
  const addTag = useMutation({
    mutationFn: ({ id, tag }: { id: number; tag: string }) => nodesApi.addTag(id, tag),
    onSuccess: () => {
      setTagInput('')
      void queryClient.invalidateQueries({ queryKey: ['node', tagsTarget?.id] })
    },
  })
  const removeTag = useMutation({
    mutationFn: ({ id, tag }: { id: number; tag: string }) => nodesApi.removeTag(id, tag),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['node', tagsTarget?.id] }),
  })
  const quickDownload = useMutation({
    mutationFn: async (fileId: number) => {
      const res = await filesApi.getDownloadUrl(fileId)
      window.open(res.url, '_blank')
    },
  })

  const onFilesPicked = (files: FileList | null) => {
    if (!files?.length) return
    const list: UploadItem[] = Array.from(files).map((file) => ({
      id: `u${++uploadSeq}`,
      file,
      progress: 0,
      status: 'uploading',
    }))
    setUploads((prev) => [...prev, ...list])
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  const openNode = (node: { id: number; node_type: string; name?: string }) => {
    if (node.node_type === 'folder') {
      const name = node.name ?? nodesQuery.data?.find((n) => n.id === node.id)?.name ?? 'Папка'
      setCrumbs((prev) => [...prev, { id: node.id, name }])
    } else {
      navigate(`/files/${node.id}`)
    }
  }

  const handleSelectNode = (nodeId: number) => {
    selectNode(nodeId, projectId)
  }

  const handleContextMenu = (e: React.MouseEvent, node: { id: number; name: string; node_type: string }) => {
    e.preventDefault()
    e.stopPropagation()
    selectNode(node.id, projectId)
    setMenu({
      position: { top: e.clientY + 2, left: e.clientX + 2 },
      node,
    })
  }

  const canWrite = projectQuery.data ? ['redactor', 'admin'].includes(projectQuery.data.effective_role) : false
  const isProjectAdmin = projectQuery.data?.effective_role === 'admin'
  const accessDenied = projectQuery.error instanceof ApiError && projectQuery.error.code === 'FORBIDDEN'

  const startDrag = (e: React.DragEvent, node: { id: number; name: string; node_type: string }) => {
    if (!canWrite || isTrash) return
    setDraggedNode(node)
    e.dataTransfer.setData('text/plain', String(node.id))
    e.dataTransfer.effectAllowed = 'move'
  }

  const endDrag = () => {
    setDraggedNode(null)
    setDropTargetKey(null)
  }

  const canDropOnFolder = (folderId: number | null) => {
    if (!draggedNode || !canWrite || isTrash) return false
    if (draggedNode.id === folderId) return false
    if (folderId === parentId) return false
    return true
  }

  const handleDropOnTarget = (e: React.DragEvent, targetParentId: number | null, targetLabel: string) => {
    e.preventDefault()
    e.stopPropagation()
    setDropTargetKey(null)
    if (!draggedNode || !canDropOnFolder(targetParentId)) return
    const moved = draggedNode
    setDraggedNode(null)
    moveMutation.mutate({ id: moved.id, targetParentId, targetLabel })
  }

  if (projectQuery.isLoading)
    return (
      <Box sx={{ p: 3 }}>
        <LoadingState />
      </Box>
    )
  if (projectQuery.isError)
    return (
      <Box sx={{ p: 3 }}>
        {accessDenied ? (
          <EmptyState
            icon={<LockOutlinedIcon sx={{ fontSize: 56 }} />}
            title="Нет доступа к проекту"
            description="Этот проект приватный. Попросите администратора проекта пригласить вас."
          />
        ) : (
          <ErrorState message={errorMessage(projectQuery.error)} onRetry={() => void projectQuery.refetch()} />
        )}
      </Box>
    )
  if (!projectQuery.data)
    return (
      <Box sx={{ p: 3 }}>
        <LoadingState />
      </Box>
    )

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', flex: 1, minHeight: 0, overflow: 'hidden' }}>
      {/* .sheet-head */}
      <Box
        sx={{
          px: '22px',
          pt: '16px',
          pb: '12px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1.5,
          flexWrap: 'wrap',
          flexShrink: 0,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5, minWidth: 0, flexWrap: 'wrap' }}>
          {isTrash ? (
            <>
              <Box
                component="button"
                onClick={() => setSearchParams({})}
                sx={{
                  border: 'none',
                  bgcolor: 'transparent',
                  px: 1.5,
                  py: 0.65,
                  borderRadius: 9999,
                  fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                  fontSize: '1.25rem',
                  fontWeight: 500,
                  color: 'text.secondary',
                  cursor: 'pointer',
                  '&:hover': { bgcolor: s.surfaceContainer, color: 'text.primary' },
                }}
              >
                {projectQuery.data.name}
              </Box>
              <ChevronRightIcon sx={{ fontSize: 18, color: 'text.secondary' }} />
              <Typography
                sx={{
                  px: 1.25,
                  py: 0.65,
                  fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                  fontSize: '1.25rem',
                  fontWeight: 500,
                  color: 'text.primary',
                }}
              >
                Корзина
              </Typography>
            </>
          ) : (
            crumbs.map((crumb, i) => {
              const isCurrent = i === crumbs.length - 1
              const label = i === 0 ? projectQuery.data.name : crumb.name
              const crumbDropKey = `crumb:${crumb.id ?? 'root'}`
              const isDropActive = dropTargetKey === crumbDropKey
              return (
                <Box key={`${crumb.id ?? 'root'}-${i}`} sx={{ display: 'flex', alignItems: 'center', gap: 0.25 }}>
                  {i > 0 && <ChevronRightIcon sx={{ fontSize: 18, color: 'text.secondary' }} />}
                  <Box
                    component="button"
                    onClick={() => !isCurrent && setCrumbs((prev) => prev.slice(0, i + 1))}
                    onDragOver={(e) => {
                      if (!isCurrent && canDropOnFolder(crumb.id)) {
                        e.preventDefault()
                        e.dataTransfer.dropEffect = 'move'
                        setDropTargetKey(crumbDropKey)
                      }
                    }}
                    onDragLeave={() => {
                      if (dropTargetKey === crumbDropKey) setDropTargetKey(null)
                    }}
                    onDrop={(e) => {
                      if (!isCurrent) handleDropOnTarget(e, crumb.id, i === 0 ? 'корень проекта' : crumb.name)
                    }}
                    sx={{
                      border: isDropActive ? '1.5px dashed' : '1.5px solid transparent',
                      borderColor: isDropActive ? 'primary.main' : 'transparent',
                      bgcolor: isDropActive ? s.primaryContainer : 'transparent',
                      px: 1.5,
                      py: 0.55,
                      borderRadius: 9999,
                      fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                      fontSize: '1.25rem',
                      fontWeight: 500,
                      color: isDropActive ? s.onPrimaryContainer : isCurrent ? 'text.primary' : 'text.secondary',
                      cursor: isCurrent ? 'default' : 'pointer',
                      transition: 'background-color 0.12s ease, border-color 0.12s ease',
                      '&:hover': isCurrent ? undefined : { bgcolor: s.surfaceContainer, color: 'text.primary' },
                    }}
                  >
                    {label}
                  </Box>
                </Box>
              )
            })
          )}
        </Box>

        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25 }}>
          {isProjectAdmin && (
            <Tooltip title="Настройки и участники проекта">
              <IconButton onClick={() => navigate(`/projects/${projectId}/settings`)} aria-label="Настройки проекта">
                <SettingsOutlinedIcon fontSize="small" />
              </IconButton>
            </Tooltip>
          )}
          {canWrite && !isTrash && (
            <>
              <Button
                variant="outlined"
                startIcon={<CreateNewFolderOutlinedIcon />}
                onClick={() => {
                  setFolderName('')
                  setFolderDialogOpen(true)
                }}
              >
                Папка
              </Button>
              <Button variant="contained" startIcon={<UploadFileOutlinedIcon />} onClick={() => fileInputRef.current?.click()}>
                Загрузить
              </Button>
            </>
          )}
        </Box>
      </Box>

      {/* .chips-bar */}
      {!isTrash && (
        <Box
          sx={{
            px: '22px',
            pb: '14px',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 1.25,
            flexWrap: 'wrap',
            flexShrink: 0,
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
            {(
              [
                { id: 'all', label: 'Все типы' },
                { id: 'document', label: 'Документы' },
                { id: 'image', label: 'Изображения' },
              ] as const
            ).map((chip) => {
              const active = kindFilter === chip.id
              return (
                <Chip
                  key={chip.id}
                  label={chip.label}
                  size="small"
                  onClick={() => setKindFilter(chip.id)}
                  sx={{
                    height: 32,
                    px: 0.75,
                    borderRadius: '8px',
                    border: '1px solid',
                    borderColor: active ? 'transparent' : s.outline,
                    bgcolor: active ? s.secondaryContainer : 'transparent',
                    color: active ? s.onSecondaryContainer : 'text.secondary',
                    fontSize: '0.8125rem',
                    fontWeight: 500,
                    '&:hover': {
                      bgcolor: active ? s.secondaryContainer : s.surfaceContainer,
                    },
                  }}
                />
              )
            })}
          </Box>

          <ToggleButtonGroup size="small" exclusive value={view} onChange={(_, v) => v && setView(v)}>
            <ToggleButton value="list" aria-label="Список">
              <ViewListOutlinedIcon sx={{ fontSize: 18 }} />
            </ToggleButton>
            <ToggleButton value="grid" aria-label="Плитка">
              <ViewModuleOutlinedIcon sx={{ fontSize: 18 }} />
            </ToggleButton>
          </ToggleButtonGroup>
        </Box>
      )}

      {/* .scroll-area */}
      <Box sx={{ flex: 1, overflowY: 'auto', minHeight: 0 }}>
        {!isTrash && nodesQuery.isLoading && (
          <Box sx={{ p: 3 }}>
            <LoadingState />
          </Box>
        )}
        {!isTrash && nodesQuery.isError && (
          <Box sx={{ p: 3 }}>
            <ErrorState message={errorMessage(nodesQuery.error)} onRetry={() => void nodesQuery.refetch()} />
          </Box>
        )}

        {!isTrash && !nodesQuery.isLoading && items.length === 0 && (
          <Box sx={{ p: 3 }}>
            <EmptyState
              icon={<DriveFolderUploadOutlinedIcon sx={{ fontSize: 56 }} />}
              title="Здесь пока пусто"
              description={canWrite ? 'Загрузите файлы или создайте папку.' : 'В этой папке ещё нет файлов.'}
            />
          </Box>
        )}

        {isTrash && trashQuery.isLoading && (
          <Box sx={{ p: 3 }}>
            <LoadingState />
          </Box>
        )}
        {isTrash && !trashQuery.isLoading && items.length === 0 && (
          <Box sx={{ p: 3 }}>
            <EmptyState icon={<FolderOffOutlinedIcon sx={{ fontSize: 56 }} />} title="Корзина пуста" />
          </Box>
        )}

        {items.length > 0 && !isTrash && view === 'list' && (
          <Table stickyHeader sx={{ tableLayout: 'fixed', width: '100%' }}>
            <colgroup>
              <col style={{ width: '50%' }} />
              <col style={{ width: '18%' }} />
              <col style={{ width: '19%' }} />
              <col style={{ width: '13%' }} />
            </colgroup>
            <TableHead>
              <TableRow>
                <TableCell sx={{ px: '22px', py: '10px' }}>Название</TableCell>
                <TableCell sx={{ px: '18px', py: '10px' }}>Тип</TableCell>
                <TableCell sx={{ px: '18px', py: '10px' }}>Изменён</TableCell>
                <TableCell sx={{ px: '18px', py: '10px' }} align="right" />
              </TableRow>
            </TableHead>
            <TableBody>
              {items.map((node) => {
                const selected = selectedNodeId === node.id
                const nodeDropKey = `folder:${node.id}`
                const isDropOver = node.node_type === 'folder' && dropTargetKey === nodeDropKey
                const isDragging = draggedNode?.id === node.id
                return (
                  <TableRow
                    key={node.id}
                    hover
                    selected={selected}
                    draggable={canWrite}
                    onDragStart={(e) => startDrag(e, { id: node.id, name: node.name, node_type: node.node_type })}
                    onDragEnd={endDrag}
                    onDragOver={(e) => {
                      if (node.node_type === 'folder' && canDropOnFolder(node.id)) {
                        e.preventDefault()
                        e.dataTransfer.dropEffect = 'move'
                        setDropTargetKey(nodeDropKey)
                      }
                    }}
                    onDragLeave={() => {
                      if (dropTargetKey === nodeDropKey) setDropTargetKey(null)
                    }}
                    onDrop={(e) => {
                      if (node.node_type === 'folder') handleDropOnTarget(e, node.id, node.name)
                    }}
                    onContextMenu={(e) => handleContextMenu(e, { id: node.id, name: node.name, node_type: node.node_type })}
                    sx={{
                      cursor: 'pointer',
                      userSelect: 'none',
                      height: 50,
                      opacity: isDragging ? 0.45 : 1,
                      bgcolor: isDropOver ? `${s.primaryContainer} !important` : undefined,
                      outline: isDropOver ? '2px dashed' : 'none',
                      outlineOffset: -2,
                      outlineColor: 'primary.main',
                      '& td': { py: 0, height: 50 },
                      '& .tray-hover': { opacity: selected ? 1 : 0, transition: 'opacity 0.1s ease' },
                      '&:hover .tray-hover': { opacity: 1 },
                    }}
                    onClick={() => handleSelectNode(node.id)}
                    onDoubleClick={() => openNode(node)}
                  >
                    <TableCell sx={{ px: '22px' }}>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: '14px', minWidth: 0 }}>
                        <Box
                          sx={{
                            width: 32,
                            height: 32,
                            borderRadius: '10px',
                            bgcolor:
                              node.node_type === 'folder'
                                ? s.primaryContainer
                                : node.file_kind === 'image'
                                  ? s.tertiaryContainer
                                  : s.secondaryContainer,
                            display: 'grid',
                            placeItems: 'center',
                            flexShrink: 0,
                          }}
                        >
                          <FileIcon
                            node={node}
                            size={18}
                            color={
                              node.node_type === 'folder'
                                ? s.onPrimaryContainer
                                : node.file_kind === 'image'
                                  ? s.onTertiaryContainer
                                  : s.onSecondaryContainer
                            }
                          />
                        </Box>
                        <Typography variant="body2" fontWeight={500} noWrap>
                          {node.name}
                        </Typography>
                      </Box>
                    </TableCell>
                    <TableCell sx={{ px: '18px' }}>
                      <Box
                        component="span"
                        sx={{
                          display: 'inline-flex',
                          alignItems: 'center',
                          fontSize: '0.75rem',
                          fontWeight: 500,
                          px: 1.25,
                          py: 0.35,
                          borderRadius: 9999,
                          bgcolor:
                            node.node_type === 'folder'
                              ? s.surfaceContainer
                              : node.file_kind === 'image'
                                ? s.tertiaryContainer
                                : s.primaryContainer,
                          color:
                            node.node_type === 'folder'
                              ? 'text.secondary'
                              : node.file_kind === 'image'
                                ? s.onTertiaryContainer
                                : s.onPrimaryContainer,
                        }}
                      >
                        {fileTypeLabel(node)}
                      </Box>
                    </TableCell>
                    <TableCell sx={{ px: '18px' }}>
                      <Tooltip title={formatDateTime(node.updated_at)} placement="top-start">
                        <Typography
                          variant="body2"
                          color="text.secondary"
                          sx={{ fontVariantNumeric: 'tabular-nums' }}
                          noWrap
                        >
                          {formatRelative(node.updated_at)}
                        </Typography>
                      </Tooltip>
                    </TableCell>
                    <TableCell sx={{ px: '18px' }} align="right">
                      <Box sx={{ display: 'inline-flex', alignItems: 'center', justifyContent: 'flex-end', gap: 0.25 }}>
                        <Box className="tray-hover" sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.25 }}>
                          {node.node_type === 'file' && (
                            <Tooltip title="Скачать">
                              <IconButton
                                size="small"
                                onClick={(e) => {
                                  e.stopPropagation()
                                  quickDownload.mutate(node.id)
                                }}
                                sx={{ width: 34, height: 34 }}
                              >
                                <DownloadOutlinedIcon sx={{ fontSize: 17 }} />
                              </IconButton>
                            </Tooltip>
                          )}
                          <Tooltip title="Сведения">
                            <IconButton
                              size="small"
                              onClick={(e) => {
                                e.stopPropagation()
                                selectNode(node.id, projectId)
                                setInspectorOpen(true)
                              }}
                              sx={{ width: 34, height: 34 }}
                            >
                              <InfoOutlinedIcon sx={{ fontSize: 17 }} />
                            </IconButton>
                          </Tooltip>
                        </Box>
                        <IconButton
                          size="small"
                          onClick={(e) => {
                            e.stopPropagation()
                            setMenu({
                              anchorEl: e.currentTarget,
                              node: { id: node.id, name: node.name, node_type: node.node_type },
                            })
                          }}
                          sx={{ width: 34, height: 34, opacity: 0.78 }}
                        >
                          <MoreVertIcon sx={{ fontSize: 18 }} />
                        </IconButton>
                      </Box>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        )}

        {items.length > 0 && !isTrash && view === 'grid' && (
          <Box
            sx={{
              px: '22px',
              pt: '8px',
              pb: '22px',
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(216px, 1fr))',
              gap: '14px',
            }}
          >
            {items.map((node) => {
              const selected = selectedNodeId === node.id
              const nodeDropKey = `folder:${node.id}`
              const isDropOver = node.node_type === 'folder' && dropTargetKey === nodeDropKey
              const isDragging = draggedNode?.id === node.id
              return (
                <Box
                  key={node.id}
                  draggable={canWrite}
                  onDragStart={(e) => startDrag(e, { id: node.id, name: node.name, node_type: node.node_type })}
                  onDragEnd={endDrag}
                  onDragOver={(e) => {
                    if (node.node_type === 'folder' && canDropOnFolder(node.id)) {
                      e.preventDefault()
                      e.dataTransfer.dropEffect = 'move'
                      setDropTargetKey(nodeDropKey)
                    }
                  }}
                  onDragLeave={() => {
                    if (dropTargetKey === nodeDropKey) setDropTargetKey(null)
                  }}
                  onDrop={(e) => {
                    if (node.node_type === 'folder') handleDropOnTarget(e, node.id, node.name)
                  }}
                  onContextMenu={(e) => handleContextMenu(e, { id: node.id, name: node.name, node_type: node.node_type })}
                  onClick={() => handleSelectNode(node.id)}
                  onDoubleClick={() => openNode(node)}
                  sx={{
                    p: '12px',
                    borderRadius: '16px',
                    cursor: 'pointer',
                    userSelect: 'none',
                    opacity: isDragging ? 0.45 : 1,
                    bgcolor: isDropOver ? s.primaryContainer : selected ? s.secondaryContainer : s.surfaceDim,
                    outline: isDropOver ? '2px dashed' : 'none',
                    outlineColor: 'primary.main',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: '10px',
                    transition: 'background-color 0.12s ease',
                    '&:hover': {
                      bgcolor: isDropOver ? s.primaryContainer : selected ? s.secondaryContainer : s.surfaceContainer,
                    },
                  }}
                >
                  <Box
                    sx={{
                      aspectRatio: '16 / 10',
                      borderRadius: '12px',
                      bgcolor: 'background.paper',
                      display: 'grid',
                      placeItems: 'center',
                      overflow: 'hidden',
                    }}
                  >
                    <FileIcon node={node} size={38} />
                  </Box>
                  <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                    <Box sx={{ minWidth: 0 }}>
                      <Typography sx={{ fontSize: '0.845rem', fontWeight: 500 }} noWrap title={node.name}>
                        {node.name}
                      </Typography>
                      <Typography sx={{ fontSize: '0.75rem', color: 'text.secondary' }} noWrap>
                        {formatRelative(node.updated_at)}
                      </Typography>
                    </Box>
                    <IconButton
                      size="small"
                      onClick={(e) => {
                        e.stopPropagation()
                        setMenu({
                          anchorEl: e.currentTarget,
                          node: { id: node.id, name: node.name, node_type: node.node_type },
                        })
                      }}
                      sx={{ width: 32, height: 32, opacity: 0.78 }}
                    >
                      <MoreVertIcon sx={{ fontSize: 18 }} />
                    </IconButton>
                  </Box>
                </Box>
              )
            })}
          </Box>
        )}

        {isTrash && items.length > 0 && (
          <List sx={{ px: '22px', pb: '22px', display: 'flex', flexDirection: 'column', gap: 1 }}>
            {items.map((node) => (
              <ListItemButton key={node.id} sx={{ border: 1, borderColor: 'divider', borderRadius: '14px' }}>
                <ListItemIcon sx={{ minWidth: 40 }}>
                  <FileIcon node={node} />
                </ListItemIcon>
                <ListItemText
                  primary={node.name}
                  secondary={`Удалён ${formatDateTime(node.trashed_at)}`}
                  primaryTypographyProps={{ fontWeight: 500 }}
                />
                <Button size="small" startIcon={<RestoreIcon />} onClick={() => restoreMutation.mutate(node.id)}>
                  Восстановить
                </Button>
                <Button size="small" color="error" startIcon={<DeleteOutlinedIcon />} onClick={() => deleteForever.mutate(node.id)}>
                  Удалить навсегда
                </Button>
              </ListItemButton>
            ))}
          </List>
        )}
      </Box>

      <input ref={fileInputRef} type="file" multiple hidden onChange={(e) => onFilesPicked(e.target.files)} />

      <UploadManager
        projectId={projectId}
        parentId={parentId}
        items={uploads}
        onItemsChange={setUploads}
        onCompleted={invalidate}
      />

      <Dialog open={folderDialogOpen} onClose={() => setFolderDialogOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>Новая папка</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          {createFolder.isError && <Alert severity="error">{errorMessage(createFolder.error)}</Alert>}
          <TextField
            autoFocus
            fullWidth
            label="Название папки"
            value={folderName}
            onChange={(e) => setFolderName(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && folderName.trim()) createFolder.mutate(folderName.trim())
            }}
            sx={{ mt: 1 }}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button onClick={() => setFolderDialogOpen(false)} color="inherit">
            Отмена
          </Button>
          <Button variant="contained" disabled={!folderName.trim() || createFolder.isPending} onClick={() => createFolder.mutate(folderName.trim())}>
            Создать
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={Boolean(renameTarget)} onClose={() => setRenameTarget(null)} maxWidth="xs" fullWidth>
        <DialogTitle>Переименовать</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          {renameMutation.isError && <Alert severity="error">{errorMessage(renameMutation.error)}</Alert>}
          <TextField
            autoFocus
            fullWidth
            value={renameTarget?.name ?? ''}
            onChange={(e) => setRenameTarget((t) => (t ? { ...t, name: e.target.value } : t))}
            sx={{ mt: 1 }}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button onClick={() => setRenameTarget(null)} color="inherit">
            Отмена
          </Button>
          <Button
            variant="contained"
            disabled={!renameTarget?.name.trim() || renameMutation.isPending}
            onClick={() => renameTarget && renameMutation.mutate({ id: renameTarget.id, name: renameTarget.name.trim() })}
          >
            Сохранить
          </Button>
        </DialogActions>
      </Dialog>

      <Menu
        open={Boolean(menu)}
        onClose={() => setMenu(null)}
        anchorReference={menu?.position ? 'anchorPosition' : 'anchorEl'}
        anchorEl={menu?.anchorEl ?? null}
        anchorPosition={menu?.position}
      >
        {!isTrash && menu && (
          <MenuItem
            onClick={() => {
              openNode({ id: menu.node.id, node_type: menu.node.node_type, name: menu.node.name })
              setMenu(null)
            }}
          >
            <OpenInNewOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Открыть
          </MenuItem>
        )}
        {!isTrash && menu?.node.node_type === 'file' && (
          <MenuItem
            onClick={() => {
              quickDownload.mutate(menu.node.id)
              setMenu(null)
            }}
          >
            <DownloadOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Скачать
          </MenuItem>
        )}
        {menu && (
          <MenuItem
            onClick={() => {
              selectNode(menu.node.id, projectId)
              setInspectorOpen(true)
              setMenu(null)
            }}
          >
            <InfoOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Сведения
          </MenuItem>
        )}
        {canWrite && !isTrash && (
          <MenuItem
            onClick={() => {
              setMoveTarget(menu!.node)
              setMenu(null)
            }}
          >
            <DriveFileMoveOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Переместить
          </MenuItem>
        )}
        {canWrite && (
          <MenuItem
            onClick={() => {
              setRenameTarget({ id: menu!.node.id, name: menu!.node.name })
              setMenu(null)
            }}
          >
            <EditOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Переименовать
          </MenuItem>
        )}
        {canWrite && (
          <MenuItem
            onClick={() => {
              setTagsTarget({ id: menu!.node.id, name: menu!.node.name })
              setTagInput('')
              setMenu(null)
            }}
          >
            <LabelOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Теги
          </MenuItem>
        )}
        {canWrite && (
          <MenuItem
            onClick={() => {
              trashMutation.mutate(menu!.node.id)
              setMenu(null)
            }}
          >
            <DeleteOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> В корзину
          </MenuItem>
        )}
      </Menu>

      {moveTarget && (
        <MoveNodeDialog
          projectId={projectId}
          projectName={projectQuery.data.name}
          currentParentId={parentId}
          node={moveTarget}
          busy={moveMutation.isPending}
          onClose={() => setMoveTarget(null)}
          onMove={(targetParentId, targetLabel) =>
            moveMutation.mutate({ id: moveTarget.id, targetParentId, targetLabel })
          }
        />
      )}

      <Dialog
        open={Boolean(tagsTarget)}
        onClose={() => {
          setTagsTarget(null)
          invalidate()
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Теги — {tagsTarget?.name}</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          <Box sx={{ display: 'flex', gap: 1, mb: 2 }}>
            <TextField
              size="small"
              fullWidth
              placeholder="Новый тег"
              value={tagInput}
              onChange={(e) => setTagInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && tagInput.trim() && tagsTarget) addTag.mutate({ id: tagsTarget.id, tag: tagInput.trim() })
              }}
            />
            <Button
              variant="contained"
              disabled={!tagInput.trim() || addTag.isPending}
              onClick={() => tagsTarget && addTag.mutate({ id: tagsTarget.id, tag: tagInput.trim() })}
            >
              Добавить
            </Button>
          </Box>
          <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1 }}>
            {(nodeDetailsQuery.data?.user_tags ?? []).map((t) => (
              <Chip key={t.tag} label={t.tag} onDelete={() => tagsTarget && removeTag.mutate({ id: tagsTarget.id, tag: t.tag })} />
            ))}
            {nodeDetailsQuery.data && nodeDetailsQuery.data.user_tags.length === 0 && (
              <Typography variant="body2" color="text.secondary">
                Тегов нет
              </Typography>
            )}
          </Box>
        </DialogContent>
      </Dialog>

      <Snackbar open={Boolean(snack)} autoHideDuration={2500} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}

function MoveNodeDialog({
  projectId,
  projectName,
  currentParentId,
  node,
  busy,
  onClose,
  onMove,
}: {
  projectId: number
  projectName: string
  currentParentId: number | null
  node: { id: number; name: string; node_type: string }
  busy: boolean
  onClose: () => void
  onMove: (targetParentId: number | null, targetLabel: string) => void
}) {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const [path, setPath] = useState<Crumb[]>([{ id: null, name: projectName }])
  const browseFolderId = path[path.length - 1].id
  const browseLabel = path.length === 1 ? 'корень проекта' : path[path.length - 1].name

  const foldersQuery = useQuery({
    queryKey: ['move-folders', projectId, browseFolderId],
    queryFn: () => nodesApi.listChildren(projectId, browseFolderId),
  })

  const subfolders = (foldersQuery.data ?? []).filter(
    (item) => item.node_type === 'folder' && item.id !== node.id,
  )

  const isSameLocation = browseFolderId === currentParentId

  return (
    <Dialog open onClose={onClose} maxWidth="xs" fullWidth>
      <DialogTitle>Переместить {node.name}</DialogTitle>
      <DialogContent sx={{ pt: '8px !important' }}>
        <Box sx={{ display: 'flex', alignItems: 'center', flexWrap: 'wrap', gap: 0.25, mb: 1.5 }}>
          {path.map((crumb, i) => {
            const isLast = i === path.length - 1
            return (
              <Box key={`${crumb.id ?? 'root'}-${i}`} sx={{ display: 'flex', alignItems: 'center', gap: 0.25 }}>
                {i > 0 && <ChevronRightIcon sx={{ fontSize: 16, color: 'text.secondary' }} />}
                <Box
                  component="button"
                  onClick={() => !isLast && setPath((prev) => prev.slice(0, i + 1))}
                  sx={{
                    border: 'none',
                    bgcolor: 'transparent',
                    px: 1,
                    py: 0.4,
                    borderRadius: 9999,
                    font: 'inherit',
                    fontSize: '0.84rem',
                    fontWeight: isLast ? 600 : 500,
                    color: isLast ? 'text.primary' : 'text.secondary',
                    cursor: isLast ? 'default' : 'pointer',
                    '&:hover': isLast ? undefined : { bgcolor: s.surfaceContainer },
                  }}
                >
                  {i === 0 ? 'Корень проекта' : crumb.name}
                </Box>
              </Box>
            )
          })}
        </Box>

        <Box
          sx={{
            borderRadius: '14px',
            bgcolor: s.surfaceDim,
            minHeight: 160,
            maxHeight: 280,
            overflowY: 'auto',
            p: 1,
          }}
        >
          {foldersQuery.isLoading ? (
            <Box sx={{ py: 5, display: 'grid', placeItems: 'center' }}>
              <CircularProgress size={22} />
            </Box>
          ) : subfolders.length === 0 ? (
            <Typography variant="body2" color="text.secondary" sx={{ textAlign: 'center', py: 5 }}>
              Вложенных папок нет
            </Typography>
          ) : (
            <List dense disablePadding sx={{ display: 'flex', flexDirection: 'column', gap: 0.5 }}>
              {subfolders.map((folder) => (
                <ListItemButton
                  key={folder.id}
                  onClick={() => setPath((prev) => [...prev, { id: folder.id, name: folder.name }])}
                  sx={{ borderRadius: '10px', py: 0.75 }}
                >
                  <ListItemIcon sx={{ minWidth: 34 }}>
                    <FolderOutlinedIcon sx={{ fontSize: 20, color: 'primary.main' }} />
                  </ListItemIcon>
                  <ListItemText primary={folder.name} primaryTypographyProps={{ variant: 'body2', noWrap: true }} />
                  <ChevronRightIcon sx={{ fontSize: 18, color: 'text.secondary' }} />
                </ListItemButton>
              ))}
            </List>
          )}
        </Box>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2.5 }}>
        <Button onClick={onClose} color="inherit">
          Отмена
        </Button>
        <Button
          variant="contained"
          disabled={isSameLocation || busy}
          onClick={() => onMove(browseFolderId, browseLabel)}
        >
          Переместить сюда
        </Button>
      </DialogActions>
    </Dialog>
  )
}
