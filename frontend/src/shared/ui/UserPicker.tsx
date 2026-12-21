import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Autocomplete, Box, TextField, Typography } from '@mui/material'
import { usersApi } from '@/shared/api/endpoints'
import { UserAvatar } from '@/shared/ui/users'
import { fullName } from '@/shared/lib/format'
import type { UserDirectoryItem } from '@/shared/api/types'

interface UserPickerProps {
  label?: string
  value: UserDirectoryItem | null
  onChange: (user: UserDirectoryItem | null) => void
  excludeIds?: number[]
  error?: string | null
  helperText?: string
  size?: 'small' | 'medium'
  autoFocus?: boolean
}

export function UserPicker({
  label = 'Пользователь',
  value,
  onChange,
  excludeIds = [],
  error,
  helperText,
  size = 'medium',
  autoFocus = false,
}: UserPickerProps) {
  const [inputValue, setInputValue] = useState('')
  const [debounced, setDebounced] = useState('')

  useEffect(() => {
    const id = window.setTimeout(() => setDebounced(inputValue.trim()), 180)
    return () => window.clearTimeout(id)
  }, [inputValue])

  const searchQuery = useQuery({
    queryKey: ['user-directory', debounced],
    queryFn: () => usersApi.search(debounced, 15),
    staleTime: 15_000,
  })

  const excludeSet = new Set(excludeIds)
  const options = (searchQuery.data ?? []).filter((u) => !excludeSet.has(u.id))

  return (
    <Autocomplete
      value={value}
      onChange={(_, next) => onChange(next)}
      inputValue={inputValue}
      onInputChange={(_, next) => setInputValue(next)}
      options={options}
      loading={searchQuery.isLoading}
      filterOptions={(x) => x}
      isOptionEqualToValue={(a, b) => a.id === b.id}
      getOptionLabel={(opt) => {
        const name = fullName(opt)
        return name !== opt.username ? `${name} (@${opt.username})` : `@${opt.username}`
      }}
      noOptionsText={debounced ? 'Пользователи не найдены' : 'Начните вводить логин или имя'}
      loadingText="Поиск…"
      slotProps={{
        paper: {
          sx: {
            mt: 0.75,
            borderRadius: '14px',
            bgcolor: 'var(--md-surface-container-high)',
            border: '1px solid var(--md-outline)',
          },
        },
      }}
      renderOption={(props, opt) => {
        const { key, ...rest } = props
        const name = fullName(opt)
        return (
          <Box component="li" key={key} {...rest} sx={{ display: 'flex', alignItems: 'center', gap: 1.25, py: 0.75 }}>
            <UserAvatar user={opt} size={28} />
            <Box sx={{ minWidth: 0 }}>
              <Typography sx={{ fontSize: '0.845rem', fontWeight: 500, lineHeight: 1.25 }} noWrap>
                {name}
              </Typography>
              <Typography sx={{ fontSize: '0.74rem', color: 'var(--md-on-surface-muted)' }} noWrap>
                @{opt.username}
              </Typography>
            </Box>
          </Box>
        )
      }}
      renderInput={(params) => (
        <TextField
          {...params}
          size={size}
          label={label}
          autoFocus={autoFocus}
          error={Boolean(error)}
          helperText={error ?? helperText}
        />
      )}
    />
  )
}
