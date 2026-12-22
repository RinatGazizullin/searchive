#let c_text = black
#let c_muted = rgb("#4b5563")
#let c_rule = rgb("#9ca3af")
#let c_box_bg = rgb("#f9fafb")

#let setup_report(doc_title, running_header, body) = {
  set document(
    title: doc_title,
    author: "Газизуллин Р. Р., Лоскутов П. А.",
  )
  set page(
    paper: "a4",
    margin: (top: 20mm, bottom: 20mm, left: 20mm, right: 15mm),
    header: context {
      if counter(page).get().first() > 2 [
        #set text(size: 8.5pt, fill: c_muted)
        #grid(
          columns: (1fr, auto),
          [#running_header],
          [«Серчи» (Searchive)],
        )
        #v(-4pt)
        #line(length: 100%, stroke: 0.4pt + c_rule)
      ]
    },
    footer: context {
      if counter(page).get().first() > 1 [
        #set text(size: 9pt, fill: c_muted)
        #align(center)[#counter(page).display("1 из 1", both: true)]
      ]
    },
  )
  set text(
    size: 11.5pt,
    font: ("Stix Two Text", "Libertinus Serif"),
    lang: "ru",
    fill: c_text,
  )
  set par(justify: true, leading: 0.6em)
  set enum(
    full: true,
    numbering: (..nums) => {
      nums.pos().map(str).join(".")
      [.#h(8pt)]
    },
  )
  show raw: set text(
    font: ("JetBrains Mono", "DejaVu Sans Mono"),
    size: 8.5pt,
    ligatures: false,
  )
  set table(stroke: 0.5pt + black, fill: none)
  show table: set par(justify: false)
  show table.cell.where(y: 0): set text(hyphenate: false)
  set heading(numbering: "1.1")
  show heading.where(level: 1): it => {
    v(0.6em)
    it
    v(0.3em)
  }
  show heading.where(level: 2): it => {
    v(0.5em)
    it
    v(0.2em)
  }
  show heading.where(level: 3): it => block(above: 0.7em, below: 0.4em, sticky: true)[
    #text(weight: "bold")[#counter(heading).display(it.numbering)#h(6pt)#it.body]
  ]
  body
}

#let title_page(report_title, subtitle) = {
  align(center)[#par(leading: 18pt)[
    #text(weight: 900)[Университет ИТМО] \
    Факультет ПИиКТ
  ]]

  v(18%)

  align(center + horizon)[#par(leading: 18pt)[
    #text(size: 14pt, weight: 900)[#report_title] \
    #subtitle \
    Облачное хранилище файлов с поиском по содержимому \
    «Серчи» (Searchive)
  ]]

  align(right + bottom)[#table(
    stroke: none,
    columns: 2,
    align: top + left,
    [Преподаватель], [*Чупанов Аликылыч Алибекович*],
    table.cell(rowspan: 2)[Подготовили], [*Газизуллин Ринат Ришатович*],
    [*Лоскутов Прохор Александрович*],
  )]

  v(2.5%)
  align(bottom + center)[Санкт-Петербург 2026]
  pagebreak()
}

#let toc_page() = {
  align(center)[#heading(outlined: false, numbering: none)[Оглавление]]
  outline(title: none, depth: 2)
  pagebreak()
}

#let code_box(lang: "sql", code) = {
  block(
    width: 100%,
    fill: c_box_bg,
    stroke: (left: 1.5pt + rgb("#4b5563"), rest: 0.3pt + rgb("#d1d5db")),
    inset: (left: 8pt, right: 6pt, y: 5pt),
    breakable: true,
  )[
    #set par(justify: false, leading: 0.45em)
    #raw(lang: lang, block: true, code)
  ]
}

#let kpi_card(label, value, sub) = {
  rect(
    width: 100%,
    fill: none,
    stroke: 0.5pt + black,
    inset: 7pt,
  )[
    #set par(justify: false, leading: 0.45em)
    #set text(hyphenate: false)
    #text(size: 7.5pt, fill: c_muted, weight: "bold")[#label]
    #v(2pt)
    #text(size: 12.5pt, fill: c_text, weight: "bold")[#value]
    #v(2pt)
    #text(size: 7.8pt, fill: c_muted)[#sub]
  ]
}

#let er_box(x, y, w, h, title, fields) = {
  place(top + left, dx: x, dy: y, rect(
    width: w,
    height: h,
    stroke: 0.65pt + black,
    fill: white,
    radius: 1.5pt,
    inset: 0pt,
  )[
    #set par(justify: false, leading: 0.36em)
    #block(
      width: 100%,
      fill: rgb("#f3f4f6"),
      inset: (x: 3pt, y: 2pt),
      stroke: (bottom: 0.5pt + black),
    )[
      #align(center)[#text(size: 7pt, weight: "bold")[#title]]
    ]
    #block(inset: (x: 3pt, y: 2pt))[
      #text(size: 6.3pt, font: ("JetBrains Mono", "DejaVu Sans Mono"))[#fields]
    ]
  ])
}

#let uml_class(x, y, w, h, stereotype, title, body) = {
  place(top + left, dx: x, dy: y, rect(
    width: w,
    height: h,
    stroke: 0.65pt + black,
    fill: white,
    radius: 1.5pt,
    inset: 0pt,
  )[
    #set par(justify: false, leading: 0.36em)
    #block(
      width: 100%,
      fill: rgb("#f3f4f6"),
      inset: (x: 3pt, y: 2pt),
      stroke: (bottom: 0.5pt + black),
    )[
      #align(center)[
        #if stereotype != "" [
          #text(size: 5.8pt, style: "italic", fill: c_muted)[«#stereotype»] \
        ]
        #text(size: 7pt, weight: "bold")[#title]
      ]
    ]
    #block(inset: (x: 3.5pt, y: 2.5pt))[
      #text(size: 6.2pt, font: ("JetBrains Mono", "DejaVu Sans Mono"))[#body]
    ]
  ])
}

#let rel_line(p1, p2, label: "", lpos: none, dashed: false) = {
  place(top + left, line(
    start: p1,
    end: p2,
    stroke: (paint: black, thickness: 0.55pt, dash: if dashed { "dashed" } else { "solid" }),
  ))
  if label != "" and lpos != none {
    place(top + left, dx: lpos.at(0), dy: lpos.at(1), box(fill: white, inset: 1pt)[
      #text(size: 6.2pt, fill: c_muted)[#label]
    ])
  }
}
