import { Box } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import DescriptionIcon from '@mui/icons-material/Description'
import ImageOutlinedIcon from '@mui/icons-material/ImageOutlined'
import InsertDriveFileOutlinedIcon from '@mui/icons-material/InsertDriveFileOutlined'
import PictureAsPdfOutlinedIcon from '@mui/icons-material/PictureAsPdfOutlined'
import TableChartOutlinedIcon from '@mui/icons-material/TableChartOutlined'
import CodeOutlinedIcon from '@mui/icons-material/CodeOutlined'
import ArchiveOutlinedIcon from '@mui/icons-material/ArchiveOutlined'
import AudioFileOutlinedIcon from '@mui/icons-material/AudioFileOutlined'
import MovieOutlinedIcon from '@mui/icons-material/MovieOutlined'
import FolderIcon from '@mui/icons-material/Folder'
import type { ReactNode } from 'react'
import type { FileKind, FileNode } from '@/shared/api/types'

export function FileIcon({
  node,
  size = 26,
  color,
}: {
  node: Pick<FileNode, 'node_type' | 'file_kind' | 'name'>
  size?: number
  color?: string
}): ReactNode {
  const theme = useTheme()

  const resolvedColor =
    color ??
    (node.node_type === 'folder'
      ? theme.palette.primary.main
      : node.file_kind === 'image'
        ? theme.palette.secondary.main
        : node.file_kind === 'document'
          ? theme.palette.primary.main
          : theme.palette.text.secondary)

  const props = { sx: { fontSize: size, color: resolvedColor } }
  if (node.node_type === 'folder') return <FolderIcon {...props} />
  const name = node.name.toLowerCase()
  const ext = name.includes('.') ? name.split('.').pop()! : ''
  if (ext === 'pdf') return <PictureAsPdfOutlinedIcon {...props} />
  if (['xlsx', 'xls', 'csv', 'ods'].includes(ext)) return <TableChartOutlinedIcon {...props} />
  if (['doc', 'docx', 'odt', 'rtf', 'txt', 'md', 'typ'].includes(ext)) return <DescriptionIcon {...props} />
  if (['js', 'ts', 'go', 'py', 'rs', 'java', 'c', 'cpp', 'html', 'css', 'json', 'yaml', 'yml', 'sql'].includes(ext))
    return <CodeOutlinedIcon {...props} />
  if (['zip', 'rar', '7z', 'tar', 'gz'].includes(ext)) return <ArchiveOutlinedIcon {...props} />
  if (['mp3', 'wav', 'flac', 'ogg', 'm4a'].includes(ext)) return <AudioFileOutlinedIcon {...props} />
  if (['mp4', 'mkv', 'avi', 'mov', 'webm'].includes(ext)) return <MovieOutlinedIcon {...props} />
  if (node.file_kind === 'image' || ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'bmp'].includes(ext))
    return <ImageOutlinedIcon {...props} />
  return <InsertDriveFileOutlinedIcon {...props} />
}

export function FileThumb({ node }: { node: Pick<FileNode, 'node_type' | 'file_kind' | 'name'> }) {
  return (
    <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <FileIcon node={node} size={44} />
    </Box>
  )
}

export function kindColor(kind?: FileKind | null, nodeType?: string): string {
  if (nodeType === 'folder') return 'primary.main'
  if (kind === 'image') return 'secondary.main'
  if (kind === 'document') return 'primary.main'
  return 'text.secondary'
}
