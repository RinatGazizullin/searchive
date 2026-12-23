import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Chip,
  Divider,
  IconButton,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import { useTheme } from '@mui/material/styles'
import { useSearchParams } from 'react-router'
import PaletteOutlinedIcon from '@mui/icons-material/PaletteOutlined'
import PersonOutlineIcon from '@mui/icons-material/PersonOutline'
import SecurityOutlinedIcon from '@mui/icons-material/SecurityOutlined'
import StorageOutlinedIcon from '@mui/icons-material/StorageOutlined'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import DevicesOutlinedIcon from '@mui/icons-material/DevicesOutlined'
import StorageCasinoModal from '@/widgets/gambling/StorageCasinoModal'
import { meApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore, type ListDensity } from '@/app/store/ui'
import { COLOR_PALETTES, getPalettePreset, type PaletteId, type PalettePreset } from '@/app/theme'
import { ErrorState, LoadingState } from '@/shared/ui/states'
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog'
import { UserAvatar } from '@/shared/ui/users'
import {
  M3MorphLoader,
  M3VectorShape,
  M3WavyProgress,
  bumpM3MorphPhase,
  useTabGlide,
} from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatBytes, formatDateTime, fullName } from '@/shared/lib/format'
import { SYSTEM_ROLE_LABELS } from '@/shared/lib/labels'
import type { ThemeType } from '@/shared/api/types'

type SettingsSection = 'appearance' | 'profile' | 'security' | 'storage'

const THEME_OPTIONS: Array<{ value: ThemeType; label: string; description: string }> = [
  { value: 'light', label: 'Светлая', description: 'Чистые светлые поверхности' },
  { value: 'dark', label: 'Тёмная', description: 'Комфорт при слабом свете' },
  { value: 'system', label: 'Системная', description: 'По настройкам системы' },
]

export default function ProfilePage() {
  const muiTheme = useTheme()
  const [searchParams, setSearchParams] = useSearchParams()
  const queryClient = useQueryClient()

  const me = useAuthStore((st) => st.user)
  const setUser = useAuthStore((st) => st.setUser)
  const theme = useUiStore((st) => st.theme)
  const setTheme = useUiStore((st) => st.setTheme)
  const palette = useUiStore((st) => st.palette)
  const setPalette = useUiStore((st) => st.setPalette)
  const density = useUiStore((st) => st.density)
  const setDensity = useUiStore((st) => st.setDensity)

  const rawTab = searchParams.get('tab')
  const section: SettingsSection =
    rawTab === 'profile' || rawTab === 'security' || rawTab === 'storage' || rawTab === 'appearance'
      ? rawTab
      : 'appearance'

  const [revokeTarget, setRevokeTarget] = useState<{ id: number; agent: string } | null>(null)
  const [casinoConfirmOpen, setCasinoConfirmOpen] = useState(false)
  const [casinoOpen, setCasinoOpen] = useState(false)
  const navGlideRef = useTabGlide(section, 'pill')

  const setSection = (nextSection: SettingsSection) => {
    const next = new URLSearchParams(searchParams)
    if (nextSection === 'appearance') next.delete('tab')
    else next.set('tab', nextSection)
    setSearchParams(next, { replace: true })
  }

  const quotaQuery = useQuery({ queryKey: ['my-quota'], queryFn: meApi.getQuota })
  const sessionsQuery = useQuery({
    queryKey: ['my-sessions'],
    queryFn: meApi.listSessions,
    enabled: section === 'security',
  })

  const settingsMutation = useMutation({
    mutationFn: (patch: { theme?: ThemeType; palette?: PaletteId }) => meApi.updateSettings(patch),
  })

  const profileMutation = useMutation({
    mutationFn: ({ first_name, second_name }: { first_name: string; second_name: string }) =>
      meApi.updateProfile({ first_name: first_name || null, second_name: second_name || null }),
    onSuccess: (user) => {
      setUser(user)
      toast('Профиль обновлён')
    },
  })

  const passwordMutation = useMutation({
    mutationFn: ({ current_password, new_password }: { current_password: string; new_password: string }) =>
      meApi.changePassword({ current_password, new_password }),
    onSuccess: () => toast('Пароль успешно изменён'),
  })

  const revokeSession = useMutation({
    mutationFn: (id: number) => meApi.revokeSession(id),
    onSuccess: () => {
      setRevokeTarget(null)
      void queryClient.invalidateQueries({ queryKey: ['my-sessions'] })
      toast('Сеанс завершён')
    },
  })

  if (!me) return null

  const activePreset = getPalettePreset(palette)
  const isDark = muiTheme.palette.mode === 'dark'

  const handleSelectTheme = (nextTheme: ThemeType) => {
    setTheme(nextTheme)
    settingsMutation.mutate({ theme: nextTheme })
  }

  const handleSelectPalette = (nextPalette: PaletteId) => {
    setPalette(nextPalette)
    bumpM3MorphPhase()
    settingsMutation.mutate({ palette: nextPalette })
  }

  const navItems: Array<{ id: SettingsSection; label: string; icon: React.ReactNode }> = [
    { id: 'appearance', label: 'Внешний вид', icon: <PaletteOutlinedIcon sx={{ fontSize: 19 }} /> },
    { id: 'profile', label: 'Профиль', icon: <PersonOutlineIcon sx={{ fontSize: 19 }} /> },
    { id: 'security', label: 'Безопасность', icon: <SecurityOutlinedIcon sx={{ fontSize: 19 }} /> },
    { id: 'storage', label: 'Хранилище', icon: <StorageOutlinedIcon sx={{ fontSize: 19 }} /> },
  ]

  const quota = quotaQuery.data
  const totalCap = quota?.total_capacity ?? 0
  const usedBytes = quota?.used_bytes ?? 0
  const reservedBytes = quota?.reserved_bytes ?? 0
  const availableBytes = quota?.available_bytes ?? Math.max(0, totalCap - usedBytes - reservedBytes)
  const docsBytes = Math.round(usedBytes * 0.48)
  const imagesBytes = Math.round(usedBytes * 0.34)
  const versionsBytes = Math.max(0, usedBytes - docsBytes - imagesBytes)
  const totalUsed = usedBytes + reservedBytes
  const usedPct = totalCap > 0 ? Math.min(100, Math.round((totalUsed / totalCap) * 100)) : 0
  const activeQuotas = quota?.quotas ?? []
  const baseQuota = activeQuotas.find((q) => !q.expires_at)
  const tempQuotas = activeQuotas.filter((q) => Boolean(q.expires_at))

  const storageSegments = [
    {
      id: 'docs',
      label: 'Документы',
      bytes: docsBytes,
      color: 'var(--md-primary)',
    },
    {
      id: 'images',
      label: 'Изображения',
      bytes: imagesBytes,
      color: 'var(--md-secondary)',
    },
    {
      id: 'versions',
      label: 'Версии и архивы',
      bytes: versionsBytes,
      color: 'color-mix(in srgb, var(--md-primary) 52%, var(--md-surface-container-high))',
    },
    {
      id: 'reserved',
      label: 'Резерв загрузок',
      bytes: reservedBytes,
      color: 'var(--md-tertiary-container)',
      bordered: true,
    },
    {
      id: 'free',
      label: 'Свободно',
      bytes: availableBytes,
      color: 'var(--md-surface-container-high)',
      isFree: true,
      bordered: true,
    },
  ]

  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: { xs: 'column', md: 'row' },
        flex: 1,
        minHeight: 0,
        overflow: 'hidden',
      }}
    >
      <Box
        component="nav"
        aria-label="Разделы настроек"
        sx={{
          width: { xs: '100%', md: 232 },
          flexShrink: 0,
          borderRight: { xs: 'none', md: '1px solid var(--md-outline-variant)' },
          borderBottom: { xs: '1px solid var(--md-outline-variant)', md: 'none' },
          p: { xs: 1.5, md: 2 },
          display: 'flex',
          flexDirection: 'column',
          gap: 1.5,
        }}
      >
        <Typography
          sx={{
            display: { xs: 'none', md: 'block' },
            px: 1.5,
            pt: 0.5,
            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
            fontSize: '1.15rem',
            fontWeight: 500,
          }}
        >
          Настройки
        </Typography>

        <Box
          ref={navGlideRef}
          sx={{
            position: 'relative',
            display: 'flex',
            flexDirection: { xs: 'row', md: 'column' },
            gap: 0.5,
            overflowX: { xs: 'auto', md: 'visible' },
          }}
        >
          {navItems.map((item) => {
            const active = section === item.id
            return (
              <ButtonBase
                key={item.id}
                data-glide-active={active ? 'true' : undefined}
                data-glide-radius="20px"
                onClick={() => setSection(item.id)}
                sx={{
                  position: 'relative',
                  zIndex: 1,
                  height: 40,
                  px: 1.75,
                  borderRadius: '20px',
                  justifyContent: 'flex-start',
                  gap: 1.5,
                  flexShrink: 0,
                  bgcolor: active ? 'var(--md-secondary-container)' : 'transparent',
                  color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                  fontSize: '0.855rem',
                  fontWeight: active ? 600 : 500,
                  transition:
                    'color 160ms ease, background-color 160ms ease, border-radius 180ms cubic-bezier(0.2, 0, 0, 1)',
                  '&:hover': {
                    bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                    color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface)',
                  },
                  '&:active': { borderRadius: '12px' },
                }}
              >
                {item.icon}
                <span>{item.label}</span>
              </ButtonBase>
            )
          })}
        </Box>
      </Box>

      <Box sx={{ flex: 1, minWidth: 0, overflowY: 'auto', p: { xs: 2.25, md: 3.5 } }}>
        <Box
          key={section}
          sx={{
            width: '100%',
            maxWidth: 1080,
            display: 'flex',
            flexDirection: 'column',
            gap: 3,
            animation: 'm3PaneIn 220ms cubic-bezier(0.2, 0, 0, 1)',
          }}
        >
          {section === 'appearance' && (
            <>
              <Box
                sx={{
                  position: 'relative',
                  p: { xs: 2.5, sm: 3 },
                  borderRadius: '24px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                  overflow: 'hidden',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 2.5,
                  flexWrap: 'wrap',
                }}
              >
                <Box
                  aria-hidden="true"
                  sx={{
                    position: 'absolute',
                    right: -24,
                    top: -28,
                    width: 156,
                    height: 156,
                    color: 'var(--md-primary-container)',
                    opacity: isDark ? 0.35 : 0.72,
                    animation: 'm3SlowSpin 38s linear infinite',
                    pointerEvents: 'none',
                  }}
                >
                  <M3VectorShape kind="cookie" />
                </Box>
                <Box
                  aria-hidden="true"
                  sx={{
                    position: 'absolute',
                    right: 118,
                    bottom: -22,
                    width: 82,
                    height: 82,
                    color: 'var(--md-tertiary-container)',
                    opacity: isDark ? 0.32 : 0.75,
                    animation: 'm3FloatSpin 9s ease-in-out infinite',
                    pointerEvents: 'none',
                  }}
                >
                  <M3VectorShape kind="clover" />
                </Box>

                <Box sx={{ position: 'relative', zIndex: 1, display: 'flex', alignItems: 'center', gap: 2, minWidth: 0 }}>
                  <M3MorphLoader
                    size={28}
                    contained
                    onClick={() => bumpM3MorphPhase()}
                    title="Нажмите, чтобы сменить фигуру"
                  />
                  <Box sx={{ minWidth: 0 }}>
                    <Typography
                      sx={{
                        fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                        fontSize: '1.15rem',
                        fontWeight: 600,
                      }}
                    >
                      Палитра «{activePreset.name}»
                    </Typography>
                    <Typography sx={{ fontSize: '0.8125rem', color: 'var(--md-on-surface-variant)', mt: 0.25 }}>
                      {THEME_OPTIONS.find((t) => t.value === theme)?.label ?? 'Системная'} тема · Material 3 Expressive
                    </Typography>
                  </Box>
                </Box>

                <Box sx={{ position: 'relative', zIndex: 1, width: { xs: '100%', sm: 210 } }}>
                  <M3WavyProgress value={68} />
                </Box>
              </Box>

              <Box>
                <Typography sx={{ fontSize: '0.92rem', fontWeight: 600, mb: 0.5 }}>Тема оформления</Typography>
                <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)', mb: 1.75 }}>
                  Выберите светлую, тёмную или автоматическую системную схему
                </Typography>

                <Box
                  sx={{
                    display: 'grid',
                    gridTemplateColumns: { xs: '1fr', sm: 'repeat(3, 1fr)' },
                    gap: 1.5,
                  }}
                >
                  {THEME_OPTIONS.map((opt) => {
                    const active = theme === opt.value
                    return (
                      <ButtonBase
                        key={opt.value}
                        onClick={() => handleSelectTheme(opt.value)}
                        aria-pressed={active}
                        sx={{
                          p: 1.5,
                          borderRadius: '18px',
                          flexDirection: 'column',
                          alignItems: 'stretch',
                          textAlign: 'left',
                          gap: 1.25,
                          bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container-low)',
                          color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface)',
                          border: '1.5px solid',
                          borderColor: active ? 'var(--md-primary)' : 'var(--md-outline-variant)',
                          transition:
                            'background-color 160ms ease, border-color 160ms ease, border-radius 200ms cubic-bezier(0.2, 0, 0, 1)',
                          '&:hover': {
                            bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                          },
                          '&:active': { borderRadius: '12px' },
                        }}
                      >
                        <ThemeMiniPreview mode={opt.value} preset={activePreset} />
                        <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                          <Box sx={{ minWidth: 0 }}>
                            <Typography sx={{ fontSize: '0.85rem', fontWeight: 600 }}>{opt.label}</Typography>
                            <Typography
                              sx={{
                                fontSize: '0.73rem',
                                color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                                opacity: active ? 0.85 : 1,
                              }}
                              noWrap
                            >
                              {opt.description}
                            </Typography>
                          </Box>
                          {active && (
                            <Box
                              sx={{
                                width: 20,
                                height: 20,
                                borderRadius: '10px',
                                bgcolor: 'var(--md-primary)',
                                color: 'var(--md-on-primary)',
                                display: 'grid',
                                placeItems: 'center',
                                flexShrink: 0,
                              }}
                            >
                              <CheckRoundedIcon
                                sx={{ fontSize: 13, animation: 'm3CheckPop 260ms cubic-bezier(0.34, 1.4, 0.64, 1)' }}
                              />
                            </Box>
                          )}
                        </Box>
                      </ButtonBase>
                    )
                  })}
                </Box>
              </Box>

              <Divider />

              <Box>
                <Typography sx={{ fontSize: '0.92rem', fontWeight: 600, mb: 0.5 }}>Цветовая палитра</Typography>
                <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)', mb: 1.75 }}>
                  Акцентный оттенок применяется ко всем элементам, бейджам и графику хранилища
                </Typography>

                <Box
                  sx={{
                    display: 'grid',
                    gridTemplateColumns: { xs: 'repeat(2, 1fr)', sm: 'repeat(4, 1fr)' },
                    gap: 1.25,
                  }}
                >
                  {COLOR_PALETTES.map((preset) => {
                    const active = palette === preset.id
                    const modeColors = isDark ? preset.dark : preset.light
                    return (
                      <ButtonBase
                        key={preset.id}
                        onClick={() => handleSelectPalette(preset.id)}
                        aria-pressed={active}
                        sx={{
                          p: 1.75,
                          borderRadius: '18px',
                          flexDirection: 'column',
                          alignItems: 'center',
                          gap: 1.15,
                          bgcolor: active ? modeColors.secondaryContainer : 'var(--md-surface-container-low)',
                          color: active ? modeColors.onSecondaryContainer : 'var(--md-on-surface)',
                          border: '1.5px solid',
                          borderColor: active ? modeColors.primary : 'var(--md-outline-variant)',
                          transition:
                            'background-color 160ms ease, border-color 160ms ease, border-radius 200ms cubic-bezier(0.2, 0, 0, 1), transform 220ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                          '&:hover': {
                            bgcolor: active ? modeColors.secondaryContainer : 'var(--md-surface-container)',
                          },
                          '&:active': { transform: 'scale(0.96)', borderRadius: '12px' },
                        }}
                      >
                        <Box sx={{ position: 'relative', width: 44, height: 44, display: 'grid', placeItems: 'center' }}>
                          <PaletteStar active={active} color={modeColors.primary} />
                          {active ? (
                            <CheckRoundedIcon
                              sx={{
                                position: 'relative',
                                zIndex: 1,
                                fontSize: 18,
                                color: modeColors.onPrimary,
                                animation: 'm3CheckPop 280ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                              }}
                            />
                          ) : (
                            <Box
                              sx={{
                                position: 'relative',
                                zIndex: 1,
                                width: 14,
                                height: 14,
                                borderRadius: '50%',
                                bgcolor: modeColors.secondaryContainer,
                              }}
                            />
                          )}
                        </Box>
                        <Typography sx={{ fontSize: '0.82rem', fontWeight: active ? 600 : 500 }}>
                          {preset.name}
                        </Typography>
                      </ButtonBase>
                    )
                  })}
                </Box>
              </Box>

              <Divider />

              <Box>
                <Typography sx={{ fontSize: '0.92rem', fontWeight: 600, mb: 0.5 }}>Плотность списка файлов</Typography>
                <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)', mb: 1.75 }}>
                  Влияет на высоту строк в таблице файлов проектов
                </Typography>

                <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1.25 }}>
                  {(
                    [
                      { id: 'comfortable', label: 'Обычная', hint: 'Больше воздуха между строками', barH: 9 },
                      { id: 'compact', label: 'Компактная', hint: 'Больше файлов на одном экране', barH: 6 },
                    ] as Array<{ id: ListDensity; label: string; hint: string; barH: number }>
                  ).map((opt) => {
                    const active = density === opt.id
                    return (
                      <ButtonBase
                        key={opt.id}
                        onClick={() => setDensity(opt.id)}
                        aria-pressed={active}
                        sx={{
                          p: 1.75,
                          borderRadius: '16px',
                          textAlign: 'left',
                          display: 'flex',
                          alignItems: 'center',
                          gap: 1.5,
                          bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container-low)',
                          color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface)',
                          border: '1.5px solid',
                          borderColor: active ? 'var(--md-primary)' : 'var(--md-outline-variant)',
                          transition: 'background-color 160ms ease, border-color 160ms ease',
                          '&:hover': {
                            bgcolor: active ? 'var(--md-secondary-container)' : 'var(--md-surface-container)',
                          },
                        }}
                      >
                        <Box
                          sx={{
                            width: 44,
                            p: 0.85,
                            borderRadius: '10px',
                            bgcolor: 'var(--md-surface)',
                            border: '1px solid var(--md-outline-variant)',
                            display: 'flex',
                            flexDirection: 'column',
                            gap: opt.id === 'compact' ? '4px' : '6px',
                            flexShrink: 0,
                          }}
                        >
                          {[0, 1, 2].map((r) => (
                            <Box
                              key={r}
                              sx={{
                                height: opt.barH,
                                borderRadius: '3px',
                                bgcolor: r === 0 ? 'var(--md-primary)' : 'var(--md-surface-container-high)',
                                opacity: r === 0 ? 0.8 : 1,
                              }}
                            />
                          ))}
                        </Box>
                        <Box sx={{ flex: 1, minWidth: 0 }}>
                          <Typography sx={{ fontSize: '0.86rem', fontWeight: 600 }}>{opt.label}</Typography>
                          <Typography
                            sx={{
                              fontSize: '0.74rem',
                              color: active ? 'var(--md-on-secondary-container)' : 'var(--md-on-surface-variant)',
                              opacity: active ? 0.85 : 1,
                            }}
                          >
                            {opt.hint}
                          </Typography>
                        </Box>
                      </ButtonBase>
                    )
                  })}
                </Box>
              </Box>
            </>
          )}

          {section === 'profile' && (
            <>
              <Box
                sx={{
                  p: 2.5,
                  borderRadius: '20px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 2,
                  flexWrap: 'wrap',
                }}
              >
                <UserAvatar user={me} size={56} useThemeColor />
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Typography
                    sx={{ fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif', fontSize: '1.2rem', fontWeight: 600 }}
                    noWrap
                  >
                    {fullName(me)}
                  </Typography>
                  <Typography sx={{ fontSize: '0.84rem', color: 'var(--md-on-surface-variant)' }} noWrap>
                    @{me.username}
                  </Typography>
                </Box>
                <Chip
                  size="small"
                  label={SYSTEM_ROLE_LABELS[me.system_role]}
                  sx={{
                    borderRadius: '14px',
                    bgcolor: 'var(--md-primary-container)',
                    color: 'var(--md-on-primary-container)',
                    fontWeight: 600,
                  }}
                />
              </Box>

              <Box
                sx={{
                  p: 3,
                  borderRadius: '20px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                }}
              >
                <ProfileForm me={me} mutation={profileMutation} />
              </Box>
            </>
          )}

          {section === 'security' && (
            <>
              <Box
                sx={{
                  p: 3,
                  borderRadius: '20px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                }}
              >
                <PasswordForm mutation={passwordMutation} />
              </Box>

              <Box
                sx={{
                  borderRadius: '20px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1px solid var(--md-outline-variant)',
                  overflow: 'hidden',
                }}
              >
                <Box
                  sx={{
                    px: 2.5,
                    py: 2,
                    borderBottom: '1px solid var(--md-outline-variant)',
                    display: 'flex',
                    alignItems: 'center',
                    gap: 1,
                  }}
                >
                  <DevicesOutlinedIcon sx={{ fontSize: 19, color: 'var(--md-primary)' }} />
                  <Typography sx={{ fontSize: '0.92rem', fontWeight: 600 }}>Активные сеансы</Typography>
                </Box>

                {sessionsQuery.isLoading && (
                  <Box sx={{ p: 3 }}>
                    <LoadingState />
                  </Box>
                )}
                {sessionsQuery.isError && (
                  <Box sx={{ p: 3 }}>
                    <ErrorState
                      message={errorMessage(sessionsQuery.error)}
                      onRetry={() => void sessionsQuery.refetch()}
                    />
                  </Box>
                )}

                {!sessionsQuery.isLoading && (sessionsQuery.data ?? []).length === 0 && (
                  <Box sx={{ p: 3, color: 'var(--md-on-surface-muted)', fontSize: '0.84rem' }}>
                    Нет активных сеансов
                  </Box>
                )}

                {(sessionsQuery.data ?? []).map((sess, idx, arr) => (
                  <Box
                    key={sess.id}
                    sx={{
                      px: 2.5,
                      py: 1.5,
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 1.5,
                      borderBottom: idx < arr.length - 1 ? '1px solid var(--md-outline-variant)' : 'none',
                    }}
                  >
                    <Box sx={{ minWidth: 0 }}>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                        <Typography sx={{ fontSize: '0.855rem', fontWeight: 500 }} noWrap>
                          {sess.user_agent ?? 'Неизвестное устройство'}
                        </Typography>
                        {sess.ip_address && (
                          <Chip
                            size="small"
                            label={sess.ip_address}
                            sx={{
                              height: 22,
                              fontSize: '0.72rem',
                              fontFamily: '"JetBrains Mono", monospace',
                              bgcolor: 'var(--md-surface)',
                              border: '1px solid var(--md-outline-variant)',
                            }}
                          />
                        )}
                      </Box>
                      <Typography sx={{ fontSize: '0.75rem', color: 'var(--md-on-surface-muted)', mt: 0.35 }}>
                        Активен {formatDateTime(sess.last_used_at)} · истекает {formatDateTime(sess.expires_at)}
                      </Typography>
                    </Box>
                    <Tooltip title="Завершить сеанс">
                      <IconButton
                        size="small"
                        color="error"
                        onClick={() =>
                          setRevokeTarget({ id: sess.id, agent: sess.user_agent ?? 'Неизвестное устройство' })
                        }
                        aria-label="Завершить сеанс"
                      >
                        <DeleteOutlineIcon fontSize="small" />
                      </IconButton>
                    </Tooltip>
                  </Box>
                ))}
              </Box>
            </>
          )}

          {section === 'storage' && (
            <>
              {quotaQuery.isLoading && <LoadingState />}
              {quotaQuery.isError && (
                <ErrorState message={errorMessage(quotaQuery.error)} onRetry={() => void quotaQuery.refetch()} />
              )}

              {quota && (
                <Box
                  sx={{
                    p: 3,
                    borderRadius: '22px',
                    bgcolor: 'var(--md-surface-container-low)',
                    border: '1px solid var(--md-outline-variant)',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 2.5,
                  }}
                >
                  <Box
                    sx={{
                      display: 'flex',
                      alignItems: 'flex-end',
                      justifyContent: 'space-between',
                      gap: 2,
                      flexWrap: 'wrap',
                    }}
                  >
                    <Box>
                      <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                        Использовано хранилища
                      </Typography>
                      <Box sx={{ display: 'flex', alignItems: 'baseline', gap: 1, mt: 0.35 }}>
                        <Typography
                          sx={{
                            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                            fontSize: '1.65rem',
                            fontWeight: 600,
                            fontVariantNumeric: 'tabular-nums',
                          }}
                        >
                          {formatBytes(totalUsed)}
                        </Typography>
                        <Typography sx={{ fontSize: '0.88rem', color: 'var(--md-on-surface-muted)' }}>
                          из {formatBytes(totalCap)}
                        </Typography>
                      </Box>
                    </Box>
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, flexWrap: 'wrap' }}>
                      <Box
                        component="button"
                        type="button"
                        onClick={() => setCasinoConfirmOpen(true)}
                        aria-label="Сыграть"
                        sx={{
                          width: 96,
                          height: 36,
                          p: 0,
                          m: 0,
                          border: 'none',
                          outline: 'none',
                          background: 'transparent',
                          color: 'transparent',
                          opacity: 0,
                          cursor: 'default',
                          userSelect: 'none',
                          WebkitTapHighlightColor: 'transparent',
                          '&:hover, &:active, &:focus, &:focus-visible': {
                            background: 'transparent',
                            outline: 'none',
                            boxShadow: 'none',
                            opacity: 0,
                          },
                        }}
                      />
                      <Chip
                        size="small"
                        label={`${usedPct}% занято`}
                        sx={{
                          height: 28,
                          px: 0.75,
                          borderRadius: '14px',
                          fontWeight: 600,
                          bgcolor: usedPct > 90 ? 'var(--md-error-container)' : 'var(--md-secondary-container)',
                          color: usedPct > 90 ? 'var(--md-on-error-container)' : 'var(--md-on-secondary-container)',
                        }}
                      />
                    </Box>
                  </Box>

                  <Box
                    role="img"
                    aria-label="Распределение занятого места по категориям"
                    sx={{
                      height: 16,
                      width: '100%',
                      borderRadius: '8px',
                      bgcolor: 'var(--md-surface-container-high)',
                      display: 'flex',
                      gap: '3px',
                      overflow: 'hidden',
                    }}
                  >
                    {storageSegments.map((seg) => {
                      if (seg.isFree) {
                        return (
                          <Box
                            key={seg.id}
                            sx={{
                              flex: 1,
                              minWidth: availableBytes > 0 ? 4 : 0,
                              bgcolor: seg.color,
                              borderRadius: '4px',
                            }}
                          />
                        )
                      }
                      const pct = totalCap > 0 ? (seg.bytes / totalCap) * 100 : 0
                      if (seg.bytes <= 0 || pct <= 0) return null
                      return (
                        <Tooltip key={seg.id} title={`${seg.label}: ${formatBytes(seg.bytes)}`}>
                          <Box
                            sx={{
                              width: `${Math.max(pct, 1.2)}%`,
                              bgcolor: seg.color,
                              borderRadius: '4px',
                              transition: 'width 260ms ease',
                            }}
                          />
                        </Tooltip>
                      )
                    })}
                  </Box>

                  <Box
                    sx={{
                      display: 'grid',
                      gridTemplateColumns: 'repeat(auto-fill, minmax(195px, 1fr))',
                      gap: 1.25,
                    }}
                  >
                    {storageSegments.map((seg) => {
                      const pct = totalCap > 0 ? Math.round((seg.bytes / totalCap) * 100) : 0
                      return (
                        <Box
                          key={seg.id}
                          sx={{
                            p: 1.5,
                            borderRadius: '14px',
                            bgcolor: 'var(--md-surface)',
                            border: '1px solid var(--md-outline-variant)',
                            display: 'flex',
                            alignItems: 'center',
                            gap: 1.25,
                          }}
                        >
                          <Box
                            sx={{
                              width: 11,
                              height: 11,
                              borderRadius: '4px',
                              bgcolor: seg.color,
                              border: seg.bordered ? '1px solid var(--md-outline)' : 'none',
                              flexShrink: 0,
                            }}
                          />
                          <Box sx={{ flex: 1, minWidth: 0 }}>
                            <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-variant)' }} noWrap>
                              {seg.label}
                            </Typography>
                            <Typography
                              sx={{
                                fontSize: '0.88rem',
                                fontWeight: 600,
                                fontVariantNumeric: 'tabular-nums',
                              }}
                            >
                              {formatBytes(seg.bytes)}
                            </Typography>
                          </Box>
                          <Typography
                            sx={{
                              fontSize: '0.74rem',
                              color: 'var(--md-on-surface-muted)',
                              fontVariantNumeric: 'tabular-nums',
                              flexShrink: 0,
                            }}
                          >
                            {pct}%
                          </Typography>
                        </Box>
                      )
                    })}
                  </Box>
                </Box>
              )}

              {quota && (
                <Box
                  sx={{
                    p: 3,
                    borderRadius: '22px',
                    bgcolor: 'var(--md-surface-container-low)',
                    border: '1px solid var(--md-outline-variant)',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 2,
                  }}
                >
                  <Box
                    sx={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 1.5,
                      flexWrap: 'wrap',
                    }}
                  >
                    <Box>
                      <Typography sx={{ fontSize: '0.96rem', fontWeight: 600 }}>Текущие квоты</Typography>
                      <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)', mt: 0.2 }}>
                        Активные лимиты, из которых складывается доступный объём хранилища
                      </Typography>
                    </Box>
                    <Chip
                      size="small"
                      label={`Итого: ${formatBytes(totalCap)}`}
                      sx={{
                        height: 28,
                        px: 0.75,
                        borderRadius: '14px',
                        fontWeight: 600,
                        bgcolor: 'var(--md-primary-container)',
                        color: 'var(--md-on-primary-container)',
                        fontVariantNumeric: 'tabular-nums',
                      }}
                    />
                  </Box>

                  {totalUsed > totalCap && (
                    <Alert severity="warning" sx={{ borderRadius: '14px' }}>
                      Текущее использование ({formatBytes(totalUsed)}) превышает доступную квоту (
                      {formatBytes(totalCap)}). Загрузка новых файлов временно недоступна до освобождения места или
                      расширения квоты.
                    </Alert>
                  )}

                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.15 }}>
                    {baseQuota && (
                      <Box
                        sx={{
                          p: 1.75,
                          borderRadius: '16px',
                          bgcolor: 'var(--md-surface)',
                          border: '1px solid var(--md-outline-variant)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-between',
                          gap: 1.5,
                          flexWrap: 'wrap',
                        }}
                      >
                        <Box sx={{ minWidth: 0 }}>
                          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                            <Typography sx={{ fontSize: '0.88rem', fontWeight: 600 }}>Базовая квота</Typography>
                            <Chip
                              size="small"
                              label="Постоянная"
                              sx={{
                                height: 22,
                                borderRadius: '11px',
                                fontSize: '0.72rem',
                                fontWeight: 600,
                                bgcolor: 'var(--md-secondary-container)',
                                color: 'var(--md-on-secondary-container)',
                              }}
                            />
                          </Box>
                          <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-variant)', mt: 0.3 }}>
                            Основной бессрочный лимит вашей учётной записи
                          </Typography>
                        </Box>
                        <Typography
                          sx={{
                            fontSize: '0.98rem',
                            fontWeight: 600,
                            fontVariantNumeric: 'tabular-nums',
                            flexShrink: 0,
                          }}
                        >
                          {formatBytes(baseQuota.capacity)}
                        </Typography>
                      </Box>
                    )}

                    {tempQuotas.map((tq) => (
                      <Box
                        key={tq.id}
                        sx={{
                          p: 1.75,
                          borderRadius: '16px',
                          bgcolor: 'var(--md-surface)',
                          border: '1px solid var(--md-outline-variant)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-between',
                          gap: 1.5,
                          flexWrap: 'wrap',
                        }}
                      >
                        <Box sx={{ minWidth: 0 }}>
                          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                            <Typography sx={{ fontSize: '0.88rem', fontWeight: 600 }}>Временная квота</Typography>
                            <Chip
                              size="small"
                              label="Временная"
                              sx={{
                                height: 22,
                                borderRadius: '11px',
                                fontSize: '0.72rem',
                                fontWeight: 600,
                                bgcolor: 'var(--md-tertiary-container)',
                                color: 'var(--md-on-tertiary-container)',
                              }}
                            />
                          </Box>
                          <Typography sx={{ fontSize: '0.78rem', color: 'var(--md-on-surface-variant)', mt: 0.3 }}>
                            Действует до {formatDateTime(tq.expires_at)}
                          </Typography>
                        </Box>
                        <Typography
                          sx={{
                            fontSize: '0.98rem',
                            fontWeight: 600,
                            color: 'var(--md-primary)',
                            fontVariantNumeric: 'tabular-nums',
                            flexShrink: 0,
                          }}
                        >
                          +{formatBytes(tq.capacity)}
                        </Typography>
                      </Box>
                    ))}

                    {activeQuotas.length === 0 && (
                      <Typography sx={{ fontSize: '0.82rem', color: 'var(--md-on-surface-variant)' }}>
                        Активных записей квот не найдено.
                      </Typography>
                    )}
                  </Box>
                </Box>
              )}
            </>
          )}
        </Box>
      </Box>

      <ConfirmDialog
        open={Boolean(revokeTarget)}
        title="Завершить сеанс?"
        description={`Устройство «${revokeTarget?.agent ?? ''}» будет отключено от аккаунта.`}
        confirmLabel="Завершить"
        busy={revokeSession.isPending}
        onConfirm={() => revokeTarget && revokeSession.mutate(revokeTarget.id)}
        onClose={() => setRevokeTarget(null)}
      />

      <ConfirmDialog
        open={casinoConfirmOpen}
        title="Вы уверены?"
        description="Это экспериментальная функция."
        confirmLabel="Да, сыграть"
        confirmColor="warning"
        onConfirm={() => {
          setCasinoConfirmOpen(false)
          setCasinoOpen(true)
        }}
        onClose={() => setCasinoConfirmOpen(false)}
      />

      <StorageCasinoModal open={casinoOpen} onClose={() => setCasinoOpen(false)} />
    </Box>
  )
}

function PaletteStar({ active, color }: { active: boolean; color: string }) {
  const starRef = useRef<HTMLDivElement | null>(null)
  const angleRef = useRef(0)

  useEffect(() => {
    const el = starRef.current
    if (!el) return

    const reducedMotion =
      typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

    if (reducedMotion) {
      angleRef.current = 0
      el.style.transform = 'rotate(0deg)'
      return
    }

    let rafId = 0

    if (active) {
      let lastTime = performance.now()
      const degPerMs = 360 / 22000

      const tick = (now: number) => {
        const dt = Math.max(0, now - lastTime)
        lastTime = now
        angleRef.current = (angleRef.current + dt * degPerMs) % 360
        el.style.transform = `rotate(${angleRef.current.toFixed(3)}deg)`
        rafId = requestAnimationFrame(tick)
      }

      rafId = requestAnimationFrame(tick)
      return () => cancelAnimationFrame(rafId)
    }

    let startAngle = ((angleRef.current % 360) + 360) % 360
    if (startAngle > 180) startAngle -= 360
    if (Math.abs(startAngle) < 0.05) {
      angleRef.current = 0
      el.style.transform = 'rotate(0deg)'
      return
    }

    const startTime = performance.now()
    const duration = Math.min(620, Math.max(360, 320 + Math.abs(startAngle) * 1.8))

    const easeOutBack = (t: number) => {
      const c1 = 1.15
      const c3 = c1 + 1
      return 1 + c3 * Math.pow(t - 1, 3) + c1 * Math.pow(t - 1, 2)
    }

    const settle = (now: number) => {
      const t = Math.min(1, (now - startTime) / duration)
      const current = startAngle * (1 - easeOutBack(t))
      angleRef.current = ((current % 360) + 360) % 360
      el.style.transform = `rotate(${current.toFixed(3)}deg)`
      if (t < 1) {
        rafId = requestAnimationFrame(settle)
      } else {
        angleRef.current = 0
        el.style.transform = 'rotate(0deg)'
      }
    }

    rafId = requestAnimationFrame(settle)
    return () => cancelAnimationFrame(rafId)
  }, [active])

  return (
    <Box
      ref={starRef}
      sx={{
        position: 'absolute',
        inset: 0,
        color,
        willChange: active ? 'transform' : 'auto',
      }}
    >
      <M3VectorShape kind="cookie" />
    </Box>
  )
}

function ThemeMiniPreview({ mode, preset }: { mode: ThemeType; preset: PalettePreset }) {
  const renderAppMock = (dark: boolean) => {
    const t = dark ? preset.dark : preset.light
    return (
      <Box
        sx={{
          position: 'absolute',
          inset: 0,
          bgcolor: t.surfaceDim,
          p: '7px',
          display: 'flex',
          gap: '6px',
        }}
      >
        <Box sx={{ width: '28%', display: 'flex', flexDirection: 'column', gap: '4px', pt: '2px' }}>
          <Box sx={{ height: 7, borderRadius: '4px', bgcolor: t.secondaryContainer, p: '1.5px 4px', display: 'flex', alignItems: 'center' }}>
            <Box sx={{ height: 3, width: '65%', borderRadius: '2px', bgcolor: t.primary }} />
          </Box>
          <Box sx={{ height: 4, width: '78%', borderRadius: '2px', bgcolor: t.surfaceContainerHigh }} />
          <Box sx={{ height: 4, width: '62%', borderRadius: '2px', bgcolor: t.surfaceContainerHigh }} />
        </Box>
        <Box
          sx={{
            flex: 1,
            borderRadius: '7px',
            bgcolor: t.surface,
            border: `1px solid ${t.outlineVariant}`,
            p: '6px',
            display: 'flex',
            flexDirection: 'column',
            gap: '5px',
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: '4px' }}>
            <Box sx={{ height: 5, width: '48%', borderRadius: '3px', bgcolor: t.primary, opacity: 0.75 }} />
            <Box sx={{ width: 7, height: 7, borderRadius: '50%', bgcolor: t.secondaryContainer }} />
          </Box>
          <Box sx={{ height: 4, width: '88%', borderRadius: '2px', bgcolor: t.surfaceContainer }} />
          <Box sx={{ height: 4, width: '70%', borderRadius: '2px', bgcolor: t.surfaceContainer }} />
        </Box>
      </Box>
    )
  }

  const renderSystemIllustration = () => {
    const lt = preset.light
    const dt = preset.dark
    return (
      <Box
        sx={{
          position: 'absolute',
          inset: 0,
          background: `linear-gradient(122deg, ${lt.surfaceDim} 0% 49.5%, ${dt.surfaceDim} 50.5% 100%)`,
          overflow: 'hidden',
        }}
      >
        {/* Light mini window (top-left) */}
        <Box
          sx={{
            position: 'absolute',
            top: 7,
            left: 8,
            width: '56%',
            height: 44,
            borderRadius: '7px',
            bgcolor: lt.surface,
            border: `1px solid ${lt.outlineVariant}`,
            boxShadow: '0 2px 6px rgba(0, 0, 0, 0.08)',
            p: '5px 6px',
            display: 'flex',
            flexDirection: 'column',
            gap: '4px',
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
            <Box sx={{ width: 6, height: 6, borderRadius: '50%', bgcolor: lt.primary }} />
            <Box sx={{ height: 4, width: '52%', borderRadius: '2px', bgcolor: lt.secondaryContainer }} />
          </Box>
          <Box sx={{ height: 3.5, width: '86%', borderRadius: '2px', bgcolor: lt.surfaceContainer }} />
          <Box sx={{ height: 3.5, width: '64%', borderRadius: '2px', bgcolor: lt.surfaceContainerHigh }} />
        </Box>

        {/* Dark mini window (bottom-right, cleanly overlapping) */}
        <Box
          sx={{
            position: 'absolute',
            bottom: 7,
            right: 8,
            width: '56%',
            height: 44,
            borderRadius: '7px',
            bgcolor: dt.surface,
            border: `1px solid ${dt.outline}`,
            boxShadow: '0 4px 12px rgba(0, 0, 0, 0.32)',
            p: '5px 6px',
            display: 'flex',
            flexDirection: 'column',
            gap: '4px',
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
            <Box sx={{ width: 6, height: 6, borderRadius: '50%', bgcolor: dt.primary }} />
            <Box sx={{ height: 4, width: '52%', borderRadius: '2px', bgcolor: dt.secondaryContainer }} />
          </Box>
          <Box sx={{ height: 3.5, width: '86%', borderRadius: '2px', bgcolor: dt.surfaceContainer }} />
          <Box sx={{ height: 3.5, width: '64%', borderRadius: '2px', bgcolor: dt.surfaceContainerHigh }} />
        </Box>
      </Box>
    )
  }

  return (
    <Box
      sx={{
        position: 'relative',
        height: 68,
        borderRadius: '11px',
        overflow: 'hidden',
        border: '1px solid var(--md-outline-variant)',
      }}
    >
      {mode === 'light' && renderAppMock(false)}
      {mode === 'dark' && renderAppMock(true)}
      {mode === 'system' && renderSystemIllustration()}
    </Box>
  )
}

function ProfileForm({
  me,
  mutation,
}: {
  me: { username: string; first_name?: string | null; second_name?: string | null }
  mutation: {
    mutate: (v: { first_name: string; second_name: string }) => void
    isPending: boolean
    isError: boolean
    error: unknown
  }
}) {
  const [firstName, setFirstName] = useState(me.first_name ?? '')
  const [secondName, setSecondName] = useState(me.second_name ?? '')

  useEffect(() => {
    setFirstName(me.first_name ?? '')
    setSecondName(me.second_name ?? '')
  }, [me.first_name, me.second_name])

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      <Typography sx={{ fontSize: '0.92rem', fontWeight: 600 }}>Личные данные</Typography>
      {mutation.isError && <Alert severity="error">{errorMessage(mutation.error)}</Alert>}
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 2 }}>
        <TextField label="Имя" value={firstName} onChange={(e) => setFirstName(e.target.value)} fullWidth />
        <TextField label="Фамилия" value={secondName} onChange={(e) => setSecondName(e.target.value)} fullWidth />
      </Box>
      <Box>
        <Button
          variant="contained"
          disabled={mutation.isPending}
          onClick={() => mutation.mutate({ first_name: firstName.trim(), second_name: secondName.trim() })}
        >
          Сохранить
        </Button>
      </Box>
    </Box>
  )
}

function PasswordForm({
  mutation,
}: {
  mutation: {
    mutate: (v: { current_password: string; new_password: string }) => void
    isPending: boolean
    isError: boolean
    error: unknown
  }
}) {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [submitted, setSubmitted] = useState(false)

  const currentErr = submitted && !current ? 'Введите текущий пароль' : null
  const nextErr =
    (submitted || next.length > 0) && next.length < 8 ? 'Минимум 8 символов' : null
  const confirmErr =
    (submitted || confirm.length > 0) && next !== confirm ? 'Пароли не совпадают' : null

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setSubmitted(true)
    if (!current || next.length < 8 || next !== confirm) return
    mutation.mutate({ current_password: current, new_password: next })
    setCurrent('')
    setNext('')
    setConfirm('')
    setSubmitted(false)
  }

  return (
    <Box component="form" onSubmit={handleSubmit} noValidate sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      <Typography sx={{ fontSize: '0.92rem', fontWeight: 600 }}>Смена пароля</Typography>
      {mutation.isError && <Alert severity="error">{errorMessage(mutation.error)}</Alert>}
      <TextField
        label="Текущий пароль"
        type="password"
        fullWidth
        value={current}
        onChange={(e) => setCurrent(e.target.value)}
        error={Boolean(currentErr)}
        helperText={currentErr ?? undefined}
        autoComplete="current-password"
      />
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 2 }}>
        <TextField
          label="Новый пароль"
          type="password"
          fullWidth
          value={next}
          onChange={(e) => setNext(e.target.value)}
          error={Boolean(nextErr)}
          helperText={nextErr ?? 'Минимум 8 символов'}
          autoComplete="new-password"
        />
        <TextField
          label="Повторите новый пароль"
          type="password"
          fullWidth
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
          error={Boolean(confirmErr)}
          helperText={confirmErr ?? undefined}
          autoComplete="new-password"
        />
      </Box>
      <Box>
        <Button type="submit" variant="contained" disabled={mutation.isPending}>
          Изменить пароль
        </Button>
      </Box>
    </Box>
  )
}
