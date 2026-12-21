import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Chip,
  Divider,
  IconButton,
  List,
  ListItem,
  ListItemText,
  LinearProgress,
  Snackbar,
  Tab,
  Tabs,
  TextField,
  Typography,
} from '@mui/material'
import { useTheme } from '@mui/material/styles'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined'
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined'
import BrightnessAutoOutlinedIcon from '@mui/icons-material/BrightnessAutoOutlined'
import CheckIcon from '@mui/icons-material/Check'
import { meApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import { COLOR_PALETTES, getSurfaceTokens } from '@/app/theme'
import { ErrorState, LoadingState } from '@/shared/ui/states'
import { UserAvatar } from '@/shared/ui/users'
import { formatBytes, formatDateTime, fullName } from '@/shared/lib/format'
import { SYSTEM_ROLE_LABELS } from '@/shared/lib/labels'
import type { ThemeType } from '@/shared/api/types'

export default function ProfilePage() {
  const muiTheme = useTheme()
  const s = getSurfaceTokens(muiTheme.palette.mode)
  const me = useAuthStore((st) => st.user)
  const setUser = useAuthStore((st) => st.setUser)
  const theme = useUiStore((st) => st.theme)
  const setTheme = useUiStore((st) => st.setTheme)
  const palette = useUiStore((st) => st.palette)
  const setPalette = useUiStore((st) => st.setPalette)
  const queryClient = useQueryClient()

  const [tab, setTab] = useState<'profile' | 'appearance' | 'security' | 'sessions'>('profile')
  const [snack, setSnack] = useState<string | null>(null)

  const quotaQuery = useQuery({ queryKey: ['my-quota'], queryFn: meApi.getQuota })
  const sessionsQuery = useQuery({ queryKey: ['my-sessions'], queryFn: meApi.listSessions, enabled: tab === 'sessions' })

  const profileMutation = useMutation({
    mutationFn: ({ first_name, second_name }: { first_name: string; second_name: string }) =>
      meApi.updateProfile({ first_name: first_name || null, second_name: second_name || null }),
    onSuccess: (user) => {
      setUser(user)
      setSnack('Профиль обновлён')
    },
  })

  const passwordMutation = useMutation({
    mutationFn: ({ current_password, new_password }: { current_password: string; new_password: string }) =>
      meApi.changePassword({ current_password, new_password }),
    onSuccess: () => setSnack('Пароль изменён'),
  })

  const revokeSession = useMutation({
    mutationFn: (id: number) => meApi.revokeSession(id),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['my-sessions'] }),
  })

  if (!me) return null

  const quota = quotaQuery.data
  const usedPercent =
    quota && quota.total_capacity > 0
      ? Math.min(100, Math.round(((quota.used_bytes + quota.reserved_bytes) / quota.total_capacity) * 100))
      : 0

  const themeOptions: Array<{ value: ThemeType; label: string; description: string; icon: React.ReactNode }> = [
    { value: 'light', label: 'Светлая', description: 'Светлые поверхности и контрастный текст', icon: <LightModeOutlinedIcon /> },
    { value: 'dark', label: 'Тёмная', description: 'Комфортная работа при слабом освещении', icon: <DarkModeOutlinedIcon /> },
    { value: 'system', label: 'Системная', description: 'Автоматически по настройкам ОС', icon: <BrightnessAutoOutlinedIcon /> },
  ]

  return (
    <Box sx={{ width: '100%' }}>
      <Box
        sx={{
          display: 'grid',
          gridTemplateColumns: { xs: '1fr', lg: '1fr 1fr' },
          gap: 2,
          mb: 3,
        }}
      >
        <Box
          sx={{
            p: 2.5,
            borderRadius: '16px',
            bgcolor: s.surfaceDim,
            display: 'flex',
            alignItems: 'center',
            gap: 2,
          }}
        >
          <UserAvatar user={me} size={56} useThemeColor />
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography variant="h5" noWrap>
              {fullName(me)}
            </Typography>
            <Typography color="text.secondary" noWrap>
              @{me.username}
            </Typography>
          </Box>
          <Chip
            size="small"
            label={SYSTEM_ROLE_LABELS[me.system_role]}
            sx={{ borderRadius: 9999, bgcolor: s.primaryContainer, color: s.onPrimaryContainer }}
          />
        </Box>

        {quota && (
          <Box
            sx={{
              p: 2.5,
              borderRadius: '16px',
              bgcolor: s.surfaceDim,
              display: 'flex',
              flexDirection: 'column',
              justifyContent: 'center',
              gap: 1,
            }}
          >
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <Typography variant="subtitle2">Хранилище</Typography>
              <Typography variant="body2" color="text.secondary" sx={{ fontVariantNumeric: 'tabular-nums' }}>
                {formatBytes(quota.used_bytes + quota.reserved_bytes)} из {formatBytes(quota.total_capacity)}
              </Typography>
            </Box>
            <LinearProgress
              variant="determinate"
              value={usedPercent}
              color={usedPercent > 90 ? 'error' : 'primary'}
              sx={{ borderRadius: 9999, height: 8, bgcolor: s.surfaceContainerHigh }}
            />
            <Typography variant="caption" color="text.secondary">
              Свободно {formatBytes(quota.available_bytes)}
              {quota.reserved_bytes > 0 ? ` · зарезервировано ${formatBytes(quota.reserved_bytes)}` : ''}
            </Typography>
          </Box>
        )}
      </Box>

      <Tabs
        value={tab}
        onChange={(_, v) => setTab(v)}
        sx={{ mb: 3, borderBottom: 1, borderColor: 'divider' }}
      >
        <Tab value="profile" label="Профиль" />
        <Tab value="appearance" label="Оформление" />
        <Tab value="security" label="Безопасность" />
        <Tab value="sessions" label="Сеансы" />
      </Tabs>

      {tab === 'profile' && (
        <Box sx={{ p: 3, borderRadius: '16px', bgcolor: s.surfaceDim }}>
          <ProfileForm me={me} mutation={profileMutation} />
        </Box>
      )}

      {tab === 'appearance' && (
        <Box sx={{ p: 3, borderRadius: '16px', bgcolor: s.surfaceDim }}>
          <Typography variant="subtitle2" sx={{ mb: 1.5 }}>
            Тема оформления
          </Typography>
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: { xs: '1fr', sm: 'repeat(3, 1fr)' },
              gap: 1.5,
            }}
          >
            {themeOptions.map((opt) => {
              const active = theme === opt.value
              return (
                <ButtonBase
                  key={opt.value}
                  onClick={() => setTheme(opt.value)}
                  sx={{
                    p: 2,
                    borderRadius: '14px',
                    textAlign: 'left',
                    display: 'flex',
                    alignItems: 'flex-start',
                    gap: 1.5,
                    bgcolor: active ? s.secondaryContainer : s.surface,
                    color: active ? s.onSecondaryContainer : 'text.primary',
                    border: '1px solid',
                    borderColor: active ? 'primary.main' : 'divider',
                    transition: 'background-color 0.14s ease, border-color 0.14s ease',
                    '&:hover': {
                      bgcolor: active ? s.secondaryContainer : s.surfaceContainer,
                    },
                  }}
                >
                  <Box
                    sx={{
                      width: 36,
                      height: 36,
                      borderRadius: '10px',
                      bgcolor: active ? 'primary.main' : s.surfaceContainer,
                      color: active ? 'primary.contrastText' : 'text.secondary',
                      display: 'grid',
                      placeItems: 'center',
                      flexShrink: 0,
                    }}
                  >
                    {opt.icon}
                  </Box>
                  <Box sx={{ flex: 1, minWidth: 0 }}>
                    <Typography variant="body2" fontWeight={600}>
                      {opt.label}
                    </Typography>
                    <Typography
                      variant="caption"
                      sx={{
                        color: active ? s.onSecondaryContainer : 'text.secondary',
                        opacity: active ? 0.85 : 1,
                        display: 'block',
                        mt: 0.25,
                      }}
                    >
                      {opt.description}
                    </Typography>
                  </Box>
                </ButtonBase>
              )
            })}
          </Box>

          <Divider sx={{ my: 3 }} />

          <Typography variant="subtitle2" sx={{ mb: 0.5 }}>
            Цветовая палитра
          </Typography>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 2 }}>
            Выберите акцентную палитру для кнопок, выделений и активных элементов интерфейса
          </Typography>
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: { xs: 'repeat(2, 1fr)', md: 'repeat(4, 1fr)' },
              gap: 1.5,
            }}
          >
            {COLOR_PALETTES.map((preset) => {
              const active = palette === preset.id
              const modeColors = muiTheme.palette.mode === 'light' ? preset.light : preset.dark
              return (
                <ButtonBase
                  key={preset.id}
                  onClick={() => setPalette(preset.id)}
                  sx={{
                    p: 1.75,
                    borderRadius: '14px',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 1.5,
                    bgcolor: active ? modeColors.secondaryContainer : s.surface,
                    color: active ? modeColors.onSecondaryContainer : 'text.primary',
                    border: '1.5px solid',
                    borderColor: active ? modeColors.primary : 'divider',
                    transition: 'background-color 0.14s ease, border-color 0.14s ease',
                    '&:hover': {
                      bgcolor: active ? modeColors.secondaryContainer : s.surfaceContainer,
                    },
                  }}
                >
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, minWidth: 0 }}>
                    <Box sx={{ display: 'flex', alignItems: 'center' }}>
                      <Box
                        sx={{
                          width: 24,
                          height: 24,
                          borderRadius: 9999,
                          bgcolor: modeColors.primary,
                          display: 'grid',
                          placeItems: 'center',
                          color: modeColors.onPrimary,
                        }}
                      >
                        {active && <CheckIcon sx={{ fontSize: 15 }} />}
                      </Box>
                      <Box
                        sx={{
                          width: 16,
                          height: 16,
                          borderRadius: 9999,
                          bgcolor: modeColors.secondary,
                          ml: -0.6,
                          border: '2px solid',
                          borderColor: active ? modeColors.secondaryContainer : s.surface,
                        }}
                      />
                      <Box
                        sx={{
                          width: 14,
                          height: 14,
                          borderRadius: 9999,
                          bgcolor: modeColors.primaryContainer,
                          ml: -0.5,
                          border: '2px solid',
                          borderColor: active ? modeColors.secondaryContainer : s.surface,
                        }}
                      />
                    </Box>
                    <Typography variant="body2" fontWeight={active ? 600 : 500} noWrap>
                      {preset.name}
                    </Typography>
                  </Box>
                </ButtonBase>
              )
            })}
          </Box>
        </Box>
      )}

      {tab === 'security' && (
        <Box sx={{ p: 3, borderRadius: '16px', bgcolor: s.surfaceDim }}>
          <PasswordForm mutation={passwordMutation} />
        </Box>
      )}

      {tab === 'sessions' && (
        <Box sx={{ borderRadius: '16px', bgcolor: s.surfaceDim, overflow: 'hidden' }}>
          {sessionsQuery.isLoading && <LoadingState />}
          {sessionsQuery.isError && <ErrorState message={errorMessage(sessionsQuery.error)} onRetry={() => void sessionsQuery.refetch()} />}
          <List dense disablePadding>
            {(sessionsQuery.data ?? []).map((sess, idx, arr) => (
              <ListItem key={sess.id} divider={idx < arr.length - 1} sx={{ px: 2.5, py: 1.5 }}>
                <ListItemText
                  primary={
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                      <Typography variant="body2" fontWeight={500}>
                        {sess.user_agent ?? 'Неизвестное устройство'}
                      </Typography>
                      {sess.ip_address && <Chip size="small" label={sess.ip_address} variant="outlined" />}
                    </Box>
                  }
                  secondary={`Активен ${formatDateTime(sess.last_used_at)} · истекает ${formatDateTime(sess.expires_at)}`}
                />
                <IconButton size="small" color="error" onClick={() => revokeSession.mutate(sess.id)} aria-label="Завершить сеанс">
                  <DeleteOutlineIcon fontSize="small" />
                </IconButton>
              </ListItem>
            ))}
          </List>
        </Box>
      )}

      <Snackbar open={Boolean(snack)} autoHideDuration={2500} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}

function ProfileForm({
  me,
  mutation,
}: {
  me: { username: string; first_name?: string | null; second_name?: string | null }
  mutation: { mutate: (v: { first_name: string; second_name: string }) => void; isPending: boolean; isError: boolean; error: unknown }
}) {
  const [firstName, setFirstName] = useState(me.first_name ?? '')
  const [secondName, setSecondName] = useState(me.second_name ?? '')

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      <Typography variant="subtitle2">Личные данные</Typography>
      {mutation.isError && <Alert severity="error">{errorMessage(mutation.error)}</Alert>}
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 2 }}>
        <TextField label="Имя" value={firstName} onChange={(e) => setFirstName(e.target.value)} fullWidth />
        <TextField label="Фамилия" value={secondName} onChange={(e) => setSecondName(e.target.value)} fullWidth />
      </Box>
      <Box>
        <Button variant="contained" disabled={mutation.isPending} onClick={() => mutation.mutate({ first_name: firstName, second_name: secondName })}>
          Сохранить
        </Button>
      </Box>
    </Box>
  )
}

function PasswordForm({
  mutation,
}: {
  mutation: { mutate: (v: { current_password: string; new_password: string }) => void; isPending: boolean; isError: boolean; error: unknown }
}) {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const mismatch = confirm.length > 0 && next !== confirm

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      <Typography variant="subtitle2">Смена пароля</Typography>
      {mutation.isError && <Alert severity="error">{errorMessage(mutation.error)}</Alert>}
      <TextField
        label="Текущий пароль"
        type="password"
        fullWidth
        value={current}
        onChange={(e) => setCurrent(e.target.value)}
        autoComplete="current-password"
      />
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 2 }}>
        <TextField
          label="Новый пароль"
          type="password"
          fullWidth
          value={next}
          onChange={(e) => setNext(e.target.value)}
          helperText="Минимум 8 символов"
          autoComplete="new-password"
        />
        <TextField
          label="Повторите новый пароль"
          type="password"
          fullWidth
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
          error={mismatch}
          helperText={mismatch ? 'Пароли не совпадают' : ' '}
          autoComplete="new-password"
        />
      </Box>
      <Box>
        <Button
          variant="contained"
          disabled={!current || next.length < 8 || next !== confirm || mutation.isPending}
          onClick={() => mutation.mutate({ current_password: current, new_password: next })}
        >
          Изменить пароль
        </Button>
      </Box>
    </Box>
  )
}
