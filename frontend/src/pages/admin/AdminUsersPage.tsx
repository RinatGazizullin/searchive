import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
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
  Switch,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Tooltip,
  Typography,
} from "@mui/material";
import SearchIcon from "@mui/icons-material/Search";
import SavingsOutlinedIcon from "@mui/icons-material/SavingsOutlined";
import BlockOutlinedIcon from "@mui/icons-material/BlockOutlined";
import CheckCircleOutlineIcon from "@mui/icons-material/CheckCircleOutline";
import DeleteOutlineIcon from "@mui/icons-material/DeleteOutline";
import { adminApi } from "@/shared/api/endpoints";
import { errorMessage } from "@/shared/api/client";
import { useAuthStore } from "@/app/store/auth";
import { ErrorState, LoadingState } from "@/shared/ui/states";
import { ConfirmDialog } from "@/shared/ui/ConfirmDialog";
import { UserCell } from "@/shared/ui/users";
import { toast } from "@/shared/ui/toast";
import { formatBytes, formatDate, formatDateTime } from "@/shared/lib/format";
import { SYSTEM_ROLE_LABELS } from "@/shared/lib/labels";
import type { Quota, SystemRole, User } from "@/shared/api/types";

const SYSTEM_ROLES: SystemRole[] = ["user", "moderator", "admin"];

export default function AdminUsersPage() {
  const queryClient = useQueryClient();
  const [search, setSearch] = useState("");
  const [quotaTarget, setQuotaTarget] = useState<User | null>(null);
  const [disableTarget, setDisableTarget] = useState<User | null>(null);

  const usersQuery = useQuery({
    queryKey: ["admin-users", search],
    queryFn: () => adminApi.listUsers({ search: search || undefined, limit: 100 }),
  });

  const invalidate = () => void queryClient.invalidateQueries({ queryKey: ["admin-users"] });

  const roleMutation = useMutation({
    mutationFn: ({ userId, role }: { userId: number; role: SystemRole }) =>
      adminApi.updateUserRole(userId, role),
    onSuccess: () => {
      invalidate();
      toast("Системная роль обновлена");
    },
  });

  const disableMutation = useMutation({
    mutationFn: ({ userId, disabled }: { userId: number; disabled: boolean }) =>
      adminApi.setUserDisabled(userId, disabled),
    onSuccess: (_, vars) => {
      invalidate();
      setDisableTarget(null);
      toast(vars.disabled ? "Пользователь заблокирован" : "Пользователь разблокирован");
    },
  });

  const me = useAuthStore((s) => s.user?.id);

  return (
    <Box sx={{ width: "100%" }}>
      <Box
        sx={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 2,
          mb: 2.5,
          flexWrap: "wrap",
        }}
      >
        <Box>
          <Typography
            sx={{
              fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
              fontSize: "1.375rem",
              fontWeight: 500,
              letterSpacing: "-0.02em",
            }}
          >
            Пользователи
          </Typography>
          <Typography sx={{ fontSize: "0.8125rem", color: "var(--md-on-surface-muted)", mt: 0.25 }}>
            Управление ролями, блокировками и квотами хранилища
          </Typography>
        </Box>
        <TextField
          size="small"
          placeholder="Поиск по логину"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          slotProps={{
            input: {
              startAdornment: (
                <InputAdornment position="start">
                  <SearchIcon fontSize="small" />
                </InputAdornment>
              ),
            },
          }}
          sx={{ width: 260 }}
        />
      </Box>

      {usersQuery.isLoading && <LoadingState />}
      {usersQuery.isError && (
        <ErrorState
          message={errorMessage(usersQuery.error)}
          onRetry={() => void usersQuery.refetch()}
        />
      )}

      {(usersQuery.data?.length ?? 0) > 0 && (
        <Box
          sx={{
            borderRadius: "18px",
            bgcolor: "var(--md-surface-container-low)",
            border: "1px solid var(--md-outline-variant)",
            overflow: "hidden",
          }}
        >
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Пользователь</TableCell>
                <TableCell sx={{ width: 180 }}>Системная роль</TableCell>
                <TableCell sx={{ width: 150 }}>Зарегистрирован</TableCell>
                <TableCell sx={{ width: 140 }}>Статус</TableCell>
                <TableCell sx={{ width: 200 }} align="right" />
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
                      onChange={(e) =>
                        roleMutation.mutate({ userId: u.id, role: e.target.value as SystemRole })
                      }
                      sx={{ minWidth: 155 }}
                    >
                      {SYSTEM_ROLES.map((r) => (
                        <MenuItem key={r} value={r}>
                          {SYSTEM_ROLE_LABELS[r]}
                        </MenuItem>
                      ))}
                    </TextField>
                  </TableCell>
                  <TableCell sx={{ fontSize: "0.82rem", color: "var(--md-on-surface-variant)" }}>
                    {formatDate(u.created_at)}
                  </TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      icon={
                        u.is_disabled ? (
                          <BlockOutlinedIcon sx={{ fontSize: "14px !important" }} />
                        ) : (
                          <CheckCircleOutlineIcon sx={{ fontSize: "14px !important" }} />
                        )
                      }
                      label={u.is_disabled ? "Заблокирован" : "Активен"}
                      sx={{
                        height: 24,
                        borderRadius: "12px",
                        fontSize: "0.74rem",
                        bgcolor: u.is_disabled
                          ? "var(--md-error-container)"
                          : "var(--md-ok-container)",
                        color: u.is_disabled
                          ? "var(--md-on-error-container)"
                          : "var(--md-on-ok-container)",
                        "& .MuiChip-icon": { color: "inherit" },
                      }}
                    />
                  </TableCell>
                  <TableCell align="right">
                    <Box sx={{ display: "inline-flex", alignItems: "center", gap: 0.75 }}>
                      <Button
                        size="small"
                        variant="outlined"
                        startIcon={<SavingsOutlinedIcon sx={{ fontSize: 16 }} />}
                        onClick={() => setQuotaTarget(u)}
                      >
                        Квоты
                      </Button>
                      <Tooltip title={u.is_disabled ? "Разблокировать" : "Заблокировать"}>
                        <span>
                          <Switch
                            size="small"
                            checked={!u.is_disabled}
                            disabled={u.id === me}
                            onChange={(e) => {
                              if (!e.target.checked) setDisableTarget(u);
                              else disableMutation.mutate({ userId: u.id, disabled: false });
                            }}
                          />
                        </span>
                      </Tooltip>
                    </Box>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      )}

      {quotaTarget && <QuotaDialog user={quotaTarget} onClose={() => setQuotaTarget(null)} />}

      <ConfirmDialog
        open={Boolean(disableTarget)}
        title="Заблокировать пользователя?"
        description={`Учётная запись @${disableTarget?.username ?? ""} потеряет доступ к системе до разблокировки.`}
        confirmLabel="Заблокировать"
        busy={disableMutation.isPending}
        onConfirm={() =>
          disableTarget && disableMutation.mutate({ userId: disableTarget.id, disabled: true })
        }
        onClose={() => setDisableTarget(null)}
      />
    </Box>
  );
}

function QuotaDialog({ user, onClose }: { user: User; onClose: () => void }) {
  const queryClient = useQueryClient();
  const [baseCapacity, setBaseCapacity] = useState("");
  const [baseError, setBaseError] = useState<string | null>(null);
  const [tempCapacity, setTempCapacity] = useState("");
  const [tempExpires, setTempExpires] = useState("");
  const [tempError, setTempError] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState<Quota | null>(null);

  const quotasQuery = useQuery({
    queryKey: ["admin-quotas", user.id],
    queryFn: () => adminApi.listUserQuotas(user.id),
  });

  const invalidate = () =>
    void queryClient.invalidateQueries({ queryKey: ["admin-quotas", user.id] });

  const setBase = useMutation({
    mutationFn: (capacity: number) => adminApi.setBaseQuota(user.id, capacity),
    onSuccess: () => {
      invalidate();
      setBaseCapacity("");
      setBaseError(null);
      toast("Базовая квота обновлена");
    },
  });
  const addTemp = useMutation({
    mutationFn: () =>
      adminApi.addTemporaryQuota(
        user.id,
        Number(tempCapacity),
        new Date(tempExpires).toISOString(),
      ),
    onSuccess: () => {
      invalidate();
      setTempCapacity("");
      setTempExpires("");
      setTempError(null);
      toast("Временная квота выдана");
    },
  });
  const deleteQuota = useMutation({
    mutationFn: (quotaId: number) => adminApi.deleteQuota(quotaId),
    onSuccess: () => {
      invalidate();
      setConfirmDelete(null);
      toast("Квота удалена");
    },
  });

  const summary = quotasQuery.data?.summary;
  const baseQuota = (quotasQuery.data?.quotas ?? []).find(
    (q) => q.expires_at === null || q.expires_at === undefined,
  );
  const tempQuotas = (quotasQuery.data?.quotas ?? []).filter((q) => q !== baseQuota);

  const submitBase = () => {
    const val = Number(baseCapacity);
    if (!baseCapacity.trim() || !Number.isFinite(val) || val <= 0) {
      setBaseError("Укажите положительный размер в байтах");
      return;
    }
    setBaseError(null);
    setBase.mutate(val);
  };

  const submitTemp = () => {
    const val = Number(tempCapacity);
    if (!tempCapacity.trim() || val <= 0 || !tempExpires) {
      setTempError("Укажите размер и дату окончания");
      return;
    }
    setTempError(null);
    addTemp.mutate();
  };

  return (
    <Dialog open onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>Квоты пользователя @{user.username}</DialogTitle>
      <DialogContent sx={{ pt: "12px !important" }}>
        {summary && (
          <Box
            sx={{
              display: "grid",
              gridTemplateColumns: "repeat(3, 1fr)",
              gap: 1.5,
              mb: 2.5,
            }}
          >
            <Box
              sx={{
                p: 1.5,
                borderRadius: "14px",
                bgcolor: "var(--md-surface-dim)",
                border: "1px solid var(--md-outline-variant)",
              }}
            >
              <Typography sx={{ fontSize: "0.73rem", color: "var(--md-on-surface-muted)" }}>
                Занято
              </Typography>
              <Typography sx={{ fontWeight: 600, fontSize: "0.95rem", mt: 0.25 }}>
                {formatBytes(summary.used_bytes)}
              </Typography>
            </Box>
            <Box
              sx={{
                p: 1.5,
                borderRadius: "14px",
                bgcolor: "var(--md-surface-dim)",
                border: "1px solid var(--md-outline-variant)",
              }}
            >
              <Typography sx={{ fontSize: "0.73rem", color: "var(--md-on-surface-muted)" }}>
                Резерв
              </Typography>
              <Typography sx={{ fontWeight: 600, fontSize: "0.95rem", mt: 0.25 }}>
                {formatBytes(summary.reserved_bytes)}
              </Typography>
            </Box>
            <Box
              sx={{
                p: 1.5,
                borderRadius: "14px",
                bgcolor:
                  summary.available_bytes <= 0
                    ? "var(--md-error-container)"
                    : "var(--md-ok-container)",
                color:
                  summary.available_bytes <= 0
                    ? "var(--md-on-error-container)"
                    : "var(--md-on-ok-container)",
              }}
            >
              <Typography sx={{ fontSize: "0.73rem", opacity: 0.85 }}>Доступно</Typography>
              <Typography sx={{ fontWeight: 600, fontSize: "0.95rem", mt: 0.25 }}>
                {formatBytes(summary.available_bytes)}
              </Typography>
            </Box>
          </Box>
        )}

        <Typography sx={{ fontSize: "0.86rem", fontWeight: 600, mb: 1 }}>Базовая квота</Typography>
        <Box sx={{ display: "flex", alignItems: "flex-start", gap: 1, mb: 1 }}>
          <TextField
            size="small"
            label="Ёмкость, байт"
            value={baseCapacity}
            onChange={(e) => {
              setBaseCapacity(e.target.value.replace(/\D/g, ""));
              if (baseError) setBaseError(null);
            }}
            error={Boolean(baseError)}
            helperText={baseError ?? undefined}
            slotProps={{ htmlInput: { inputMode: "numeric" } }}
            sx={{ maxWidth: 220 }}
          />
          <Button
            variant="outlined"
            disabled={setBase.isPending}
            onClick={submitBase}
            sx={{ mt: 0.25 }}
          >
            Установить
          </Button>
        </Box>
        {baseQuota && (
          <Typography variant="caption" color="text.secondary" display="block">
            Текущая: {formatBytes(baseQuota.capacity)}
          </Typography>
        )}
        {setBase.isError && (
          <Alert severity="error" sx={{ mt: 1 }}>
            {errorMessage(setBase.error)}
          </Alert>
        )}

        <Divider sx={{ my: 2.25 }} />

        <Typography sx={{ fontSize: "0.86rem", fontWeight: 600, mb: 0.75 }}>
          Временные квоты
        </Typography>
        <List dense disablePadding sx={{ mb: 1.5 }}>
          {tempQuotas.map((q) => (
            <ListItem
              key={q.id}
              sx={{
                px: 1.5,
                py: 0.75,
                mb: 0.75,
                borderRadius: "12px",
                bgcolor: "var(--md-surface-dim)",
                border: "1px solid var(--md-outline-variant)",
              }}
              secondaryAction={
                <IconButton size="small" color="error" onClick={() => setConfirmDelete(q)}>
                  <DeleteOutlineIcon fontSize="small" />
                </IconButton>
              }
            >
              <ListItemText
                primary={formatBytes(q.capacity)}
                secondary={`до ${formatDateTime(q.expires_at)}`}
              />
            </ListItem>
          ))}
          {tempQuotas.length === 0 && (
            <Typography sx={{ fontSize: "0.82rem", color: "var(--md-on-surface-muted)", py: 1 }}>
              Временных квот нет
            </Typography>
          )}
        </List>

        <Box sx={{ display: "flex", alignItems: "flex-start", gap: 1, flexWrap: "wrap" }}>
          <TextField
            size="small"
            label="Байт"
            value={tempCapacity}
            onChange={(e) => {
              setTempCapacity(e.target.value.replace(/\D/g, ""));
              if (tempError) setTempError(null);
            }}
            slotProps={{ htmlInput: { inputMode: "numeric" } }}
            sx={{ maxWidth: 150 }}
          />
          <TextField
            size="small"
            type="date"
            label="Действует до"
            slotProps={{ inputLabel: { shrink: true } }}
            value={tempExpires}
            onChange={(e) => {
              setTempExpires(e.target.value);
              if (tempError) setTempError(null);
            }}
          />
          <Button
            variant="outlined"
            disabled={addTemp.isPending}
            onClick={submitTemp}
            sx={{ mt: 0.25 }}
          >
            Выдать
          </Button>
        </Box>
        {tempError && (
          <Typography sx={{ fontSize: "0.74rem", color: "var(--md-error)", mt: 0.75 }}>
            {tempError}
          </Typography>
        )}
        {addTemp.isError && (
          <Alert severity="error" sx={{ mt: 1 }}>
            {errorMessage(addTemp.error)}
          </Alert>
        )}
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2.5 }}>
        <Button onClick={onClose} color="inherit">
          Закрыть
        </Button>
      </DialogActions>

      <ConfirmDialog
        open={Boolean(confirmDelete)}
        title="Удалить временную квоту?"
        description={`Квота #${confirmDelete?.id ?? ""} на ${formatBytes(confirmDelete?.capacity)} будет удалена.`}
        confirmLabel="Удалить"
        busy={deleteQuota.isPending}
        onConfirm={() => confirmDelete && deleteQuota.mutate(confirmDelete.id)}
        onClose={() => setConfirmDelete(null)}
      />
    </Dialog>
  );
}
