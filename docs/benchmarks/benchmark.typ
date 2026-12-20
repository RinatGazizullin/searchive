#set document(
  title: "Отчёт о бенчмаркинге и профилировании SQL-запросов БД «Серчи» (Searchive)",
  author: "Газизуллин Р. Р., Лоскутов П. А.",
)

#let c_text = black
#let c_muted = rgb("#4b5563")
#let c_before = rgb("#b45309")
#let c_after = rgb("#047857")
#let c_bar_fill = rgb("#374151")
#let c_bar_track = rgb("#e5e7eb")

#set page(
  paper: "a4",
  margin: (top: 18mm, bottom: 18mm, left: 16mm, right: 16mm),
  header: context {
    if counter(page).get().first() > 2 [
      #set text(size: 8pt, fill: c_muted)
      #grid(
        columns: (1fr, auto),
        [Бенчмаркинг и профилирование SQL-запросов БД «Серчи» (Searchive)],
        [PostgreSQL 18.7],
      )
      #v(-4pt)
      #line(length: 100%, stroke: 0.4pt + rgb("#9ca3af"))
    ]
  },
  footer: context {
    if counter(page).get().first() > 1 [
      #set text(size: 8.5pt, fill: c_muted)
      #line(length: 100%, stroke: 0.4pt + rgb("#9ca3af"))
      #v(-4pt)
      #align(center)[#counter(page).display("1 из 1", both: true)]
    ]
  },
)

#set text(
  size: 11pt,
  font: ("Stix Two Text", "Libertinus Serif"),
  lang: "ru",
  fill: c_text,
)

#set par(justify: true, leading: 0.58em)

#show raw: set text(
  font: ("JetBrains Mono", "DejaVu Sans Mono"),
  size: 8.5pt,
  ligatures: false,
  features: (calt: 0, liga: 0),
)

// Таблицы строго как в docs/srs/main.typ: без заливки (дефолтный фон),
// одинаковая толщина и цвет всех линий сетки
#set table(
  stroke: 0.5pt + black,
  fill: none,
)
#show table: set par(justify: false)
#show table.cell.where(y: 0): set text(hyphenate: false)

#set enum(
  full: true,
  numbering: (..nums) => {
    nums.pos().map(str).join(".")
    [.#h(6pt)]
  },
)

// Сдержанные карточки сводных показателей (без цветных заливок)
#let kpi_card(label, value, sub) = {
  rect(
    width: 100%,
    fill: none,
    stroke: 0.5pt + black,
    inset: 7pt,
  )[
    #set par(justify: false, leading: 0.45em)
    #set text(hyphenate: false)
    #text(size: 7.2pt, fill: c_muted, weight: "bold")[#label]
    #v(2pt)
    #text(size: 13pt, fill: c_text, weight: "bold")[#value]
    #v(2pt)
    #text(size: 7.4pt, fill: c_muted)[#sub]
  ]
}

// SQL-запрос: минималистично, только тонкая левая линия
#let sql_box(code) = {
  block(
    width: 100%,
    fill: none,
    stroke: (left: 1.5pt + rgb("#6b7280")),
    inset: (left: 7pt, right: 4pt, y: 3.5pt),
    breakable: false,
  )[
    #set par(justify: false, leading: 0.44em)
    #show raw: set text(
      font: ("JetBrains Mono", "DejaVu Sans Mono"),
      size: 7.4pt,
      fill: c_text,
      ligatures: false,
      features: (calt: 0, liga: 0),
    )
    #raw(code)
  ]
}

// EXPLAIN (ANALYZE, BUFFERS): ТОЛЬКО левая вертикальная линия, чтобы сразу
// визуально различать БЫЛО (янтарная) и СТАЛО (зелёная)
#let plan_box(title, body, accent: c_before, font_size: 6pt, line_leading: 0.36em) = {
  block(
    width: 100%,
    fill: none,
    stroke: (left: 2.2pt + accent),
    inset: (left: 7.5pt, right: 2pt, y: 3.2pt),
    breakable: false,
  )[
    #set par(justify: false, leading: line_leading)
    #text(size: 7.6pt, weight: "bold", fill: accent)[#title]
    #v(1.5pt)
    #show raw: set text(
      font: ("JetBrains Mono", "DejaVu Sans Mono"),
      size: font_size,
      fill: c_text,
      ligatures: false,
      features: (calt: 0, liga: 0),
    )
    #raw(body)
  ]
}

#let analysis_box(content) = {
  block(
    width: 100%,
    fill: none,
    stroke: (left: 1.2pt + black),
    inset: (left: 7pt, right: 2pt, y: 3pt),
    breakable: false,
  )[
    #set text(size: 8.8pt, fill: c_text)
    #set par(justify: true, leading: 0.5em)
    *Инженерный анализ:* #content
  ]
}

#let mono(s, size: 6.8pt, fill: c_text, weight: "regular") = {
  show raw: set text(
    font: ("JetBrains Mono", "DejaVu Sans Mono"),
    size: size,
    fill: fill,
    weight: weight,
    ligatures: false,
    features: (calt: 0, liga: 0),
  )
  raw(s)
}

#let hbar(pct) = {
  box(width: 100%, height: 6pt, fill: c_bar_track, radius: 1pt)[
    #place(top + left, rect(width: calc.min(100%, calc.max(1.5%, pct * 1%)), height: 6pt, fill: c_bar_fill, radius: 1pt))
  ]
}

// ============================================================================
// Титульный лист (в стиле SRS ИТМО)
// ============================================================================
#align(center)[#par(justify: false, leading: 20pt)[#text(size: 12pt, weight: 900)[Университет ИТМО] \ #text(size: 12pt)[Факультет ПИиКТ]]]

#v(18%)

#align(center + horizon)[#par(justify: false, leading: 20pt)[
  #text(size: 13.5pt, weight: 900)[Отчёт о бенчмаркинге и профилировании SQL-запросов \ БД «Серчи» (Searchive)] \
  #text(size: 11.5pt)[Облачное хранилище файлов с поиском по содержимому] \
  #text(size: 10pt, fill: c_muted)[Сравнительный анализ планов `EXPLAIN (ANALYZE, BUFFERS)` до и после применения `sql/index.sql` \ (35 индексов, 21 таблица, PostgreSQL 18.7)]
]]

#align(right + bottom)[#table(
  stroke: none,
  columns: 2,
  align: top + left,
  [Преподаватель], [*Чупанов Аликылыч Алибекович*],
  table.cell(rowspan: 2)[Подготовили], [*Газизуллин Ринат Ришатович*],
  [*Лоскутов Прохор Александрович*],
)]

#v(2.5%)

#align(bottom + center)[#text(size: 11pt)[Санкт-Петербург 2026]]

#pagebreak()

// ============================================================================
// Оглавление
// ============================================================================
#align(center)[#heading(outlined: false, numbering: none)[Оглавление]]
#v(6pt)
#show outline.entry.where(level: 1): set text(weight: "bold", size: 10.5pt)
#show outline.entry.where(level: 2): set text(size: 8.8pt)
#outline(title: none, depth: 2)

#pagebreak()

// Нумерация и сдержанное оформление заголовков (как в SRS)
#set heading(numbering: "1.1")

#show heading.where(level: 1): it => {
  v(8pt)
  block(
    below: 7pt,
    width: 100%,
    sticky: true,
    text(size: 13pt, weight: "bold", fill: c_text)[#counter(heading).display(it.numbering) #h(6pt) #it.body],
  )
}

#show heading.where(level: 2): it => {
  v(5pt)
  block(
    below: 3.5pt,
    sticky: true,
    text(size: 11pt, weight: "bold", fill: c_text)[#counter(heading).display(it.numbering) #h(5pt) #it.body],
  )
}

#show heading.where(level: 3): it => {
  v(4pt)
  block(
    below: 3pt,
    sticky: true,
    text(size: 10pt, weight: "bold", fill: c_text)[#counter(heading).display(it.numbering) #h(5pt) #it.body],
  )
}

= Методология тестирования и конфигурация стенда

Бенчмаркинг выполнялся на полном домене базы данных *«Серчи» (Searchive)* в изолированном экземпляре СУБД PostgreSQL 18.7
(21 таблица, суммарно *1 291 600 строк*, объём данных таблиц — *210.66 МБ*).
Испытания проводились в два строго воспроизводимых этапа на идентичном наборе синтетических данных:

+ *Базовое состояние (до применения пользовательских индексов):* развёрнуты схема и ограничения целостности (`sql/ddl.sql`, `sql/constraints.sql`, `sql/safe.sql`, `sql/funct.sql`), загружен тестовый датасет (`sql/seed.sql`) и выполнен `VACUUM ANALYZE`. Присутствуют только первичные ключи и уникальные ограничения домена (суммарный объём индексов — 56.10 МБ).
+ *Оптимизированное состояние (после применения `sql/index.sql`):* созданы все 35 пользовательских индексов (31 индекс B-tree, включая 18 частичных и 2 покрывающих с `INCLUDE`; 3 индекса GIN; 1 индекс BRIN), зафиксированы время построения и размер каждого индекса на диске, повторно выполнен `VACUUM ANALYZE` (общий объём индексов вырос до 128.88 МБ).

Для каждого из 35 целевых запросов (`Q1–Q35` из `sql/benchmark.sql`) выполнялись 2 прогревочных и 7 измеренных прогонов
с профилированием `EXPLAIN (ANALYZE, BUFFERS)`. В сводных таблицах приведены медианное время выполнения (`Execution Time`),
диапазон минимального и максимального времени, медианное время планирования (`Planning Time`), оценка стоимости планировщика (`Total Cost`),
число обращений к 8-килобайтным страницам буферного кеша (`shared hit` и `shared read`), а также количество возвращённых и отброшенных фильтром строк.

== Конфигурация тестового стенда

#{
  set text(size: 9pt)
  table(
    columns: (1.1fr, 1.9fr),
    align: (left, left),
    inset: (x: 6pt, y: 4.5pt),
    table.header(
      [*Параметр стенда*],
      [*Фактическое значение*],
    ),
    [Версия СУБД], [PostgreSQL 18.7 (Debian 18.7-1.pgdg13+5) on x86_64-pc-linux-gnu, compiled by gcc (Debian 14.2.0-19) 14.2.0, 64-bit],
    [Размер разделяемого буферного кеша (`shared_buffers`)], [`128MB`],
    [Память на сортировку и хеширование (`work_mem`)], [`4MB`],
    [Оценка системного кеша (`effective_cache_size`)], [`4GB`],
    [Стоимость случайного чтения (`random_page_cost`)], [`4`],
    [Максимум параллельных воркеров (`max_parallel_workers_per_gather`)], [`2`],
    [Глобальный параметр замера ввода-вывода (`track_io_timing`)], [`off` (включался на уровне сессии при снятии планов)],
    [Суммарный объём тестовой базы], [1 291 600 строк в 21 таблице · данные 210.66 МБ · индексы 56.10 МБ → 128.88 МБ],
  )
}

#pagebreak()
== Объём данных и индексов по всем 21 таблицам

#{
  set text(size: 8.5pt)
  table(
    columns: (1.45fr, 0.9fr, 1.05fr, 0.85fr, 0.88fr, 0.95fr),
    align: (left, right, right, right, right, right),
    inset: (x: 5pt, y: 4pt),
    table.header(
      [*Таблица*],
      [*Количество \ строк*],
      [*Объём данных \ (heap)*],
      [*Индексы \ до*],
      [*Индексы \ после*],
      [*Прирост \ индексов*],
    ),
    [#mono("file_content", size: 8pt)], [135 000], [66 МБ], [5936 КБ], [23 МБ], [+17.20 МБ],
    [#mono("activity_log", size: 8pt)], [300 500], [44 МБ], [6608 КБ], [25 МБ], [+18.77 МБ],
    [#mono("blob", size: 8pt)], [135 000], [22 МБ], [9544 КБ], [27 МБ], [+17.67 МБ],
    [#mono("snapshot", size: 8pt)], [135 000], [16 МБ], [8528 КБ], [11 МБ], [+2.91 МБ],
    [#mono("processing_job", size: 8pt)], [135 100], [13 МБ], [3008 КБ], [7280 КБ], [+4.17 МБ],
    [#mono("file_node", size: 8pt)], [100 000], [13 МБ], [8512 КБ], [9432 КБ], [+920 КБ],
    [#mono("file_comment", size: 8pt)], [100 000], [11 МБ], [2208 КБ], [8416 КБ], [+6.06 МБ],
    [#mono("ticket", size: 8pt)], [60 000], [9152 КБ], [6320 КБ], [6536 КБ], [+216 КБ],
    [#mono("abuse_report", size: 8pt)], [40 000], [5816 КБ], [1072 КБ], [2320 КБ], [+1.22 МБ],
    [#mono("file_lock", size: 8pt)], [40 000], [3024 КБ], [960 КБ], [992 КБ], [+32 КБ],
    [#mono("invitation", size: 8pt)], [25 000], [2312 КБ], [720 КБ], [1728 КБ], [+1 008 КБ],
    [#mono("user_tag", size: 8pt)], [30 000], [1840 КБ], [968 КБ], [1944 КБ], [+976 КБ],
    [#mono("roles_in_node", size: 8pt)], [25 000], [1504 КБ], [1088 КБ], [1872 КБ], [+784 КБ],
    [#mono("project_member", size: 8pt)], [15 000], [920 КБ], [632 КБ], [1112 КБ], [+480 КБ],
    [#mono("project", size: 8pt)], [5 000], [568 КБ], [424 КБ], [464 КБ], [+40 КБ],
    [#mono("user_session", size: 8pt)], [2 000], [440 КБ], [328 КБ], [408 КБ], [+80 КБ],
    [#mono("app_user", size: 8pt)], [2 000], [384 КБ], [232 КБ], [232 КБ], [—],
    [#mono("access_request", size: 8pt)], [2 000], [288 КБ], [112 КБ], [288 КБ], [+176 КБ],
    [#mono("quota", size: 8pt)], [2 500], [168 КБ], [136 КБ], [256 КБ], [+120 КБ],
    [#mono("settings", size: 8pt)], [2 000], [136 КБ], [64 КБ], [64 КБ], [—],
    [#mono("ownership_transfer", size: 8pt)], [500], [88 КБ], [48 КБ], [104 КБ], [+56 КБ],
    [*Итого (21 таблица)*], [*1 291 600*], [*210.66 МБ*], [*56.10 МБ*], [*128.88 МБ*], [*+72.78 МБ*],
  )
}

#pagebreak()
= Сводные результаты профилирования (Q1–Q35)

Применение 35 пользовательских индексов полностью устранило все 30 полных табличных сканирований
(24 последовательных сканирований `Seq Scan` и 6 параллельных полных сканирований `Parallel Seq Scan`).
После индексирования все 35 запросов используют индексные методы доступа: 14 прямых сканирований `Index Scan`, 8 обратных сканирований `Index Scan Backward`, 10 комбинаций `Bitmap Index Scan + Bitmap Heap Scan`, 2 покрывающих сканирований `Index Only Scan` и 1 обратных покрывающих сканирований `Index Only Scan Backward`.

#v(4pt)
#grid(
  columns: (1fr, 1fr, 1fr, 1fr),
  gutter: 6pt,
  kpi_card(
    "СУММАРНОЕ ВРЕМЯ (35 ЗАПРОСОВ)",
    "45.9× быстрее",
    "130.35 → 2.84 мс (−97.8%)",
  ),
  kpi_card(
    "УСКОРЕНИЕ ПО ЗАПРОСАМ",
    "70.8×",
    "геометрическое среднее (от 2.4× до 1 690.4×)",
  ),
  kpi_card(
    "СОКРАЩЕНИЕ ЧТЕНИЯ БУФЕРОВ",
    "−96.6%",
    "73 017 → 2 490 страниц (в 29.3 раза)",
  ),
  kpi_card(
    "НАКЛАДНЫЕ РАСХОДЫ (35 ИНДЕКСОВ)",
    "+72.76 МБ",
    "+34.5% к объёму данных · построение 3.40 с",
  ),
)
#v(6pt)

== Сводная таблица измерений до и после индексирования

#{
  set text(size: 7.4pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (21pt, 1fr, 38pt, 45pt, 41pt, 62pt, 40pt, 43pt, 44pt),
    align: (left, left, right, right, right, right, right, right, right),
    inset: (x: 3.5pt, y: 3.2pt),
    table.header(
      [*Код*],
      [*Запрос и целевой индекс*],
      [*Время до, мс*],
      [*Время с индексом, мс*],
      [*Ускорение*],
      [*Буферы (до → после)*],
      [*Снижение буферов*],
      [*Стоимость до*],
      [*Стоимость с индексом*],
    ),
    [*Q1*], [Активные квоты пользователя \ #mono("idx_quota_user", size: 6.2pt, fill: c_muted)], [0.070], [0.009], [*7.8×*], [17 → 3], [−82.4%], [60.8], [4.3],
    [*Q2*], [Лента последних 20 публичных проектов \ #mono("idx_project_public", size: 6.2pt, fill: c_muted)], [0.284], [0.010], [*28.4×*], [66 → 6], [−90.9%], [148.5], [1.5],
    [*Q3*], [Список проектов, в которых участвует пользователь \ #mono("idx_project_member_user", size: 6.2pt, fill: c_muted)], [0.349], [0.009], [*38.8×*], [111 → 10], [−91.0%], [298.5], [30.0],
    [*Q4*], [Входящие pending-приглашения пользователя \ #mono("idx_invitation_invitee", size: 6.2pt, fill: c_muted)], [0.056], [0.004], [*14.0×*], [20 → 4], [−80.0%], [99.1], [8.3],
    [*Q5*], [Поиск просроченных pending-приглашений \ #mono("idx_invitation_pending_expires", size: 6.2pt, fill: c_muted)], [0.362], [0.018], [*20.1×*], [303 → 31], [−89.8%], [494.6], [10.3],
    [*Q6*], [История одобренных запросов доступа к проекту \ #mono("idx_access_request_project", size: 6.2pt, fill: c_muted)], [0.068], [0.004], [*17.0×*], [31 → 3], [−90.3%], [61.0], [8.3],
    [*Q7*], [История запросов доступа конкретного заявителя \ #mono("idx_access_request_requester", size: 6.2pt, fill: c_muted)], [0.062], [0.004], [*15.5×*], [31 → 3], [−90.3%], [56.0], [8.3],
    [*Q8*], [Входящие предложения передачи владения пользователю \ #mono("idx_ownership_transfer_to_user", size: 6.2pt, fill: c_muted)], [0.021], [0.008], [*2.6×*], [7 → 3], [−57.1%], [14.5], [8.3],
    [*Q9*], [Просроченные предложения передачи владения \ #mono("idx_ownership_transfer_pending_expires", size: 6.2pt, fill: c_muted)], [0.040], [0.016], [*2.5×*], [7 → 5], [−28.6%], [19.2], [7.5],
    [*Q10*], [Поиск дочерних узлов папки по parent \ #mono("idx_file_node_parent_fk", size: 6.2pt, fill: c_muted)], [5.090], [0.009], [*565.6×*], [1 614 → 11], [−99.3%], [2 864.0], [38.5],
    [*Q11*], [Просмотр корзины проекта \ #mono("idx_file_node_trashed", size: 6.2pt, fill: c_muted)], [3.004], [0.011], [*273.1×*], [1 614 → 20], [−98.8%], [2 864.0], [8.3],
    [*Q12*], [Файлы и папки, доступные пользователю напрямую \ #mono("idx_roles_in_node_user", size: 6.2pt, fill: c_muted)], [0.430], [0.011], [*39.1×*], [184 → 16], [−91.3%], [496.5], [46.2],
    [*Q13*], [Поиск файлов и папок по пользовательскому тегу \ #mono("idx_user_tag_tag", size: 6.2pt, fill: c_muted)], [0.036], [0.015], [*2.4×*], [4 → 4], [0.0%], [10.2], [2.0],
    [*Q14*], [Подсчёт занятого объёма активных блоков владельца \ #mono("idx_blob_owner_active", size: 6.2pt, fill: c_muted)], [5.210], [0.021], [*248.1×*], [2 756 → 5], [−99.8%], [4 781.2], [5.8],
    [*Q15*], [Поиск дубликатов блоков владельца по SHA-256 хэшу \ #mono("idx_blob_owner_hash", size: 6.2pt, fill: c_muted)], [5.946], [0.060], [*99.1×*], [2 756 → 85], [−96.9%], [5 118.5], [239.4],
    [*Q16*], [Поиск версий файла, ссылающихся на блок данных \ #mono("idx_snapshot_blob", size: 6.2pt, fill: c_muted)], [5.325], [0.004], [*1 331.2×*], [2 096 → 4], [−99.8%], [3 783.5], [8.4],
    [*Q17*], [Поиск просроченных активных блокировок файлов \ #mono("idx_file_lock_active_expires", size: 6.2pt, fill: c_muted)], [0.197], [0.018], [*10.9×*], [26 → 3], [−88.5%], [157.7], [2.1],
    [*Q18*], [Комментарии к файлу в хронологическом порядке \ #mono("idx_comment_file", size: 6.2pt, fill: c_muted)], [3.364], [0.006], [*560.7×*], [1 429 → 5], [−99.7%], [2 679.0], [8.4],
    [*Q19*], [Комментарии к конкретной версии файла \ #mono("idx_comment_snapshot", size: 6.2pt, fill: c_muted)], [1.897], [0.008], [*237.1×*], [1 429 → 5], [−99.7%], [2 679.0], [8.4],
    [*Q20*], [Полнотекстовый поиск по содержимому файлов \ #mono("idx_content_search", size: 6.2pt, fill: c_muted)], [12.96], [1.303], [*9.9×*], [10 058 → 1 900], [−81.1%], [10 134.2], [55.7],
    [*Q21*], [Поиск изображений по автоматическим тегам классификатора \ #mono("idx_content_auto_tags", size: 6.2pt, fill: c_muted)], [3.479], [0.059], [*59.0×*], [1 625 → 56], [−96.6%], [10 125.5], [45.8],
    [*Q22*], [Фильтрация изображений по диапазону даты съёмки EXIF \ #mono("idx_content_taken_at", size: 6.2pt, fill: c_muted)], [9.423], [0.020], [*471.1×*], [8 514 → 52], [−99.4%], [10 728.1], [190.2],
    [*Q23*], [Захват следующей готовой задачи из очереди воркером \ #mono("idx_job_pending", size: 6.2pt, fill: c_muted)], [3.065], [0.011], [*278.6×*], [1 669 → 3], [−99.8%], [4 035.3], [0.3],
    [*Q24*], [Поиск зависших задач с истёкшим сроком выполнения \ #mono("idx_job_acquired_lease", size: 6.2pt, fill: c_muted)], [3.336], [0.014], [*238.3×*], [1 669 → 3], [−99.8%], [4 033.3], [8.2],
    [*Q25*], [Получение статуса обработки конкретной версии файла \ #mono("idx_job_snapshot_created", size: 6.2pt, fill: c_muted)], [2.600], [0.010], [*260.0×*], [1 669 → 4], [−99.8%], [3 357.8], [8.4],
    [*Q26*], [Очередь ошибок обработки для перезапуска администратором \ #mono("idx_job_failed", size: 6.2pt, fill: c_muted)], [5.604], [0.020], [*280.2×*], [1 669 → 52], [−96.9%], [3 399.9], [2.7],
    [*Q27*], [Подсчёт зарезервированной квоты владельца проектов по тикетам \ #mono("idx_ticket_project_active", size: 6.2pt, fill: c_muted)], [2.952], [0.115], [*25.7×*], [1 144 → 26], [−97.7%], [2 207.1], [25.4],
    [*Q28*], [Поиск просроченных активных тикетов загрузки \ #mono("idx_ticket_active_expires", size: 6.2pt, fill: c_muted)], [2.212], [0.010], [*221.2×*], [1 139 → 3], [−99.7%], [2 343.0], [2.4],
    [*Q29*], [Очередь модерации жалоб по категории \ #mono("idx_report_queue", size: 6.2pt, fill: c_muted)], [0.901], [0.020], [*45.0×*], [722 → 4], [−99.4%], [1 330.8], [58.3],
    [*Q30*], [Лента последних 50 событий в проекте \ #mono("idx_log_project", size: 6.2pt, fill: c_muted)], [8.908], [0.019], [*468.8×*], [5 670 → 53], [−99.1%], [8 165.5], [204.6],
    [*Q31*], [История событий по конкретному файлу \ #mono("idx_log_file", size: 6.2pt, fill: c_muted)], [7.661], [0.012], [*638.4×*], [5 670 → 6], [−99.9%], [8 159.4], [16.3],
    [*Q32*], [Адресные уведомления пользователя \ #mono("idx_log_target_users", size: 6.2pt, fill: c_muted)], [13.52], [0.008], [*1 690.4×*], [5 908 → 3], [−99.9%], [8 162.1], [146.1],
    [*Q33*], [Аналитика активности за последний день \ #mono("idx_log_created_brin", size: 6.2pt, fill: c_muted)], [13.94], [0.955], [*14.6×*], [5 670 → 92], [−98.4%], [8 831.1], [6 027.3],
    [*Q34*], [Активные сессии пользователя \ #mono("idx_user_session_user", size: 6.2pt, fill: c_muted)], [0.090], [0.006], [*15.0×*], [50 → 3], [−94.0%], [85.0], [8.3],
    [*Q35*], [Журнал последних попыток входа в панель администратора \ #mono("idx_log_admin_login", size: 6.2pt, fill: c_muted)], [7.887], [0.015], [*525.8×*], [5 670 → 4], [−99.9%], [8 173.1], [3.9],
    table.cell(colspan: 2)[*Итого по 35 запросам* \ #text(size: 6.6pt, fill: c_muted)[геометрическое среднее ускорения: 70.8×]], [*130.35*], [*2.84*], [*45.9×*], [*73 017 → 2 490*], [*−96.6%*], [*119 957.1*], [*7 258.4*],
  )
}

#pagebreak()
== Распределение ускорения запросов (логарифмическая шкала)

На диаграмме ниже все 35 запросов упорядочены по убыванию кратности ускорения медианного времени выполнения.
Длина полосы пропорциональна десятичному логарифму ускорения ($log_10$),
что позволяет наглядно сопоставить как малые справочные таблицы, так и крупные операции фильтрации и поиска.

#v(3pt)
#{
  set text(size: 7.4pt)
  set par(justify: false, leading: 0.4em)
  table(
    columns: (22pt, 155pt, 1fr, 44pt),
    align: (left + horizon, left + horizon, left + horizon, right + horizon),
    inset: (x: 4pt, y: 2.5pt),
    table.header(
      [*Код*],
      [*Индекс*],
      [*Ускорение (логарифмическая шкала)*],
      [*Кратность*],
    ),
    [*Q32*], [#mono("idx_log_target_users", size: 6.5pt)], [#hbar(92.8)], [*1 690.4×*],
    [*Q16*], [#mono("idx_snapshot_blob", size: 6.5pt)], [#hbar(89.9)], [*1 331.2×*],
    [*Q31*], [#mono("idx_log_file", size: 6.5pt)], [#hbar(80.7)], [*638.4×*],
    [*Q10*], [#mono("idx_file_node_parent_fk", size: 6.5pt)], [#hbar(79.2)], [*565.6×*],
    [*Q18*], [#mono("idx_comment_file", size: 6.5pt)], [#hbar(79.1)], [*560.7×*],
    [*Q35*], [#mono("idx_log_admin_login", size: 6.5pt)], [#hbar(78.2)], [*525.8×*],
    [*Q22*], [#mono("idx_content_taken_at", size: 6.5pt)], [#hbar(76.9)], [*471.1×*],
    [*Q30*], [#mono("idx_log_project", size: 6.5pt)], [#hbar(76.8)], [*468.8×*],
    [*Q26*], [#mono("idx_job_failed", size: 6.5pt)], [#hbar(70.4)], [*280.2×*],
    [*Q23*], [#mono("idx_job_pending", size: 6.5pt)], [#hbar(70.3)], [*278.6×*],
    [*Q11*], [#mono("idx_file_node_trashed", size: 6.5pt)], [#hbar(70.1)], [*273.1×*],
    [*Q25*], [#mono("idx_job_snapshot_created", size: 6.5pt)], [#hbar(69.5)], [*260.0×*],
    [*Q14*], [#mono("idx_blob_owner_active", size: 6.5pt)], [#hbar(68.9)], [*248.1×*],
    [*Q24*], [#mono("idx_job_acquired_lease", size: 6.5pt)], [#hbar(68.4)], [*238.3×*],
    [*Q19*], [#mono("idx_comment_snapshot", size: 6.5pt)], [#hbar(68.3)], [*237.1×*],
    [*Q28*], [#mono("idx_ticket_active_expires", size: 6.5pt)], [#hbar(67.4)], [*221.2×*],
    [*Q15*], [#mono("idx_blob_owner_hash", size: 6.5pt)], [#hbar(57.4)], [*99.1×*],
    [*Q21*], [#mono("idx_content_auto_tags", size: 6.5pt)], [#hbar(50.9)], [*59.0×*],
    [*Q29*], [#mono("idx_report_queue", size: 6.5pt)], [#hbar(47.6)], [*45.0×*],
    [*Q12*], [#mono("idx_roles_in_node_user", size: 6.5pt)], [#hbar(45.8)], [*39.1×*],
    [*Q3*], [#mono("idx_project_member_user", size: 6.5pt)], [#hbar(45.7)], [*38.8×*],
    [*Q2*], [#mono("idx_project_public", size: 6.5pt)], [#hbar(41.8)], [*28.4×*],
    [*Q27*], [#mono("idx_ticket_project_active", size: 6.5pt)], [#hbar(40.5)], [*25.7×*],
    [*Q5*], [#mono("idx_invitation_pending_expires", size: 6.5pt)], [#hbar(37.5)], [*20.1×*],
    [*Q6*], [#mono("idx_access_request_project", size: 6.5pt)], [#hbar(35.4)], [*17.0×*],
    [*Q7*], [#mono("idx_access_request_requester", size: 6.5pt)], [#hbar(34.2)], [*15.5×*],
    [*Q34*], [#mono("idx_user_session_user", size: 6.5pt)], [#hbar(33.8)], [*15.0×*],
    [*Q33*], [#mono("idx_log_created_brin", size: 6.5pt)], [#hbar(33.5)], [*14.6×*],
    [*Q4*], [#mono("idx_invitation_invitee", size: 6.5pt)], [#hbar(33.0)], [*14.0×*],
    [*Q17*], [#mono("idx_file_lock_active_expires", size: 6.5pt)], [#hbar(29.9)], [*10.9×*],
    [*Q20*], [#mono("idx_content_search", size: 6.5pt)], [#hbar(28.7)], [*9.9×*],
    [*Q1*], [#mono("idx_quota_user", size: 6.5pt)], [#hbar(25.6)], [*7.8×*],
    [*Q8*], [#mono("idx_ownership_transfer_to_user", size: 6.5pt)], [#hbar(12.1)], [*2.6×*],
    [*Q9*], [#mono("idx_ownership_transfer_pending_expires", size: 6.5pt)], [#hbar(11.4)], [*2.5×*],
    [*Q13*], [#mono("idx_user_tag_tag", size: 6.5pt)], [#hbar(10.9)], [*2.4×*],
  )
}

#pagebreak()
= Накладные расходы на пользовательские индексы (`sql/index.sql`)

Набор `sql/index.sql` включает 35 специализированных индексов: 31 индекс B-tree
(из них 18 частичных и 2 покрывающих с `INCLUDE`), 3 инвертированных индекса GIN
для полнотекстового поиска и массивов, а также 1 блочно-диапазонный индекс BRIN.
Суммарный размер всех 35 пользовательских индексов составляет *72.76 МБ*
(34.5% от объёма данных таблиц 210.66 МБ),
а общее время их последовательного построения — *3 397.58 мс* (3.40 с).

== Полный перечень пользовательских индексов

#{
  set text(size: 7.3pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (24pt, 152pt, 84pt, 1fr, 44pt, 50pt),
    align: (left, left, left, left, right, right),
    inset: (x: 3.5pt, y: 3.1pt),
    table.header(
      [*Код*],
      [*Имя индекса и таблица*],
      [*Тип индекса*],
      [*Ключ и условие отбора*],
      [*Размер \ на диске*],
      [*Время \ построения, мс*],
    ),
    [*Q1*], [#mono("idx_quota_user", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("quota", size: 6.4pt, fill: c_muted)]], [B-tree (покрывающий, составной)], [#mono("(user_id, expires_at) INCLUDE (capacity)", size: 6.1pt)], [120 КБ], [61.93],
    [*Q2*], [#mono("idx_project_public", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("project", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(created_at) WHERE project_type = 'public'", size: 6.1pt)], [40 КБ], [69.06],
    [*Q3*], [#mono("idx_project_member_user", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("project_member", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(user_id, project_id)", size: 6.1pt)], [480 КБ], [59.39],
    [*Q4*], [#mono("idx_invitation_invitee", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("invitation", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(invitee_id, status, created_at)", size: 6.1pt)], [968 КБ], [62.77],
    [*Q5*], [#mono("idx_invitation_pending_expires", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("invitation", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(expires_at) WHERE status = 'pending'", size: 6.1pt)], [40 КБ], [66.75],
    [*Q6*], [#mono("idx_access_request_project", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("access_request", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(project_id, status, created_at)", size: 6.1pt)], [96 КБ], [70.86],
    [*Q7*], [#mono("idx_access_request_requester", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("access_request", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(requester_id, created_at DESC)", size: 6.1pt)], [80 КБ], [71.85],
    [*Q8*], [#mono("idx_ownership_transfer_to_user", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("ownership_transfer", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(to_user_id, status, created_at)", size: 6.1pt)], [40 КБ], [90.46],
    [*Q9*], [#mono("idx_ownership_transfer_pending_expires", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("ownership_transfer", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(expires_at) WHERE status = 'pending'", size: 6.1pt)], [16 КБ], [89.44],
    [*Q10*], [#mono("idx_file_node_parent_fk", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_node", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(parent) WHERE parent IS NOT NULL", size: 6.1pt)], [848 КБ], [106.94],
    [*Q11*], [#mono("idx_file_node_trashed", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_node", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, составной)], [#mono("(project_id, trashed_at) WHERE trashed_at IS NOT NULL", size: 6.1pt)], [72 КБ], [73.26],
    [*Q12*], [#mono("idx_roles_in_node_user", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("roles_in_node", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(user_id, node_id)", size: 6.1pt)], [784 КБ], [77.15],
    [*Q13*], [#mono("idx_user_tag_tag", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("user_tag", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(tag, node_id)", size: 6.1pt)], [976 КБ], [90.50],
    [*Q14*], [#mono("idx_blob_owner_active", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("blob", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, покрывающий)], [#mono("(owner_id) INCLUDE (size) WHERE ref_count > 0", size: 6.1pt)], [4184 КБ], [103.76],
    [*Q15*], [#mono("idx_blob_owner_hash", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("blob", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, составной)], [#mono("(owner_id, hash) WHERE hash IS NOT NULL", size: 6.1pt)], [14 МБ], [116.43],
    [*Q16*], [#mono("idx_snapshot_blob", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("snapshot", size: 6.4pt, fill: c_muted)]], [B-tree], [#mono("(blob_id)", size: 6.1pt)], [2984 КБ], [86.32],
    [*Q17*], [#mono("idx_file_lock_active_expires", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_lock", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(expires_at) WHERE status = 'active'", size: 6.1pt)], [32 КБ], [72.05],
    [*Q18*], [#mono("idx_comment_file", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_comment", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(file_id, created_at)", size: 6.1pt)], [3104 КБ], [81.80],
    [*Q19*], [#mono("idx_comment_snapshot", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_comment", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(snapshot_id, created_at)", size: 6.1pt)], [3104 КБ], [100.92],
    [*Q20*], [#mono("idx_content_search", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_content", size: 6.4pt, fill: c_muted)]], [GIN], [#mono("USING GIN (search_vector)", size: 6.1pt)], [16 МБ], [492.25],
    [*Q21*], [#mono("idx_content_auto_tags", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_content", size: 6.4pt, fill: c_muted)]], [GIN], [#mono("USING GIN (auto_tags)", size: 6.1pt)], [384 КБ], [99.84],
    [*Q22*], [#mono("idx_content_taken_at", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("file_content", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(taken_at) WHERE taken_at IS NOT NULL", size: 6.1pt)], [344 КБ], [70.80],
    [*Q23*], [#mono("idx_job_pending", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("processing_job", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(next_retry_at) WHERE status = 'pending'", size: 6.1pt)], [32 КБ], [84.65],
    [*Q24*], [#mono("idx_job_acquired_lease", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("processing_job", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(lease_expires_at) WHERE status = 'acquired'", size: 6.1pt)], [16 КБ], [67.33],
    [*Q25*], [#mono("idx_job_snapshot_created", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("processing_job", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, составной)], [#mono("(snapshot_id, created_at DESC) WHERE snapshot_id IS NOT NULL", size: 6.1pt)], [4176 КБ], [103.92],
    [*Q26*], [#mono("idx_job_failed", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("processing_job", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(created_at DESC) WHERE status = 'failed'", size: 6.1pt)], [48 КБ], [85.43],
    [*Q27*], [#mono("idx_ticket_project_active", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("ticket", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, составной)], [#mono("(project_id, expires_at) WHERE status IN ('pending', 'uploaded')", size: 6.1pt)], [168 КБ], [59.15],
    [*Q28*], [#mono("idx_ticket_active_expires", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("ticket", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(expires_at) WHERE status IN ('pending', 'uploaded')", size: 6.1pt)], [48 КБ], [71.83],
    [*Q29*], [#mono("idx_report_queue", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("abuse_report", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(status, reason, created_at)", size: 6.1pt)], [1248 КБ], [78.04],
    [*Q30*], [#mono("idx_log_project", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("activity_log", size: 6.4pt, fill: c_muted)]], [B-tree (составной)], [#mono("(project_id, created_at)", size: 6.1pt)], [9280 КБ], [154.68],
    [*Q31*], [#mono("idx_log_file", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("activity_log", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, составной)], [#mono("(file_id, created_at) WHERE file_id IS NOT NULL", size: 6.1pt)], [9264 КБ], [126.84],
    [*Q32*], [#mono("idx_log_target_users", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("activity_log", size: 6.4pt, fill: c_muted)]], [GIN], [#mono("USING GIN (target_user_ids)", size: 6.1pt)], [600 КБ], [89.18],
    [*Q33*], [#mono("idx_log_created_brin", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("activity_log", size: 6.4pt, fill: c_muted)]], [BRIN], [#mono("USING BRIN (created_at)", size: 6.1pt)], [24 КБ], [99.40],
    [*Q34*], [#mono("idx_user_session_user", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("user_session", size: 6.4pt, fill: c_muted)]], [B-tree (частичный, составной)], [#mono("(user_id, expires_at) WHERE revoked_at IS NULL", size: 6.1pt)], [80 КБ], [88.83],
    [*Q35*], [#mono("idx_log_admin_login", size: 6.1pt, weight: "bold") \ #text(size: 6.8pt, fill: c_muted)[Таблица: #mono("activity_log", size: 6.4pt, fill: c_muted)]], [B-tree (частичный)], [#mono("(created_at DESC) WHERE action = 'admin.login'", size: 6.1pt)], [32 КБ], [73.77],
    table.cell(colspan: 2)[*Итого (35 пользовательских индексов)*], [31 B-tree · 3 GIN · 1 BRIN], [+34.5% к объёму данных таблиц], [*72.76 МБ*], [*3 397.58*],
  )
}

#v(8pt)
== Распределение объёма пользовательских индексов на диске

Четыре крупнейших индекса (`idx_content_search`, `idx_blob_owner_hash`, `idx_log_project` и `idx_log_file`)
занимают *48.18 МБ* — *66.2%* всего дискового объёма, отведённого под пользовательские индексы.
Напротив, 20 наиболее компактных индексов (преимущественно частичных B-tree и BRIN) в сумме занимают лишь *2.14 МБ*
(2.9% от общего объёма).

#v(4pt)
#{
  set text(size: 7.8pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (146pt, 84pt, 1fr, 50pt, 38pt),
    align: (left + horizon, left + horizon, left + horizon, right + horizon, right + horizon),
    inset: (x: 4pt, y: 3.4pt),
    table.header(
      [*Индекс (15 крупнейших)*],
      [*Таблица*],
      [*Относительный размер на диске*],
      [*Размер*],
      [*Доля*],
    ),
    [#mono("idx_content_search", size: 6.8pt)], [#mono("file_content", size: 6.8pt, fill: c_muted)], [#hbar(100.0)], [16 МБ], [22.7%],
    [#mono("idx_blob_owner_hash", size: 6.8pt)], [#mono("blob", size: 6.8pt, fill: c_muted)], [#hbar(82.4)], [14 МБ], [18.7%],
    [#mono("idx_log_project", size: 6.8pt)], [#mono("activity_log", size: 6.8pt, fill: c_muted)], [#hbar(55.0)], [9280 КБ], [12.5%],
    [#mono("idx_log_file", size: 6.8pt)], [#mono("activity_log", size: 6.8pt, fill: c_muted)], [#hbar(54.9)], [9264 КБ], [12.4%],
    [#mono("idx_blob_owner_active", size: 6.8pt)], [#mono("blob", size: 6.8pt, fill: c_muted)], [#hbar(24.8)], [4184 КБ], [5.6%],
    [#mono("idx_job_snapshot_created", size: 6.8pt)], [#mono("processing_job", size: 6.8pt, fill: c_muted)], [#hbar(24.7)], [4176 КБ], [5.6%],
    [#mono("idx_comment_file", size: 6.8pt)], [#mono("file_comment", size: 6.8pt, fill: c_muted)], [#hbar(18.4)], [3104 КБ], [4.2%],
    [#mono("idx_comment_snapshot", size: 6.8pt)], [#mono("file_comment", size: 6.8pt, fill: c_muted)], [#hbar(18.4)], [3104 КБ], [4.2%],
    [#mono("idx_snapshot_blob", size: 6.8pt)], [#mono("snapshot", size: 6.8pt, fill: c_muted)], [#hbar(17.7)], [2984 КБ], [4.0%],
    [#mono("idx_report_queue", size: 6.8pt)], [#mono("abuse_report", size: 6.8pt, fill: c_muted)], [#hbar(7.4)], [1248 КБ], [1.7%],
    [#mono("idx_user_tag_tag", size: 6.8pt)], [#mono("user_tag", size: 6.8pt, fill: c_muted)], [#hbar(5.8)], [976 КБ], [1.3%],
    [#mono("idx_invitation_invitee", size: 6.8pt)], [#mono("invitation", size: 6.8pt, fill: c_muted)], [#hbar(5.7)], [968 КБ], [1.3%],
    [#mono("idx_file_node_parent_fk", size: 6.8pt)], [#mono("file_node", size: 6.8pt, fill: c_muted)], [#hbar(5.0)], [848 КБ], [1.1%],
    [#mono("idx_roles_in_node_user", size: 6.8pt)], [#mono("roles_in_node", size: 6.8pt, fill: c_muted)], [#hbar(4.6)], [784 КБ], [1.1%],
    [#mono("idx_log_target_users", size: 6.8pt)], [#mono("activity_log", size: 6.8pt, fill: c_muted)], [#hbar(3.6)], [600 КБ], [0.8%],
    [*Остальные 20 индексов (суммарно)*], [#text(size: 7.2pt, fill: c_muted)[13 таблиц]], [#hbar(13.0)], [*2.14 МБ*], [*2.9%*],
  )
}

#pagebreak()
= Детальные планы EXPLAIN и профили выполнения (Q1–Q35)

В данном разделе для каждого из 35 запросов приведены: исходный SQL-запрос, таблица ключевых метрик профилирования
до и после применения `sql/index.sql`, подлинные планы `EXPLAIN (ANALYZE, BUFFERS)` и краткий инженерный анализ.
Для визуального разделения состояний в блоках планов используется вертикальная линия слева: янтарная — до индексирования, зелёная — после применения индекса.

== Q1. Активные квоты пользователя
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("quota", size: 8pt, fill: c_text) · Индекс: #mono("idx_quota_user", size: 8pt, fill: c_text) (B-tree (покрывающий, составной), 120 КБ) ·
  *Ускорение: 7.8×* · *Изменение буферов: −82.4%*
]
#v(3.5pt)
#sql_box("SELECT COALESCE(SUM(capacity), 0) AS total_capacity\nFROM quota\nWHERE user_id = 42\n  AND (expires_at IS NULL OR expires_at > now())")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Only Scan*], [—],
    [Время выполнения (медиана)], [0.070 мс], [*0.009 мс*], [*7.8× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.070 – 0.076 мс], [0.008 – 0.011 мс], [—],
    [Время планирования (медиана)], [0.018 мс], [0.024 мс], [+0.006 мс],
    [Оценка стоимости планировщика (Total Cost)], [60.77], [4.32], [−92.9%],
    [Буферы (shared hit / shared read, всего страниц)], [17 / 0 (17)], [*3 / 0 (3)*], [*−82.4%*],
    [Строк возвращено / отброшено фильтром], [1 / 2 499], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Aggregate  (cost=60.76..60.77 rows=1 width=32) (actual time=0.065..0.066 rows=1.00 loops=1)\n  Buffers: shared hit=17\n  ->  Seq Scan on quota  (cost=0.00..60.75 rows=1 width=8) (actual time=0.003..0.065 rows=1.00 loops=1)\n        Filter: ((user_id = 42) AND ((expires_at IS NULL) OR (expires_at > now())))\n        Rows Removed by Filter: 2499\n        Buffers: shared hit=17\nPlanning Time: 0.017 ms\nExecution Time: 0.070 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_quota_user (стало)",
  "Aggregate  (cost=4.31..4.32 rows=1 width=32) (actual time=0.003..0.003 rows=1.00 loops=1)\n  Buffers: shared hit=3\n  ->  Index Only Scan using idx_quota_user on quota  (cost=0.28..4.30 rows=1 width=8) (actual time=0.002..0.002 rows=1.00 loops=1)\n        Index Cond: (user_id = 42)\n        Filter: ((expires_at IS NULL) OR (expires_at > now()))\n        Heap Fetches: 0\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.023 ms\nExecution Time: 0.008 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Покрывающий составной индекс `idx_quota_user (user_id, expires_at) INCLUDE (capacity)` (120 КБ) переводит агрегацию с полного сканирования `Seq Scan` (17 буферов) на `Index Only Scan` без обращений к таблице (`Heap Fetches: 0`, 3 буфера). Поле `capacity` читается прямо из листа индекса, ускоряя расчёт квоты в 7.8×.]

#pagebreak()

== Q2. Лента последних 20 публичных проектов
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("project", size: 8pt, fill: c_text) · Индекс: #mono("idx_project_public", size: 8pt, fill: c_text) (B-tree (частичный), 40 КБ) ·
  *Ускорение: 28.4×* · *Изменение буферов: −90.9%*
]
#v(3.5pt)
#sql_box("SELECT id, name, owner_id, created_at\nFROM project\nWHERE project_type = 'public'\nORDER BY created_at DESC\nLIMIT 20")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [0.284 мс], [*0.010 мс*], [*28.4× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.277 – 0.293 мс], [0.008 – 0.019 мс], [—],
    [Время планирования (медиана)], [0.015 мс], [0.019 мс], [+0.004 мс],
    [Оценка стоимости планировщика (Total Cost)], [148.51], [1.46], [−99.0%],
    [Буферы (shared hit / shared read, всего страниц)], [66 / 0 (66)], [*6 / 0 (6)*], [*−90.9%*],
    [Строк возвращено / отброшено фильтром], [20 / 4 250], [20 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=148.46..148.51 rows=20 width=36) (actual time=0.279..0.281 rows=20.00 loops=1)\n  Buffers: shared hit=66\n  ->  Sort  (cost=148.46..150.33 rows=750 width=36) (actual time=0.279..0.280 rows=20.00 loops=1)\n        Sort Key: created_at DESC\n        Sort Method: top-N heapsort  Memory: 27kB\n        Buffers: shared hit=66\n        ->  Seq Scan on project  (cost=0.00..128.50 rows=750 width=36) (actual time=0.002..0.183 rows=750.00 loops=1)\n              Filter: (project_type = 'public'::project_type)\n              Rows Removed by Filter: 4250\n              Buffers: shared hit=66\nPlanning Time: 0.017 ms\nExecution Time: 0.285 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_project_public (стало)",
  "Limit  (cost=0.28..1.46 rows=20 width=36) (actual time=0.002..0.007 rows=20.00 loops=1)\n  Buffers: shared hit=6\n  ->  Index Scan Backward using idx_project_public on project  (cost=0.28..44.52 rows=750 width=36) (actual time=0.002..0.006 rows=20.00 loops=1)\n        Index Searches: 1\n        Buffers: shared hit=6\nPlanning Time: 0.017 ms\nExecution Time: 0.010 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс `idx_project_public (created_at) WHERE project_type = 'public'` (40 КБ) исключает приватные проекты. Планировщик заменяет `Seq Scan` + `top-N heapsort` (66 буферов) обратным проходом `Index Scan Backward` с ранним остановом по `LIMIT 20` (6 буферов), давая ускорение 28.4×.]

#pagebreak()

== Q3. Список проектов, в которых участвует пользователь
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("project_member", size: 8pt, fill: c_text) · Индекс: #mono("idx_project_member_user", size: 8pt, fill: c_text) (B-tree (составной), 480 КБ) ·
  *Ускорение: 38.8×* · *Изменение буферов: −91.0%*
]
#v(3.5pt)
#sql_box("SELECT project_id, role_type, joined_at\nFROM project_member\nWHERE user_id = 42")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [0.349 мс], [*0.009 мс*], [*38.8× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.339 – 0.400 мс], [0.008 – 0.012 мс], [—],
    [Время планирования (медиана)], [0.010 мс], [0.011 мс], [+0.001 мс],
    [Оценка стоимости планировщика (Total Cost)], [298.50], [30.00], [−89.9%],
    [Буферы (shared hit / shared read, всего страниц)], [111 / 0 (111)], [*10 / 0 (10)*], [*−91.0%*],
    [Строк возвращено / отброшено фильтром], [8 / 14 992], [8 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Seq Scan on project_member  (cost=0.00..298.50 rows=8 width=20) (actual time=0.003..0.338 rows=8.00 loops=1)\n  Filter: (user_id = 42)\n  Rows Removed by Filter: 14992\n  Buffers: shared hit=111\nPlanning Time: 0.010 ms\nExecution Time: 0.341 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_project_member_user (стало)",
  "Bitmap Heap Scan on project_member  (cost=4.35..30.00 rows=8 width=20) (actual time=0.009..0.012 rows=8.00 loops=1)\n  Recheck Cond: (user_id = 42)\n  Heap Blocks: exact=8\n  Buffers: shared hit=10\n  ->  Bitmap Index Scan on idx_project_member_user  (cost=0.00..4.34 rows=8 width=0) (actual time=0.005..0.005 rows=8.00 loops=1)\n        Index Cond: (user_id = 42)\n        Index Searches: 1\n        Buffers: shared hit=2\nPlanning Time: 0.027 ms\nExecution Time: 0.019 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Составной индекс `idx_project_member_user (user_id, project_id)` (480 КБ) устраняет полное сканирование `project_member` (111 буферов). План переходит на `Bitmap Index Scan` + `Bitmap Heap Scan` (10 буферов), ускоряя выборку в 38.8×.]

#pagebreak()

== Q4. Входящие pending-приглашения пользователя
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("invitation", size: 8pt, fill: c_text) · Индекс: #mono("idx_invitation_invitee", size: 8pt, fill: c_text) (B-tree (составной), 968 КБ) ·
  *Ускорение: 14.0×* · *Изменение буферов: −80.0%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, node_id, inviter_id, role, created_at\nFROM invitation\nWHERE invitee_id = 42 AND status = 'pending'\nORDER BY created_at DESC")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Index Scan (уникальный индекс)], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [0.056 мс], [*0.004 мс*], [*14.0× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.055 – 0.088 мс], [0.003 – 0.006 мс], [—],
    [Время планирования (медиана)], [0.019 мс], [0.017 мс], [−0.002 мс],
    [Оценка стоимости планировщика (Total Cost)], [99.06], [8.31], [−91.6%],
    [Буферы (shared hit / shared read, всего страниц)], [20 / 0 (20)], [*4 / 0 (4)*], [*−80.0%*],
    [Строк возвращено / отброшено фильтром], [2 / 0], [2 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Sort  (cost=99.05..99.06 rows=1 width=44) (actual time=0.045..0.045 rows=2.00 loops=1)\n  Sort Key: created_at DESC\n  Sort Method: quicksort  Memory: 25kB\n  Buffers: shared hit=20\n  ->  Index Scan using uq_invitation_pending_per_target on invitation  (cost=0.28..99.04 rows=1 width=44) (actual time=0.015..0.043 rows=2.00 loops=1)\n        Index Cond: (invitee_id = 42)\n        Index Searches: 1\n        Buffers: shared hit=20\nPlanning Time: 0.020 ms\nExecution Time: 0.049 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_invitation_invitee (стало)",
  "Index Scan Backward using idx_invitation_invitee on invitation  (cost=0.29..8.31 rows=1 width=44) (actual time=0.002..0.002 rows=2.00 loops=1)\n  Index Cond: ((invitee_id = 42) AND (status = 'pending'::invitation_status))\n  Index Searches: 1\n  Buffers: shared hit=4\nPlanning Time: 0.017 ms\nExecution Time: 0.004 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[До применения `sql/index.sql` PostgreSQL 18 задействовал частичный уникальный индекс `uq_invitation_pending_per_target`, но выполнял сортировку `Sort` по `created_at DESC` (20 буферов). Индекс `idx_invitation_invitee (invitee_id, status, created_at)` (968 КБ) даёт `Index Scan Backward` без сортировки: буферы снижаются до 4, время — в 14.0×.]

#pagebreak()

== Q5. Поиск просроченных pending-приглашений
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("invitation", size: 8pt, fill: c_text) · Индекс: #mono("idx_invitation_pending_expires", size: 8pt, fill: c_text) (B-tree (частичный), 40 КБ) ·
  *Ускорение: 20.1×* · *Изменение буферов: −89.8%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, invitee_id, expires_at\nFROM invitation\nWHERE status = 'pending' AND expires_at <= now()\nORDER BY expires_at ASC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Bitmap Index Scan + Bitmap Heap Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [0.362 мс], [*0.018 мс*], [*20.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.349 – 0.394 мс], [0.013 – 0.064 мс], [—],
    [Время планирования (медиана)], [0.022 мс], [0.026 мс], [+0.004 мс],
    [Оценка стоимости планировщика (Total Cost)], [494.63], [10.27], [−97.9%],
    [Буферы (shared hit / shared read, всего страниц)], [303 / 0 (303)], [*31 / 0 (31)*], [*−89.8%*],
    [Строк возвращено / отброшено фильтром], [50 / 2 000], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=494.51..494.63 rows=50 width=32) (actual time=0.342..0.345 rows=50.00 loops=1)\n  Buffers: shared hit=303\n  ->  Sort  (cost=494.51..500.26 rows=2300 width=32) (actual time=0.342..0.343 rows=50.00 loops=1)\n        Sort Key: expires_at\n        Sort Method: top-N heapsort  Memory: 28kB\n        Buffers: shared hit=303\n        ->  Bitmap Heap Scan on invitation  (cost=89.36..418.11 rows=2300 width=32) (actual time=0.073..0.300 rows=500.00 loops=1)\n              Recheck Cond: (status = 'pending'::invitation_status)\n              Filter: (expires_at <= now())\n              Rows Removed by Filter: 2000\n              Heap Blocks: exact=285\n              Buffers: shared hit=303\n              ->  Bitmap Index Scan on uq_invitation_pending_per_target  (cost=0.00..88.78 rows=2500 width=0) (actual time=0.061..0.061 rows=2500.00 loops=1)\n                    Index Searches: 1\n                    Buffers: shared hit=18\nPlanning Time: 0.022 ms\nExecution Time: 0.351 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_invitation_pending_expires (стало)",
  "Limit  (cost=0.28..10.27 rows=50 width=32) (actual time=0.003..0.013 rows=50.00 loops=1)\n  Buffers: shared hit=31\n  ->  Index Scan using idx_invitation_pending_expires on invitation  (cost=0.28..459.80 rows=2300 width=32) (actual time=0.003..0.010 rows=50.00 loops=1)\n        Index Cond: (expires_at <= now())\n        Index Searches: 1\n        Buffers: shared hit=31\nPlanning Time: 0.024 ms\nExecution Time: 0.018 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[В базовом состоянии планировщик читал все `pending`-приглашения через `uq_invitation_pending_per_target` (303 буферов) и сортировал результат. Частичный индекс `idx_invitation_pending_expires (expires_at) WHERE status = 'pending'` (40 КБ) переводит план на `Index Scan` с ранним остановом по `LIMIT 50` (31 буфер, ускорение 20.1×).]

#pagebreak()

== Q6. История одобренных запросов доступа к проекту
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("access_request", size: 8pt, fill: c_text) · Индекс: #mono("idx_access_request_project", size: 8pt, fill: c_text) (B-tree (составной), 96 КБ) ·
  *Ускорение: 17.0×* · *Изменение буферов: −90.3%*
]
#v(3.5pt)
#sql_box("SELECT id, node_id, requester_id, granted_role, created_at, reviewed_at\nFROM access_request\nWHERE project_id = 100 AND status = 'approved'\nORDER BY created_at DESC")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [0.068 мс], [*0.004 мс*], [*17.0× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.067 – 0.072 мс], [0.003 – 0.033 мс], [—],
    [Время планирования (медиана)], [0.014 мс], [0.018 мс], [+0.004 мс],
    [Оценка стоимости планировщика (Total Cost)], [61.02], [8.30], [−86.4%],
    [Буферы (shared hit / shared read, всего страниц)], [31 / 0 (31)], [*3 / 0 (3)*], [*−90.3%*],
    [Строк возвращено / отброшено фильтром], [1 / 1 999], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Sort  (cost=61.01..61.02 rows=1 width=44) (actual time=0.064..0.064 rows=1.00 loops=1)\n  Sort Key: created_at DESC\n  Sort Method: quicksort  Memory: 25kB\n  Buffers: shared hit=31\n  ->  Seq Scan on access_request  (cost=0.00..61.00 rows=1 width=44) (actual time=0.005..0.063 rows=1.00 loops=1)\n        Filter: ((project_id = 100) AND (status = 'approved'::request_status))\n        Rows Removed by Filter: 1999\n        Buffers: shared hit=31\nPlanning Time: 0.014 ms\nExecution Time: 0.068 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_access_request_project (стало)",
  "Index Scan Backward using idx_access_request_project on access_request  (cost=0.28..8.30 rows=1 width=44) (actual time=0.003..0.004 rows=1.00 loops=1)\n  Index Cond: ((project_id = 100) AND (status = 'approved'::request_status))\n  Index Searches: 1\n  Buffers: shared hit=3\nPlanning Time: 0.026 ms\nExecution Time: 0.007 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный уникальный индекс `uq_access_request_pending` покрывает только статус `'pending'`, поэтому выборка рассмотренных заявок проекта (`status = 'approved'`) без `sql/index.sql` выполняла полный `Seq Scan` (31 буфер, 0.068 мс) и `Sort`. Составной индекс `idx_access_request_project (project_id, status, created_at)` (96 КБ) переводит запрос на `Index Scan Backward` по 3 буферам за 0.004 мс — ускорение 17.0×.]

#pagebreak()

== Q7. История запросов доступа конкретного заявителя
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("access_request", size: 8pt, fill: c_text) · Индекс: #mono("idx_access_request_requester", size: 8pt, fill: c_text) (B-tree (составной), 80 КБ) ·
  *Ускорение: 15.5×* · *Изменение буферов: −90.3%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, status, created_at\nFROM access_request\nWHERE requester_id = 142\nORDER BY created_at DESC\nLIMIT 20")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [0.062 мс], [*0.004 мс*], [*15.5× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.061 – 0.064 мс], [0.004 – 0.013 мс], [—],
    [Время планирования (медиана)], [0.012 мс], [0.013 мс], [+0.001 мс],
    [Оценка стоимости планировщика (Total Cost)], [56.02], [8.29], [−85.2%],
    [Буферы (shared hit / shared read, всего страниц)], [31 / 0 (31)], [*3 / 0 (3)*], [*−90.3%*],
    [Строк возвращено / отброшено фильтром], [1 / 1 999], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=56.01..56.02 rows=1 width=28) (actual time=0.058..0.059 rows=1.00 loops=1)\n  Buffers: shared hit=31\n  ->  Sort  (cost=56.01..56.02 rows=1 width=28) (actual time=0.058..0.058 rows=1.00 loops=1)\n        Sort Key: created_at DESC\n        Sort Method: quicksort  Memory: 25kB\n        Buffers: shared hit=31\n        ->  Seq Scan on access_request  (cost=0.00..56.00 rows=1 width=28) (actual time=0.003..0.057 rows=1.00 loops=1)\n              Filter: (requester_id = 142)\n              Rows Removed by Filter: 1999\n              Buffers: shared hit=31\nPlanning Time: 0.011 ms\nExecution Time: 0.062 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_access_request_requester (стало)",
  "Limit  (cost=0.28..8.29 rows=1 width=28) (actual time=0.005..0.006 rows=1.00 loops=1)\n  Buffers: shared hit=3\n  ->  Index Scan using idx_access_request_requester on access_request  (cost=0.28..8.29 rows=1 width=28) (actual time=0.005..0.005 rows=1.00 loops=1)\n        Index Cond: (requester_id = 142)\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.026 ms\nExecution Time: 0.010 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Составной индекс `idx_access_request_requester (requester_id, created_at DESC)` (80 КБ) заменяет `Seq Scan` (31 буфер) и `Sort` на прямой `Index Scan` по 3 буферам, ускоряя запрос в 15.5×.]

#pagebreak()

== Q8. Входящие предложения передачи владения пользователю
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("ownership_transfer", size: 8pt, fill: c_text) · Индекс: #mono("idx_ownership_transfer_to_user", size: 8pt, fill: c_text) (B-tree (составной), 40 КБ) ·
  *Ускорение: 2.6×* · *Изменение буферов: −57.1%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, from_user_id, created_at\nFROM ownership_transfer\nWHERE to_user_id = 51 AND status = 'pending'\nORDER BY created_at DESC")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [0.021 мс], [*0.008 мс*], [*2.6× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.020 – 0.023 мс], [0.004 – 0.029 мс], [—],
    [Время планирования (медиана)], [0.016 мс], [0.030 мс], [+0.014 мс],
    [Оценка стоимости планировщика (Total Cost)], [14.52], [8.29], [−42.9%],
    [Буферы (shared hit / shared read, всего страниц)], [7 / 0 (7)], [*3 / 0 (3)*], [*−57.1%*],
    [Строк возвращено / отброшено фильтром], [1 / 499], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Sort  (cost=14.51..14.52 rows=1 width=32) (actual time=0.018..0.018 rows=1.00 loops=1)\n  Sort Key: created_at DESC\n  Sort Method: quicksort  Memory: 25kB\n  Buffers: shared hit=7\n  ->  Seq Scan on ownership_transfer  (cost=0.00..14.50 rows=1 width=32) (actual time=0.003..0.017 rows=1.00 loops=1)\n        Filter: ((to_user_id = 51) AND (status = 'pending'::transfer_status))\n        Rows Removed by Filter: 499\n        Buffers: shared hit=7\nPlanning Time: 0.015 ms\nExecution Time: 0.021 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_ownership_transfer_to_user (стало)",
  "Index Scan Backward using idx_ownership_transfer_to_user on ownership_transfer  (cost=0.27..8.29 rows=1 width=32) (actual time=0.003..0.003 rows=1.00 loops=1)\n  Index Cond: ((to_user_id = 51) AND (status = 'pending'::transfer_status))\n  Index Searches: 1\n  Buffers: shared hit=3\nPlanning Time: 0.025 ms\nExecution Time: 0.006 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Таблица `ownership_transfer` содержит 500 строк (7 страниц), но составной индекс `idx_ownership_transfer_to_user (to_user_id, status, created_at)` (40 КБ) заменяет `Seq Scan` + `Sort` на `Index Scan Backward` по 3 буферам — ускорение 2.6× уже на малом объёме и логарифмический рост при масштабировании.]

#pagebreak()

== Q9. Просроченные предложения передачи владения
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("ownership_transfer", size: 8pt, fill: c_text) · Индекс: #mono("idx_ownership_transfer_pending_expires", size: 8pt, fill: c_text) (B-tree (частичный), 16 КБ) ·
  *Ускорение: 2.5×* · *Изменение буферов: −28.6%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, expires_at\nFROM ownership_transfer\nWHERE status = 'pending' AND expires_at <= now()\nORDER BY expires_at ASC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [0.040 мс], [*0.016 мс*], [*2.5× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.034 – 0.060 мс], [0.014 – 0.042 мс], [—],
    [Время планирования (медиана)], [0.020 мс], [0.030 мс], [+0.010 мс],
    [Оценка стоимости планировщика (Total Cost)], [19.20], [7.52], [−60.8%],
    [Буферы (shared hit / shared read, всего страниц)], [7 / 0 (7)], [*5 / 0 (5)*], [*−28.6%*],
    [Строк возвращено / отброшено фильтром], [50 / 400], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=19.07..19.20 rows=50 width=24) (actual time=0.031..0.034 rows=50.00 loops=1)\n  Buffers: shared hit=7\n  ->  Sort  (cost=19.07..19.32 rows=100 width=24) (actual time=0.031..0.032 rows=50.00 loops=1)\n        Sort Key: expires_at\n        Sort Method: quicksort  Memory: 32kB\n        Buffers: shared hit=7\n        ->  Seq Scan on ownership_transfer  (cost=0.00..15.75 rows=100 width=24) (actual time=0.002..0.023 rows=100.00 loops=1)\n              Filter: ((status = 'pending'::transfer_status) AND (expires_at <= now()))\n              Rows Removed by Filter: 400\n              Buffers: shared hit=7\nPlanning Time: 0.017 ms\nExecution Time: 0.039 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_ownership_transfer_pending_expires (стало)",
  "Limit  (cost=0.14..7.52 rows=50 width=24) (actual time=0.002..0.009 rows=50.00 loops=1)\n  Buffers: shared hit=5\n  ->  Index Scan using idx_ownership_transfer_pending_expires on ownership_transfer  (cost=0.14..14.89 rows=100 width=24) (actual time=0.002..0.007 rows=50.00 loops=1)\n        Index Cond: (expires_at <= now())\n        Index Searches: 1\n        Buffers: shared hit=5\nPlanning Time: 0.023 ms\nExecution Time: 0.013 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс `idx_ownership_transfer_pending_expires (expires_at) WHERE status = 'pending'` (16 КБ) устраняет `Seq Scan` и сортировку, читая просроченные предложения через `Index Scan` (5 буферов против 7, ускорение 2.5×).]

#pagebreak()

== Q10. Поиск дочерних узлов папки по parent
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_node", size: 8pt, fill: c_text) · Индекс: #mono("idx_file_node_parent_fk", size: 8pt, fill: c_text) (B-tree (частичный), 848 КБ) ·
  *Ускорение: 565.6×* · *Изменение буферов: −99.3%*
]
#v(3.5pt)
#sql_box("SELECT id, name, node_type, trashed_at\nFROM file_node\nWHERE parent = 500")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [5.090 мс], [*0.009 мс*], [*565.6× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.380 – 5.205 мс], [0.009 – 0.012 мс], [—],
    [Время планирования (медиана)], [0.042 мс], [0.013 мс], [−0.029 мс],
    [Оценка стоимости планировщика (Total Cost)], [2 864.00], [38.46], [−98.7%],
    [Буферы (shared hit / shared read, всего страниц)], [1 614 / 0 (1 614)], [*11 / 0 (11)*], [*−99.3%*],
    [Строк возвращено / отброшено фильтром], [9 / 99 991], [9 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Seq Scan on file_node  (cost=0.00..2864.00 rows=9 width=34) (actual time=0.368..3.109 rows=9.00 loops=1)\n  Filter: (parent = 500)\n  Rows Removed by Filter: 99991\n  Buffers: shared hit=1614\nPlanning Time: 0.031 ms\nExecution Time: 3.112 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_file_node_parent_fk (стало)",
  "Bitmap Heap Scan on file_node  (cost=4.36..38.46 rows=9 width=34) (actual time=0.004..0.006 rows=9.00 loops=1)\n  Recheck Cond: (parent = 500)\n  Heap Blocks: exact=9\n  Buffers: shared hit=11\n  ->  Bitmap Index Scan on idx_file_node_parent_fk  (cost=0.00..4.36 rows=9 width=0) (actual time=0.002..0.002 rows=9.00 loops=1)\n        Index Cond: (parent = 500)\n        Index Searches: 1\n        Buffers: shared hit=2\nPlanning Time: 0.012 ms\nExecution Time: 0.009 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[На 100 000 узлах `file_node` отсутствие индекса по `parent` вынуждало выполнять `Seq Scan` по 1 614 страницам (5.090 мс). Частичный индекс `idx_file_node_parent_fk (parent) WHERE parent IS NOT NULL` (848 КБ) переводит выборку на `Bitmap Index Scan` + `Bitmap Heap Scan` (11 буферов), ускоряя запрос в 565.6× и защищая `ON DELETE CASCADE`.]

#pagebreak()

== Q11. Просмотр корзины проекта
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_node", size: 8pt, fill: c_text) · Индекс: #mono("idx_file_node_trashed", size: 8pt, fill: c_text) (B-tree (частичный, составной), 72 КБ) ·
  *Ускорение: 273.1×* · *Изменение буферов: −98.8%*
]
#v(3.5pt)
#sql_box("SELECT id, name, trashed_at\nFROM file_node\nWHERE project_id = 100 AND trashed_at IS NOT NULL\nORDER BY trashed_at DESC")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [3.004 мс], [*0.011 мс*], [*273.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [2.591 – 3.256 мс], [0.009 – 0.017 мс], [—],
    [Время планирования (медиана)], [0.038 мс], [0.024 мс], [−0.014 мс],
    [Оценка стоимости планировщика (Total Cost)], [2 864.02], [8.30], [−99.7%],
    [Буферы (shared hit / shared read, всего страниц)], [1 614 / 0 (1 614)], [*20 / 0 (20)*], [*−98.8%*],
    [Строк возвращено / отброшено фильтром], [18 / 99 982], [18 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Sort  (cost=2864.01..2864.02 rows=1 width=30) (actual time=2.714..2.715 rows=18.00 loops=1)\n  Sort Key: trashed_at DESC\n  Sort Method: quicksort  Memory: 25kB\n  Buffers: shared hit=1614\n  ->  Seq Scan on file_node  (cost=0.00..2864.00 rows=1 width=30) (actual time=0.278..2.709 rows=18.00 loops=1)\n        Filter: ((trashed_at IS NOT NULL) AND (project_id = 100))\n        Rows Removed by Filter: 99982\n        Buffers: shared hit=1614\nPlanning Time: 0.024 ms\nExecution Time: 2.720 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_file_node_trashed (стало)",
  "Index Scan Backward using idx_file_node_trashed on file_node  (cost=0.28..8.30 rows=1 width=30) (actual time=0.006..0.011 rows=18.00 loops=1)\n  Index Cond: (project_id = 100)\n  Index Searches: 1\n  Buffers: shared hit=20\nPlanning Time: 0.037 ms\nExecution Time: 0.017 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный составной индекс корзины `idx_file_node_trashed (project_id, trashed_at) WHERE trashed_at IS NOT NULL` занимает всего 72 КБ. Он полностью устраняет `Seq Scan` (1 614 буферов) и сортировку `Sort`, выполняя `Index Scan Backward` за 0.011 мс вместо 3.004 мс (ускорение 273.1×).]

#pagebreak()

== Q12. Файлы и папки, доступные пользователю напрямую
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("roles_in_node", size: 8pt, fill: c_text) · Индекс: #mono("idx_roles_in_node_user", size: 8pt, fill: c_text) (B-tree (составной), 784 КБ) ·
  *Ускорение: 39.1×* · *Изменение буферов: −91.3%*
]
#v(3.5pt)
#sql_box("SELECT node_id, role_type, joined_at\nFROM roles_in_node\nWHERE user_id = 42")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [0.430 мс], [*0.011 мс*], [*39.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.419 – 0.450 мс], [0.010 – 0.012 мс], [—],
    [Время планирования (медиана)], [0.006 мс], [0.011 мс], [+0.005 мс],
    [Оценка стоимости планировщика (Total Cost)], [496.50], [46.18], [−90.7%],
    [Буферы (shared hit / shared read, всего страниц)], [184 / 0 (184)], [*16 / 0 (16)*], [*−91.3%*],
    [Строк возвращено / отброшено фильтром], [13 / 24 987], [13 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Seq Scan on roles_in_node  (cost=0.00..496.50 rows=13 width=20) (actual time=0.002..0.415 rows=13.00 loops=1)\n  Filter: (user_id = 42)\n  Rows Removed by Filter: 24987\n  Buffers: shared hit=184\nPlanning Time: 0.005 ms\nExecution Time: 0.416 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_roles_in_node_user (стало)",
  "Bitmap Heap Scan on roles_in_node  (cost=4.39..46.18 rows=13 width=20) (actual time=0.004..0.007 rows=13.00 loops=1)\n  Recheck Cond: (user_id = 42)\n  Heap Blocks: exact=13\n  Buffers: shared hit=16\n  ->  Bitmap Index Scan on idx_roles_in_node_user  (cost=0.00..4.38 rows=13 width=0) (actual time=0.002..0.002 rows=13.00 loops=1)\n        Index Cond: (user_id = 42)\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.011 ms\nExecution Time: 0.010 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Первичный ключ `roles_in_node` начинается с `node_id`, поэтому поиск по `user_id` выполнял `Seq Scan` (184 буфера). Индекс `idx_roles_in_node_user (user_id, node_id)` (784 КБ) сокращает чтение до 16 буферов и ускоряет запрос в 39.1×.]

#pagebreak()

== Q13. Поиск файлов и папок по пользовательскому тегу
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("user_tag", size: 8pt, fill: c_text) · Индекс: #mono("idx_user_tag_tag", size: 8pt, fill: c_text) (B-tree (составной), 976 КБ) ·
  *Ускорение: 2.4×* · *Изменение буферов: 0.0%*
]
#v(3.5pt)
#sql_box("SELECT node_id, tag\nFROM user_tag\nWHERE tag = 'audit'\nORDER BY node_id DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Index Only Scan Backward (первичный ключ)], [*Index Only Scan Backward*], [—],
    [Время выполнения (медиана)], [0.036 мс], [*0.015 мс*], [*2.4× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.035 – 0.065 мс], [0.013 – 0.016 мс], [—],
    [Время планирования (медиана)], [0.014 мс], [0.010 мс], [−0.004 мс],
    [Оценка стоимости планировщика (Total Cost)], [10.24], [2.02], [−80.3%],
    [Буферы (shared hit / shared read, всего страниц)], [4 / 0 (4)], [*4 / 0 (4)*], [*0.0%*],
    [Строк возвращено / отброшено фильтром], [50 / 0], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=0.29..10.24 rows=50 width=14) (actual time=0.029..0.040 rows=50.00 loops=1)\n  Buffers: shared hit=4\n  ->  Index Only Scan Backward using user_tag_pkey on user_tag  (cost=0.29..746.79 rows=3750 width=14) (actual time=0.028..0.037 rows=50.00 loops=1)\n        Index Cond: (tag = 'audit'::text)\n        Heap Fetches: 0\n        Index Searches: 1\n        Buffers: shared hit=4\nPlanning Time: 0.032 ms\nExecution Time: 0.046 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_user_tag_tag (стало)",
  "Limit  (cost=0.29..2.02 rows=50 width=14) (actual time=0.002..0.011 rows=50.00 loops=1)\n  Buffers: shared hit=4\n  ->  Index Only Scan Backward using idx_user_tag_tag on user_tag  (cost=0.29..129.91 rows=3750 width=14) (actual time=0.002..0.009 rows=50.00 loops=1)\n        Index Cond: (tag = 'audit'::text)\n        Heap Fetches: 0\n        Index Searches: 1\n        Buffers: shared hit=4\nPlanning Time: 0.009 ms\nExecution Time: 0.013 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[PostgreSQL 18 уже в базовом состоянии применил `Index Only Scan Backward` по первичному ключу `user_tag_pkey (node_id, tag)` за счёт механизма skip scan (4 буфера, 0.036 мс). Выделенный индекс `idx_user_tag_tag (tag, node_id)` (976 КБ) обеспечивает непрерывный диапазонный проход, снижая расчётную стоимость в 5.1 раза и время выполнения в 2.4× (до 0.015 мс).]

#pagebreak()

== Q14. Подсчёт занятого объёма активных блоков владельца
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("blob", size: 8pt, fill: c_text) · Индекс: #mono("idx_blob_owner_active", size: 8pt, fill: c_text) (B-tree (частичный, покрывающий), 4184 КБ) ·
  *Ускорение: 248.1×* · *Изменение буферов: −99.8%*
]
#v(3.5pt)
#sql_box("SELECT COALESCE(SUM(size), 0) AS used_bytes\nFROM blob\nWHERE owner_id = 100 AND ref_count > 0")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Only Scan*], [—],
    [Время выполнения (медиана)], [5.210 мс], [*0.021 мс*], [*248.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [4.220 – 6.731 мс], [0.013 – 0.054 мс], [—],
    [Время планирования (медиана)], [0.044 мс], [0.023 мс], [−0.021 мс],
    [Оценка стоимости планировщика (Total Cost)], [4 781.18], [5.75], [−99.9%],
    [Буферы (shared hit / shared read, всего страниц)], [2 756 / 0 (2 756)], [*5 / 0 (5)*], [*−99.8%*],
    [Строк возвращено / отброшено фильтром], [1 / 134 919], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Aggregate  (cost=4781.17..4781.18 rows=1 width=32) (actual time=4.428..4.428 rows=1.00 loops=1)\n  Buffers: shared hit=2756\n  ->  Seq Scan on blob  (cost=0.00..4781.00 rows=66 width=8) (actual time=0.006..4.419 rows=81.00 loops=1)\n        Filter: ((ref_count > 0) AND (owner_id = 100))\n        Rows Removed by Filter: 134919\n        Buffers: shared hit=2756\nPlanning Time: 0.051 ms\nExecution Time: 4.437 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_blob_owner_active (стало)",
  "Aggregate  (cost=5.74..5.75 rows=1 width=32) (actual time=0.009..0.010 rows=1.00 loops=1)\n  Buffers: shared hit=5\n  ->  Index Only Scan using idx_blob_owner_active on blob  (cost=0.42..5.58 rows=66 width=8) (actual time=0.003..0.007 rows=81.00 loops=1)\n        Index Cond: (owner_id = 100)\n        Heap Fetches: 0\n        Index Searches: 1\n        Buffers: shared hit=5\nPlanning Time: 0.016 ms\nExecution Time: 0.013 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный покрывающий индекс `idx_blob_owner_active (owner_id) INCLUDE (size) WHERE ref_count > 0` (4184 КБ) полностью исключает чтение таблицы `blob` (2 756 буферов): `Seq Scan` заменяется на `Index Only Scan` с `Heap Fetches: 0` и всего 5 буферами, ускоряя расчёт занятой квоты в 248.1×.]

#pagebreak()

== Q15. Поиск дубликатов блоков владельца по SHA-256 хэшу
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("blob", size: 8pt, fill: c_text) · Индекс: #mono("idx_blob_owner_hash", size: 8pt, fill: c_text) (B-tree (частичный, составной), 14 МБ) ·
  *Ускорение: 99.1×* · *Изменение буферов: −96.9%*
]
#v(3.5pt)
#sql_box("SELECT id, object_key, size, ref_count\nFROM blob\nWHERE owner_id = 100\n  AND hash = md5('shared_blob_100') || md5('shared_blob_100')")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [5.946 мс], [*0.060 мс*], [*99.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.362 – 6.707 мс], [0.051 – 0.076 мс], [—],
    [Время планирования (медиана)], [0.065 мс], [0.033 мс], [−0.032 мс],
    [Оценка стоимости планировщика (Total Cost)], [5 118.50], [239.43], [−95.3%],
    [Буферы (shared hit / shared read, всего страниц)], [2 756 / 0 (2 756)], [*85 / 0 (85)*], [*−96.9%*],
    [Строк возвращено / отброшено фильтром], [54 / 134 946], [54 / 27], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Seq Scan on blob  (cost=0.00..5118.50 rows=1 width=48) (actual time=0.014..3.917 rows=54.00 loops=1)\n  Filter: ((owner_id = 100) AND ((hash)::text = 'd51b87213927224f62bfb24342b1c519d51b87213927224f62bfb24342b1c519'::text))\n  Rows Removed by Filter: 134946\n  Buffers: shared hit=2756\nPlanning Time: 0.060 ms\nExecution Time: 3.925 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_blob_owner_hash (стало)",
  "Bitmap Heap Scan on blob  (cost=4.92..239.43 rows=1 width=48) (actual time=0.009..0.045 rows=54.00 loops=1)\n  Recheck Cond: ((owner_id = 100) AND (hash IS NOT NULL))\n  Filter: ((hash)::text = 'd51b87213927224f62bfb24342b1c519d51b87213927224f62bfb24342b1c519'::text)\n  Rows Removed by Filter: 27\n  Heap Blocks: exact=81\n  Buffers: shared hit=85\n  ->  Bitmap Index Scan on idx_blob_owner_hash  (cost=0.00..4.92 rows=66 width=0) (actual time=0.005..0.005 rows=81.00 loops=1)\n        Index Cond: (owner_id = 100)\n        Index Searches: 1\n        Buffers: shared hit=4\nPlanning Time: 0.025 ms\nExecution Time: 0.050 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс `idx_blob_owner_hash (owner_id, hash) WHERE hash IS NOT NULL` (14 МБ) устраняет `Seq Scan` (2 756 буферов), сужая выборку до 85 буферов (ускорение 99.1×). В плане заметна деталь: столбец `blob.hash` имеет тип `CHAR(64)`, а выражение `md5(...) || md5(...)` возвращает `TEXT`, поэтому проверка хэша выполняется через `Filter: ((hash)::text = ...)`. Явное приведение параметра к `CHAR(64)` позволит включить `hash` непосредственно в `Index Cond`.]

#pagebreak()

== Q16. Поиск версий файла, ссылающихся на блок данных
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("snapshot", size: 8pt, fill: c_text) · Индекс: #mono("idx_snapshot_blob", size: 8pt, fill: c_text) (B-tree, 2984 КБ) ·
  *Ускорение: 1 331.2×* · *Изменение буферов: −99.8%*
]
#v(3.5pt)
#sql_box("SELECT id, file_id, version, modified_at\nFROM snapshot\nWHERE blob_id = 5000")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [5.325 мс], [*0.004 мс*], [*1 331.2× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [5.030 – 5.413 мс], [0.002 – 0.009 мс], [—],
    [Время планирования (медиана)], [0.039 мс], [0.009 мс], [−0.030 мс],
    [Оценка стоимости планировщика (Total Cost)], [3 783.50], [8.44], [−99.8%],
    [Буферы (shared hit / shared read, всего страниц)], [2 096 / 0 (2 096)], [*4 / 0 (4)*], [*−99.8%*],
    [Строк возвращено / отброшено фильтром], [1 / 134 999], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Seq Scan on snapshot  (cost=0.00..3783.50 rows=1 width=28) (actual time=0.168..3.476 rows=1.00 loops=1)\n  Filter: (blob_id = 5000)\n  Rows Removed by Filter: 134999\n  Buffers: shared hit=2096\nPlanning Time: 0.043 ms\nExecution Time: 3.487 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_snapshot_blob (стало)",
  "Index Scan using idx_snapshot_blob on snapshot  (cost=0.42..8.44 rows=1 width=28) (actual time=0.001..0.001 rows=1.00 loops=1)\n  Index Cond: (blob_id = 5000)\n  Index Searches: 1\n  Buffers: shared hit=4\nPlanning Time: 0.008 ms\nExecution Time: 0.003 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[B-tree индекс `idx_snapshot_blob (blob_id)` (2984 КБ) ускоряет обратный поиск версий по блоку при подсчёте ссылок и сборке мусора: `Seq Scan` по 2 096 буферам заменяется на `Index Scan` по 4 буферам (ускорение 1 331.2×).]

#pagebreak()

== Q17. Поиск просроченных активных блокировок файлов
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_lock", size: 8pt, fill: c_text) · Индекс: #mono("idx_file_lock_active_expires", size: 8pt, fill: c_text) (B-tree (частичный), 32 КБ) ·
  *Ускорение: 10.9×* · *Изменение буферов: −88.5%*
]
#v(3.5pt)
#sql_box("SELECT id, file_id, locked_by, expires_at\nFROM file_lock\nWHERE status = 'active' AND expires_at <= now()\nORDER BY expires_at ASC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Index Scan (уникальный индекс)], [*Index Scan*], [—],
    [Время выполнения (медиана)], [0.197 мс], [*0.018 мс*], [*10.9× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.197 – 0.205 мс], [0.014 – 0.035 мс], [—],
    [Время планирования (медиана)], [0.018 мс], [0.040 мс], [+0.022 мс],
    [Оценка стоимости планировщика (Total Cost)], [157.74], [2.14], [−98.6%],
    [Буферы (shared hit / shared read, всего страниц)], [26 / 0 (26)], [*3 / 0 (3)*], [*−88.5%*],
    [Строк возвращено / отброшено фильтром], [50 / 1 500], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=157.62..157.74 rows=50 width=32) (actual time=0.188..0.192 rows=50.00 loops=1)\n  Buffers: shared hit=26\n  ->  Sort  (cost=157.62..162.40 rows=1914 width=32) (actual time=0.188..0.189 rows=50.00 loops=1)\n        Sort Key: expires_at\n        Sort Method: top-N heapsort  Memory: 28kB\n        Buffers: shared hit=26\n        ->  Index Scan using uq_file_lock_active_per_file on file_lock  (cost=0.28..94.04 rows=1914 width=32) (actual time=0.005..0.148 rows=500.00 loops=1)\n              Filter: (expires_at <= now())\n              Rows Removed by Filter: 1500\n              Index Searches: 1\n              Buffers: shared hit=26\nPlanning Time: 0.019 ms\nExecution Time: 0.196 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_file_lock_active_expires (стало)",
  "Limit  (cost=0.28..2.14 rows=50 width=32) (actual time=0.003..0.009 rows=50.00 loops=1)\n  Buffers: shared hit=3\n  ->  Index Scan using idx_file_lock_active_expires on file_lock  (cost=0.28..73.45 rows=1965 width=32) (actual time=0.003..0.007 rows=50.00 loops=1)\n        Index Cond: (expires_at <= now())\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.023 ms\nExecution Time: 0.014 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[В базовом состоянии использовался `uq_file_lock_active_per_file` (26 буферов) с фильтрацией и сортировкой. Частичный индекс `idx_file_lock_active_expires (expires_at) WHERE status = 'active'` (32 КБ) устраняет сортировку и сокращает чтение до 3 буферов (ускорение 10.9×).]

#pagebreak()

== Q18. Комментарии к файлу в хронологическом порядке
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_comment", size: 8pt, fill: c_text) · Индекс: #mono("idx_comment_file", size: 8pt, fill: c_text) (B-tree (составной), 3104 КБ) ·
  *Ускорение: 560.7×* · *Изменение буферов: −99.7%*
]
#v(3.5pt)
#sql_box("SELECT id, snapshot_id, author_id, content, created_at\nFROM file_comment\nWHERE file_id = 15000\nORDER BY created_at DESC")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [3.364 мс], [*0.006 мс*], [*560.7× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.242 – 3.521 мс], [0.005 – 0.034 мс], [—],
    [Время планирования (медиана)], [0.045 мс], [0.015 мс], [−0.030 мс],
    [Оценка стоимости планировщика (Total Cost)], [2 679.02], [8.44], [−99.7%],
    [Буферы (shared hit / shared read, всего страниц)], [1 429 / 0 (1 429)], [*5 / 0 (5)*], [*−99.7%*],
    [Строк возвращено / отброшено фильтром], [2 / 99 998], [2 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Sort  (cost=2679.01..2679.02 rows=1 width=74) (actual time=3.550..3.551 rows=2.00 loops=1)\n  Sort Key: created_at DESC\n  Sort Method: quicksort  Memory: 25kB\n  Buffers: shared hit=1429\n  ->  Seq Scan on file_comment  (cost=0.00..2679.00 rows=1 width=74) (actual time=0.171..3.545 rows=2.00 loops=1)\n        Filter: (file_id = 15000)\n        Rows Removed by Filter: 99998\n        Buffers: shared hit=1429\nPlanning Time: 0.041 ms\nExecution Time: 3.563 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_comment_file (стало)",
  "Index Scan Backward using idx_comment_file on file_comment  (cost=0.42..8.44 rows=1 width=74) (actual time=0.003..0.004 rows=2.00 loops=1)\n  Index Cond: (file_id = 15000)\n  Index Searches: 1\n  Buffers: shared hit=5\nPlanning Time: 0.016 ms\nExecution Time: 0.006 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Составной индекс `idx_comment_file (file_id, created_at)` (3104 КБ) заменяет `Seq Scan` по 100 000 комментариям (1 429 буферов) и `quicksort` одним `Index Scan Backward` по 5 буферам — ускорение 560.7× (3.364 → 0.006 мс).]

#pagebreak()

== Q19. Комментарии к конкретной версии файла
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_comment", size: 8pt, fill: c_text) · Индекс: #mono("idx_comment_snapshot", size: 8pt, fill: c_text) (B-tree (составной), 3104 КБ) ·
  *Ускорение: 237.1×* · *Изменение буферов: −99.7%*
]
#v(3.5pt)
#sql_box("SELECT id, author_id, content, created_at\nFROM file_comment\nWHERE snapshot_id = 5000\nORDER BY created_at ASC")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [1.897 мс], [*0.008 мс*], [*237.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [1.791 – 2.199 мс], [0.005 – 0.012 мс], [—],
    [Время планирования (медиана)], [0.015 мс], [0.019 мс], [+0.004 мс],
    [Оценка стоимости планировщика (Total Cost)], [2 679.02], [8.44], [−99.7%],
    [Буферы (shared hit / shared read, всего страниц)], [1 429 / 0 (1 429)], [*5 / 0 (5)*], [*−99.7%*],
    [Строк возвращено / отброшено фильтром], [2 / 99 998], [2 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Sort  (cost=2679.01..2679.02 rows=1 width=66) (actual time=2.666..2.667 rows=2.00 loops=1)\n  Sort Key: created_at\n  Sort Method: quicksort  Memory: 25kB\n  Buffers: shared hit=1429\n  ->  Seq Scan on file_comment  (cost=0.00..2679.00 rows=1 width=66) (actual time=0.122..2.663 rows=2.00 loops=1)\n        Filter: (snapshot_id = 5000)\n        Rows Removed by Filter: 99998\n        Buffers: shared hit=1429\nPlanning Time: 0.023 ms\nExecution Time: 2.672 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_comment_snapshot (стало)",
  "Index Scan using idx_comment_snapshot on file_comment  (cost=0.42..8.44 rows=1 width=66) (actual time=0.009..0.010 rows=2.00 loops=1)\n  Index Cond: (snapshot_id = 5000)\n  Index Searches: 1\n  Buffers: shared hit=5\nPlanning Time: 0.032 ms\nExecution Time: 0.016 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Составной индекс `idx_comment_snapshot (snapshot_id, created_at)` (3104 КБ) убирает `Seq Scan` (1 429 буферов) и сортировку `Sort`, переходя на прямой `Index Scan` по 5 буферам (ускорение 237.1×), что ускоряет выборку комментариев версии и `ON DELETE CASCADE`.]

#pagebreak()

== Q20. Полнотекстовый поиск по содержимому файлов
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_content", size: 8pt, fill: c_text) · Индекс: #mono("idx_content_search", size: 8pt, fill: c_text) (GIN, 16 МБ) ·
  *Ускорение: 9.9×* · *Изменение буферов: −81.1%*
]
#v(2.5pt)
#sql_box("SELECT fc.snapshot_id, fn.name, ts_rank(fc.search_vector, plainto_tsquery('english', 'quarterly_audit_2026')) AS rank\nFROM file_content fc\nJOIN snapshot s   ON s.id = fc.snapshot_id\nJOIN file_node fn ON fn.id = s.file_id\nWHERE fc.search_vector @@ plainto_tsquery('english', 'quarterly_audit_2026')\nORDER BY rank DESC\nLIMIT 20")
#v(2.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 2.2pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [12.96 мс], [*1.303 мс*], [*9.9× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [12.65 – 14.45 мс], [1.099 – 1.450 мс], [—],
    [Время планирования (медиана)], [0.187 мс], [0.225 мс], [+0.038 мс],
    [Оценка стоимости планировщика (Total Cost)], [10 134.20], [55.74], [−99.4%],
    [Буферы (shared hit / shared read, всего страниц)], [2 372 / 7 686 (10 058)], [*1 900 / 0 (1 900)*], [*−81.1%*],
    [Строк возвращено / отброшено фильтром], [20 / 134 730], [20 / 0], [—],
  )
}
#v(2.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=10134.19..10134.20 rows=1 width=26) (actual time=12.570..12.571 rows=20.00 loops=1)\n  Buffers: shared hit=2466 read=7592 written=94\n  I/O Timings: shared read=0.241 write=0.119\n  ->  Sort  (cost=10134.19..10134.20 rows=1 width=26) (actual time=12.569..12.570 rows=20.00 loops=1)\n        Sort Key: (ts_rank(fc.search_vector, '''quarter'' & ''audit'' & ''2026'''::tsquery)) DESC\n        Sort Method: top-N heapsort  Memory: 26kB\n        Buffers: shared hit=2466 read=7592 written=94\n        I/O Timings: shared read=0.241 write=0.119\n        ->  Nested Loop  (cost=0.59..10134.18 rows=1 width=26) (actual time=0.396..12.544 rows=270.00 loops=1)\n              Buffers: shared hit=2466 read=7592 written=94\n              I/O Timings: shared read=0.241 write=0.119\n              ->  Nested Loop  (cost=0.29..10133.81 rows=1 width=296) (actual time=0.393..12.170 rows=270.00 loops=1)\n                    Buffers: shared hit=1656 read=7592 written=94\n                    I/O Timings: shared read=0.241 write=0.119\n                    ->  Seq Scan on file_content fc  (cost=0.00..10125.50 rows=1 width=288) (actual time=0.390..11.812 rows=270.00 loops=1)\n                          Filter: (search_vector @@ '''quarter'' & ''audit'' & ''2026'''::tsquery)\n                          Rows Removed by Filter: 134730\n                          Buffers: shared hit=846 read=7592 written=94\n                          I/O Timings: shared read=0.241 write=0.119\n                    ->  Index Scan using snapshot_pkey on snapshot s  (cost=0.29..8.31 rows=1 width=16) (actual time=0.001..0.001 rows=1.00 loops=270)\n                          Index Cond: (id = fc.snapshot_id)\n                          Index Searches: 270\n                          Buffers: shared hit=810\n              ->  Index Scan using file_node_pkey on file_node fn  (cost=0.29..0.37 rows=1 width=22) (actual time=0.001..0.001 rows=1.00 loops=270)\n                    Index Cond: (id = s.file_id)\n                    Index Searches: 270\n                    Buffers: shared hit=810\nPlanning:\n  Buffers: shared hit=23\nPlanning Time: 0.162 ms\nExecution Time: 12.581 ms",
  accent: c_before,
  font_size: 5.05pt,
  line_leading: 0.28em,
)
#v(2.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_content_search (стало)",
  "Limit  (cost=55.73..55.74 rows=1 width=26) (actual time=1.470..1.473 rows=20.00 loops=1)\n  Buffers: shared hit=1900\n  ->  Sort  (cost=55.73..55.74 rows=1 width=26) (actual time=1.470..1.471 rows=20.00 loops=1)\n        Sort Key: (ts_rank(fc.search_vector, '''quarter'' & ''audit'' & ''2026'''::tsquery)) DESC\n        Sort Method: top-N heapsort  Memory: 26kB\n        Buffers: shared hit=1900\n        ->  Nested Loop  (cost=43.62..55.72 rows=1 width=26) (actual time=0.070..1.438 rows=270.00 loops=1)\n              Buffers: shared hit=1900\n              ->  Nested Loop  (cost=43.32..55.35 rows=1 width=297) (actual time=0.066..0.811 rows=270.00 loops=1)\n                    Buffers: shared hit=1090\n                    ->  Bitmap Heap Scan on file_content fc  (cost=43.03..47.04 rows=1 width=289) (actual time=0.062..0.214 rows=270.00 loops=1)\n                          Recheck Cond: (search_vector @@ '''quarter'' & ''audit'' & ''2026'''::tsquery)\n                          Heap Blocks: exact=270\n                          Buffers: shared hit=280\n                          ->  Bitmap Index Scan on idx_content_search  (cost=0.00..43.03 rows=1 width=0) (actual time=0.041..0.041 rows=270.00 loops=1)\n                                Index Cond: (search_vector @@ '''quarter'' & ''audit'' & ''2026'''::tsquery)\n                                Index Searches: 1\n                                Buffers: shared hit=10\n                    ->  Index Scan using snapshot_pkey on snapshot s  (cost=0.29..8.31 rows=1 width=16) (actual time=0.002..0.002 rows=1.00 loops=270)\n                          Index Cond: (id = fc.snapshot_id)\n                          Index Searches: 270\n                          Buffers: shared hit=810\n              ->  Index Scan using file_node_pkey on file_node fn  (cost=0.29..0.37 rows=1 width=22) (actual time=0.002..0.002 rows=1.00 loops=270)\n                    Index Cond: (id = s.file_id)\n                    Index Searches: 270\n                    Buffers: shared hit=810\nPlanning:\n  Buffers: shared hit=24\nPlanning Time: 0.235 ms\nExecution Time: 1.492 ms",
  accent: c_after,
  font_size: 5.05pt,
  line_leading: 0.28em,
)
#v(2.5pt)
#analysis_box[Инвертированный GIN-индекс `idx_content_search` (16 МБ) заменяет полное сканирование `file_content` (10 058 буферов) на `Bitmap Index Scan` + `Bitmap Heap Scan` (1 900 буферов), ускоряя полнотекстовый поиск в 9.9× (12.96 → 1.303 мс). Основная доля оставшихся буферов приходится на соединения `Nested Loop` со `snapshot` и `file_node` для 270 совпадений.]

#pagebreak()

== Q21. Поиск изображений по автоматическим тегам классификатора
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_content", size: 8pt, fill: c_text) · Индекс: #mono("idx_content_auto_tags", size: 8pt, fill: c_text) (GIN, 384 КБ) ·
  *Ускорение: 59.0×* · *Изменение буферов: −96.6%*
]
#v(3.5pt)
#sql_box("SELECT snapshot_id, auto_tags\nFROM file_content\nWHERE auto_tags @> ARRAY['audit', 'urgent']\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [3.479 мс], [*0.059 мс*], [*59.0× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.368 – 3.645 мс], [0.051 – 0.108 мс], [—],
    [Время планирования (медиана)], [0.012 мс], [0.019 мс], [+0.007 мс],
    [Оценка стоимости планировщика (Total Cost)], [10 125.50], [45.81], [−99.5%],
    [Буферы (shared hit / shared read, всего страниц)], [97 / 1 528 (1 625)], [*56 / 0 (56)*], [*−96.6%*],
    [Строк возвращено / отброшено фильтром], [50 / 24 514], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=0.00..10125.50 rows=1 width=53) (actual time=0.057..3.260 rows=50.00 loops=1)\n  Buffers: shared hit=360 read=1186 written=94\n  I/O Timings: shared read=0.110 write=0.117\n  ->  Seq Scan on file_content  (cost=0.00..10125.50 rows=1 width=53) (actual time=0.057..3.257 rows=50.00 loops=1)\n        Filter: (auto_tags @> '{audit,urgent}'::text[])\n        Rows Removed by Filter: 24658\n        Buffers: shared hit=360 read=1186 written=94\n        I/O Timings: shared read=0.110 write=0.117\nPlanning Time: 0.012 ms\nExecution Time: 3.263 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_content_auto_tags (стало)",
  "Limit  (cost=41.80..45.81 rows=1 width=53) (actual time=0.039..0.050 rows=50.00 loops=1)\n  Buffers: shared hit=56\n  ->  Bitmap Heap Scan on file_content  (cost=41.80..45.81 rows=1 width=53) (actual time=0.039..0.048 rows=50.00 loops=1)\n        Recheck Cond: (auto_tags @> '{audit,urgent}'::text[])\n        Heap Blocks: exact=50\n        Buffers: shared hit=56\n        ->  Bitmap Index Scan on idx_content_auto_tags  (cost=0.00..41.80 rows=1 width=0) (actual time=0.023..0.023 rows=270.00 loops=1)\n              Index Cond: (auto_tags @> '{audit,urgent}'::text[])\n              Index Searches: 1\n              Buffers: shared hit=5\nPlanning:\n  Buffers: shared hit=1\nPlanning Time: 0.013 ms\nExecution Time: 0.054 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[GIN-индекс `idx_content_auto_tags` (384 КБ) на массиве `TEXT[]` заменяет `Seq Scan` (1 625 буферов) на `Bitmap Index Scan` + `Bitmap Heap Scan` (56 буферов), ускоряя поиск по автотегам в 59.0×.]

#pagebreak()

== Q22. Фильтрация изображений по диапазону даты съёмки EXIF
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("file_content", size: 8pt, fill: c_text) · Индекс: #mono("idx_content_taken_at", size: 8pt, fill: c_text) (B-tree (частичный), 344 КБ) ·
  *Ускорение: 471.1×* · *Изменение буферов: −99.4%*
]
#v(3.5pt)
#sql_box("SELECT snapshot_id, taken_at, camera_model\nFROM file_content\nWHERE taken_at BETWEEN now() - INTERVAL '7 days' AND now()\nORDER BY taken_at DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Parallel Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [9.423 мс], [*0.020 мс*], [*471.1× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [8.659 – 11.99 мс], [0.019 – 0.022 мс], [—],
    [Время планирования (медиана)], [0.044 мс], [0.025 мс], [−0.019 мс],
    [Оценка стоимости планировщика (Total Cost)], [10 728.13], [190.18], [−98.2%],
    [Буферы (shared hit / shared read, всего страниц)], [4 212 / 4 302 (8 514)], [*52 / 0 (52)*], [*−99.4%*],
    [Строк возвращено / отброшено фильтром], [50 / 44 712], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=10722.30..10728.13 rows=50 width=28) (actual time=7.059..9.047 rows=50.00 loops=1)\n  Buffers: shared hit=4494 read=4020\n  I/O Timings: shared read=0.267\n  ->  Gather Merge  (cost=10722.30..10841.57 rows=1024 width=28) (actual time=7.058..9.043 rows=50.00 loops=1)\n        Workers Planned: 2\n        Workers Launched: 2\n        Buffers: shared hit=4494 read=4020\n        I/O Timings: shared read=0.267\n        ->  Sort  (cost=9722.28..9723.35 rows=427 width=28) (actual time=5.649..5.651 rows=50.00 loops=3)\n              Sort Key: taken_at DESC\n              Sort Method: top-N heapsort  Memory: 30kB\n              Buffers: shared hit=4494 read=4020\n              I/O Timings: shared read=0.267\n              Worker 0:  Sort Method: top-N heapsort  Memory: 30kB\n              Worker 1:  Sort Method: top-N heapsort  Memory: 30kB\n              ->  Parallel Seq Scan on file_content  (cost=0.00..9703.62 rows=427 width=28) (actual time=0.099..5.576 rows=288.00 loops=3)\n                    Filter: ((taken_at <= now()) AND (taken_at >= (now() - '7 days'::interval)))\n                    Rows Removed by Filter: 44712\n                    Buffers: shared hit=4418 read=4020\n                    I/O Timings: shared read=0.267\nPlanning Time: 0.046 ms\nExecution Time: 9.061 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_content_taken_at (стало)",
  "Limit  (cost=0.30..190.18 rows=50 width=27) (actual time=0.003..0.015 rows=50.00 loops=1)\n  Buffers: shared hit=52\n  ->  Index Scan Backward using idx_content_taken_at on file_content  (cost=0.30..3892.79 rows=1025 width=27) (actual time=0.003..0.012 rows=50.00 loops=1)\n        Index Cond: ((taken_at >= (now() - '7 days'::interval)) AND (taken_at <= now()))\n        Index Searches: 1\n        Buffers: shared hit=52\nPlanning Time: 0.024 ms\nExecution Time: 0.020 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Без индекса фильтрация изображений по дате съёмки EXIF (`taken_at`) запускала `Parallel Seq Scan` по всей таблице `file_content` (8 514 буферов, 9.423 мс). Частичный индекс `idx_content_taken_at (taken_at) WHERE taken_at IS NOT NULL` (344 КБ) переводит план на `Index Scan Backward` (52 буфера, ускорение 471.1×).]

#pagebreak()

== Q23. Захват следующей готовой задачи из очереди воркером
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("processing_job", size: 8pt, fill: c_text) · Индекс: #mono("idx_job_pending", size: 8pt, fill: c_text) (B-tree (частичный), 32 КБ) ·
  *Ускорение: 278.6×* · *Изменение буферов: −99.8%*
]
#v(3.5pt)
#sql_box("SELECT id, job_type, snapshot_id, target_object_key, next_retry_at\nFROM processing_job\nWHERE status = 'pending'\n  AND next_retry_at <= now()\nORDER BY next_retry_at ASC\nLIMIT 1")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [3.065 мс], [*0.011 мс*], [*278.6× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.049 – 3.086 мс], [0.010 – 0.016 мс], [—],
    [Время планирования (медиана)], [0.023 мс], [0.027 мс], [+0.004 мс],
    [Оценка стоимости планировщика (Total Cost)], [4 035.28], [0.35], [−100.0%],
    [Буферы (shared hit / shared read, всего страниц)], [1 669 / 0 (1 669)], [*3 / 0 (3)*], [*−99.8%*],
    [Строк возвращено / отброшено фильтром], [1 / 134 700], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=4035.28..4035.28 rows=1 width=62) (actual time=3.106..3.107 rows=1.00 loops=1)\n  Buffers: shared hit=1669\n  ->  Sort  (cost=4035.28..4036.29 rows=405 width=62) (actual time=3.106..3.106 rows=1.00 loops=1)\n        Sort Key: next_retry_at\n        Sort Method: top-N heapsort  Memory: 25kB\n        Buffers: shared hit=1669\n        ->  Seq Scan on processing_job  (cost=0.00..4033.25 rows=405 width=62) (actual time=3.063..3.081 rows=400.00 loops=1)\n              Filter: ((status = 'pending'::job_status) AND (next_retry_at <= now()))\n              Rows Removed by Filter: 134700\n              Buffers: shared hit=1669\nPlanning Time: 0.018 ms\nExecution Time: 3.110 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_job_pending (стало)",
  "Limit  (cost=0.28..0.35 rows=1 width=62) (actual time=0.006..0.007 rows=1.00 loops=1)\n  Buffers: shared hit=3\n  ->  Index Scan using idx_job_pending on processing_job  (cost=0.28..31.29 rows=401 width=62) (actual time=0.006..0.006 rows=1.00 loops=1)\n        Index Cond: (next_retry_at <= now())\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.026 ms\nExecution Time: 0.011 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс очереди `idx_job_pending (next_retry_at) WHERE status = 'pending'` занимает всего 32 КБ на таблице из 135 100 задач. Захват следующей задачи воркером переходит с `Seq Scan` + `top-N heapsort` (1 669 буферов) на `Index Scan` по 3 буферам (ускорение 278.6×).]

#pagebreak()

== Q24. Поиск зависших задач с истёкшим сроком выполнения
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("processing_job", size: 8pt, fill: c_text) · Индекс: #mono("idx_job_acquired_lease", size: 8pt, fill: c_text) (B-tree (частичный), 16 КБ) ·
  *Ускорение: 238.3×* · *Изменение буферов: −99.8%*
]
#v(3.5pt)
#sql_box("SELECT id, snapshot_id, attempts, lease_expires_at\nFROM processing_job\nWHERE status = 'acquired'\n  AND lease_expires_at <= now()\nORDER BY lease_expires_at ASC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [3.336 мс], [*0.014 мс*], [*238.3× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.278 – 3.940 мс], [0.013 – 0.015 мс], [—],
    [Время планирования (медиана)], [0.024 мс], [0.024 мс], [0.000 мс],
    [Оценка стоимости планировщика (Total Cost)], [4 033.27], [8.17], [−99.8%],
    [Буферы (shared hit / shared read, всего страниц)], [1 669 / 0 (1 669)], [*3 / 0 (3)*], [*−99.8%*],
    [Строк возвращено / отброшено фильтром], [50 / 134 850], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=4033.26..4033.27 rows=1 width=28) (actual time=3.234..3.237 rows=50.00 loops=1)\n  Buffers: shared hit=1669\n  ->  Sort  (cost=4033.26..4033.27 rows=1 width=28) (actual time=3.234..3.235 rows=50.00 loops=1)\n        Sort Key: lease_expires_at\n        Sort Method: top-N heapsort  Memory: 28kB\n        Buffers: shared hit=1669\n        ->  Seq Scan on processing_job  (cost=0.00..4033.25 rows=1 width=28) (actual time=3.189..3.217 rows=250.00 loops=1)\n              Filter: ((status = 'acquired'::job_status) AND (lease_expires_at <= now()))\n              Rows Removed by Filter: 134850\n              Buffers: shared hit=1669\nPlanning Time: 0.028 ms\nExecution Time: 3.240 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_job_acquired_lease (стало)",
  "Limit  (cost=0.15..8.17 rows=1 width=28) (actual time=0.002..0.009 rows=50.00 loops=1)\n  Buffers: shared hit=3\n  ->  Index Scan using idx_job_acquired_lease on processing_job  (cost=0.15..8.17 rows=1 width=28) (actual time=0.002..0.007 rows=50.00 loops=1)\n        Index Cond: (lease_expires_at <= now())\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.024 ms\nExecution Time: 0.014 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс `idx_job_acquired_lease (lease_expires_at) WHERE status = 'acquired'` (16 КБ) убирает `Seq Scan` (1 669 буферов) и сортировку при поиске зависших задач воркеров (`REL-4`), снижая время с 3.336 до 0.014 мс (ускорение 238.3×, 3 буфера).]

#pagebreak()

== Q25. Получение статуса обработки конкретной версии файла
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("processing_job", size: 8pt, fill: c_text) · Индекс: #mono("idx_job_snapshot_created", size: 8pt, fill: c_text) (B-tree (частичный, составной), 4176 КБ) ·
  *Ускорение: 260.0×* · *Изменение буферов: −99.8%*
]
#v(3.5pt)
#sql_box("SELECT id, status, error_message, created_at\nFROM processing_job\nWHERE snapshot_id = 50000\nORDER BY created_at DESC\nLIMIT 1")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [2.600 мс], [*0.010 мс*], [*260.0× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [2.515 – 2.637 мс], [0.006 – 0.038 мс], [—],
    [Время планирования (медиана)], [0.016 мс], [0.027 мс], [+0.011 мс],
    [Оценка стоимости планировщика (Total Cost)], [3 357.77], [8.44], [−99.7%],
    [Буферы (shared hit / shared read, всего страниц)], [1 669 / 0 (1 669)], [*4 / 0 (4)*], [*−99.8%*],
    [Строк возвращено / отброшено фильтром], [1 / 135 099], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=3357.76..3357.77 rows=1 width=39) (actual time=2.503..2.503 rows=1.00 loops=1)\n  Buffers: shared hit=1669\n  ->  Sort  (cost=3357.76..3357.77 rows=1 width=39) (actual time=2.503..2.503 rows=1.00 loops=1)\n        Sort Key: created_at DESC\n        Sort Method: quicksort  Memory: 25kB\n        Buffers: shared hit=1669\n        ->  Seq Scan on processing_job  (cost=0.00..3357.75 rows=1 width=39) (actual time=0.960..2.502 rows=1.00 loops=1)\n              Filter: (snapshot_id = 50000)\n              Rows Removed by Filter: 135099\n              Buffers: shared hit=1669\nPlanning Time: 0.014 ms\nExecution Time: 2.505 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_job_snapshot_created (стало)",
  "Limit  (cost=0.42..8.44 rows=1 width=39) (actual time=0.005..0.006 rows=1.00 loops=1)\n  Buffers: shared hit=4\n  ->  Index Scan using idx_job_snapshot_created on processing_job  (cost=0.42..8.44 rows=1 width=39) (actual time=0.005..0.005 rows=1.00 loops=1)\n        Index Cond: (snapshot_id = 50000)\n        Index Searches: 1\n        Buffers: shared hit=4\nPlanning Time: 0.040 ms\nExecution Time: 0.012 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный составной индекс `idx_job_snapshot_created (snapshot_id, created_at DESC) WHERE snapshot_id IS NOT NULL` (4176 КБ) избавляет от полного сканирования `processing_job` (1 669 буферов) при получении статуса обработки версии (`FR-5`): `Index Scan` с `LIMIT 1` читает 4 буфера за 0.010 мс (ускорение 260.0×).]

#pagebreak()

== Q26. Очередь ошибок обработки для перезапуска администратором
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("processing_job", size: 8pt, fill: c_text) · Индекс: #mono("idx_job_failed", size: 8pt, fill: c_text) (B-tree (частичный), 48 КБ) ·
  *Ускорение: 280.2×* · *Изменение буферов: −96.9%*
]
#v(3.5pt)
#sql_box("SELECT id, snapshot_id, attempts, error_message, created_at\nFROM processing_job\nWHERE status = 'failed'\nORDER BY created_at DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [5.604 мс], [*0.020 мс*], [*280.2× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [3.120 – 5.725 мс], [0.016 – 0.078 мс], [—],
    [Время планирования (медиана)], [0.059 мс], [0.021 мс], [−0.038 мс],
    [Оценка стоимости планировщика (Total Cost)], [3 399.90], [2.71], [−99.9%],
    [Буферы (shared hit / shared read, всего страниц)], [1 669 / 0 (1 669)], [*52 / 0 (52)*], [*−96.9%*],
    [Строк возвращено / отброшено фильтром], [50 / 133 758], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=3399.77..3399.90 rows=50 width=47) (actual time=4.912..4.915 rows=50.00 loops=1)\n  Buffers: shared hit=1669\n  ->  Sort  (cost=3399.77..3402.93 rows=1265 width=47) (actual time=4.912..4.913 rows=50.00 loops=1)\n        Sort Key: created_at DESC\n        Sort Method: top-N heapsort  Memory: 32kB\n        Buffers: shared hit=1669\n        ->  Seq Scan on processing_job  (cost=0.00..3357.75 rows=1265 width=47) (actual time=0.010..4.672 rows=1342.00 loops=1)\n              Filter: (status = 'failed'::job_status)\n              Rows Removed by Filter: 133758\n              Buffers: shared hit=1669\nPlanning Time: 0.057 ms\nExecution Time: 4.924 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_job_failed (стало)",
  "Limit  (cost=0.28..2.71 rows=50 width=47) (actual time=0.004..0.015 rows=50.00 loops=1)\n  Buffers: shared hit=52\n  ->  Index Scan using idx_job_failed on processing_job  (cost=0.28..62.46 rows=1279 width=47) (actual time=0.004..0.013 rows=50.00 loops=1)\n        Index Searches: 1\n        Buffers: shared hit=52\nPlanning Time: 0.019 ms\nExecution Time: 0.019 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс `idx_job_failed (created_at DESC) WHERE status = 'failed'` (48 КБ) индексирует только упавшие задания и заменяет `Seq Scan` + `top-N heapsort` (1 669 буферов) на `Index Scan` (52 буфера), ускоряя очередь ошибок администратора (`FR-35`) в 280.2×.]

#pagebreak()

== Q27. Подсчёт зарезервированной квоты владельца проектов по тикетам
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("ticket", size: 8pt, fill: c_text) · Индекс: #mono("idx_ticket_project_active", size: 8pt, fill: c_text) (B-tree (частичный, составной), 168 КБ) ·
  *Ускорение: 25.7×* · *Изменение буферов: −97.7%*
]
#v(2.5pt)
#sql_box("SELECT COALESCE(SUM(t.size), 0) AS reserved_bytes\nFROM ticket t\nJOIN project p ON p.id = t.project_id\nWHERE p.owner_id = 42\n  AND t.status IN ('pending', 'uploaded')\n  AND t.expires_at > now()")
#v(2.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 2.2pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Bitmap Index Scan + Bitmap Heap Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [2.952 мс], [*0.115 мс*], [*25.7× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [2.720 – 4.594 мс], [0.103 – 0.172 мс], [—],
    [Время планирования (медиана)], [0.118 мс], [0.100 мс], [−0.018 мс],
    [Оценка стоимости планировщика (Total Cost)], [2 207.05], [25.39], [−98.8%],
    [Буферы (shared hit / shared read, всего страниц)], [1 144 / 0 (1 144)], [*26 / 0 (26)*], [*−97.7%*],
    [Строк возвращено / отброшено фильтром], [1 / 59 000], [1 / 0], [—],
  )
}
#v(2.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Aggregate  (cost=2207.04..2207.05 rows=1 width=32) (actual time=2.852..2.853 rows=1.00 loops=1)\n  Buffers: shared hit=1144\n  ->  Nested Loop  (cost=4.31..2207.03 rows=1 width=8) (actual time=2.483..2.849 rows=1.00 loops=1)\n        Join Filter: (p.id = t.project_id)\n        Rows Removed by Join Filter: 2999\n        Buffers: shared hit=1144\n        ->  Seq Scan on ticket t  (cost=0.00..2189.00 rows=80 width=16) (actual time=2.448..2.526 rows=1000.00 loops=1)\n              Filter: ((status = ANY ('{pending,uploaded}'::upload_status[])) AND (expires_at > now()))\n              Rows Removed by Filter: 59000\n              Buffers: shared hit=1139\n        ->  Materialize  (cost=4.31..14.44 rows=3 width=8) (actual time=0.000..0.000 rows=3.00 loops=1000)\n              Storage: Memory  Maximum Storage: 17kB\n              Buffers: shared hit=5\n              ->  Bitmap Heap Scan on project p  (cost=4.31..14.42 rows=3 width=8) (actual time=0.012..0.013 rows=3.00 loops=1)\n                    Recheck Cond: (owner_id = 42)\n                    Heap Blocks: exact=3\n                    Buffers: shared hit=5\n                    ->  Bitmap Index Scan on uq_project_owner_name  (cost=0.00..4.30 rows=3 width=0) (actual time=0.007..0.007 rows=3.00 loops=1)\n                          Index Cond: (owner_id = 42)\n                          Index Searches: 1\n                          Buffers: shared hit=2\nPlanning:\n  Buffers: shared hit=6\nPlanning Time: 0.113 ms\nExecution Time: 2.867 ms",
  accent: c_before,
  font_size: 5.05pt,
  line_leading: 0.28em,
)
#v(2.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_ticket_project_active (стало)",
  "Aggregate  (cost=25.38..25.39 rows=1 width=32) (actual time=0.100..0.101 rows=1.00 loops=1)\n  Buffers: shared hit=26\n  ->  Hash Join  (cost=14.75..25.38 rows=1 width=8) (actual time=0.012..0.100 rows=1.00 loops=1)\n        Hash Cond: (t.project_id = p.id)\n        Buffers: shared hit=26\n        ->  Index Scan using idx_ticket_active_expires on ticket t  (cost=0.29..10.70 rows=81 width=16) (actual time=0.002..0.057 rows=1000.00 loops=1)\n              Index Cond: (expires_at > now())\n              Index Searches: 1\n              Buffers: shared hit=21\n        ->  Hash  (cost=14.42..14.42 rows=3 width=8) (actual time=0.004..0.005 rows=3.00 loops=1)\n              Buckets: 1024  Batches: 1  Memory Usage: 9kB\n              Buffers: shared hit=5\n              ->  Bitmap Heap Scan on project p  (cost=4.31..14.42 rows=3 width=8) (actual time=0.003..0.004 rows=3.00 loops=1)\n                    Recheck Cond: (owner_id = 42)\n                    Heap Blocks: exact=3\n                    Buffers: shared hit=5\n                    ->  Bitmap Index Scan on uq_project_owner_name  (cost=0.00..4.30 rows=3 width=0) (actual time=0.001..0.001 rows=3.00 loops=1)\n                          Index Cond: (owner_id = 42)\n                          Index Searches: 1\n                          Buffers: shared hit=2\nPlanning:\n  Buffers: shared hit=6\nPlanning Time: 0.077 ms\nExecution Time: 0.108 ms",
  accent: c_after,
  font_size: 5.05pt,
  line_leading: 0.28em,
)
#v(2.5pt)
#analysis_box[В базовом состоянии по таблице `ticket` выполнялся `Seq Scan` (1 144 буфера суммарно). После индексирования планировщик выбрал `Hash Join` с частичным индексом `idx_ticket_active_expires` (26 буферов, ускорение 25.7×), так как активных тикетов немного; при высокой параллельной нагрузке преимущество переходит к `idx_ticket_project_active (project_id, expires_at)`.]

#pagebreak()

== Q28. Поиск просроченных активных тикетов загрузки
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("ticket", size: 8pt, fill: c_text) · Индекс: #mono("idx_ticket_active_expires", size: 8pt, fill: c_text) (B-tree (частичный), 48 КБ) ·
  *Ускорение: 221.2×* · *Изменение буферов: −99.7%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, size, expires_at\nFROM ticket\nWHERE status IN ('pending', 'uploaded')\n  AND expires_at <= now()\nORDER BY expires_at ASC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [2.212 мс], [*0.010 мс*], [*221.2× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [2.089 – 2.332 мс], [0.010 – 0.012 мс], [—],
    [Время планирования (медиана)], [0.027 мс], [0.024 мс], [−0.003 мс],
    [Оценка стоимости планировщика (Total Cost)], [2 343.00], [2.40], [−99.9%],
    [Буферы (shared hit / shared read, всего страниц)], [1 139 / 0 (1 139)], [*3 / 0 (3)*], [*−99.7%*],
    [Строк возвращено / отброшено фильтром], [50 / 56 200], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=2342.87..2343.00 rows=50 width=32) (actual time=2.214..2.217 rows=50.00 loops=1)\n  Buffers: shared hit=1139\n  ->  Sort  (cost=2342.87..2354.45 rows=4632 width=32) (actual time=2.214..2.215 rows=50.00 loops=1)\n        Sort Key: expires_at\n        Sort Method: top-N heapsort  Memory: 28kB\n        Buffers: shared hit=1139\n        ->  Seq Scan on ticket  (cost=0.00..2189.00 rows=4632 width=32) (actual time=1.746..2.000 rows=3800.00 loops=1)\n              Filter: ((status = ANY ('{pending,uploaded}'::upload_status[])) AND (expires_at <= now()))\n              Rows Removed by Filter: 56200\n              Buffers: shared hit=1139\nPlanning Time: 0.023 ms\nExecution Time: 2.222 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_ticket_active_expires (стало)",
  "Limit  (cost=0.29..2.40 rows=50 width=32) (actual time=0.002..0.008 rows=50.00 loops=1)\n  Buffers: shared hit=3\n  ->  Index Scan using idx_ticket_active_expires on ticket  (cost=0.29..200.15 rows=4735 width=32) (actual time=0.002..0.006 rows=50.00 loops=1)\n        Index Cond: (expires_at <= now())\n        Index Searches: 1\n        Buffers: shared hit=3\nPlanning Time: 0.023 ms\nExecution Time: 0.010 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный индекс `idx_ticket_active_expires (expires_at) WHERE status IN ('pending', 'uploaded')` (48 КБ) устраняет `Seq Scan` (1 139 буферов) и сортировку при снятии просроченных резервов квоты (`REL-9`): `Index Scan` читает 3 буфера (ускорение 221.2×).]

#pagebreak()

== Q29. Очередь модерации жалоб по категории
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("abuse_report", size: 8pt, fill: c_text) · Индекс: #mono("idx_report_queue", size: 8pt, fill: c_text) (B-tree (составной), 1248 КБ) ·
  *Ускорение: 45.0×* · *Изменение буферов: −99.4%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, file_id, reporter_id, created_at\nFROM abuse_report\nWHERE status = 'pending' AND reason = 'spam'\nORDER BY created_at ASC\nLIMIT 20")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [0.901 мс], [*0.020 мс*], [*45.0× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.870 – 0.911 мс], [0.013 – 0.032 мс], [—],
    [Время планирования (медиана)], [0.011 мс], [0.037 мс], [+0.026 мс],
    [Оценка стоимости планировщика (Total Cost)], [1 330.80], [58.34], [−95.6%],
    [Буферы (shared hit / shared read, всего страниц)], [722 / 0 (722)], [*4 / 0 (4)*], [*−99.4%*],
    [Строк возвращено / отброшено фильтром], [20 / 39 667], [20 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=1330.75..1330.80 rows=20 width=40) (actual time=0.892..0.893 rows=20.00 loops=1)\n  Buffers: shared hit=722\n  ->  Sort  (cost=1330.75..1331.58 rows=329 width=40) (actual time=0.892..0.892 rows=20.00 loops=1)\n        Sort Key: created_at\n        Sort Method: top-N heapsort  Memory: 26kB\n        Buffers: shared hit=722\n        ->  Seq Scan on abuse_report  (cost=0.00..1322.00 rows=329 width=40) (actual time=0.803..0.869 rows=333.00 loops=1)\n              Filter: ((status = 'pending'::abuse_report_status) AND (reason = 'spam'::reason_type))\n              Rows Removed by Filter: 39667\n              Buffers: shared hit=722\nPlanning Time: 0.010 ms\nExecution Time: 0.896 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_report_queue (стало)",
  "Limit  (cost=0.29..58.34 rows=20 width=40) (actual time=0.016..0.021 rows=20.00 loops=1)\n  Buffers: shared hit=4\n  ->  Index Scan using idx_report_queue on abuse_report  (cost=0.29..963.87 rows=332 width=40) (actual time=0.015..0.019 rows=20.00 loops=1)\n        Index Cond: ((status = 'pending'::abuse_report_status) AND (reason = 'spam'::reason_type))\n        Index Searches: 1\n        Buffers: shared hit=4\nPlanning Time: 0.054 ms\nExecution Time: 0.028 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Составной индекс `idx_report_queue (status, reason, created_at)` (1248 КБ) точно соответствует фильтрам и сортировке очереди модерации (`FR-32`). `Seq Scan` (722 буфера) заменяется на `Index Scan` по 4 буферам — ускорение 45.0×.]

#pagebreak()

== Q30. Лента последних 50 событий в проекте
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("activity_log", size: 8pt, fill: c_text) · Индекс: #mono("idx_log_project", size: 8pt, fill: c_text) (B-tree (составной), 9280 КБ) ·
  *Ускорение: 468.8×* · *Изменение буферов: −99.1%*
]
#v(3.5pt)
#sql_box("SELECT id, file_id, user_id, action, created_at\nFROM activity_log\nWHERE project_id = 100\nORDER BY created_at DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Parallel Seq Scan], [*Index Scan Backward*], [—],
    [Время выполнения (медиана)], [8.908 мс], [*0.019 мс*], [*468.8× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [7.515 – 9.788 мс], [0.018 – 0.023 мс], [—],
    [Время планирования (медиана)], [0.032 мс], [0.018 мс], [−0.014 мс],
    [Оценка стоимости планировщика (Total Cost)], [8 165.53], [204.63], [−97.5%],
    [Буферы (shared hit / shared read, всего страниц)], [2 332 / 3 338 (5 670)], [*53 / 0 (53)*], [*−99.1%*],
    [Строк возвращено / отброшено фильтром], [50 / 100 147], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=8159.71..8165.53 rows=50 width=45) (actual time=5.514..7.351 rows=50.00 loops=1)\n  Buffers: shared hit=2614 read=3056\n  I/O Timings: shared read=0.328\n  ->  Gather Merge  (cost=8159.71..8166.70 rows=60 width=45) (actual time=5.513..7.349 rows=50.00 loops=1)\n        Workers Planned: 2\n        Workers Launched: 2\n        Buffers: shared hit=2614 read=3056\n        I/O Timings: shared read=0.328\n        ->  Sort  (cost=7159.68..7159.75 rows=25 width=45) (actual time=3.913..3.914 rows=16.67 loops=3)\n              Sort Key: created_at DESC\n              Sort Method: quicksort  Memory: 27kB\n              Buffers: shared hit=2614 read=3056\n              I/O Timings: shared read=0.328\n              Worker 0:  Sort Method: quicksort  Memory: 25kB\n              Worker 1:  Sort Method: quicksort  Memory: 26kB\n              ->  Parallel Seq Scan on activity_log  (cost=0.00..7159.10 rows=25 width=45) (actual time=0.323..3.869 rows=20.00 loops=3)\n                    Filter: (project_id = 100)\n                    Rows Removed by Filter: 100147\n                    Buffers: shared hit=2538 read=3056\n                    I/O Timings: shared read=0.328\nPlanning Time: 0.031 ms\nExecution Time: 7.363 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_log_project (стало)",
  "Limit  (cost=0.42..204.63 rows=50 width=45) (actual time=0.003..0.015 rows=50.00 loops=1)\n  Buffers: shared hit=53\n  ->  Index Scan Backward using idx_log_project on activity_log  (cost=0.42..245.47 rows=60 width=45) (actual time=0.003..0.013 rows=50.00 loops=1)\n        Index Cond: (project_id = 100)\n        Index Searches: 1\n        Buffers: shared hit=53\nPlanning Time: 0.018 ms\nExecution Time: 0.019 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[На таблице `activity_log` (300 500 строк) выборка ленты проекта без индекса запускала `Parallel Seq Scan` (5 670 буферов, 8.908 мс). Составной индекс `idx_log_project (project_id, created_at)` (9280 КБ) переводит план на `Index Scan Backward` (53 буфера, ускорение 468.8×).]

#pagebreak()

== Q31. История событий по конкретному файлу
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("activity_log", size: 8pt, fill: c_text) · Индекс: #mono("idx_log_file", size: 8pt, fill: c_text) (B-tree (частичный, составной), 9264 КБ) ·
  *Ускорение: 638.4×* · *Изменение буферов: −99.9%*
]
#v(3.5pt)
#sql_box("SELECT id, user_id, action, details, created_at\nFROM activity_log\nWHERE file_id = 15000\nORDER BY created_at DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Parallel Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [7.661 мс], [*0.012 мс*], [*638.4× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [7.301 – 8.147 мс], [0.011 – 0.014 мс], [—],
    [Время планирования (медиана)], [0.033 мс], [0.020 мс], [−0.013 мс],
    [Оценка стоимости планировщика (Total Cost)], [8 159.37], [16.31], [−99.8%],
    [Буферы (shared hit / shared read, всего страниц)], [4 522 / 1 148 (5 670)], [*6 / 0 (6)*], [*−99.9%*],
    [Строк возвращено / отброшено фильтром], [3 / 100 166], [3 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=8159.14..8159.37 rows=2 width=85) (actual time=5.553..7.500 rows=3.00 loops=1)\n  Buffers: shared hit=4628 read=1042 written=94\n  I/O Timings: shared read=0.095 write=0.132\n  ->  Gather Merge  (cost=8159.14..8159.37 rows=2 width=85) (actual time=5.552..7.498 rows=3.00 loops=1)\n        Workers Planned: 2\n        Workers Launched: 2\n        Buffers: shared hit=4628 read=1042 written=94\n        I/O Timings: shared read=0.095 write=0.132\n        ->  Sort  (cost=7159.11..7159.12 rows=1 width=85) (actual time=4.051..4.051 rows=1.00 loops=3)\n              Sort Key: created_at DESC\n              Sort Method: quicksort  Memory: 25kB\n              Buffers: shared hit=4628 read=1042 written=94\n              I/O Timings: shared read=0.095 write=0.132\n              Worker 0:  Sort Method: quicksort  Memory: 25kB\n              Worker 1:  Sort Method: quicksort  Memory: 25kB\n              ->  Parallel Seq Scan on activity_log  (cost=0.00..7159.10 rows=1 width=85) (actual time=2.169..4.019 rows=1.00 loops=3)\n                    Filter: (file_id = 15000)\n                    Rows Removed by Filter: 100166\n                    Buffers: shared hit=4552 read=1042 written=94\n                    I/O Timings: shared read=0.095 write=0.132\nPlanning Time: 0.033 ms\nExecution Time: 7.509 ms",
  accent: c_before,
  font_size: 5.8pt,
  line_leading: 0.35em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_log_file (стало)",
  "Limit  (cost=16.30..16.31 rows=3 width=85) (actual time=0.006..0.007 rows=3.00 loops=1)\n  Buffers: shared hit=6\n  ->  Sort  (cost=16.30..16.31 rows=3 width=85) (actual time=0.006..0.007 rows=3.00 loops=1)\n        Sort Key: created_at DESC\n        Sort Method: quicksort  Memory: 25kB\n        Buffers: shared hit=6\n        ->  Bitmap Heap Scan on activity_log  (cost=4.45..16.27 rows=3 width=85) (actual time=0.004..0.005 rows=3.00 loops=1)\n              Recheck Cond: (file_id = 15000)\n              Heap Blocks: exact=3\n              Buffers: shared hit=6\n              ->  Bitmap Index Scan on idx_log_file  (cost=0.00..4.45 rows=3 width=0) (actual time=0.002..0.002 rows=3.00 loops=1)\n                    Index Cond: (file_id = 15000)\n                    Index Searches: 1\n                    Buffers: shared hit=3\nPlanning Time: 0.021 ms\nExecution Time: 0.011 ms",
  accent: c_after,
  font_size: 5.8pt,
  line_leading: 0.35em,
)
#v(3.5pt)
#analysis_box[История событий по конкретному файлу без индекса требовала `Parallel Seq Scan` по всей таблице `activity_log` (5 670 буферов). Частичный составной индекс `idx_log_file (file_id, created_at) WHERE file_id IS NOT NULL` (9264 КБ) сужает чтение до 6 буферов и ускоряет запрос в 638.4× (до 0.012 мс).]

#pagebreak()

== Q32. Адресные уведомления пользователя
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("activity_log", size: 8pt, fill: c_text) · Индекс: #mono("idx_log_target_users", size: 8pt, fill: c_text) (GIN, 600 КБ) ·
  *Ускорение: 1 690.4×* · *Изменение буферов: −99.9%*
]
#v(3.5pt)
#sql_box("SELECT id, project_id, file_id, action, created_at\nFROM activity_log\nWHERE target_user_ids @> ARRAY[42::BIGINT]\nORDER BY created_at DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Parallel Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [13.52 мс], [*0.008 мс*], [*1 690.4× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [13.29 – 14.31 мс], [0.007 – 0.009 мс], [—],
    [Время планирования (медиана)], [0.050 мс], [0.023 мс], [−0.027 мс],
    [Оценка стоимости планировщика (Total Cost)], [8 162.09], [146.10], [−98.2%],
    [Буферы (shared hit / shared read, всего страниц)], [5 908 / 0 (5 908)], [*3 / 0 (3)*], [*−99.9%*],
    [Строк возвращено / отброшено фильтром], [0 / 100 167], [0 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=8159.29..8162.09 rows=24 width=45) (actual time=11.292..13.727 rows=0.00 loops=1)\n  Buffers: shared hit=5908\n  ->  Gather Merge  (cost=8159.29..8162.09 rows=24 width=45) (actual time=11.291..13.725 rows=0.00 loops=1)\n        Workers Planned: 2\n        Workers Launched: 2\n        Buffers: shared hit=5908\n        ->  Sort  (cost=7159.27..7159.30 rows=10 width=45) (actual time=9.764..9.765 rows=0.00 loops=3)\n              Sort Key: created_at DESC\n              Sort Method: quicksort  Memory: 25kB\n              Buffers: shared hit=5908\n              Worker 0:  Sort Method: quicksort  Memory: 25kB\n              Worker 1:  Sort Method: quicksort  Memory: 25kB\n              ->  Parallel Seq Scan on activity_log  (cost=0.00..7159.10 rows=10 width=45) (actual time=9.731..9.731 rows=0.00 loops=3)\n                    Filter: (target_user_ids @> '{42}'::bigint[])\n                    Rows Removed by Filter: 100167\n                    Buffers: shared hit=5832\nPlanning Time: 0.070 ms\nExecution Time: 13.738 ms",
  accent: c_before,
  font_size: 5.8pt,
  line_leading: 0.35em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_log_target_users (стало)",
  "Limit  (cost=146.01..146.10 rows=35 width=45) (actual time=0.003..0.003 rows=0.00 loops=1)\n  Buffers: shared hit=3\n  ->  Sort  (cost=146.01..146.10 rows=35 width=45) (actual time=0.003..0.003 rows=0.00 loops=1)\n        Sort Key: created_at DESC\n        Sort Method: quicksort  Memory: 25kB\n        Buffers: shared hit=3\n        ->  Bitmap Heap Scan on activity_log  (cost=12.98..145.11 rows=35 width=45) (actual time=0.002..0.002 rows=0.00 loops=1)\n              Recheck Cond: (target_user_ids @> '{42}'::bigint[])\n              Buffers: shared hit=3\n              ->  Bitmap Index Scan on idx_log_target_users  (cost=0.00..12.97 rows=35 width=0) (actual time=0.001..0.001 rows=0.00 loops=1)\n                    Index Cond: (target_user_ids @> '{42}'::bigint[])\n                    Index Searches: 1\n                    Buffers: shared hit=3\nPlanning:\n  Buffers: shared hit=1\nPlanning Time: 0.023 ms\nExecution Time: 0.008 ms",
  accent: c_after,
  font_size: 5.8pt,
  line_leading: 0.35em,
)
#v(3.5pt)
#analysis_box[Максимальное ускорение во всём бенчмарке — 1 690.4× (13.52 → 0.008 мс) при сокращении буферов с 5 908 до 3. GIN-индекс `idx_log_target_users` по массиву `BIGINT[]` занимает всего 600 КБ (пустые массивы `'{}'` в GIN не создают записей). Отказ от избыточного фильтра `WHERE cardinality(target_user_ids) > 0` позволил планировщику напрямую задействовать `Bitmap Index Scan` по оператору `@>`.]

#pagebreak()

== Q33. Аналитика активности за последний день
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("activity_log", size: 8pt, fill: c_text) · Индекс: #mono("idx_log_created_brin", size: 8pt, fill: c_text) (BRIN, 24 КБ) ·
  *Ускорение: 14.6×* · *Изменение буферов: −98.4%*
]
#v(3.5pt)
#sql_box("SELECT action, count(*)\nFROM activity_log\nWHERE created_at >= now() - INTERVAL '1 day'\nGROUP BY action")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Parallel Seq Scan], [*Bitmap Index Scan + Bitmap Heap Scan*], [—],
    [Время выполнения (медиана)], [13.94 мс], [*0.955 мс*], [*14.6× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [13.76 – 14.26 мс], [0.803 – 1.203 мс], [—],
    [Время планирования (медиана)], [0.035 мс], [0.035 мс], [0.000 мс],
    [Оценка стоимости планировщика (Total Cost)], [8 831.11], [6 027.26], [−31.7%],
    [Буферы (shared hit / shared read, всего страниц)], [5 670 / 0 (5 670)], [*92 / 0 (92)*], [*−98.4%*],
    [Строк возвращено / отброшено фильтром], [7 / 99 543], [7 / 2 856], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Finalize GroupAggregate  (cost=8823.03..8831.11 rows=7 width=21) (actual time=11.738..13.868 rows=7.00 loops=1)\n  Group Key: action\n  Buffers: shared hit=5670\n  ->  Gather Merge  (cost=8823.03..8830.96 rows=17 width=21) (actual time=11.727..13.863 rows=21.00 loops=1)\n        Workers Planned: 2\n        Workers Launched: 2\n        Buffers: shared hit=5670\n        ->  Partial GroupAggregate  (cost=7823.00..7828.97 rows=7 width=21) (actual time=10.194..10.236 rows=7.00 loops=3)\n              Group Key: action\n              Buffers: shared hit=5670\n              ->  Sort  (cost=7823.00..7824.97 rows=787 width=13) (actual time=10.184..10.199 rows=624.00 loops=3)\n                    Sort Key: action\n                    Sort Method: quicksort  Memory: 39kB\n                    Buffers: shared hit=5670\n                    Worker 0:  Sort Method: quicksort  Memory: 33kB\n                    Worker 1:  Sort Method: quicksort  Memory: 33kB\n                    ->  Parallel Seq Scan on activity_log  (cost=0.00..7785.15 rows=787 width=13) (actual time=9.970..10.064 rows=624.00 loops=3)\n                          Filter: (created_at >= (now() - '1 day'::interval))\n                          Rows Removed by Filter: 99543\n                          Buffers: shared hit=5594\nPlanning Time: 0.034 ms\nExecution Time: 13.881 ms",
  accent: c_before,
  font_size: 5.8pt,
  line_leading: 0.35em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_log_created_brin (стало)",
  "HashAggregate  (cost=6027.19..6027.26 rows=7 width=21) (actual time=1.283..1.284 rows=7.00 loops=1)\n  Group Key: action\n  Batches: 1  Memory Usage: 32kB\n  Buffers: shared hit=92\n  ->  Bitmap Heap Scan on activity_log  (cost=12.50..6017.99 rows=1840 width=13) (actual time=0.517..1.013 rows=1872.00 loops=1)\n        Recheck Cond: (created_at >= (now() - '1 day'::interval))\n        Rows Removed by Index Recheck: 2856\n        Heap Blocks: lossy=90\n        Buffers: shared hit=92\n        ->  Bitmap Index Scan on idx_log_created_brin  (cost=0.00..12.04 rows=6830 width=0) (actual time=0.012..0.012 rows=900.00 loops=1)\n              Index Cond: (created_at >= (now() - '1 day'::interval))\n              Index Searches: 1\n              Buffers: shared hit=2\nPlanning:\n  Buffers: shared hit=1\nPlanning Time: 0.045 ms\nExecution Time: 1.299 ms",
  accent: c_after,
  font_size: 5.8pt,
  line_leading: 0.35em,
)
#v(3.5pt)
#analysis_box[Блочно-диапазонный индекс BRIN `idx_log_created_brin` занимает всего 24 КБ на таблице из 300 500 записей (в сотни раз меньше B-tree `idx_log_project`), отсекает подавляющую часть страниц таблицы (92 буфера вместо 5 670) и ускоряет суточную аналитику в 14.6× (13.94 → 0.955 мс).]

#pagebreak()

== Q34. Активные сессии пользователя
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("user_session", size: 8pt, fill: c_text) · Индекс: #mono("idx_user_session_user", size: 8pt, fill: c_text) (B-tree (частичный, составной), 80 КБ) ·
  *Ускорение: 15.0×* · *Изменение буферов: −94.0%*
]
#v(3.5pt)
#sql_box("SELECT id, user_agent, ip_address, last_used_at, expires_at\nFROM user_session\nWHERE user_id = 42\n  AND revoked_at IS NULL\n  AND expires_at > now()")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [0.090 мс], [*0.006 мс*], [*15.0× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [0.087 – 0.104 мс], [0.006 – 0.007 мс], [—],
    [Время планирования (медиана)], [0.016 мс], [0.015 мс], [−0.001 мс],
    [Оценка стоимости планировщика (Total Cost)], [85.00], [8.30], [−90.2%],
    [Буферы (shared hit / shared read, всего страниц)], [50 / 0 (50)], [*3 / 0 (3)*], [*−94.0%*],
    [Строк возвращено / отброшено фильтром], [1 / 1 999], [1 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Seq Scan on user_session  (cost=0.00..85.00 rows=1 width=83) (actual time=0.004..0.086 rows=1.00 loops=1)\n  Filter: ((revoked_at IS NULL) AND (user_id = 42) AND (expires_at > now()))\n  Rows Removed by Filter: 1999\n  Buffers: shared hit=50\nPlanning Time: 0.013 ms\nExecution Time: 0.089 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_user_session_user (стало)",
  "Index Scan using idx_user_session_user on user_session  (cost=0.28..8.30 rows=1 width=83) (actual time=0.014..0.015 rows=1.00 loops=1)\n  Index Cond: ((user_id = 42) AND (expires_at > now()))\n  Index Searches: 1\n  Buffers: shared hit=3\nPlanning Time: 0.057 ms\nExecution Time: 0.022 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Частичный составной индекс `idx_user_session_user (user_id, expires_at) WHERE revoked_at IS NULL` (80 КБ) исключает отозванные сессии и переводит выборку активных сессий пользователя с `Seq Scan` (50 буферов) на `Index Scan` по 3 буферам — ускорение 15.0× (0.090 → 0.006 мс).]

#pagebreak()

== Q35. Журнал последних попыток входа в панель администратора
#v(-2pt)
#text(size: 8.5pt, fill: c_muted)[
  Таблица: #mono("activity_log", size: 8pt, fill: c_text) · Индекс: #mono("idx_log_admin_login", size: 8pt, fill: c_text) (B-tree (частичный), 32 КБ) ·
  *Ускорение: 525.8×* · *Изменение буферов: −99.9%*
]
#v(3.5pt)
#sql_box("SELECT id, user_id, details, created_at\nFROM activity_log\nWHERE action = 'admin.login'\nORDER BY created_at DESC\nLIMIT 50")
#v(3.5pt)
#{
  set text(size: 7.9pt)
  set par(justify: false, leading: 0.42em)
  table(
    columns: (1.45fr, 1fr, 1fr, 0.9fr),
    align: (left, right, right, right),
    inset: (x: 4.5pt, y: 3pt),
    table.header(
      [*Метрика профилирования*],
      [*До индекса*],
      [*С индексом*],
      [*Изменение*],
    ),
    [Метод доступа (основной узел)], [Parallel Seq Scan], [*Index Scan*], [—],
    [Время выполнения (медиана)], [7.887 мс], [*0.015 мс*], [*525.8× быстрее*],
    [Диапазон времени выполнения (минимум – максимум)], [7.877 – 8.031 мс], [0.014 – 0.021 мс], [—],
    [Время планирования (медиана)], [0.058 мс], [0.019 мс], [−0.039 мс],
    [Оценка стоимости планировщика (Total Cost)], [8 173.12], [3.86], [−100.0%],
    [Буферы (shared hit / shared read, всего страниц)], [5 670 / 0 (5 670)], [*4 / 0 (4)*], [*−99.9%*],
    [Строк возвращено / отброшено фильтром], [50 / 100 000], [50 / 0], [—],
  )
}
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — До индекса (было)",
  "Limit  (cost=8167.30..8173.12 rows=50 width=72) (actual time=6.020..7.418 rows=50.00 loops=1)\n  Buffers: shared hit=5670\n  ->  Gather Merge  (cost=8167.30..8236.02 rows=590 width=72) (actual time=6.019..7.414 rows=50.00 loops=1)\n        Workers Planned: 2\n        Workers Launched: 2\n        Buffers: shared hit=5670\n        ->  Sort  (cost=7167.28..7167.89 rows=246 width=72) (actual time=4.641..4.642 rows=33.67 loops=3)\n              Sort Key: created_at DESC\n              Sort Method: top-N heapsort  Memory: 38kB\n              Buffers: shared hit=5670\n              Worker 0:  Sort Method: top-N heapsort  Memory: 38kB\n              Worker 1:  Sort Method: top-N heapsort  Memory: 38kB\n              ->  Parallel Seq Scan on activity_log  (cost=0.00..7159.10 rows=246 width=72) (actual time=4.576..4.591 rows=166.67 loops=3)\n                    Filter: (action = 'admin.login'::text)\n                    Rows Removed by Filter: 100000\n                    Buffers: shared hit=5594\nPlanning Time: 0.058 ms\nExecution Time: 7.434 ms",
  accent: c_before,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#plan_box(
  "EXPLAIN (ANALYZE, BUFFERS) — После применения sql/index.sql: idx_log_admin_login (стало)",
  "Limit  (cost=0.27..3.86 rows=50 width=72) (actual time=0.004..0.011 rows=50.00 loops=1)\n  Buffers: shared hit=4\n  ->  Index Scan using idx_log_admin_login on activity_log  (cost=0.27..36.94 rows=511 width=72) (actual time=0.004..0.009 rows=50.00 loops=1)\n        Index Searches: 1\n        Buffers: shared hit=4\nPlanning Time: 0.017 ms\nExecution Time: 0.014 ms",
  accent: c_after,
  font_size: 6pt,
  line_leading: 0.36em,
)
#v(3.5pt)
#analysis_box[Отказ от отдельной таблицы аудита администраторов в пользу единого журнала `activity_log` с частичным индексом `idx_log_admin_login (created_at DESC) WHERE action = 'admin.login'` (32 КБ) полностью оправдал себя: вместо `Parallel Seq Scan` по 300 500 строкам (5 670 буферов, 7.887 мс) планировщик выполняет `Index Scan` всего по 4 буферам за 0.015 мс — ускорение 525.8× при минимальном размере индекса.]

#pagebreak()
= Выводы

Проведённое профилирование всех 35 пользовательских индексов из `sql/index.sql` на реальном экземпляре
PostgreSQL 18.7 (21 таблица, 1 291 600 строк, 210.66 МБ табличных данных) подтверждает
высокую практическую эффективность спроектированной индексной стратегии БД «Серчи» (Searchive):

+ *Кратное снижение латентности и нагрузки на буферный кеш.* Суммарное медианное время выполнения 35 типовых запросов сократилось с *130.35 мс* до *2.84 мс* (в *45.9 раза*, −97.8%), а геометрическое среднее ускорения составило *70.8×* (от 2.4× в Q13 до 1 690.4× в Q32). Суммарное количество прочитанных 8-килобайтных страниц уменьшилось на *96.6%* (с 73 017 до 2 490 страниц, в 29.3 раза). Все 30 полных табличных сканирований (24 последовательных `Seq Scan` и 6 параллельных `Parallel Seq Scan`) полностью исключены из планов.

+ *Баланс между специализированными типами индексов.*
  - *Частичные B-tree индексы* (18 из 35) обеспечивают лучшее соотношение скорости и занимаемого места: индексы рабочих очередей, корзины и аудита входов администраторов (`idx_log_admin_login` ускорил Q35 в 525.8× без выделения отдельной таблицы) занимают десятки килобайт и дают ускорение на два–три порядка.
  - *Покрывающие индексы с `INCLUDE`* (`idx_quota_user` в Q1 и `idx_blob_owner_active` в Q14) переводят агрегации подсчёта квот на `Index Only Scan` (`Heap Fetches: 0`), сокращая чтение буферов до 3–5 страниц.
  - *Индексы GIN* (`idx_content_search`, `idx_content_auto_tags`, `idx_log_target_users`) обеспечивают индексируемый поиск по `tsvector` и массивам: на уведомлениях `activity_log.target_user_ids` (Q32) достигнуто максимальное ускорение *1 690.4×*.
  - *Индекс BRIN* (`idx_log_created_brin` в Q33) занимает лишь *24 КБ* на таблице из 300 500 записей и ускоряет суточную аналитику за счёт физической корреляции `created_at` в журнале активности.

+ *Умеренные накладные расходы на хранение и построение.* Все 35 пользовательских индексов занимают *72.76 МБ* (+34.5% к объёму табличных данных) и строятся последовательно за *3.40 с*. Основная доля объёма (66.2%, 48.18 МБ) сосредоточена в четырёх индексах крупнейших таблиц (`idx_content_search`, `idx_blob_owner_hash`, `idx_log_project`, `idx_log_file`).

+ *Практические рекомендации.*
  - В Q15 столбец `blob.hash` имеет тип `CHAR(64)`, из-за чего сравнение с `TEXT`-выражением идёт через `Filter` вместо `Index Cond`; рекомендуется приводить параметр к `CHAR(64)` на стороне приложения или использовать `TEXT` с `CHECK (length(hash) = 64)`.
  - В Q20 при росте базы рекомендуется ограничивать полнотекстовый поиск областью проекта или актуальными версиями файлов, чтобы снизить число обращений `Nested Loop` к `snapshot` и `file_node`.
  - Для сохранения эффективности BRIN-индекса `idx_log_created_brin` следует поддерживать режим добавления записей в `activity_log` без массовых обновлений.
