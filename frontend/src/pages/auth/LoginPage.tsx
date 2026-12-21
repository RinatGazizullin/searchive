import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Alert, Button, Stack, TextField } from '@mui/material'
import { useLocation, useNavigate } from 'react-router'
import AuthLayout from '@/widgets/auth/AuthLayout'
import { useAuthStore } from '@/app/store/auth'
import { errorMessage } from '@/shared/api/client'
import { M3MorphLoader } from '@/shared/ui/expressive'

const schema = z.object({
  username: z.string().min(1, 'Введите имя пользователя'),
  password: z.string().min(1, 'Введите пароль'),
})

type FormValues = z.infer<typeof schema>

export default function LoginPage() {
  const login = useAuthStore((s) => s.login)
  const navigate = useNavigate()
  const location = useLocation()
  const [serverError, setServerError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({ resolver: zodResolver(schema) })

  const onSubmit = async (values: FormValues) => {
    setServerError(null)
    try {
      await login(values.username, values.password)
      const from = (location.state as { from?: string } | null)?.from
      navigate(from && from !== '/login' ? from : '/', { replace: true })
    } catch (e) {
      setServerError(errorMessage(e))
    }
  }

  return (
    <AuthLayout mode="login" title="Добро пожаловать" subtitle="Войдите в свой аккаунт Серчи">
      <Stack component="form" onSubmit={handleSubmit(onSubmit)} spacing={2} noValidate>
        {serverError && <Alert severity="error" sx={{ borderRadius: '12px' }}>{serverError}</Alert>}
        <TextField
          {...register('username')}
          label="Имя пользователя"
          fullWidth
          autoComplete="username"
          autoFocus
          error={Boolean(errors.username)}
          helperText={errors.username?.message}
        />
        <TextField
          {...register('password')}
          label="Пароль"
          type="password"
          fullWidth
          autoComplete="current-password"
          error={Boolean(errors.password)}
          helperText={errors.password?.message}
        />
        <Button type="submit" fullWidth variant="contained" size="large" disabled={isSubmitting} sx={{ mt: 0.5 }}>
          {isSubmitting ? <M3MorphLoader size={18} /> : 'Войти'}
        </Button>
      </Stack>
    </AuthLayout>
  )
}
