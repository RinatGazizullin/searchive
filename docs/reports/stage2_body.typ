#import "_common.typ": *

#let stage2_body(level_offset: 0) = [
  #set heading(offset: level_offset)

  = Концептуальная (ER) модель базы данных

  На основе спецификации требований (`docs/srs/main.typ`) и прецедентов использования (UC-1 – UC-15) спроектирована концептуальная модель предметной области информационной системы «Серчи» (Searchive). Модель включает *21 сущность* (при минимальном требовании 10 сущностей), сгруппированных в шесть логических подсистем:

  #table(
    columns: (1.3fr, 2.2fr, 2.5fr),
    align: (left + top, left + top, left + top),
    table.header([*Подсистема*], [*Сущности (21)*], [*Назначение*]),
    [Идентификация и квоты],
    [`app_user`, `settings`, `user_session`, `quota`],
    [Учётные записи, персональные настройки темы и палитры, активные сессии, квоты хранения],
    [Проекты и права],
    [`project`, `project_member`, `ownership_transfer`],
    [Рабочие пространства (`private`/`public`), участники проектов, передача владения],
    [Файловое дерево и теги],
    [`file_node`, `roles_in_node`, `user_tag`],
    [Иерархия папок и файлов, точечные права на узел с наследованием, пользовательские теги],
    [Хранение и версии],
    [`blob`, `snapshot`, `file_lock`, `ticket`],
    [Дедуплицированные бинарные блоки (SHA-256), линейные версии файлов, блокировки редактирования, тикеты загрузки],
    [Совместная работа и модерация],
    [`invitation`, `access_request`, `file_comment`, `abuse_report`],
    [Приглашения к проектам и узлам, заявки на доступ, комментарии к версиям, очередь жалоб],
    [Индексация и аудит],
    [`file_content`, `processing_job`, `activity_log`],
    [Полнотекстовый индекс, EXIF и авто-теги, очередь заданий обработчика, журнал событий и уведомлений],
  )

  == Связи «многие-ко-многим» (M:N)

  В ER-модели реализовано четыре отношения типа «многие-ко-многим», раскрытых в даталогической модели через ассоциативные таблицы с собственными атрибутами:

  - *`app_user` ↔ `project` (через `project_member`)* — один пользователь может участвовать во множестве проектов, а проект включает множество участников; атрибуты связи: `role_type` (`viewer`, `comment`, `redactor`, `admin`) и дата вступления `joined_at`.
  - *`app_user` ↔ `file_node` (через `roles_in_node`)* — пользователь может получать индивидуальный доступ ко множеству файлов и папок, а к одному узлу доступ может быть выдан множеству пользователей; атрибуты связи: `role_type` и `joined_at`.
  - *`file_node` ↔ `tag` (через `user_tag`)* — узлу присваивается множество пользовательских тегов, а один тег может встречаться на множестве узлов; атрибуты связи: автор `created_by` и `created_at`.
  - *`file_node` ↔ `blob` (через `snapshot`)* — файл имеет множество версий (снимков), а один физический блок `blob` может использоваться несколькими версиями/файлами одного владельца при совпадении SHA-256 (дедупликация, FR-10).

  == ER-диаграмма

  На рис. 1 представлена разработанная концептуальная ER-модель предметной области (`assets/er.drawio`).

  #figure(
    kind: image,
    image("er.jpg", width: 100%, height: 195mm, fit: "contain"),
    caption: [ER-модель базы данных информационной системы «Серчи»],
  )

  #page(flipped: true, margin: (top: 16mm, bottom: 16mm, left: 15mm, right: 15mm))[
    = Даталогическая модель в PostgreSQL

    Даталогическая модель реализована в `sql/ddl.sql` под PostgreSQL 18 (схема `searchive`) и представлена на рис. 2 (`assets/data.drawio`).

    #figure(
      kind: image,
      image("data.jpg", width: 100%, height: 145mm, fit: "contain"),
      caption: [Даталогическая модель базы данных в PostgreSQL 18],
    )
  ]

  Для строгой типизации доменов значений в `sql/ddl.sql` определены *18 перечислимых типов (`ENUM`)*: `theme_type`, `palette_type`, `system_role_type`, `role_type`, `invitation_status`, `request_status`, `transfer_status`, `project_type`, `node_type`, `file_kind`, `lock_status`, `reason_type`, `abuse_report_status`, `report_decision`, `moderation_action`, `upload_status`, `job_type`, `job_status`.

  #table(
    columns: (1.25fr, 1.15fr, 2.3fr, 1.3fr),
    align: (left + top, left + top, left + top, left + top),
    table.header([*Таблица*], [*Первичный ключ*], [*Внешние ключи и политики `ON DELETE`*], [*Краткое назначение*]),
    [`settings`], [`id`], [—], [Тема и цветовая палитра],
    [`app_user`], [`id`], [`settings_id → settings` (`SET NULL`)], [Пользователи и системные роли],
    [`user_session`], [`id`], [`user_id → app_user` (`CASCADE`)], [Хэши сессий, IP, User-Agent],
    [`quota`], [`id`], [`user_id → app_user` (`CASCADE`)], [Базовая и временные квоты],
    [`project`], [`id`], [`owner_id → app_user` (`CASCADE`)], [Проекты (`private`/`public`)],
    [`project_member`], [`(project_id, user_id)`], [`project_id`, `user_id` (`CASCADE`)], [Состав и роли проекта (M:N)],
    [`file_node`], [`id`], [`project_id`, `parent → file_node` (`CASCADE`), `created_by` (`SET NULL`)], [Дерево папок и файлов],
    [`roles_in_node`], [`(node_id, user_id)`], [`node_id`, `user_id` (`CASCADE`)], [Права на узел (M:N)],
    [`user_tag`], [`(node_id, tag)`], [`node_id` (`CASCADE`), `created_by` (`SET NULL`)], [Пользовательские теги (M:N)],
    [`invitation`], [`id`], [`project_id`, `node_id`, `invitee_id` (`CASCADE`), `inviter_id` (`SET NULL`)], [Приглашения со сроком 7 дней],
    [`access_request`], [`id`], [`project_id`, `node_id`, `requester_id` (`CASCADE`), `reviewed_by` (`SET NULL`)], [Запросы доступа],
    [`ownership_transfer`], [`id`], [`project_id`, `from_user_id`, `to_user_id` (`CASCADE`)], [Передача владения проектом],
    [`blob`], [`id`], [`owner_id → app_user` (`CASCADE`)], [Физические объекты в S3],
    [`snapshot`], [`id`], [`file_id` (`CASCADE`), `blob_id` (`RESTRICT`), `modified_by` (`SET NULL`)], [Линейные версии файлов],
    [`file_lock`], [`id`], [`file_id`, `locked_by` (`CASCADE`)], [Блокировки файлов (TTL 2 ч)],
    [`file_comment`], [`id`], [`snapshot_id`, `file_id` (`CASCADE`), `author_id` (`SET NULL`)], [Комментарии к версиям],
    [`file_content`], [`id`], [`snapshot_id → snapshot` (`CASCADE`)], [Индекс `tsvector`, EXIF, авто-теги],
    [`ticket`], [`id`], [`project_id`, `parent_id`, `user_id` (`CASCADE`), `target_file_id` (`SET NULL`)], [Тикеты загрузки и резерв квоты],
    [`processing_job`], [`id`], [`snapshot_id` (`CASCADE`), `blob_id` (`SET NULL`)], [Очередь фоновой обработки],
    [`abuse_report`], [`id`], [`project_id`, `file_id`, `snapshot_id`, `reporter_id`, `moderator_id` (`SET NULL`)], [Очередь жалоб модерации],
    [`activity_log`], [`id`], [`project_id`, `file_id`, `user_id` (`SET NULL`)], [Журнал действий и уведомлений],
  )

  Схема приведена к третьей нормальной форме (3NF/BCNF). Осознанно введены три контролируемые денормализации для производительности: счётчик ссылок `blob.ref_count` (избавляет от агрегации `snapshot` при подсчёте квоты), дублирующий `file_comment.file_id` (для быстрой выборки комментариев файла без `JOIN snapshot`) и материализованный `file_content.search_vector`. Все три инварианта автоматически поддерживаются триггерами.

  = Целостность данных: DDL-ограничения и триггеры

  == Ограничения целостности (`sql/constraints.sql`)

  На уровне DDL заданы `CHECK`-ограничения и уникальные (в том числе частичные с `NULLS NOT DISTINCT`) индексы:

  - *Регистронезависимая уникальность логина*: `uq_app_user_username_lower ON app_user (lower(username))`.
  - *Одна базовая квота на пользователя*: частичный индекс `uq_quota_base_per_user ON quota (user_id) WHERE expires_at IS NULL`, `capacity > 0`.
  - *Уникальность имён в папке среди активных узлов*: `uq_file_node_active_name ON file_node (project_id, parent, name) NULLS NOT DISTINCT WHERE trashed_at IS NULL` + проверка безопасного имени (запрет `/`, `\`, `.`, `..`) и соответствия `node_type`/`file_kind`.
  - *Защита от дублей активных сущностей*: не более одного `pending`-приглашения на цель (`uq_invitation_pending_per_target`), не более одной `pending`-заявки (`uq_access_request_pending`), не более одной передачи владения на проект (`uq_ownership_transfer_pending`), не более одной активной блокировки на файл (`uq_file_lock_active_per_file`), не более одной активной задачи обработки на снимок (`uq_processing_job_active_snapshot`), не более одной открытой жалобы от пользователя на файл (`uq_abuse_report_open_per_reporter_file`).
  - *Инварианты модерации*: закрытый репорт обязан иметь `decision`; при `dismissed` массив `resolution_actions` пуст; при `action_taken` — непуст; запрещено одновременное сочетание `author_warned` и `author_banned`.

  == Триггеры целостности и автоматизации (`sql/safe.sql`)

  Реализовано *13 триггеров* (11 триггерных функций PL/pgSQL), обеспечивающих бизнес-инварианты непосредственно в СУБД:

  #table(
    columns: (1.5fr, 1.0fr, 2.5fr),
    align: (left + top, left + top, left + top),
    table.header([*Триггер*], [*Таблица / Событие*], [*Обеспечиваемый инвариант*]),
    [`app_user_init_settings`], [`app_user` \ `BEFORE INSERT`], [Автоматически создаёт запись в `settings` при регистрации пользователя],
    [`file_node_check_hierarchy`], [`file_node` \ `BEFORE INS/UPD`], [Проверяет, что `parent` — папка того же проекта, не допускает циклов в дереве (рекурсивный обход), обновляет `updated_at`],
    [`snapshot_before_insert`], [`snapshot` \ `BEFORE INSERT`], [Проверяет, что `file_id` — файл, блокирует узел `FOR UPDATE` и вычисляет последовательный номер `version` (FR-8, REL-7)],
    [`snapshot_after_insert`], [`snapshot` \ `AFTER INSERT`], [Автоматически ставит задание `process_snapshot` в `processing_job`, обновляет `file_node.updated_at` и пишет событие в `activity_log`],
    [`snapshot_sync_blob_ref`], [`snapshot` \ `AFTER INS/UPD/DEL`], [Инкрементирует/декрементирует `blob.ref_count`; при достижении 0 ставит отложенную задачу `delete_blob` (REL-8)],
    [`ticket_check_quota`], [`ticket` \ `BEFORE INSERT`], [Блокирует владельца проекта `FOR UPDATE` и атомарно проверяет доступную квоту с учётом `used + reserved` (FR-12, REL-7)],
    [`file_comment_sync_file_id`], [`file_comment` \ `BEFORE INS/UPD`], [Синхронизирует `file_id` из связанного `snapshot` для исключения рассинхронизации],
    [`abuse_report_timestamps`], [`abuse_report` \ `BEFORE INS/UPD`], [Управляет `resolved_at` при переходе статуса в `closed`],
    [`file_node_sync_audit_iu` / `_d`], [`file_node` \ `AFTER INS/UPD/DEL`], [Автоматически логирует создание, переименование, перемещение, корзину, восстановление и удаление узлов (с защитой каскадного удаления проекта)],
    [`invitation_check_node_project`], [`invitation` \ `BEFORE INS/UPD`], [Проверяет принадлежность `node_id` указанному `project_id`],
    [`access_request_check_node_project`], [`access_request` \ `BEFORE INS/UPD`], [Проверяет принадлежность `node_id` указанному `project_id`],
    [`ticket_check_nodes`], [`ticket` \ `BEFORE INS/UPD`], [Проверяет, что `parent_id` — папка проекта, а `target_file_id` — файл того же проекта],
    [`abuse_report_check_refs`], [`abuse_report` \ `BEFORE INS/UPD`], [Проверяет взаимную согласованность `project_id`, `file_id` и `snapshot_id`],
  )

  = Скрипты создания, удаления и заполнения БД

  Все SQL-скрипты централизованы в каталоге `sql/` и используются как единственный источник истины:

  - *Создание схемы*: `sql/ddl.sql`, `sql/constraints.sql`, `sql/index.sql`, `sql/funct.sql`, `sql/safe.sql`. Через `sql/embed.go` (`//go:embed`) они встраиваются в единую Go-миграцию Goose (`migrations/schema.go`) и применяются командой `make migrate-up` (`go run ./cmd/server migrate up`).
  - *Удаление и очистка*: `sql/delete.sql` (полное удаление схемы `DROP SCHEMA IF EXISTS searchive CASCADE`), откат миграции `make migrate-down`, а также сервисная команда `make clean-db` (очистка всех пользовательских таблиц БД с сохранением `goose_db_version` и полная очистка S3-бакета). Для создания администратора предусмотрена команда `make add-admin [User] [Pass]`.
  - *Заполнение тестовыми данными*: `sql/seed.sql` генерирует реалистичный датасет из *1 291 600 строк* (210.66 МБ данных heap) по всем 21 таблице с использованием `generate_series` (2 000 пользователей, 5 000 проектов, 100 000 узлов дерева, 135 000 снимков и блоков, 300 500 записей журнала активности и т.д.).

  = PL/pgSQL-функции для критически важных запросов (`sql/funct.sql`)

  Для инкапсуляции критичных по консистентности и производительности операций разработано *9 функций PL/pgSQL и SQL*, непосредственно обслуживающих прецеденты первого этапа:

  #table(
    columns: (1.75fr, 0.85fr, 2.4fr),
    align: (left + top, left + top, left + top),
    table.header([*Функция*], [*Прецеденты / Требования*], [*Назначение и механизм*]),
    [`get_user_quota_summary(p_user_id)`], [UC-2, UC-12, UC-15 \ FR-12], [Возвращает `(total_capacity, used_bytes, reserved_bytes, available_bytes)` по действующим квотам, активным блокам `ref_count > 0` и неистёкшим тикетам],
    [`acquire_file_lock(p_file_id, p_user_id, p_ttl)`], [UC-6 \ FR-21 – FR-23], [Атомарно (`FOR UPDATE` на `file_node`) истекает старую блокировку, продлевает свою или создаёт новую на 2 ч; при занятости другим пользователем бросает `P0001`],
    [`acquire_next_processing_job(p_lease_ttl)`], [UC-10 \ REL-2, REL-4], [Бесконфликтный захват задания из очереди через `FOR UPDATE SKIP LOCKED`, инкремент `attempts`, установка `lease_expires_at`],
    [`fail_processing_job(p_job_id, p_error)`], [UC-10 \ REL-6], [Реализует экспоненциальный backoff (`30s * 2^(attempts-1)`) при `attempts < max_attempts`, иначе переводит задачу в `failed`],
    [`get_file_path(p_file_id)`], [UC-1, UC-2], [Рекурсивный (`WITH RECURSIVE`) подъём по `file_node.parent` для построения полного пути вида `/dir/sub/file.pdf`],
    [`build_file_search_vector(...)`], [UC-1, UC-11 \ FR-4, FR-37 – FR-41], [Формирует двуязычный (`russian` + `english`) взвешенный `tsvector`: вес `A` (имя и теги), `B` (модель камеры EXIF), `C` (полный текст и OCR)],
    [`search_accessible_files(...)`], [UC-1, UC-11 \ FR-6, SEC-2], [Полнотекстовый поиск с ранжированием `ts_rank`, фильтрами по виду файла, дате съёмки и тегам строго среди последних не удалённых версий доступных пользователю файлов],
    [`expire_stale_records()`], [UC-3, UC-6, UC-10 \ FR-17, FR-22, REL-4, REL-9], [Пакетное истечение просроченных блокировок, тикетов загрузки, приглашений, передач владения и возврат зависших задач воркеров с возвратом счётчиков `GET DIAGNOSTICS`],
    [`get_user_sync_feed(p_user_id, p_since, p_limit)`], [FR-14, FR-24, USE-6], [Инкрементальная лента событий и уведомлений пользователя с момента `p_since` по адресным `target_user_ids` и доступным проектам/файлам],
  )

  Ниже приведён фрагмент ключевой функции захвата заданий `acquire_next_processing_job`, гарантирующей отсутствие гонок при параллельной работе нескольких экземпляров воркера:

  #code_box(lang: "sql", "WITH next_job AS (
    SELECT pj.id FROM processing_job pj
    WHERE pj.status = 'pending' AND pj.next_retry_at <= now()
    ORDER BY pj.next_retry_at ASC, pj.id ASC
    FOR UPDATE SKIP LOCKED LIMIT 1
)
UPDATE processing_job pj
SET status = 'acquired', attempts = pj.attempts + 1,
    acquired_at = now(), lease_expires_at = now() + p_lease_ttl
FROM next_job WHERE pj.id = next_job.id
RETURNING pj.id, pj.job_type, pj.snapshot_id, pj.blob_id, pj.target_object_key;")

  = Индексирование и обоснование полезности

  На основе анализа шаблонов доступа всех 15 прецедентов спроектированы *35 пользовательских индексов* (`sql/index.sql`), включающих:

  - *Составные и частичные B-tree индексы* (29 шт.) — ускоряют выборочные фильтры по активным/ожидающим записям (`WHERE status = 'pending'`, `WHERE status = 'active'`, `WHERE trashed_at IS NOT NULL`, `WHERE revoked_at IS NULL`, `WHERE action = 'admin.login'`).
  - *Покрывающие индексы с `INCLUDE`* (2 шт.) — `idx_quota_user ON quota (user_id, expires_at) INCLUDE (capacity)` и `idx_blob_owner_active ON blob (owner_id) INCLUDE (size) WHERE ref_count > 0`, позволяющие выполнять подсчёт квот через `Index Only Scan` без обращения к heap-страницам.
  - *GIN-индексы* (3 шт.) — `idx_content_search` (полнотекстовый `search_vector`), `idx_content_auto_tags` (массив авто-тегов `@>`), `idx_log_target_users` (массив получателей уведомлений `target_user_ids`).
  - *BRIN-индекс* (1 шт.) — `idx_log_created_brin` по монотонно растущему полю `activity_log.created_at` (минимальный размер индекса при фильтрации ленты синхронизации).

  Полное профилирование 35 целевых запросов (Q1–Q35) до и после создания индексов выполнено на PostgreSQL 18.7 на датасете из 1 291 600 строк (подробный отчёт с планами `EXPLAIN (ANALYZE, BUFFERS)` приведён в `docs/benchmarks/benchmark.typ`). Сводные результаты:

  #v(4pt)
  #grid(
    columns: (1fr, 1fr, 1fr, 1fr),
    gutter: 6pt,
    kpi_card("СУММАРНОЕ ВРЕМЯ (Q1–Q35)", "45.9× быстрее", "130.35 → 2.84 мс (−97.8%)"),
    kpi_card("СРЕДНЕЕ УСКОРЕНИЕ", "70.8×", "геометрическое (2.4× – 1 690.4×)"),
    kpi_card("ЧТЕНИЕ БУФЕРОВ", "−96.6%", "73 017 → 2 490 страниц"),
    kpi_card("НАКЛАДНЫЕ РАСХОДЫ", "+72.76 МБ", "+34.5% к heap · сборка 3.40 с"),
  )
  #v(4pt)

  Все 30 полных табличных сканирований (`24 Seq Scan` и `6 Parallel Seq Scan`) полностью устранены; каждый из 35 запросов соответствует целевому нефункциональному требованию `PERF-2` (< 300 мс) с многократным запасом (медианное время < 0.1 мс).
]
