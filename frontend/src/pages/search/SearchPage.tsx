import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Box, Button, Chip, TextField, Typography } from '@mui/material'
import { useTheme } from '@mui/material/styles'
import SearchIcon from '@mui/icons-material/Search'
import TuneIcon from '@mui/icons-material/Tune'
import { useNavigate, useSearchParams } from 'react-router'
import { searchApi } from '@/shared/api/endpoints'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { FileIcon } from '@/shared/ui/FileIcon'
import { highlight } from '@/shared/lib/highlight'
import { KIND_LABELS } from '@/shared/lib/labels'
import { useUiStore } from '@/app/store/ui'
import { getSurfaceTokens } from '@/app/theme'
import type { FileKind, SearchResult } from '@/shared/api/types'

const KINDS: Array<FileKind | ''> = ['', 'document', 'image', 'other']

export default function SearchPage() {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)
  const [params, setParams] = useSearchParams()
  const navigate = useNavigate()
  const selectedNodeId = useUiStore((st) => st.selectedNodeId)
  const selectNode = useUiStore((st) => st.selectNode)

  const activeQ = params.get('q') ?? ''
  const [fileKind, setFileKind] = useState(params.get('file_kind') ?? '')
  const [tags, setTags] = useState(params.get('tags') ?? '')
  const [takenFrom, setTakenFrom] = useState(params.get('taken_from') ?? '')
  const [takenTo, setTakenTo] = useState(params.get('taken_to') ?? '')
  const [showFilters, setShowFilters] = useState(
    Boolean(params.get('tags') || params.get('taken_from') || params.get('taken_to')),
  )

  useEffect(() => {
    const next: Record<string, string> = {}
    if (activeQ.trim()) next.q = activeQ.trim()
    if (fileKind) next.file_kind = fileKind
    if (tags.trim()) next.tags = tags.trim()
    if (takenFrom) next.taken_from = takenFrom
    if (takenTo) next.taken_to = takenTo
    setParams(next, { replace: true })
  }, [activeQ, fileKind, tags, takenFrom, takenTo, setParams])

  const hasFilters = Boolean(activeQ || fileKind || tags.trim() || takenFrom || takenTo)

  const searchQuery = useQuery({
    queryKey: ['search', activeQ, fileKind, tags.trim(), takenFrom, takenTo],
    queryFn: () =>
      searchApi.search({
        q: activeQ || undefined,
        file_kind: fileKind || undefined,
        tags: tags.trim() ? tags.split(',').map((t) => t.trim()).filter(Boolean) : undefined,
        taken_from: takenFrom || undefined,
        taken_to: takenTo || undefined,
        limit: 50,
      }),
    enabled: hasFilters,
  })

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 2, mb: 2, flexWrap: 'wrap' }}>
        <Typography variant="h5">
          {activeQ ? `Результаты поиска: ${activeQ}` : 'Поиск по содержимому'}
        </Typography>
        <Button
          variant={showFilters ? 'contained' : 'outlined'}
          size="small"
          startIcon={<TuneIcon fontSize="small" />}
          onClick={() => setShowFilters((v) => !v)}
        >
          Доп. фильтры
        </Button>
      </Box>

      <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexWrap: 'wrap', mb: 2 }}>
        {KINDS.map((k) => {
          const active = fileKind === k
          return (
            <Chip
              key={k || 'all'}
              size="small"
              label={k ? KIND_LABELS[k] : 'Все типы'}
              onClick={() => setFileKind(k)}
              sx={{
                height: 32,
                px: 0.75,
                borderRadius: '8px',
                border: '1px solid',
                borderColor: active ? 'transparent' : s.outline,
                bgcolor: active ? s.secondaryContainer : 'transparent',
                color: active ? s.onSecondaryContainer : 'text.secondary',
                '&:hover': { bgcolor: active ? s.secondaryContainer : s.surfaceContainer },
              }}
            />
          )
        })}
      </Box>

      {showFilters && (
        <Box
          sx={{
            p: 2,
            mb: 2.5,
            borderRadius: '16px',
            bgcolor: s.surfaceDim,
            display: 'flex',
            gap: 1.5,
            flexWrap: 'wrap',
          }}
        >
          <TextField
            size="small"
            label="Теги (через запятую)"
            value={tags}
            onChange={(e) => setTags(e.target.value)}
            sx={{ minWidth: 220, flex: 1 }}
          />
          <TextField
            size="small"
            type="date"
            label="Съёмка с"
            slotProps={{ inputLabel: { shrink: true } }}
            value={takenFrom}
            onChange={(e) => setTakenFrom(e.target.value)}
          />
          <TextField
            size="small"
            type="date"
            label="Съёмка по"
            slotProps={{ inputLabel: { shrink: true } }}
            value={takenTo}
            onChange={(e) => setTakenTo(e.target.value)}
          />
        </Box>
      )}

      {!hasFilters && (
        <EmptyState
          icon={<SearchIcon sx={{ fontSize: 56 }} />}
          title="Введите запрос в строке поиска сверху"
          description="Поиск работает по извлечённому тексту документов, автотегам и вашим тегам."
        />
      )}

      {searchQuery.isLoading && <LoadingState label="Ищем…" />}
      {searchQuery.isError && <ErrorState message={String(searchQuery.error)} onRetry={() => void searchQuery.refetch()} />}

      {searchQuery.data && searchQuery.data.length === 0 && hasFilters && (
        <EmptyState title="Ничего не найдено" description="Попробуйте изменить запрос или фильтры." />
      )}

      <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
        {(searchQuery.data ?? []).map((result) => (
          <ResultCard
            key={`${result.file_id}-${result.snapshot_id}`}
            result={result}
            query={activeQ}
            selected={selectedNodeId === result.file_id}
            onSelect={() => selectNode(result.file_id, result.project_id)}
            onOpen={() => navigate(`/files/${result.file_id}`)}
          />
        ))}
      </Box>
    </Box>
  )
}

function ResultCard({
  result,
  query,
  selected,
  onSelect,
  onOpen,
}: {
  result: SearchResult
  query: string
  selected: boolean
  onSelect: () => void
  onOpen: () => void
}) {
  const theme = useTheme()
  const s = getSurfaceTokens(theme.palette.mode)

  return (
    <Box
      onClick={onSelect}
      onDoubleClick={onOpen}
      sx={{
        p: 2,
        borderRadius: '16px',
        bgcolor: selected ? s.secondaryContainer : s.surfaceDim,
        display: 'flex',
        gap: 2,
        cursor: 'pointer',
        transition: 'background-color 0.12s ease',
        '&:hover': { bgcolor: selected ? s.secondaryContainer : s.surfaceContainer },
      }}
    >
      {result.preview_url ? (
        <Box
          component="img"
          src={result.preview_url}
          alt=""
          sx={{ width: 112, height: 76, borderRadius: '12px', objectFit: 'cover', flexShrink: 0 }}
        />
      ) : (
        <Box
          sx={{
            width: 112,
            height: 76,
            borderRadius: '12px',
            bgcolor: 'background.paper',
            display: 'grid',
            placeItems: 'center',
            flexShrink: 0,
          }}
        >
          <FileIcon node={{ name: result.file_name, node_type: 'file', file_kind: result.file_kind }} size={34} />
        </Box>
      )}
      <Box sx={{ minWidth: 0, flex: 1, userSelect: 'none' }}>
        <Typography fontWeight={600} noWrap>
          {result.file_name}
        </Typography>
        <Typography variant="caption" color="text.secondary">
          Проект #{result.project_id} · v{result.version}
          {result.taken_at ? ` · съёмка ${new Date(result.taken_at).toLocaleDateString('ru-RU')}` : ''}
        </Typography>
        {result.snippet_text && (
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.75 }} noWrap>
            {highlight(result.snippet_text, query)}
          </Typography>
        )}
        <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75, mt: 1 }}>
          {result.user_tags.slice(0, 4).map((t) => (
            <Chip key={`u-${t}`} size="small" label={`#${t}`} sx={{ borderRadius: 9999, bgcolor: 'background.paper' }} />
          ))}
          {result.auto_tags.slice(0, 4).map((t) => (
            <Chip
              key={`a-${t}`}
              size="small"
              label={t}
              sx={{ borderRadius: 9999, bgcolor: s.tertiaryContainer, color: s.onTertiaryContainer }}
            />
          ))}
        </Box>
      </Box>
    </Box>
  )
}
