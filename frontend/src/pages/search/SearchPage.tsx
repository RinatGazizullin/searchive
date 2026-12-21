import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Box, Button, ButtonBase, Chip, TextField, Typography } from '@mui/material'
import SearchIcon from '@mui/icons-material/Search'
import TuneOutlinedIcon from '@mui/icons-material/TuneOutlined'
import AutoAwesomeOutlinedIcon from '@mui/icons-material/AutoAwesomeOutlined'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { useNavigate, useSearchParams } from 'react-router'
import { searchApi } from '@/shared/api/endpoints'
import { EmptyState, ErrorState, LoadingState } from '@/shared/ui/states'
import { FileIcon } from '@/shared/ui/FileIcon'
import { useTabGlide } from '@/shared/ui/expressive'
import { highlight } from '@/shared/lib/highlight'
import { KIND_LABELS } from '@/shared/lib/labels'
import { useUiStore } from '@/app/store/ui'
import type { FileKind, SearchResult } from '@/shared/api/types'

const KINDS: Array<FileKind | ''> = ['', 'document', 'image', 'other']

export default function SearchPage() {
  const [params, setParams] = useSearchParams()
  const navigate = useNavigate()
  const selectedNodeId = useUiStore((st) => st.selectedNodeId)
  const selectNode = useUiStore((st) => st.selectNode)
  const searchFiltersOpen = useUiStore((st) => st.searchFiltersOpen)
  const setSearchFiltersOpen = useUiStore((st) => st.setSearchFiltersOpen)

  const activeQ = params.get('q') ?? ''
  const [fileKind, setFileKind] = useState(params.get('file_kind') ?? '')
  const [tags, setTags] = useState(params.get('tags') ?? '')
  const [takenFrom, setTakenFrom] = useState(params.get('taken_from') ?? '')
  const [takenTo, setTakenTo] = useState(params.get('taken_to') ?? '')

  const kindGlideRef = useTabGlide(fileKind || 'all', 'pill')

  useEffect(() => {
    if (params.get('tags') || params.get('taken_from') || params.get('taken_to')) {
      setSearchFiltersOpen(true)
    }
  }, [params, setSearchFiltersOpen])

  useEffect(() => {
    const next: Record<string, string> = {}
    if (activeQ.trim()) next.q = activeQ.trim()
    if (fileKind) next.file_kind = fileKind
    if (tags.trim()) next.tags = tags.trim()
    if (takenFrom) next.taken_from = takenFrom
    if (takenTo) next.taken_to = takenTo
    setParams(next, { replace: true })
  }, [activeQ, fileKind, tags, takenFrom, takenTo, setParams])

  const hasExtraFilters = Boolean(tags.trim() || takenFrom || takenTo)
  const hasFilters = Boolean(activeQ || fileKind || hasExtraFilters)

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

  const resetFilters = () => {
    setFileKind('')
    setTags('')
    setTakenFrom('')
    setTakenTo('')
  }

  return (
    <Box sx={{ maxWidth: 960, mx: 'auto' }}>
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 2,
          mb: 2,
          flexWrap: 'wrap',
        }}
      >
        <Box>
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: '1.35rem',
              fontWeight: 500,
              letterSpacing: '-0.02em',
            }}
          >
            {activeQ ? `Результаты: «${activeQ}»` : 'Поиск по содержимому'}
          </Typography>
          {searchQuery.data && hasFilters && (
            <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-muted)', mt: 0.25 }}>
              Найдено: {searchQuery.data.length}
            </Typography>
          )}
        </Box>
        <Button
          variant={searchFiltersOpen ? 'contained' : 'outlined'}
          size="small"
          startIcon={<TuneOutlinedIcon fontSize="small" />}
          onClick={() => setSearchFiltersOpen(!searchFiltersOpen)}
        >
          Фильтры EXIF и тегов
        </Button>
      </Box>

      <Box
        ref={kindGlideRef}
        sx={{ position: 'relative', display: 'flex', alignItems: 'center', gap: 0.75, flexWrap: 'wrap', mb: 2 }}
      >
        {KINDS.map((k) => {
          const active = fileKind === k
          return (
            <ButtonBase
              key={k || 'all'}
              data-glide-active={active ? 'true' : undefined}
              onClick={() => setFileKind(k)}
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
                transition: 'color 150ms ease, background-color 150ms ease, border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
                '&:hover': { bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)' },
                '&:active': { borderRadius: '6px' },
              }}
            >
              {k ? KIND_LABELS[k] : 'Все типы'}
            </ButtonBase>
          )
        })}
      </Box>

      {searchFiltersOpen && (
        <Box
          sx={{
            p: 2.25,
            mb: 2.5,
            borderRadius: '18px',
            bgcolor: 'var(--md-surface-container-low)',
            border: '1px solid var(--md-outline-variant)',
            display: 'flex',
            alignItems: 'center',
            gap: 1.5,
            flexWrap: 'wrap',
          }}
        >
          <TextField
            size="small"
            label="Теги (через запятую)"
            placeholder="отчёт, презентация"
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
          {(fileKind || hasExtraFilters) && (
            <Button
              size="small"
              color="inherit"
              startIcon={<CloseRoundedIcon sx={{ fontSize: 16 }} />}
              onClick={resetFilters}
            >
              Сбросить
            </Button>
          )}
        </Box>
      )}

      {!hasFilters && (
        <EmptyState
          icon={<SearchIcon sx={{ fontSize: 28 }} />}
          title="Введите запрос или задайте фильтры"
          description="Поиск работает по извлечённому тексту документов, автотегам, вашим тегам и дате съёмки EXIF."
        />
      )}

      {searchQuery.isLoading && <LoadingState label="Ищем…" />}
      {searchQuery.isError && (
        <ErrorState message={String(searchQuery.error)} onRetry={() => void searchQuery.refetch()} />
      )}

      {searchQuery.data && searchQuery.data.length === 0 && hasFilters && (
        <EmptyState title="Ничего не найдено" description="Попробуйте изменить запрос или ослабить фильтры." />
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
  return (
    <Box
      onClick={onSelect}
      onDoubleClick={onOpen}
      onMouseDown={(e) => {
        if (e.detail > 1) e.preventDefault()
      }}
      sx={{
        p: 2,
        borderRadius: '18px',
        bgcolor: selected ? 'var(--md-secondary-container)' : 'var(--md-surface-container-low)',
        border: '1px solid',
        borderColor: selected ? 'transparent' : 'var(--md-outline-variant)',
        display: 'flex',
        gap: 2,
        cursor: 'pointer',
        userSelect: 'none',
        transition: 'background-color 140ms ease, border-color 140ms ease',
        '&:hover': {
          bgcolor: selected ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
        },
      }}
    >
      {result.preview_url ? (
        <Box
          component="img"
          src={result.preview_url}
          alt=""
          sx={{
            width: 116,
            height: 78,
            borderRadius: '12px',
            objectFit: 'cover',
            flexShrink: 0,
            border: '1px solid var(--md-outline-variant)',
          }}
        />
      ) : (
        <Box
          sx={{
            width: 116,
            height: 78,
            borderRadius: '12px',
            bgcolor: 'var(--md-surface)',
            border: '1px solid var(--md-outline-variant)',
            display: 'grid',
            placeItems: 'center',
            flexShrink: 0,
          }}
        >
          <FileIcon node={{ name: result.file_name, node_type: 'file', file_kind: result.file_kind }} size={34} />
        </Box>
      )}
      <Box sx={{ minWidth: 0, flex: 1 }}>
        <Typography sx={{ fontSize: '0.92rem', fontWeight: 600 }} noWrap>
          {result.file_name}
        </Typography>
        <Typography sx={{ fontSize: '0.76rem', color: 'var(--md-on-surface-variant)' }}>
          Проект #{result.project_id} · v{result.version}
          {result.taken_at ? ` · съёмка ${new Date(result.taken_at).toLocaleDateString('ru-RU')}` : ''}
        </Typography>
        {result.snippet_text && (
          <Typography
            sx={{ fontSize: '0.82rem', color: 'var(--md-on-surface-variant)', mt: 0.75, lineHeight: 1.45 }}
            noWrap
          >
            {highlight(result.snippet_text, query)}
          </Typography>
        )}
        <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75, mt: 1 }}>
          {result.user_tags.slice(0, 4).map((t) => (
            <Chip
              key={`u-${t}`}
              size="small"
              label={`#${t}`}
              sx={{
                height: 24,
                borderRadius: '12px',
                fontSize: '0.73rem',
                bgcolor: 'var(--md-surface)',
                border: '1px solid var(--md-outline-variant)',
              }}
            />
          ))}
          {result.auto_tags.slice(0, 4).map((t) => (
            <Chip
              key={`a-${t}`}
              size="small"
              icon={<AutoAwesomeOutlinedIcon sx={{ fontSize: '13px !important' }} />}
              label={t}
              sx={{
                height: 24,
                borderRadius: '12px',
                fontSize: '0.73rem',
                bgcolor: 'var(--md-tertiary-container)',
                color: 'var(--md-on-tertiary-container)',
                '& .MuiChip-icon': { color: 'inherit' },
              }}
            />
          ))}
        </Box>
      </Box>
    </Box>
  )
}
