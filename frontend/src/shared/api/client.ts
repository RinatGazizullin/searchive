import type { ErrorCode, ErrorResponse } from './types'
import { getToken } from './token'

export class ApiError extends Error {
  readonly status: number
  readonly code: ErrorCode | string
  readonly details?: Record<string, unknown>
  readonly path?: string

  constructor(
    status: number,
    code: ErrorCode | string,
    message: string,
    details?: Record<string, unknown>,
    path?: string,
  ) {
    super(message)
    this.status = status
    this.code = code
    this.details = details
    this.path = path
  }
}

const UNAUTHORIZED_EVENT = 'searchive:unauthorized'
let unauthorizedSuppressed = false

export function setUnauthorizedSuppressed(suppressed: boolean): void {
  unauthorizedSuppressed = suppressed
}

export function onUnauthorized(listener: () => void): () => void {
  window.addEventListener(UNAUTHORIZED_EVENT, listener)
  return () => window.removeEventListener(UNAUTHORIZED_EVENT, listener)
}

function emitUnauthorized(): void {
  if (unauthorizedSuppressed) return
  window.dispatchEvent(new Event(UNAUTHORIZED_EVENT))
}

export function buildQuery(params: Record<string, string | number | boolean | undefined | null>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') continue
    search.set(key, String(value))
  }
  const qs = search.toString()
  return qs ? `?${qs}` : ''
}

async function parseError(response: Response, path: string): Promise<ApiError> {
  let code: ErrorCode | string = 'INTERNAL_ERROR'
  let message = `Ошибка ${response.status}`
  let details: Record<string, unknown> | undefined
  try {
    const body = (await response.json()) as ErrorResponse
    if (body?.error) {
      code = body.error.code
      message = body.error.message || message
      details = body.error.details
    }
  } catch {
    void 0
  }
  return new ApiError(response.status, code, message, details, path)
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  let payload: string | undefined
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }
  const response = await fetch(path, {
    method,
    headers,
    body: payload,
    credentials: 'include',
    cache: 'no-store',
  })
  if (response.status === 401 && !path.startsWith('/api/auth/')) {
    emitUnauthorized()
  }
  if (!response.ok) {
    throw await parseError(response, path)
  }
  if (response.status === 204) {
    return undefined as T
  }
  const text = await response.text()
  return (text ? JSON.parse(text) : undefined) as T
}

export const api = {
  get: <T>(path: string, params?: Record<string, string | number | boolean | undefined | null>) =>
    request<T>('GET', path + buildQuery(params ?? {})),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string, params?: Record<string, string | number | boolean | undefined | null>) =>
    request<T>('DELETE', path + buildQuery(params ?? {})),
}

const CONSTRAINT_ERROR_MESSAGES: Record<string, string> = {
  uq_app_user_username_lower: 'Пользователь с таким логином уже существует',
  uq_app_user_settings: 'Настройки уже привязаны к другому пользователю',
  uq_quota_base_per_user: 'Базовая квота для этого пользователя уже задана',
  uq_project_owner_name: 'У вас уже есть проект с таким названием',
  uq_file_node_active_name: 'Файл или папка с таким именем уже существует в этой директории',
  uq_invitation_pending_per_target: 'Активное приглашение для этого пользователя уже отправлено',
  uq_access_request_pending: 'Заявка на доступ к этому ресурсу уже отправлена и ожидает рассмотрения',
  uq_ownership_transfer_pending: 'Для этого проекта уже есть активный запрос на передачу владения',
  uq_snapshot_file_version: 'Версия с таким номером для этого файла уже существует',
  uq_file_lock_active_per_file: 'Этот файл уже заблокирован другим пользователем',
  uq_file_content_snapshot: 'Содержимое для этой версии файла уже проиндексировано',
  uq_processing_job_active_snapshot: 'Задача обработки для этой версии файла уже выполняется',
  uq_abuse_report_open_per_reporter_file: 'Вы уже отправили жалобу на этот файл, и она находится на рассмотрении',
  project_member_pkey: 'Пользователь уже является участником этого проекта',
  node_role_pkey: 'Роль для этого пользователя на этом элементе уже назначена',
  user_tag_pkey: 'Такой тег уже добавлен к файлу',
  user_session_token_hash_key: 'Конфликт токена сессии — попробуйте ещё раз',
  blob_object_key_key: 'Конфликт ключа объекта в хранилище — попробуйте ещё раз',
  ticket_object_key_key: 'Конфликт ключа загрузки в хранилище — попробуйте ещё раз',
}

const KNOWN_ERROR_MESSAGES: Record<string, string> = {
  'user is already the project owner': 'Этот пользователь уже является владельцем проекта',
  'user already owns this project': 'Вы уже являетесь владельцем этого проекта',
  'user already has access to this resource': 'У вас уже есть доступ к этому ресурсу',
  'user already has access to this project': 'У вас уже есть доступ к этому проекту',
  'user account is disabled': 'Учётная запись заблокирована',
  'access forbidden': 'Недостаточно прав для выполнения действия',
  'access denied, requestable': 'Нет доступа к этому ресурсу — вы можете запросить доступ',
  'resource not found': 'Ресурс не найден',
  'storage quota exceeded': 'Превышена квота хранилища',
  'file is locked by another user': 'Файл заблокирован другим пользователем',
  'invalid state transition': 'Операция недоступна для текущего состояния',
  'rate limit exceeded': 'Слишком много запросов — попробуйте чуть позже',
  'cooldown active': 'Подождите немного перед повторной попыткой',
  'object storage unavailable': 'Хранилище временно недоступно',
  'folder hierarchy cycle detected': 'Нельзя переместить папку внутрь самой себя',
  'file or ancestor folder is trashed': 'Файл или родительская папка находятся в корзине',
  'internal server error': 'Внутренняя ошибка сервера',
  'must be between 1 and 20 characters': 'Имя пользователя должно содержать от 1 до 20 символов',
  'must be at least 8 characters': 'Пароль должен содержать минимум 8 символов',
  'must not exceed 72 bytes': 'Пароль слишком длинный',
  'must not exceed 128 characters': 'Значение не должно превышать 128 символов',
  'must not be empty': 'Поле не может быть пустым',
  'must be positive': 'Значение должно быть положительным',
  'must be a positive integer': 'Значение должно быть положительным целым числом',
  'must be in the future': 'Дата должна быть в будущем',
  'must be rfc3339 timestamp': 'Некорректный формат даты',
  'invalid rfc3339 timestamp': 'Некорректный формат даты',
  'taken_from must not be after taken_to': 'Дата начала не может быть позже даты окончания',
  'invalid json body': 'Некорректный формат запроса',
  'exceeds maximum length of 255 characters': 'Название не должно превышать 255 символов',
  'must not contain path separators': 'Название не должно содержать символы / или \\',
  'cannot transfer ownership to yourself': 'Нельзя передать владение самому себе',
  'cannot invite yourself': 'Нельзя пригласить самого себя',
  'cannot change your own role': 'Нельзя изменить собственную роль',
  'cannot disable your own account': 'Нельзя заблокировать собственный аккаунт',
  'cannot remove project owner': 'Нельзя исключить владельца проекта',
  'admin role cannot be granted on individual nodes': 'Роль администратора нельзя выдать на отдельный файл или папку',
  'admin role cannot be granted on a specific node': 'Роль администратора нельзя выдать на отдельный файл или папку',
  'unsupported or corrupt image format': 'Неподдерживаемый или повреждённый формат изображения',
  'invalid report decision': 'Некорректное решение по жалобе',
  'invalid moderation action': 'Некорректная мера модерации',
  'dismissed report cannot have resolution actions': 'При отклонении жалобы нельзя указывать меры',
  'action_taken decision requires at least one resolution action': 'При решении «Приняты меры» нужно выбрать хотя бы одну меру',
  'author_warned and author_banned cannot be combined': 'Нельзя одновременно предупредить и заблокировать автора',
  'content_removed and content_restored cannot be combined': 'Нельзя одновременно удалить и восстановить контент',
  'content_restored can only be applied to files': 'Восстановление контента применимо только к файлам',
  'cannot ban yourself': 'Нельзя заблокировать самого себя',
  'cannot ban a system administrator': 'Нельзя заблокировать системного администратора',
  'cannot ban author because target owner no longer exists': 'Нельзя заблокировать автора, так как владелец ресурса больше не существует',
  'resolution exceeds maximum length': 'Комментарий решения слишком длинный',
}

function formatApiError(error: ApiError): string {
  const constraintRaw = error.details?.constraint
  if (typeof constraintRaw === 'string' && constraintRaw) {
    const mapped = CONSTRAINT_ERROR_MESSAGES[constraintRaw.toLowerCase()]
    if (mapped) return mapped
  }

  const msg = error.message.trim()
  const constraintMatch = msg.match(/\b(uq_[a-z0-9_]+|[a-z0-9_]+_(?:pkey|key))\b/i)
  if (constraintMatch) {
    const mapped = CONSTRAINT_ERROR_MESSAGES[constraintMatch[1].toLowerCase()]
    if (mapped) return mapped
    return 'Конфликт: такая запись уже существует'
  }

  const normalized = msg.replace(/^(?:conflict|invalid state transition|validation failed|unauthorized|access forbidden|resource not found):\s*/i, '').toLowerCase()
  if (KNOWN_ERROR_MESSAGES[normalized]) {
    return KNOWN_ERROR_MESSAGES[normalized]
  }
  if (KNOWN_ERROR_MESSAGES[msg.toLowerCase()]) {
    return KNOWN_ERROR_MESSAGES[msg.toLowerCase()]
  }

  if (normalized.includes('only failed jobs can be retried')) {
    return 'Повторить можно только задачи со статусом «Ошибка»'
  }

  switch (error.code) {
    case 'UNAUTHORIZED':
      if (error.path?.startsWith('/api/auth/login') || error.path?.startsWith('/_admin/api/auth/login')) {
        return 'Неверное имя пользователя или пароль'
      }
      if (error.path?.startsWith('/api/me/password')) {
        return 'Неверный текущий пароль'
      }
      return 'Требуется авторизация'
    case 'FORBIDDEN':
      return 'Недостаточно прав для выполнения действия'
    case 'ACCESS_DENIED_REQUESTABLE':
      return 'Нет доступа к этому ресурсу — вы можете запросить доступ'
    case 'NOT_FOUND':
      return 'Ресурс не найден'
    case 'QUOTA_EXCEEDED':
      return 'Превышена квота хранилища'
    case 'FILE_LOCKED':
      return 'Файл заблокирован другим пользователем'
    case 'COOLDOWN_ACTIVE':
      return 'Слишком частые запросы — повторите чуть позже'
    case 'RATE_LIMITED':
      return 'Превышен лимит запросов — повторите чуть позже'
    case 'STORAGE_UNAVAILABLE':
      return 'Хранилище временно недоступно'
    case 'CONFLICT':
      if (/^conflict(?::\s*)?$/i.test(msg)) {
        return 'Конфликт: операция не может быть выполнена из-за существующей записи'
      }
      break
    case 'INTERNAL_ERROR':
      return 'Внутренняя ошибка сервера'
  }

  return error.message
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return formatApiError(error)
  if (error instanceof Error) return error.message
  return 'Неизвестная ошибка'
}