import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Alert, Box, Button, Stack, TextField } from '@mui/material'
import { useNavigate } from 'react-router'
import AuthLayout from '@/widgets/auth/AuthLayout'
import { useAuthStore } from '@/app/store/auth'
import { errorMessage } from '@/shared/api/client'
import { M3MorphLoader } from '@/shared/ui/expressive'

const schema = z
  .object({
    username: z
      .string()
      .min(3, 'Минимум 3 символа')
      .regex(/^[a-zA-Z0-9_.-]+$/, 'Только латиница, цифры, точка, дефис и подчёркивание'),
    password: z.string().min(8, 'Минимум 8 символов'),
    confirm: z.string(),
    first_name: z.string().optional(),
    second_name: z.string().optional(),
  })
  .refine((v) => v.password === v.confirm, { message: 'Пароли не совпадают', path: ['confirm'] })

type FormValues = z.infer<typeof schema>

export default function RegisterPage() {
  const registerUser = useAuthStore((s) => s.register)
  const navigate = useNavigate()
  const [serverError, setServerError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({ resolver: zodResolver(schema) })

  const onSubmit = async (values: FormValues) => {
    setServerError(null)
    try {
      await registerUser({
        username: values.username,
        password: values.password,
        first_name: values.first_name || null,
        second_name: values.second_name || null,
      })
      navigate('/', { replace: true })
    } catch (e) {
      setServerError(errorMessage(e))
    }
  }

  return (
    <AuthLayout mode="register" title="Создать аккаунт" subtitle="Заполните данные для работы в Серчи">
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
        <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1.5 }}>
          <TextField {...register('first_name')} label="Имя" placeholder="Необязательно" fullWidth />
          <TextField {...register('second_name')} label="Фамилия" placeholder="Необязательно" fullWidth />
        </Box>
        <TextField
          {...register('password')}
          label="Пароль"
          type="password"
          fullWidth
          autoComplete="new-password"
          error={Boolean(errors.password)}
          helperText={errors.password?.message}
        />
        <TextField
          {...register('confirm')}
          label="Повторите пароль"
          type="password"
          fullWidth
          autoComplete="new-password"
          error={Boolean(errors.confirm)}
          helperText={errors.confirm?.message}
        />
        <Button type="submit" fullWidth variant="contained" size="large" disabled={isSubmitting} sx={{ mt: 0.5 }}>
          {isSubmitting ? <M3MorphLoader size={18} /> : 'Создать аккаунт'}
        </Button>
      </Stack>
    </AuthLayout>
  )
}
