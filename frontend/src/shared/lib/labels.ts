import type {
  AbuseReportStatus,
  FileKind,
  InvitationStatus,
  JobStatus,
  ModerationAction,
  ReasonType,
  ReportDecision,
  RequestStatus,
  RoleType,
  SystemRole,
  TransferStatus,
} from '@/shared/api/types'

export const ROLE_LABELS: Record<RoleType, string> = {
  viewer: 'Читатель',
  comment: 'Комментатор',
  redactor: 'Редактор',
  admin: 'Администратор проекта',
}

export const ROLE_SHORT: Record<RoleType, string> = {
  viewer: 'Читатель',
  comment: 'Комментарии',
  redactor: 'Редактор',
  admin: 'Админ',
}

export const SYSTEM_ROLE_LABELS: Record<SystemRole, string> = {
  user: 'Пользователь',
  moderator: 'Модератор',
  admin: 'Администратор',
}

export const KIND_LABELS: Record<FileKind, string> = {
  document: 'Документ',
  image: 'Изображение',
  other: 'Другое',
}

export const PROCESSING_LABELS: Record<JobStatus, string> = {
  pending: 'Ожидает обработки',
  acquired: 'Обрабатывается',
  done: 'Проиндексирован',
  failed: 'Ошибка обработки',
}

export const INVITATION_STATUS_LABELS: Record<InvitationStatus, string> = {
  pending: 'Ожидает',
  accepted: 'Принята',
  declined: 'Отклонена',
  revoked: 'Отозвана',
  expired: 'Истекла',
}

export const REQUEST_STATUS_LABELS: Record<RequestStatus, string> = {
  pending: 'Ожидает',
  approved: 'Одобрена',
  declined: 'Отклонена',
}

export const TRANSFER_STATUS_LABELS: Record<TransferStatus, string> = {
  pending: 'Ожидает',
  accepted: 'Принята',
  declined: 'Отклонена',
  revoked: 'Отозвана',
  expired: 'Истекла',
}

export const REPORT_STATUS_LABELS: Record<AbuseReportStatus, string> = {
  pending: 'Новая',
  reviewing: 'На рассмотрении',
  closed: 'Закрыта',
}

export const REASON_LABELS: Record<ReasonType, string> = {
  spam: 'Спам',
  harassment: 'Травля',
  inappropriate: 'Неприемлемый контент',
  illegal: 'Незаконный контент',
  violence: 'Насилие',
  other: 'Другое',
}

export const DECISION_LABELS: Record<ReportDecision, string> = {
  dismissed: 'Отклонена',
  action_taken: 'Приняты меры',
}

export const MODERATION_ACTION_LABELS: Record<ModerationAction, string> = {
  content_removed: 'Контент удалён',
  content_restored: 'Контент восстановлен',
  author_warned: 'Автор предупреждён',
  author_banned: 'Автор заблокирован',
  reporter_warned: 'Заявитель предупреждён',
}

export const JOB_TYPE_LABELS: Record<string, string> = {
  process_snapshot: 'Обработка снимка',
  delete_blob: 'Удаление блока',
}

export const ACTION_LABELS: Record<string, string> = {
  'project.created': 'Создан проект',
  'project.updated': 'Проект обновлён',
  'project.member_role_updated': 'Изменена роль участника',
  'project.member_removed': 'Участник исключён из проекта',
  'project.ownership_transfer_created': 'Запрошена передача владения',
  'project.ownership_transfer_declined': 'Передача владения отклонена',
  'project.ownership_transfer_revoked': 'Передача владения отозвана',
  'project.ownership_transferred': 'Владение проектом передано',
  'project.ownership_transfer_quota_exceeded': 'Передача владения: превышение квоты',
  'node.role_updated': 'Изменена роль на узле',
  'node.role_revoked': 'Роль на узле отозвана',
  'admin.user_role_updated': 'Изменена системная роль',
  'admin.user_status_updated': 'Изменён статус учётной записи',
  'admin.quota_updated': 'Изменена квота',
  'admin.temporary_quota_added': 'Выдана временная квота',
  'admin.login': 'Вход в админ-панель',
  'abuse_report.created': 'Создан репорт',
  'abuse_report.claimed': 'Репорт взят в работу',
  'abuse_report.resolved': 'Репорт закрыт',
  'moderation.author_banned': 'Автор заблокирован',
  'moderation.author_warned': 'Автор предупреждён',
  'moderation.reporter_warned': 'Заявитель предупреждён',
  'invitation.created': 'Приглашение отправлено',
  'invitation.accepted': 'Приглашение принято',
  'invitation.declined': 'Приглашение отклонено',
  'invitation.revoked': 'Приглашение отозвано',
  'access_request.created': 'Запрошен доступ',
  'access_request.approved': 'Заявка на доступ одобрена',
  'access_request.declined': 'Заявка на доступ отклонена',
  'comment.created': 'Добавлен комментарий',
  'comment.updated': 'Комментарий изменён',
  'comment.deleted': 'Комментарий удалён',
  'quota.exceeded': 'Превышена квота',
  'lock.force_released': 'Блокировка снята принудительно',
  'snapshot.processed': 'Файл обработан и проиндексирован',
  'snapshot.processing_failed': 'Ошибка обработки файла',
  'file.processed': 'Файл обработан и проиндексирован',
  'file.processing_failed': 'Ошибка обработки файла',
  'file.auto_tag_removed': 'Автотег удалён',
  'file.created': 'Создан файл',
  'file.trashed': 'Файл перемещён в корзину',
  'file.restored': 'Файл восстановлен из корзины',
  'file.deleted': 'Файл удалён навсегда',
  'file.renamed': 'Файл переименован',
  'file.moved': 'Файл перемещён',
  'folder.created': 'Создана папка',
  'folder.trashed': 'Папка перемещена в корзину',
  'folder.restored': 'Папка восстановлена',
  'folder.deleted': 'Папка удалена навсегда',
  'lock.acquired': 'Файл заблокирован',
  'lock.released': 'Блокировка снята',
  'snapshot.created': 'Загружена новая версия файла',
  'snapshot.restored': 'Восстановлена версия файла',
}

export function actionLabel(action: string): string {
  return ACTION_LABELS[action] ?? action.replaceAll('_', ' ')
}