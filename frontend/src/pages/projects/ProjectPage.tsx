import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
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
  IconButton,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Menu,
  MenuItem,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined'
import CreateNewFolderOutlinedIcon from '@mui/icons-material/CreateNewFolderOutlined'
import ViewModuleOutlinedIcon from '@mui/icons-material/ViewModuleOutlined'
import ViewListOutlinedIcon from '@mui/icons-material/ViewListOutlined'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import DeleteSweepOutlinedIcon from '@mui/icons-material/DeleteSweepOutlined'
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
import FlagOutlinedIcon from '@mui/icons-material/FlagOutlined'
import ChevronRightIcon from '@mui/icons-material/ChevronRight'
import OpenInNewOutlinedIcon from '@mui/icons-material/OpenInNewOutlined'
import PersonAddAlt1OutlinedIcon from '@mui/icons-material/PersonAddAlt1Outlined'
import CloudUploadOutlinedIcon from '@mui/icons-material/CloudUploadOutlined'
import { filesApi, moderationApi, nodesApi, projectsApi } from '@/shared/api/endpoints'
import { ApiError, errorMessage } from '@/shared/api/client'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { FileIcon } from '@/shared/ui/FileIcon'
import { NodeShareDialog } from '@/shared/ui/NodeShareDialog'
import { AccessRequestCard } from '@/shared/ui/AccessRequestCard'
import { M3MorphLoader, M3WorkerStatusBadge, useTabGlide } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatBytes, formatDateTime, formatRelative } from '@/shared/lib/format'
import { REASON_LABELS } from '@/shared/lib/labels'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import UploadManager, { type UploadItem } from '@/widgets/uploads/UploadManager'
import type { FileKind, FileNode, FileNodeDetails, NodeType, ReasonType, RoleType } from '@/shared/api/types'

const REPORT_REASONS: ReasonType[] = ['spam', 'harassment', 'inappropriate', 'illegal', 'violence', 'other']

const ROLE_WEIGHT: Record<RoleType, number> = {
  viewer: 1,
  comment: 2,
  redactor: 3,
  admin: 4,
}

function maxRole(...roles: Array<RoleType | null | undefined>): RoleType | undefined {
  let best: RoleType | undefined
  for (const r of roles) {
    if (!r) continue
    if (!best || ROLE_WEIGHT[r] > ROLE_WEIGHT[best]) best = r
  }
  return best
}

function isWriteRole(role?: RoleType | null): boolean {
  return role === 'redactor' || role === 'admin'
}

interface Crumb {
  id: number | null
  name: string
}

interface ContextMenuState {
  anchorEl?: HTMLElement
  position?: { top: number; left: number }
  node: { id: number; name: string; node_type: NodeType }
}

let uploadSeq = 0

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

function GridNodePreview({ node }: { node: FileNode }) {
  const canPreview = node.node_type === 'file' && node.file_kind === 'image'
  const [imgFailed, setImgFailed] = useState(false)
  const previewQuery = useQuery({
    queryKey: ['grid-preview', node.id],
    queryFn: () => filesApi.getPreviewUrl(node.id),
    enabled: canPreview && !imgFailed,
    retry: false,
    staleTime: 5 * 60 * 1000,
  })

  if (canPreview && previewQuery.data?.url && !imgFailed) {
    return (
      <Box
        component="img"
        src={previewQuery.data.url}
        alt={node.name}
        onError={() => setImgFailed(true)}
        sx={{
          width: '100%',
          height: '100%',
          objectFit: 'cover',
          display: 'block',
        }}
      />
    )
  }

  return <FileIcon node={node} size={36} />
}

export default function ProjectPage() {
  const { projectId: projectIdParam } = useParams()
  const [searchParams, setSearchParams] = useSearchParams()
  const projectId = Number(projectIdParam)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const fileInputRef = useRef<HTMLInputElement>(null)
  const listContainerRef = useRef<HTMLDivElement>(null)
  const dragDepthRef = useRef(0)

  const currentUser = useAuthStore((st) => st.user)
  const selectedNodeId = useUiStore((st) => st.selectedNodeId)
  const selectNode = useUiStore((st) => st.selectNode)
  const setInspectorOpen = useUiStore((st) => st.setInspectorOpen)
  const density = useUiStore((st) => st.density)

  const isTrash = searchParams.get('view') === 'trash'
  const rawFolderParam = searchParams.get('folder')
  const initialFolderId = !isTrash && rawFolderParam && /^\d+$/.test(rawFolderParam) ? Number(rawFolderParam) : null
  const [crumbs, setCrumbs] = useState<Crumb[]>(() =>
    initialFolderId ? [{ id: initialFolderId, name: '' }] : [{ id: null, name: '' }],
  )
  const [view, setView] = useState<'grid' | 'list'>('list')
  const [kindFilter, setKindFilter] = useState<'all' | FileKind>('all')
  const [uploads, setUploads] = useState<UploadItem[]>([])
  const [folderDialogOpen, setFolderDialogOpen] = useState(false)
  const [folderName, setFolderName] = useState('')
  const [folderError, setFolderError] = useState<string | null>(null)
  const [renameTarget, setRenameTarget] = useState<{ id: number; name: string } | null>(null)
  const [renameError, setRenameError] = useState<string | null>(null)
  const [moveTarget, setMoveTarget] = useState<{ id: number; name: string; node_type: string } | null>(null)
  const [tagsTarget, setTagsTarget] = useState<{ id: number; name: string } | null>(null)
  const [tagInput, setTagInput] = useState('')
  const [tagError, setTagError] = useState<string | null>(null)
  const [shareTarget, setShareTarget] = useState<{ id: number; name: string; node_type: NodeType } | null>(null)
  const [deleteForeverTarget, setDeleteForeverTarget] = useState<{ id: number; name: string } | null>(null)
  const [emptyTrashOpen, setEmptyTrashOpen] = useState(false)
  const [reportOpen, setReportOpen] = useState(false)
  const [reportReason, setReportReason] = useState<ReasonType>('spam')
  const [menu, setMenu] = useState<ContextMenuState | null>(null)
  const [draggedNode, setDraggedNode] = useState<{ id: number; name: string; node_type: string } | null>(null)
  const [dropTargetKey, setDropTargetKey] = useState<string | null>(null)
  const [externalDragOver, setExternalDragOver] = useState(false)

  const chipsGlideRef = useTabGlide(kindFilter, 'pill')
  const viewGlideRef = useTabGlide(view, 'pill')

  const projectQuery = useQuery({
    queryKey: ['project', projectId],
    queryFn: () => projectsApi.get(projectId),
    retry: (count, err) => !(err instanceof ApiError && (err.status === 403 || err.status === 404)) && count < 2,
  })
  const entryFolderQuery = useQuery({
    queryKey: ['node', initialFolderId],
    queryFn: () => nodesApi.getNode(initialFolderId!),
    enabled: Boolean(initialFolderId),
    retry: (count, err) => !(err instanceof ApiError && (err.status === 403 || err.status === 404)) && count < 2,
  })

  const isSharedFolderOnly = Boolean(initialFolderId && entryFolderQuery.data && !projectQuery.data && projectQuery.isError)

  useEffect(() => {
    setKindFilter('all')
    selectNode(null, projectId)
    if (!initialFolderId) {
      setCrumbs([{ id: null, name: '' }])
      return
    }
    if (entryFolderQuery.data) {
      if (projectQuery.data) {
        setCrumbs([
          { id: null, name: projectQuery.data.name },
          { id: entryFolderQuery.data.id, name: entryFolderQuery.data.name },
        ])
      } else {
        setCrumbs([{ id: entryFolderQuery.data.id, name: entryFolderQuery.data.name }])
      }
    } else {
      setCrumbs([{ id: initialFolderId, name: '' }])
    }
  }, [projectId, initialFolderId, entryFolderQuery.data?.id, entryFolderQuery.data?.name, projectQuery.data?.id, projectQuery.data?.name, selectNode])

  const parentId = crumbs[crumbs.length - 1]?.id ?? initialFolderId
  const canQueryChildren =
    !isTrash &&
    (initialFolderId
      ? Boolean(entryFolderQuery.data) && (parentId !== null || Boolean(projectQuery.data))
      : Boolean(projectQuery.data))

  const nodesQuery = useQuery({
    queryKey: ['nodes', projectId, parentId],
    queryFn: () => nodesApi.listChildren(projectId, parentId),
    enabled: canQueryChildren,
    refetchInterval: (query) => {
      const list = query.state.data ?? []
      return list.some((n) => n.processing_status === 'pending' || n.processing_status === 'acquired') ? 2000 : false
    },
  })
  const currentFolderQuery = useQuery({
    queryKey: ['node', parentId],
    queryFn: () => nodesApi.getNode(parentId!),
    enabled: !isTrash && parentId !== null && canQueryChildren,
    retry: (count, err) => !(err instanceof ApiError && (err.status === 403 || err.status === 404)) && count < 2,
  })
  const sharedNodesQuery = useQuery({
    queryKey: ['shared-nodes'],
    queryFn: nodesApi.listSharedWithMe,
    staleTime: 60_000,
  })
  const trashQuery = useQuery({
    queryKey: ['trash', projectId],
    queryFn: () => nodesApi.listTrash(projectId),
    enabled: isTrash && Boolean(projectQuery.data),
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

  const invalidate = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['nodes', projectId] })
    void queryClient.invalidateQueries({ queryKey: ['trash', projectId] })
    if (selectedNodeId) void queryClient.invalidateQueries({ queryKey: ['node', selectedNodeId] })
  }, [projectId, queryClient, selectedNodeId])

  const projectReportMutation = useMutation({
    mutationFn: () =>
      moderationApi.createReport({
        project_id: projectId,
        reason: reportReason,
      }),
    onSuccess: () => {
      setReportOpen(false)
      toast('Жалоба на проект отправлена модераторам')
    },
  })

  const restoreMutation = useMutation({
    mutationFn: (id: number) => nodesApi.restore(id),
    onSuccess: () => {
      invalidate()
      toast('Восстановлено из корзины')
    },
  })

  const trashMutation = useMutation({
    mutationFn: ({ id }: { id: number; name: string }) => nodesApi.trash(id),
    onSuccess: (_, vars) => {
      invalidate()
      toast('Перемещено в корзину', {
        description: vars.name,
        actionLabel: 'Отменить',
        onAction: () => restoreMutation.mutate(vars.id),
      })
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const deleteForever = useMutation({
    mutationFn: (id: number) => nodesApi.deletePermanently(id),
    onSuccess: () => {
      invalidate()
      setDeleteForeverTarget(null)
      toast('Удалено навсегда')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const emptyTrash = useMutation({
    mutationFn: async (ids: number[]) => {
      for (const id of ids) {
        await nodesApi.deletePermanently(id)
      }
    },
    onSuccess: () => {
      invalidate()
      setEmptyTrashOpen(false)
      toast('Корзина очищена')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const renameMutation = useMutation({
    mutationFn: ({ id, name }: { id: number; name: string }) => nodesApi.updateNode(id, { name }),
    onSuccess: (_, vars) => {
      invalidate()
      setRenameTarget(null)
      setRenameError(null)
      toast('Переименовано', { description: vars.name })
    },
  })

  const moveMutation = useMutation({
    mutationFn: ({ id, targetParentId }: { id: number; targetParentId: number | null; targetLabel: string }) =>
      nodesApi.updateNode(id, { move_parent: true, parent_id: targetParentId }),
    onSuccess: (_, vars) => {
      invalidate()
      setMoveTarget(null)
      toast(`Перемещено в ${vars.targetLabel}`)
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const createFolder = useMutation({
    mutationFn: (name: string) => nodesApi.createFolder(projectId, name, parentId),
    onSuccess: (_, name) => {
      invalidate()
      setFolderDialogOpen(false)
      setFolderName('')
      setFolderError(null)
      toast('Папка создана', { description: name })
    },
  })

  const addTag = useMutation({
    mutationFn: ({ id, tag }: { id: number; tag: string }) => nodesApi.addTag(id, tag),
    onSuccess: () => {
      setTagInput('')
      setTagError(null)
      void queryClient.invalidateQueries({ queryKey: ['node', tagsTarget?.id] })
      toast('Тег добавлен')
    },
  })

  const removeTag = useMutation({
    mutationFn: ({ id, tag }: { id: number; tag: string }) => nodesApi.removeTag(id, tag),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['node', tagsTarget?.id] })
      toast('Тег удалён')
    },
  })

  const quickDownload = useMutation({
    mutationFn: async (fileId: number) => {
      const res = await filesApi.getDownloadUrl(fileId)
      window.open(res.url, '_blank')
    },
    onError: (err) => toast(errorMessage(err), { warn: true }),
  })

  const onFilesPicked = useCallback((files: FileList | null) => {
    if (!files?.length) return
    const list: UploadItem[] = Array.from(files).map((file) => ({
      id: `u${++uploadSeq}`,
      file,
      progress: 0,
      status: 'uploading',
    }))
    setUploads((prev) => [...prev, ...list])
    if (fileInputRef.current) fileInputRef.current.value = ''
  }, [])

  const openNode = useCallback(
    (node: { id: number; node_type: string; name?: string }) => {
      if (node.node_type === 'folder') {
        const name = node.name ?? nodesQuery.data?.find((n) => n.id === node.id)?.name ?? 'Папка'
        setCrumbs((prev) => [...prev, { id: node.id, name }])
      } else {
        navigate(`/files/${node.id}`)
      }
    },
    [navigate, nodesQuery.data],
  )

  const projectRole = projectQuery.data?.effective_role
  const folderRole =
    parentId !== null
      ? (currentFolderQuery.data?.effective_role ??
          (parentId === initialFolderId ? entryFolderQuery.data?.effective_role : undefined))
      : undefined
  const effectiveRole = maxRole(projectRole, folderRole)
  const canWrite = isWriteRole(effectiveRole)
  const canWriteProject = isWriteRole(projectRole)
  const isProjectAdmin = projectRole === 'admin'
  const accessDenied = projectQuery.error instanceof ApiError && projectQuery.error.code === 'FORBIDDEN'

  const sharedNodeRoles = useMemo(() => {
    const map = new Map<number, RoleType>()
    for (const item of sharedNodesQuery.data ?? []) {
      if (item.project_id === projectId) {
        map.set(item.node_id, item.role_type)
      }
    }
    return map
  }, [projectId, sharedNodesQuery.data])

  const canWriteNode = useCallback(
    (nodeId: number): boolean => {
      if (canWrite) return true
      if (isWriteRole(sharedNodeRoles.get(nodeId))) return true
      const cached = queryClient.getQueryData<FileNodeDetails>(['node', nodeId])
      return isWriteRole(cached?.effective_role)
    },
    [canWrite, queryClient, sharedNodeRoles],
  )

  const anyModalOpen =
    folderDialogOpen ||
    Boolean(renameTarget) ||
    Boolean(moveTarget) ||
    Boolean(tagsTarget) ||
    Boolean(shareTarget) ||
    Boolean(deleteForeverTarget) ||
    emptyTrashOpen ||
    Boolean(menu)

  useEffect(() => {
    if (isTrash || anyModalOpen) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (isEditableElement(e.target) || e.metaKey || e.ctrlKey || e.altKey) return
      if (items.length === 0) {
        if (e.key === 'Backspace' && crumbs.length > 1) {
          e.preventDefault()
          setCrumbs((prev) => prev.slice(0, -1))
        }
        return
      }
      const idx = items.findIndex((item) => item.id === selectedNodeId)
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault()
        const delta = e.key === 'ArrowDown' ? 1 : -1
        const nextIdx = idx < 0 ? 0 : Math.max(0, Math.min(items.length - 1, idx + delta))
        const nextItem = items[nextIdx]
        if (nextItem) {
          selectNode(nextItem.id, projectId)
          const rowEl = listContainerRef.current?.querySelector<HTMLElement>(`[data-node-id="${nextItem.id}"]`)
          rowEl?.scrollIntoView({ block: 'nearest' })
        }
      } else if (e.key === 'Enter' && idx >= 0) {
        e.preventDefault()
        openNode(items[idx])
      } else if (e.key === 'F2' && idx >= 0 && canWriteNode(items[idx].id)) {
        e.preventDefault()
        setRenameError(null)
        setRenameTarget({ id: items[idx].id, name: items[idx].name })
      } else if (e.key === 'Delete' && idx >= 0 && canWriteNode(items[idx].id)) {
        e.preventDefault()
        trashMutation.mutate({ id: items[idx].id, name: items[idx].name })
      } else if (e.key === 'Backspace' && crumbs.length > 1) {
        e.preventDefault()
        setCrumbs((prev) => prev.slice(0, -1))
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [anyModalOpen, canWriteNode, crumbs.length, isTrash, items, openNode, projectId, selectNode, selectedNodeId, trashMutation])

  const handleSelectNode = (nodeId: number) => {
    selectNode(nodeId, projectId)
  }

  const handleContextMenu = (e: React.MouseEvent, node: { id: number; name: string; node_type: NodeType }) => {
    e.preventDefault()
    e.stopPropagation()
    selectNode(node.id, projectId)
    setMenu({
      position: { top: e.clientY + 2, left: e.clientX + 2 },
      node,
    })
  }

  const startDrag = (e: React.DragEvent, node: { id: number; name: string; node_type: string }) => {
    if (!canWriteNode(node.id) || isTrash) return
    setDraggedNode(node)
    e.dataTransfer.setData('text/plain', String(node.id))
    e.dataTransfer.effectAllowed = 'move'
  }

  const endDrag = () => {
    setDraggedNode(null)
    setDropTargetKey(null)
  }

  const canDropOnFolder = (folderId: number | null) => {
    if (!draggedNode || isTrash) return false
    if (draggedNode.id === folderId) return false
    if (folderId === parentId) return false
    return folderId === null ? canWriteProject : canWriteNode(folderId)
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

  const isExternalFileDrag = (e: React.DragEvent) =>
    !draggedNode && canWrite && !isTrash && Array.from(e.dataTransfer.types).includes('Files')

  const handleExternalDragEnter = (e: React.DragEvent) => {
    if (!isExternalFileDrag(e)) return
    e.preventDefault()
    dragDepthRef.current += 1
    setExternalDragOver(true)
  }

  const handleExternalDragOver = (e: React.DragEvent) => {
    if (!isExternalFileDrag(e)) return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'copy'
  }

  const handleExternalDragLeave = (e: React.DragEvent) => {
    if (!isExternalFileDrag(e)) return
    e.preventDefault()
    dragDepthRef.current = Math.max(0, dragDepthRef.current - 1)
    if (dragDepthRef.current === 0) setExternalDragOver(false)
  }

  const handleExternalDrop = (e: React.DragEvent) => {
    if (!isExternalFileDrag(e)) return
    e.preventDefault()
    dragDepthRef.current = 0
    setExternalDragOver(false)
    onFilesPicked(e.dataTransfer.files)
  }

  const submitCreateFolder = () => {
    const trimmed = folderName.trim()
    if (!trimmed) {
      setFolderError('Введите название папки')
      return
    }
    setFolderError(null)
    createFolder.mutate(trimmed)
  }

  const submitRename = () => {
    if (!renameTarget) return
    const trimmed = renameTarget.name.trim()
    if (!trimmed) {
      setRenameError('Введите новое название')
      return
    }
    setRenameError(null)
    renameMutation.mutate({ id: renameTarget.id, name: trimmed })
  }

  const submitTag = () => {
    if (!tagsTarget) return
    const trimmed = tagInput.trim().replace(/^#/, '')
    if (!trimmed) {
      setTagError('Введите название тега')
      return
    }
    setTagError(null)
    addTag.mutate({ id: tagsTarget.id, tag: trimmed })
  }

  const resolveNodeMeta = (node: FileNode) => {
    const cached = queryClient.getQueryData<FileNodeDetails>(['node', node.id])
    const size = node.size ?? cached?.latest_snapshot?.size ?? null
    const activeLock = node.active_lock ?? cached?.active_lock ?? null
    const processingStatus = node.processing_status ?? cached?.processing_status ?? null
    return { size, activeLock, processingStatus }
  }

  if (initialFolderId) {
    if (entryFolderQuery.isLoading || (projectQuery.isLoading && !entryFolderQuery.data)) {
      return (
        <Box sx={{ p: 3 }}>
          <LoadingState />
        </Box>
      )
    }
    if (entryFolderQuery.isError) {
      const err = entryFolderQuery.error
      if (err instanceof ApiError && err.code === 'ACCESS_DENIED_REQUESTABLE') {
        const reqProjectId = typeof err.details?.project_id === 'number' ? err.details.project_id : projectId
        return (
          <AccessRequestCard
            resourceType="folder"
            projectId={reqProjectId}
            nodeId={initialFolderId}
            onRetryAccess={() => {
              void entryFolderQuery.refetch()
              void projectQuery.refetch()
            }}
          />
        )
      }
      if (err instanceof ApiError && err.code === 'FORBIDDEN') {
        return (
          <Box sx={{ p: 3 }}>
            <EmptyState
              icon={<LockOutlinedIcon sx={{ fontSize: 28 }} />}
              title="Нет доступа к папке"
              description="Эта папка находится в приватном проекте."
            />
          </Box>
        )
      }
      return (
        <Box sx={{ p: 3 }}>
          <ErrorState message={errorMessage(err)} onRetry={() => void entryFolderQuery.refetch()} />
        </Box>
      )
    }
    if (!entryFolderQuery.data) {
      return (
        <Box sx={{ p: 3 }}>
          <LoadingState />
        </Box>
      )
    }
  } else {
    if (projectQuery.isLoading) {
      return (
        <Box sx={{ p: 3 }}>
          <LoadingState />
        </Box>
      )
    }
    if (projectQuery.isError) {
      const err = projectQuery.error
      if (err instanceof ApiError && err.code === 'ACCESS_DENIED_REQUESTABLE') {
        return (
          <AccessRequestCard
            resourceType="project"
            projectId={projectId}
            onRetryAccess={() => void projectQuery.refetch()}
          />
        )
      }
      return (
        <Box sx={{ p: 3 }}>
          {accessDenied ? (
            <EmptyState
              icon={<LockOutlinedIcon sx={{ fontSize: 28 }} />}
              title="Нет доступа к проекту"
              description="Этот проект приватный. Попросите администратора проекта пригласить вас."
            />
          ) : (
            <ErrorState message={errorMessage(err)} onRetry={() => void projectQuery.refetch()} />
          )}
        </Box>
      )
    }
    if (!projectQuery.data) {
      return (
        <Box sx={{ p: 3 }}>
          <LoadingState />
        </Box>
      )
    }
  }

  const rootTitle = projectQuery.data?.name ?? entryFolderQuery.data?.name ?? ''
  const rowHeight = density === 'compact' ? 42 : 52
  const iconBoxSize = density === 'compact' ? 28 : 32
  const currentLocationLabel = crumbs.length === 1 ? rootTitle : crumbs[crumbs.length - 1].name

  return (
    <Box
      onDragEnter={handleExternalDragEnter}
      onDragOver={handleExternalDragOver}
      onDragLeave={handleExternalDragLeave}
      onDrop={handleExternalDrop}
      sx={{
        position: 'relative',
        display: 'flex',
        flexDirection: 'column',
        flex: 1,
        minHeight: 0,
        overflow: 'hidden',
      }}
    >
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
              <ButtonBase
                onClick={() => setSearchParams({})}
                sx={{
                  px: 1.5,
                  py: 0.55,
                  borderRadius: '18px',
                  fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                  fontSize: '1.22rem',
                  fontWeight: 500,
                  color: 'var(--md-on-surface-variant)',
                  '&:hover': { bgcolor: 'var(--md-surface-container)', color: 'var(--md-on-surface)' },
                }}
              >
                {rootTitle}
              </ButtonBase>
              <ChevronRightIcon sx={{ fontSize: 18, color: 'var(--md-on-surface-muted)' }} />
              <Typography
                sx={{
                  px: 1.25,
                  py: 0.55,
                  fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                  fontSize: '1.22rem',
                  fontWeight: 500,
                  color: 'var(--md-on-surface)',
                }}
              >
                Корзина
              </Typography>
            </>
          ) : (
            crumbs.map((crumb, i) => {
              const isCurrent = i === crumbs.length - 1
              const label = i === 0 ? (crumb.id === null ? rootTitle : crumb.name || rootTitle) : crumb.name
              const crumbDropKey = `crumb:${crumb.id ?? 'root'}`
              const isDropActive = dropTargetKey === crumbDropKey
              return (
                <Box key={`${crumb.id ?? 'root'}-${i}`} sx={{ display: 'flex', alignItems: 'center', gap: 0.25 }}>
                  {i > 0 && <ChevronRightIcon sx={{ fontSize: 18, color: 'var(--md-on-surface-muted)' }} />}
                  <ButtonBase
                    disabled={isCurrent}
                    onClick={() => {
                      if (isCurrent) return
                      if (crumb.id === null && initialFolderId) {
                        setSearchParams({}, { replace: true })
                      }
                      setCrumbs((prev) => prev.slice(0, i + 1))
                    }}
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
                      if (!isCurrent) handleDropOnTarget(e, crumb.id, i === 0 ? (crumb.id === null ? 'корень проекта' : rootTitle) : crumb.name)
                    }}
                    sx={{
                      border: isDropActive ? '1.5px dashed var(--md-primary)' : '1.5px solid transparent',
                      bgcolor: isDropActive ? 'var(--md-primary-container)' : 'transparent',
                      px: 1.5,
                      py: 0.5,
                      borderRadius: '18px',
                      fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                      fontSize: '1.22rem',
                      fontWeight: 500,
                      color: isDropActive
                        ? 'var(--md-on-primary-container)'
                        : isCurrent
                          ? 'var(--md-on-surface)'
                          : 'var(--md-on-surface-variant)',
                      cursor: isCurrent ? 'default' : 'pointer',
                      transition: 'background-color 140ms ease, border-color 140ms ease',
                      '&:hover': isCurrent
                        ? undefined
                        : { bgcolor: 'var(--md-surface-container)', color: 'var(--md-on-surface)' },
                    }}
                  >
                    {label}
                  </ButtonBase>
                </Box>
              )
            })
          )}
        </Box>

        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          {isTrash && canWriteProject && items.length > 0 && (
            <Button
              variant="outlined"
              color="error"
              startIcon={<DeleteSweepOutlinedIcon />}
              onClick={() => setEmptyTrashOpen(true)}
            >
              Очистить корзину
            </Button>
          )}
          {projectQuery.data && !isSharedFolderOnly && currentUser?.id !== projectQuery.data.owner_id && (
            <Tooltip title="Пожаловаться на проект">
              <IconButton
                onClick={() => {
                  projectReportMutation.reset()
                  setReportReason('spam')
                  setReportOpen(true)
                }}
                aria-label="Пожаловаться на проект"
              >
                <FlagOutlinedIcon fontSize="small" />
              </IconButton>
            </Tooltip>
          )}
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
                  setFolderError(null)
                  setFolderDialogOpen(true)
                }}
              >
                Папка
              </Button>
              <Button
                variant="contained"
                startIcon={<UploadFileOutlinedIcon />}
                onClick={() => fileInputRef.current?.click()}
              >
                Загрузить
              </Button>
            </>
          )}
        </Box>
      </Box>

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
          <Box
            ref={chipsGlideRef}
            sx={{ position: 'relative', display: 'flex', alignItems: 'center', gap: 0.75, flexWrap: 'wrap' }}
          >
            {(
              [
                { id: 'all', label: 'Все типы' },
                { id: 'document', label: 'Документы' },
                { id: 'image', label: 'Изображения' },
              ] as const
            ).map((chip) => {
              const active = kindFilter === chip.id
              return (
                <ButtonBase
                  key={chip.id}
                  data-glide-active={active ? 'true' : undefined}
                  onClick={() => setKindFilter(chip.id)}
                  sx={{
                    position: 'relative',
                    zIndex: 1,
                    height: 32,
                    px: 1.75,
                    borderRadius: '10px',
                    border: '1px solid',
                    borderColor: active ? 'transparent' : 'var(--md-outline-variant)',
                    bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                    color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                    fontSize: '0.8125rem',
                    fontWeight: 500,
                    transition:
                      'color 160ms ease, background-color 160ms ease, border-color 160ms ease, border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
                    '&:hover': {
                      bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                    },
                    '&:active': { borderRadius: '6px' },
                  }}
                >
                  {chip.label}
                </ButtonBase>
              )
            })}
          </Box>

          <Box
            ref={viewGlideRef}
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
                { id: 'list', label: 'Список', icon: <ViewListOutlinedIcon sx={{ fontSize: 18 }} /> },
                { id: 'grid', label: 'Плитка', icon: <ViewModuleOutlinedIcon sx={{ fontSize: 18 }} /> },
              ] as const
            ).map((opt) => {
              const active = view === opt.id
              return (
                <Tooltip key={opt.id} title={opt.label}>
                  <ButtonBase
                    data-glide-active={active ? 'true' : undefined}
                    onClick={() => setView(opt.id)}
                    aria-label={opt.label}
                    sx={{
                      position: 'relative',
                      zIndex: 1,
                      width: 36,
                      height: 30,
                      borderRadius: '15px',
                      bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                      color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                      display: 'grid',
                      placeItems: 'center',
                      transition: 'color 160ms ease, background-color 160ms ease',
                    }}
                  >
                    {opt.icon}
                  </ButtonBase>
                </Tooltip>
              )
            })}
          </Box>
        </Box>
      )}

      <Box ref={listContainerRef} sx={{ flex: 1, overflowY: 'auto', minHeight: 0 }}>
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
              icon={<DriveFolderUploadOutlinedIcon sx={{ fontSize: 28 }} />}
              title="Здесь пока пусто"
              description={
                canWrite
                  ? 'Перетащите файлы сюда, загрузите с диска или создайте новую папку.'
                  : 'В этой папке ещё нет файлов.'
              }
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
            <EmptyState icon={<FolderOffOutlinedIcon sx={{ fontSize: 28 }} />} title="Корзина пуста" />
          </Box>
        )}

        {items.length > 0 && !isTrash && view === 'list' && (
          <Table stickyHeader sx={{ tableLayout: 'fixed', width: '100%' }}>
            <colgroup>
              <col />
              <col style={{ width: 172 }} />
              <col style={{ width: 138 }} />
              <col style={{ width: 96 }} />
              <col style={{ width: 158 }} />
            </colgroup>
            <TableHead>
              <TableRow>
                <TableCell sx={{ px: '22px', py: '10px' }}>Название</TableCell>
                <TableCell sx={{ px: '14px', py: '10px' }}>Статус</TableCell>
                <TableCell sx={{ px: '14px', py: '10px' }}>Изменён</TableCell>
                <TableCell sx={{ px: '14px', py: '10px' }}>Размер</TableCell>
                <TableCell sx={{ px: '14px', py: '10px' }} align="right" />
              </TableRow>
            </TableHead>
            <TableBody>
              {items.map((node) => {
                const selected = selectedNodeId === node.id
                const nodeDropKey = `folder:${node.id}`
                const isDropOver = node.node_type === 'folder' && dropTargetKey === nodeDropKey
                const isDragging = draggedNode?.id === node.id
                const { size, activeLock, processingStatus } = resolveNodeMeta(node)
                return (
                  <TableRow
                    key={node.id}
                    data-node-id={node.id}
                    hover
                    selected={selected}
                    draggable={canWriteNode(node.id)}
                    onMouseDown={(e) => {
                      if (e.detail > 1) e.preventDefault()
                    }}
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
                    onContextMenu={(e) =>
                      handleContextMenu(e, { id: node.id, name: node.name, node_type: node.node_type })
                    }
                    sx={{
                      cursor: 'pointer',
                      userSelect: 'none',
                      height: rowHeight,
                      opacity: isDragging ? 0.45 : 1,
                      bgcolor: isDropOver ? 'var(--md-primary-container) !important' : undefined,
                      outline: isDropOver ? '2px dashed var(--md-primary)' : 'none',
                      outlineOffset: -2,
                      '& td': { py: 0, height: rowHeight },
                      '& .tray-hover': { opacity: selected ? 1 : 0, transition: 'opacity 120ms ease' },
                      '&:hover .tray-hover': { opacity: 1 },
                    }}
                    onClick={() => handleSelectNode(node.id)}
                    onDoubleClick={() => openNode(node)}
                  >
                    <TableCell sx={{ px: '22px' }}>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5, minWidth: 0 }}>
                        <Box
                          sx={{
                            width: iconBoxSize,
                            height: iconBoxSize,
                            borderRadius: '10px',
                            bgcolor:
                              node.node_type === 'folder'
                                ? 'var(--md-primary-container)'
                                : node.file_kind === 'image'
                                  ? 'var(--md-tertiary-container)'
                                  : 'var(--md-secondary-container)',
                            display: 'grid',
                            placeItems: 'center',
                            flexShrink: 0,
                          }}
                        >
                          <FileIcon
                            node={node}
                            size={density === 'compact' ? 16 : 18}
                            color={
                              node.node_type === 'folder'
                                ? 'var(--md-on-primary-container)'
                                : node.file_kind === 'image'
                                  ? 'var(--md-on-tertiary-container)'
                                  : 'var(--md-on-secondary-container)'
                            }
                          />
                        </Box>
                        <Typography variant="body2" fontWeight={500} noWrap sx={{ minWidth: 0 }}>
                          {node.name}
                        </Typography>
                      </Box>
                    </TableCell>
                    <TableCell sx={{ px: '14px' }}>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexWrap: 'nowrap', overflow: 'hidden' }}>
                        {activeLock && (
                          <Tooltip
                            title={`Заблокирован @${activeLock.locked_by_username ?? activeLock.locked_by}`}
                          >
                            <Box
                              component="span"
                              sx={{
                                display: 'inline-flex',
                                alignItems: 'center',
                                gap: '4px',
                                px: '8px',
                                py: '2.5px',
                                borderRadius: '9999px',
                                bgcolor: 'var(--md-warn-container)',
                                color: 'var(--md-on-warn-container)',
                                fontSize: '0.72rem',
                                fontWeight: 500,
                                flexShrink: 0,
                              }}
                            >
                              <LockOutlinedIcon sx={{ fontSize: 13 }} />
                            </Box>
                          </Tooltip>
                        )}
                        {node.node_type === 'file' && (
                          <M3WorkerStatusBadge status={processingStatus} compact />
                        )}
                      </Box>
                    </TableCell>
                    <TableCell sx={{ px: '14px' }}>
                      <Tooltip title={formatDateTime(node.updated_at)} placement="top-start">
                        <Typography
                          variant="body2"
                          sx={{
                            color: 'var(--md-on-surface-variant)',
                            fontVariantNumeric: 'tabular-nums',
                          }}
                          noWrap
                        >
                          {formatRelative(node.updated_at)}
                        </Typography>
                      </Tooltip>
                    </TableCell>
                    <TableCell sx={{ px: '14px' }}>
                      <Typography
                        variant="body2"
                        sx={{
                          color: 'var(--md-on-surface-variant)',
                          fontVariantNumeric: 'tabular-nums',
                        }}
                        noWrap
                      >
                        {node.node_type === 'folder' ? '−' : formatBytes(size)}
                      </Typography>
                    </TableCell>
                    <TableCell sx={{ px: '14px' }} align="right">
                      <Box sx={{ display: 'inline-flex', alignItems: 'center', justifyContent: 'flex-end', gap: 0.25 }}>
                        <Box className="tray-hover" sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.25 }}>
                          <Tooltip title="Поделиться">
                            <IconButton
                              size="small"
                              aria-label="Поделиться"
                              onClick={(e) => {
                                e.stopPropagation()
                                selectNode(node.id, projectId)
                                setShareTarget({ id: node.id, name: node.name, node_type: node.node_type })
                              }}
                              sx={{ width: 32, height: 32 }}
                            >
                              <PersonAddAlt1OutlinedIcon sx={{ fontSize: 17 }} />
                            </IconButton>
                          </Tooltip>
                          {node.node_type === 'file' && (
                            <Tooltip title="Скачать">
                              <IconButton
                                size="small"
                                aria-label="Скачать"
                                onClick={(e) => {
                                  e.stopPropagation()
                                  quickDownload.mutate(node.id)
                                }}
                                sx={{ width: 32, height: 32 }}
                              >
                                <DownloadOutlinedIcon sx={{ fontSize: 17 }} />
                              </IconButton>
                            </Tooltip>
                          )}
                          {canWriteNode(node.id) && (
                            <Tooltip title="Переименовать">
                              <IconButton
                                size="small"
                                aria-label="Переименовать"
                                onClick={(e) => {
                                  e.stopPropagation()
                                  setRenameError(null)
                                  setRenameTarget({ id: node.id, name: node.name })
                                }}
                                sx={{ width: 32, height: 32 }}
                              >
                                <EditOutlinedIcon sx={{ fontSize: 17 }} />
                              </IconButton>
                            </Tooltip>
                          )}
                        </Box>
                        <Tooltip title="Ещё">
                          <IconButton
                            size="small"
                            aria-label="Ещё"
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
                        </Tooltip>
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
              const { size, activeLock, processingStatus } = resolveNodeMeta(node)
              return (
                <Box
                  key={node.id}
                  data-node-id={node.id}
                  draggable={canWriteNode(node.id)}
                  onMouseDown={(e) => {
                    if (e.detail > 1) e.preventDefault()
                  }}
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
                  onContextMenu={(e) =>
                    handleContextMenu(e, { id: node.id, name: node.name, node_type: node.node_type })
                  }
                  onClick={() => handleSelectNode(node.id)}
                  onDoubleClick={() => openNode(node)}
                  sx={{
                    p: '12px',
                    borderRadius: '16px',
                    cursor: 'pointer',
                    userSelect: 'none',
                    opacity: isDragging ? 0.45 : 1,
                    bgcolor: isDropOver
                      ? 'var(--md-primary-container)'
                      : selected
                        ? 'var(--md-secondary-container)'
                        : 'var(--md-surface-container-low)',
                    border: '1px solid',
                    borderColor: isDropOver
                      ? 'var(--md-primary)'
                      : selected
                        ? 'transparent'
                        : 'var(--md-outline-variant)',
                    outline: isDropOver ? '2px dashed var(--md-primary)' : 'none',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: '10px',
                    transition: 'background-color 140ms ease, border-color 140ms ease',
                    '&:hover': {
                      bgcolor: isDropOver
                        ? 'var(--md-primary-container)'
                        : selected
                          ? 'var(--md-secondary-container)'
                          : 'var(--md-surface-container)',
                    },
                  }}
                >
                  <Box
                    sx={{
                      position: 'relative',
                      aspectRatio: '16 / 10',
                      borderRadius: '12px',
                      bgcolor: 'var(--md-surface)',
                      border: '1px solid var(--md-outline-variant)',
                      display: 'grid',
                      placeItems: 'center',
                      overflow: 'hidden',
                    }}
                  >
                    <GridNodePreview node={node} />
                    {(activeLock || (node.node_type === 'file' && processingStatus)) && (
                      <Box
                        sx={{
                          position: 'absolute',
                          top: 8,
                          left: 8,
                          right: 8,
                          display: 'flex',
                          alignItems: 'center',
                          gap: 0.6,
                          flexWrap: 'wrap',
                          pointerEvents: 'none',
                          '& > *': { pointerEvents: 'auto' },
                        }}
                      >
                        {activeLock && (
                          <Tooltip
                            title={`Заблокирован @${activeLock.locked_by_username ?? activeLock.locked_by}`}
                          >
                            <Box
                              component="span"
                              sx={{
                                px: '8px',
                                py: '2.5px',
                                borderRadius: '9999px',
                                bgcolor: 'var(--md-warn-container)',
                                color: 'var(--md-on-warn-container)',
                                fontSize: '0.7rem',
                                fontWeight: 600,
                                display: 'inline-flex',
                                alignItems: 'center',
                                gap: '4px',
                              }}
                            >
                              <LockOutlinedIcon sx={{ fontSize: 12 }} />
                              <span>Блок</span>
                            </Box>
                          </Tooltip>
                        )}
                        {node.node_type === 'file' && (
                          <M3WorkerStatusBadge status={processingStatus} compact />
                        )}
                      </Box>
                    )}
                  </Box>
                  <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                    <Box sx={{ minWidth: 0 }}>
                      <Typography sx={{ fontSize: '0.845rem', fontWeight: 500 }} noWrap title={node.name}>
                        {node.name}
                      </Typography>
                      <Typography sx={{ fontSize: '0.75rem', color: 'var(--md-on-surface-variant)' }} noWrap>
                        {formatRelative(node.updated_at)}
                        {node.node_type === 'file' && size !== null ? ` · ${formatBytes(size)}` : ''}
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
              <Box
                key={node.id}
                sx={{
                  px: 2,
                  py: 1.25,
                  borderRadius: '14px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 1.5,
                  flexWrap: 'wrap',
                }}
              >
                <FileIcon node={node} size={22} />
                <Box sx={{ flex: 1, minWidth: 160 }}>
                  <Typography sx={{ fontSize: '0.875rem', fontWeight: 500 }} noWrap>
                    {node.name}
                  </Typography>
                  <Typography sx={{ fontSize: '0.75rem', color: 'var(--md-on-surface-variant)' }}>
                    Удалён {formatDateTime(node.trashed_at)}
                  </Typography>
                </Box>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<RestoreIcon />}
                    onClick={() => restoreMutation.mutate(node.id)}
                  >
                    Восстановить
                  </Button>
                  <Button
                    size="small"
                    color="error"
                    startIcon={<DeleteOutlinedIcon />}
                    onClick={() => setDeleteForeverTarget({ id: node.id, name: node.name })}
                  >
                    Удалить навсегда
                  </Button>
                </Box>
              </Box>
            ))}
          </List>
        )}
      </Box>

      {externalDragOver && (
        <Box
          sx={{
            position: 'absolute',
            inset: 12,
            zIndex: 30,
            borderRadius: '20px',
            bgcolor: 'color-mix(in srgb, var(--md-primary) 10%, var(--md-surface))',
            border: '2px dashed var(--md-primary)',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            gap: 1.25,
            pointerEvents: 'none',
          }}
        >
          <Box
            sx={{
              width: 56,
              height: 56,
              borderRadius: '18px',
              bgcolor: 'var(--md-primary-container)',
              color: 'var(--md-on-primary-container)',
              display: 'grid',
              placeItems: 'center',
            }}
          >
            <CloudUploadOutlinedIcon sx={{ fontSize: 28 }} />
          </Box>
          <Typography sx={{ fontSize: '1rem', fontWeight: 600, color: 'var(--md-on-surface)' }}>
            Отпустите файлы для загрузки
          </Typography>
          <Typography sx={{ fontSize: '0.825rem', color: 'var(--md-on-surface-variant)' }}>
            Папка назначения: {currentLocationLabel}
          </Typography>
        </Box>
      )}

      <input ref={fileInputRef} type="file" multiple hidden onChange={(e) => onFilesPicked(e.target.files)} />

      <UploadManager
        projectId={projectId}
        parentId={parentId}
        items={uploads}
        onItemsChange={setUploads}
        onCompleted={invalidate}
      />

      <Dialog
        open={folderDialogOpen}
        onClose={() => {
          setFolderDialogOpen(false)
          setFolderError(null)
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Новая папка</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          {createFolder.isError && (
            <Alert severity="error" sx={{ mb: 1.5 }}>
              {errorMessage(createFolder.error)}
            </Alert>
          )}
          <TextField
            autoFocus
            fullWidth
            label="Название папки"
            value={folderName}
            onChange={(e) => {
              setFolderName(e.target.value)
              if (folderError) setFolderError(null)
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                submitCreateFolder()
              }
            }}
            error={Boolean(folderError)}
            helperText={folderError ?? undefined}
            sx={{ mt: 0.5 }}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button
            onClick={() => {
              setFolderDialogOpen(false)
              setFolderError(null)
            }}
            color="inherit"
          >
            Отмена
          </Button>
          <Button variant="contained" disabled={createFolder.isPending} onClick={submitCreateFolder}>
            Создать
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog
        open={Boolean(renameTarget)}
        onClose={() => {
          setRenameTarget(null)
          setRenameError(null)
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Переименовать</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          {renameMutation.isError && (
            <Alert severity="error" sx={{ mb: 1.5 }}>
              {errorMessage(renameMutation.error)}
            </Alert>
          )}
          <TextField
            autoFocus
            fullWidth
            label="Новое название"
            value={renameTarget?.name ?? ''}
            onChange={(e) => {
              setRenameTarget((t) => (t ? { ...t, name: e.target.value } : t))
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
            sx={{ mt: 0.5 }}
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button
            onClick={() => {
              setRenameTarget(null)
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

      <NodeShareDialog
        open={Boolean(shareTarget)}
        onClose={() => setShareTarget(null)}
        projectId={projectId}
        projectType={projectQuery.data?.project_type}
        node={shareTarget}
        canManageAccess={isProjectAdmin}
      />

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
        {!isTrash && menu && (
          <MenuItem
            onClick={() => {
              selectNode(menu.node.id, projectId)
              setShareTarget(menu.node)
              setMenu(null)
            }}
          >
            <PersonAddAlt1OutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Доступ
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
        {menu && canWriteNode(menu.node.id) && !isTrash && (
          <MenuItem
            onClick={() => {
              setMoveTarget(menu.node)
              setMenu(null)
            }}
          >
            <DriveFileMoveOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Переместить
          </MenuItem>
        )}
        {menu && canWriteNode(menu.node.id) && (
          <MenuItem
            onClick={() => {
              setRenameError(null)
              setRenameTarget({ id: menu.node.id, name: menu.node.name })
              setMenu(null)
            }}
          >
            <EditOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Переименовать
          </MenuItem>
        )}
        {menu && canWriteNode(menu.node.id) && (
          <MenuItem
            onClick={() => {
              setTagsTarget({ id: menu.node.id, name: menu.node.name })
              setTagInput('')
              setTagError(null)
              setMenu(null)
            }}
          >
            <LabelOutlinedIcon fontSize="small" sx={{ mr: 1.25 }} /> Теги
          </MenuItem>
        )}
        {menu && canWriteNode(menu.node.id) && (
          <MenuItem
            onClick={() => {
              trashMutation.mutate({ id: menu.node.id, name: menu.node.name })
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
          rootParentId={isSharedFolderOnly ? initialFolderId : null}
          canWriteRoot={canWriteProject}
          projectName={rootTitle}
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
          setTagError(null)
          invalidate()
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Теги — {tagsTarget?.name}</DialogTitle>
        <DialogContent sx={{ pt: '12px !important' }}>
          <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1, mb: 2 }}>
            <TextField
              size="small"
              fullWidth
              label="Название тега"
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
            <Button variant="contained" disabled={addTag.isPending} onClick={submitTag} sx={{ flexShrink: 0 }}>
              Добавить
            </Button>
          </Box>
          <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75 }}>
            {(nodeDetailsQuery.data?.user_tags ?? []).map((t) => (
              <Chip
                key={t.tag}
                label={`#${t.tag}`}
                size="small"
                onDelete={() => tagsTarget && removeTag.mutate({ id: tagsTarget.id, tag: t.tag })}
              />
            ))}
            {nodeDetailsQuery.data && nodeDetailsQuery.data.user_tags.length === 0 && (
              <Typography variant="body2" color="text.secondary">
                Тегов нет
              </Typography>
            )}
          </Box>
        </DialogContent>
      </Dialog>

      <Dialog
        open={reportOpen}
        onClose={() => {
          setReportOpen(false)
          projectReportMutation.reset()
        }}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>Пожаловаться на проект</DialogTitle>
        <DialogContent sx={{ pt: '12px !important', display: 'flex', flexDirection: 'column', gap: 2 }}>
          {projectReportMutation.isError && <Alert severity="error">{errorMessage(projectReportMutation.error)}</Alert>}
          <TextField
            select
            label="Причина"
            value={reportReason}
            onChange={(e) => setReportReason(e.target.value as ReasonType)}
          >
            {REPORT_REASONS.map((r) => (
              <MenuItem key={r} value={r}>
                {REASON_LABELS[r]}
              </MenuItem>
            ))}
          </TextField>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2.5 }}>
          <Button
            onClick={() => {
              setReportOpen(false)
              projectReportMutation.reset()
            }}
            color="inherit"
          >
            Отмена
          </Button>
          <Button
            variant="contained"
            color="error"
            disabled={projectReportMutation.isPending}
            onClick={() => projectReportMutation.mutate()}
          >
            Отправить
          </Button>
        </DialogActions>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteForeverTarget)}
        title="Удалить навсегда?"
        description={`«${deleteForeverTarget?.name ?? ''}» будет удалён без возможности восстановления.`}
        confirmLabel="Удалить навсегда"
        busy={deleteForever.isPending}
        onConfirm={() => deleteForeverTarget && deleteForever.mutate(deleteForeverTarget.id)}
        onClose={() => setDeleteForeverTarget(null)}
      />

      <ConfirmDialog
        open={emptyTrashOpen}
        title="Очистить корзину?"
        description={`Все объекты в корзине (${items.length}) будут удалены безвозвратно.`}
        confirmLabel="Очистить"
        busy={emptyTrash.isPending}
        onConfirm={() => emptyTrash.mutate(items.map((i) => i.id))}
        onClose={() => setEmptyTrashOpen(false)}
      />
    </Box>
  )
}

function MoveNodeDialog({
  projectId,
  rootParentId,
  canWriteRoot,
  projectName,
  currentParentId,
  node,
  busy,
  onClose,
  onMove,
}: {
  projectId: number
  rootParentId: number | null
  canWriteRoot: boolean
  projectName: string
  currentParentId: number | null
  node: { id: number; name: string; node_type: string }
  busy: boolean
  onClose: () => void
  onMove: (targetParentId: number | null, targetLabel: string) => void
}) {
  const [path, setPath] = useState<Crumb[]>([{ id: rootParentId, name: projectName }])
  const browseFolderId = path[path.length - 1].id
  const browseLabel = path.length === 1 ? (rootParentId === null ? 'корень проекта' : projectName) : path[path.length - 1].name

  const foldersQuery = useQuery({
    queryKey: ['move-folders', projectId, browseFolderId],
    queryFn: () => nodesApi.listChildren(projectId, browseFolderId),
  })

  const subfolders = (foldersQuery.data ?? []).filter(
    (item) => item.node_type === 'folder' && item.id !== node.id,
  )

  const isSameLocation = browseFolderId === currentParentId
  const cannotDropHere = browseFolderId === null && !canWriteRoot

  return (
    <Dialog open onClose={onClose} maxWidth="xs" fullWidth>
      <DialogTitle>Переместить «{node.name}»</DialogTitle>
      <DialogContent sx={{ pt: '8px !important' }}>
        <Box sx={{ display: 'flex', alignItems: 'center', flexWrap: 'wrap', gap: 0.25, mb: 1.5 }}>
          {path.map((crumb, i) => {
            const isLast = i === path.length - 1
            return (
              <Box key={`${crumb.id ?? 'root'}-${i}`} sx={{ display: 'flex', alignItems: 'center', gap: 0.25 }}>
                {i > 0 && <ChevronRightIcon sx={{ fontSize: 16, color: 'var(--md-on-surface-muted)' }} />}
                <ButtonBase
                  disabled={isLast}
                  onClick={() => !isLast && setPath((prev) => prev.slice(0, i + 1))}
                  sx={{
                    px: 1,
                    py: 0.4,
                    borderRadius: '14px',
                    fontSize: '0.84rem',
                    fontWeight: isLast ? 600 : 500,
                    color: isLast ? 'var(--md-on-surface)' : 'var(--md-on-surface-variant)',
                    cursor: isLast ? 'default' : 'pointer',
                    '&:hover': isLast ? undefined : { bgcolor: 'var(--md-surface-container)' },
                  }}
                >
                  {i === 0 ? (rootParentId === null ? 'Корень проекта' : projectName) : crumb.name}
                </ButtonBase>
              </Box>
            )
          })}
        </Box>

        <Box
          sx={{
            borderRadius: '14px',
            bgcolor: 'var(--md-surface-dim)',
            border: '1px solid var(--md-outline-variant)',
            minHeight: 160,
            maxHeight: 280,
            overflowY: 'auto',
            p: 1,
          }}
        >
          {foldersQuery.isLoading ? (
            <Box sx={{ py: 5, display: 'grid', placeItems: 'center' }}>
              <M3MorphLoader size={22} contained />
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
                    <FolderOutlinedIcon sx={{ fontSize: 20, color: 'var(--md-primary)' }} />
                  </ListItemIcon>
                  <ListItemText primary={folder.name} primaryTypographyProps={{ variant: 'body2', noWrap: true }} />
                  <ChevronRightIcon sx={{ fontSize: 18, color: 'var(--md-on-surface-muted)' }} />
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
          disabled={isSameLocation || cannotDropHere || busy}
          onClick={() => onMove(browseFolderId, browseLabel)}
        >
          Переместить сюда
        </Button>
      </DialogActions>
    </Dialog>
  )
}
