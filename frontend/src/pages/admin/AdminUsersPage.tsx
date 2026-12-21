import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  IconButton,
  InputAdornment,
  List,
  ListItem,
  ListItemText,
  MenuItem,
  Paper,
  Snackbar,
  Switch,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material'
import SearchIcon from '@mui/icons-material/Search'
import SavingsIcon from '@mui/icons-material/Savings'
import BlockIcon from '@mui/icons-material/Block'
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import { adminApi } from '@/shared/api/endpoints'
import { errorMessage } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { ErrorState, LoadingState } from '@/shared/ui/states'
import { UserCell } from '@/shared/ui/users'
import { formatBytes, formatDate, formatDateTime } from '@/shared/lib/format'
import { SYSTEM_ROLE_LABELS } from '@/shared/lib/labels'
import type { Quota, SystemRole, User } from '@/shared/api/types'

const SYSTEM_ROLES: SystemRole[] = ['user', 'moderator', 'admin']

export default function AdminUsersPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [quotaTarget, setQuotaTarget] = useState<User | null>(null)
  const [snack, setSnack] = useState<string | null>(null)

  const usersQuery = useQuery({
    queryKey: ['admin-users', search],
    queryFn: () => adminApi.listUsers({ search: search || undefined, limit: 100 }),
  })

  const invalidate = () => void queryClient.invalidateQueries({ queryKey: ['admin-users'] })

  const roleMutation = useMutation({
    mutationFn: ({ userId, role }: { userId: number; role: SystemRole }) => adminApi.updateUserRole(userId, role),
    onSuccess: () => {
      invalidate()
      setSnack('Роль обновлена')
    },
  })

  const disableMutation = useMutation({
    mutationFn: ({ userId, disabled }: { userId: number; disabled: boolean }) => adminApi.setUserDisabled(userId, disabled),
    onSuccess: (_, vars) => {
      invalidate()
      setSnack(vars.disabled ? 'Пользователь заблокирован' : 'Пользователь разблокирован')
    },
  })

  const me = useAuthStore((s) => s.user?.id)

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
        <Typography variant="h5" sx={{ flex: 1 }}>
          Пользователи
        </Typography>
        <TextField
          size="small"
          placeholder="Поиск по username"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          slotProps={{ input: { startAdornment: <InputAdornment position="start"><SearchIcon fontSize="small" /></InputAdornment> } }}
          sx={{ width: 260 }}
        />
      </Box>

      {usersQuery.isLoading && <LoadingState />}
      {usersQuery.isError && <ErrorState message={errorMessage(usersQuery.error)} onRetry={() => void usersQuery.refetch()} />}

      {(usersQuery.data?.length ?? 0) > 0 && (
        <Paper>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Пользователь</TableCell>
                <TableCell sx={{ width: 170 }}>Системная роль</TableCell>
                <TableCell sx={{ width: 140 }}>Зарегистрирован</TableCell>
                <TableCell sx={{ width: 90 }}>Статус</TableCell>
                <TableCell sx={{ width: 220 }} />
              </TableRow>
            </TableHead>
            <TableBody>
              {usersQuery.data!.map((u) => (
                <TableRow key={u.id} hover>
                  <TableCell>
                    <UserCell user={u} />
                  </TableCell>
                  <TableCell>
                    <TextField
                      select
                      size="small"
                      value={u.system_role}
                      disabled={u.id === me}
                      onChange={(e) => roleMutation.mutate({ userId: u.id, role: e.target.value as SystemRole })}
                      sx={{ minWidth: 150 }}
                    >
                      {SYSTEM_ROLES.map((r) => (
                        <MenuItem key={r} value={r}>
                          {SYSTEM_ROLE_LABELS[r]}
                        </MenuItem>
                      ))}
                    </TextField>
                  </TableCell>
                  <TableCell>{formatDate(u.created_at)}</TableCell>
                  <TableCell>
                    <Tooltip title={u.is_disabled ? 'Заблокирован' : 'Активен'}>
                      <Chip
                        size="small"
                        icon={u.is_disabled ? <BlockIcon /> : <CheckCircleOutlineIcon />}
                        label={u.is_disabled ? 'Заблокирован' : 'Активен'}
                        color={u.is_disabled ? 'error' : 'success'}
                        variant="outlined"
                      />
                    </Tooltip>
                  </TableCell>
                  <TableCell>
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
                      <Button size="small" startIcon={<SavingsIcon />} onClick={() => setQuotaTarget(u)}>
                        Квоты
                      </Button>
                      <Switch
                        size="small"
                        checked={!u.is_disabled}
                        disabled={u.id === me}
                        onChange={(e) => disableMutation.mutate({ userId: u.id, disabled: !e.target.checked })}
                      />
                    </Box>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Paper>
      )}

      {quotaTarget && <QuotaDialog user={quotaTarget} onClose={() => setQuotaTarget(null)} />}

      <Snackbar open={Boolean(snack)} autoHideDuration={2500} onClose={() => setSnack(null)} message={snack} />
    </Box>
  )
}

function QuotaDialog({ user, onClose }: { user: User; onClose: () => void }) {
  const queryClient = useQueryClient()
  const [baseCapacity, setBaseCapacity] = useState('')
  const [tempCapacity, setTempCapacity] = useState('')
  const [tempExpires, setTempExpires] = useState('')
  const [confirmDelete, setConfirmDelete] = useState<Quota | null>(null)

  const quotasQuery = useQuery({
    queryKey: ['admin-quotas', user.id],
    queryFn: () => adminApi.listUserQuotas(user.id),
  })

  const invalidate = () => void queryClient.invalidateQueries({ queryKey: ['admin-quotas', user.id] })

  const setBase = useMutation({
    mutationFn: (capacity: number) => adminApi.setBaseQuota(user.id, capacity),
    onSuccess: () => {
      invalidate()
      setBaseCapacity('')
    },
  })
  const addTemp = useMutation({
    mutationFn: () => adminApi.addTemporaryQuota(user.id, Number(tempCapacity), new Date(tempExpires).toISOString()),
    onSuccess: () => {
      invalidate()
      setTempCapacity('')
      setTempExpires('')
    },
  })
  const deleteQuota = useMutation({
    mutationFn: (quotaId: number) => adminApi.deleteQuota(quotaId),
    onSuccess: () => {
      invalidate()
      setConfirmDelete(null)
    },
  })

  const summary = quotasQuery.data?.summary
  const baseQuota = (quotasQuery.data?.quotas ?? []).find((q) => q.expires_at === null || q.expires_at === undefined)
  const tempQuotas = (quotasQuery.data?.quotas ?? []).filter((q) => q !== baseQuota)

  return (
    <Dialog open onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>Квоты — @{user.username}</DialogTitle>
      <DialogContent sx={{ pt: '8px !important' }}>
        {summary && (
          <Box sx={{ display: 'flex', gap: 3, mb: 2 }}>
            <Box>
              <Typography variant="caption" color="text.secondary">
                Занято
              </Typography>
              <Typography fontWeight={600}>{formatBytes(summary.used_bytes)}</Typography>
            </Box>
            <Box>
              <Typography variant="caption" color="text.secondary">
                Зарезервировано
              </Typography>
              <Typography fontWeight={600}>{formatBytes(summary.reserved_bytes)}</Typography>
            </Box>
            <Box>
              <Typography variant="caption" color="text.secondary">
                Доступно
              </Typography>
              <Typography fontWeight={600} color={summary.available_bytes <= 0 ? 'error' : 'success.main'}>
                {formatBytes(summary.available_bytes)}
              </Typography>
            </Box>
          </Box>
        )}

        <Typography variant="subtitle2" gutterBottom>
          Базовая квота
        </Typography>
        <Box sx={{ display: 'flex', gap: 1, mb: 1 }}>
          <TextField
            size="small"
            label="Ёмкость, байт"
            value={baseCapacity}
            onChange={(e) => setBaseCapacity(e.target.value.replace(/\D/g, ''))}
            slotProps={{ htmlInput: { inputMode: 'numeric' } }}
            sx={{ maxWidth: 220 }}
          />
          <Button
            variant="outlined"
            disabled={!baseCapacity || setBase.isPending}
            onClick={() => setBase.mutate(Number(baseCapacity))}
          >
            Установить
          </Button>
        </Box>
        {baseQuota && (
          <Typography variant="caption" color="text.secondary" display="block">
            Текущая: {formatBytes(baseQuota.capacity)} (квота #{baseQuota.id})
          </Typography>
        )}
        {setBase.isError && <Alert severity="error">{errorMessage(setBase.error)}</Alert>}

        <Divider sx={{ my: 2 }} />

        <Typography variant="subtitle2" gutterBottom>
          Временные квоты
        </Typography>
        <List dense>
          {tempQuotas.map((q) => (
            <ListItem
              key={q.id}
              secondaryAction={
                <IconButton size="small" color="error" onClick={() => setConfirmDelete(q)}>
                  <DeleteOutlineIcon fontSize="small" />
                </IconButton>
              }
            >
              <ListItemText primary={formatBytes(q.capacity)} secondary={`до ${formatDateTime(q.expires_at)}`} />
            </ListItem>
          ))}
          {tempQuotas.length === 0 && (
            <ListItem>
              <ListItemText primary="Временных квот нет" primaryTypographyProps={{ color: 'text.secondary', variant: 'body2' }} />
            </ListItem>
          )}
        </List>
        <Box sx={{ display: 'flex', gap: 1, mt: 1 }}>
          <TextField
            size="small"
            label="Байт"
            value={tempCapacity}
            onChange={(e) => setTempCapacity(e.target.value.replace(/\D/g, ''))}
            slotProps={{ htmlInput: { inputMode: 'numeric' } }}
            sx={{ maxWidth: 160 }}
          />
          <TextField
            size="small"
            type="date"
            label="Действует до"
            InputLabelProps={{ shrink: true }}
            value={tempExpires}
            onChange={(e) => setTempExpires(e.target.value)}
          />
          <Button
            variant="outlined"
            disabled={!tempCapacity || !tempExpires || addTemp.isPending}
            onClick={() => addTemp.mutate()}
          >
            Выдать
          </Button>
        </Box>
        {addTemp.isError && <Alert severity="error">{errorMessage(addTemp.error)}</Alert>}
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose} color="inherit">
          Закрыть
        </Button>
      </DialogActions>

      <ConfirmDeleteQuota quota={confirmDelete} busy={deleteQuota.isPending} onConfirm={() => confirmDelete && deleteQuota.mutate(confirmDelete.id)} onClose={() => setConfirmDelete(null)} />
    </Dialog>
  )
}

function ConfirmDeleteQuota({ quota, busy, onConfirm, onClose }: { quota: Quota | null; busy: boolean; onConfirm: () => void; onClose: () => void }) {
  return (
    <Dialog open={Boolean(quota)} onClose={onClose} maxWidth="xs" fullWidth>
      <DialogTitle>Удалить квоту?</DialogTitle>
      <DialogContent>
        <Typography>
          Квота #{quota?.id} на {formatBytes(quota?.capacity)} будет удалена.
        </Typography>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose} color="inherit">
          Отмена
        </Button>
        <Button color="error" variant="contained" disabled={busy} onClick={onConfirm}>
          Удалить
        </Button>
      </DialogActions>
    </Dialog>
  )
}