import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import type { ApiClient } from './api/client'
import { attempt } from './api/result'
import type { components } from './api/schema'
import {
  add,
  change,
  fromCode,
  highlight,
  move,
  names,
  remove,
  rowsOf,
  startRows,
  uncoded,
  useChildren,
  useMine,
  useSearch,
  type Code,
  type Diagnosis,
  type Favourites,
  type Row,
} from './diagnosis'
import { useLanguage, useT } from './i18n/useT'
import { Alert, TipTag } from './ui'

type Chapter = components['schemas']['MKB10Chapter']

type Props = {
  value: Diagnosis[]
  onChange: (d: Diagnosis[]) => void
  patientId: string
  api: ApiClient
  disabled?: boolean
  // max 1 is a coded field of a document: one confirmed code, no uncoded text.
  max?: number
}

// DiagnosisPicker is the one place a diagnosis is chosen (SPEC decision 12): the chosen ones as a list, the first
// the main one, and below them one search box over the MKB-10 list, keyboard first, with a browse by chapter.
export function DiagnosisPicker({ value, onChange, patientId, api, disabled = false, max = Infinity }: Props) {
  const mine = useMine(api, patientId)
  const single = max === 1
  return (
    <div className="diagnosis-picker stack">
      {value.length > 0 && <Chosen value={value} onChange={onChange} single={single} disabled={disabled} favourites={mine} />}
      {!disabled && (single || value.length < max) && <Finder api={api} mine={mine} single={single} onChoose={(d) => onChange(add(value, d, max))} />}
    </div>
  )
}

type FinderProps = { api: ApiClient; mine: Favourites; single: boolean; onChoose: (d: Diagnosis) => void }

// Finder is the search box with its options, or the browse by chapter in its place.
function Finder({ api, mine, single, onChoose }: FinderProps) {
  const t = useT()
  const id = useId()
  const { language } = useLanguage()
  const [text, setText] = useState('')
  const [active, setActive] = useState(0)
  const [browsing, setBrowsing] = useState(false)
  const [browsed, setBrowsed] = useState<string>()
  const children = useChildren(api)
  const input = useRef<HTMLInputElement>(null)
  const answer = useSearch(api, text, () => {
    setActive(0)
    children.reset()
  })
  const q = text.trim()
  const rows = q === '' ? startRows(mine, single, (k) => t(`diagnosis.${k}`)) : answer.name === 'found' ? rowsOf(answer.codes, children.open) : []
  // The source is named wherever titles show: from the caller's own codes, else from a search's or a browse's.
  const source = mine.source ?? (answer.name === 'found' ? answer.codes[0]?.source : undefined) ?? browsed

  function choose(row: Row) {
    if (row.code) mine.remember(row.code)
    onChoose(row.code ? fromCode(row.code, language) : row.plain!)
    setText('')
    setActive(0)
    input.current?.focus()
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    const row = rows[active]
    const atEnd = e.currentTarget.selectionStart === e.currentTarget.value.length
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      setActive((a) => Math.max(0, Math.min(rows.length - 1, a + (e.key === 'ArrowDown' ? 1 : -1))))
    } else if (e.key === 'Enter' && row) {
      e.preventDefault()
      choose(row)
    } else if (e.key === 'ArrowRight' && atEnd && q !== '' && row?.code?.level === 3 && !children.open[row.code.code]) {
      e.preventDefault()
      void children.toggle(row.code.code)
    } else if (e.key === 'ArrowLeft' && atEnd && q !== '' && row?.code) {
      const parent = row.depth === 1 ? row.code.parentCode : children.open[row.code.code] ? row.code.code : undefined
      if (!parent) return
      e.preventDefault()
      void children.toggle(parent)
      setActive(rows.findIndex((r) => r.code?.code === parent))
    } else if (e.key === 'Escape' && text !== '') {
      e.preventDefault()
      setText('')
    }
  }

  const optionId = (i: number) => `${id}-option-${i}`
  const label = t('diagnosis.search')
  return (
    <div className="diagnosis-finder stack">
      <div className="toolbar">
        <input
          ref={input}
          type="text"
          role="combobox"
          aria-label={label}
          placeholder={label}
          aria-expanded={rows.length > 0 && !browsing}
          aria-controls={`${id}-options`}
          aria-autocomplete="list"
          aria-activedescendant={rows.length > 0 && !browsing ? optionId(active) : undefined}
          maxLength={100}
          autoComplete="off"
          spellCheck={false}
          value={text}
          disabled={browsing}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={onKeyDown}
        />
        <button type="button" className="quiet" aria-pressed={browsing} onClick={() => setBrowsing((b) => !b)}>
          {t('diagnosis.browse')}
        </button>
        {source && <TipTag className="diagnosis-source" label="MKB-10" tip={t('diagnosis.source', { source })} />}
      </div>
      {browsing ? (
        <Browse api={api} onSource={setBrowsed} onChoose={(c) => choose({ key: c.code, depth: 0, code: c })} />
      ) : (
        <>
          {answer.name === 'failed' && q !== '' && <Alert message={t('diagnosis.failed')} />}
          {q === '' && mine.failed && <p className="muted small">{t('diagnosis.mineFailed')}</p>}
          {q !== '' && answer.name === 'found' && answer.codes.length === 0 && (
            <Nothing text={q} near={answer.near} single={single} onNear={setText} onUncoded={() => choose({ key: 'uncoded', depth: 0, plain: uncoded(q) })} />
          )}
          <Options id={`${id}-options`} rows={rows} active={active} query={q} optionId={optionId} open={children.open} onHover={setActive} onChoose={choose} onToggle={children.toggle} />
        </>
      )}
    </div>
  )
}

type NothingProps = { text: string; near: string[]; single: boolean; onNear: (q: string) => void; onUncoded: () => void }

// Nothing is an empty result: the nearer spellings that find something, and, outside a coded field, the typed text
// as a diagnosis without a code.
function Nothing({ text, near, single, onNear, onUncoded }: NothingProps) {
  const t = useT()
  return (
    <div className="diagnosis-nothing stack">
      <p className="muted">{t('diagnosis.none')}</p>
      {near.length > 0 && (
        <p className="actions small">
          <span className="muted">{t('diagnosis.didYouMean')}</span>
          {near.map((n) => (
            <button key={n} type="button" className="quiet" onClick={() => onNear(n)}>
              {n}
            </button>
          ))}
        </p>
      )}
      {!single && (
        <p>
          <button type="button" className="quiet" onClick={onUncoded}>
            {t('diagnosis.useUncoded', { text })}
          </button>
        </p>
      )}
    </div>
  )
}

type OptionsProps = {
  id: string
  rows: Row[]
  active: number
  query: string
  optionId: (i: number) => string
  open: Record<string, Code[]>
  onHover: (i: number) => void
  onChoose: (row: Row) => void
  onToggle: (code: string) => Promise<void>
}

// Options is the listbox: the rows in their groups before anything is typed, the found codes after.
function Options({ id, rows, active, query, optionId, open, onHover, onChoose, onToggle }: OptionsProps) {
  const t = useT()
  const { language } = useLanguage()
  const option = (row: Row, i: number) => (
    <li
      key={row.key}
      id={optionId(i)}
      role="option"
      aria-selected={i === active}
      aria-label={row.code ? `${row.code.code} ${names(row.code, language).local}` : row.plain?.code ? `${row.plain.code} ${row.plain.text}` : row.plain?.text}
      data-code={row.code?.code}
      className={`term${row.depth ? ' diagnosis-child' : ''}`}
      style={row.depth ? { marginLeft: 24 } : undefined}
      onMouseEnter={() => onHover(i)}
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => onChoose(row)}
    >
      {row.code ? <CodeLine code={row.code} query={query} /> : <span>{[row.plain?.code, row.plain?.text].filter(Boolean).join(' ')}</span>}
      {row.code?.level === 3 && query !== '' && (
        <button
          type="button"
          className="quiet"
          tabIndex={-1}
          aria-expanded={!!open[row.code.code]}
          onClick={(e) => {
            e.stopPropagation()
            void onToggle(row.code!.code)
          }}
        >
          {t(open[row.code.code] ? 'diagnosis.close' : 'diagnosis.open', { code: row.code.code })}
        </button>
      )}
    </li>
  )
  const groups = [...new Set(rows.map((r) => r.group))]
  return (
    <ul id={id} role="listbox" aria-label={t('diagnosis.options')} className="cheatsheet-terms">
      {groups.map((g) =>
        g === undefined ? (
          rows.map((r, i) => option(r, i))
        ) : (
          <li key={g} role="presentation">
            <span className="muted small" aria-hidden="true">
              {g}
            </span>
            <ul role="group" aria-label={g} className="rows">
              {rows.map((r, i) => (r.group === g ? option(r, i) : null))}
            </ul>
          </li>
        ),
      )}
    </ul>
  )
}

// CodeLine is a code, its local and Latin names with the query's match marked, and its chapter with the chapter's
// name in a tooltip.
function CodeLine({ code, query }: { code: Code; query: string }) {
  const t = useT()
  const { language } = useLanguage()
  const { latin, local } = names(code, language)
  return (
    <span className="term-head">
      <strong>
        <Marked text={code.code} query={query} />
      </strong>{' '}
      <span lang="sr-Latn">
        <Marked text={local} query={query} />
      </span>{' '}
      {latin && (
        <span lang="la" className="muted">
          <Marked text={latin} query={query} />
        </span>
      )}{' '}
      <TipTag className="category" label={t('diagnosis.chapter', { number: code.chapter.number })} tip={code.chapter.name} />
    </span>
  )
}

function Marked({ text, query }: { text: string; query: string }): ReactNode {
  return highlight(text, query).map((p, i) => (p.match ? <mark key={i}>{p.text}</mark> : p.text))
}

type Place = { name: 'chapters'; chapters: Chapter[] } | { name: 'chapter'; chapter: Chapter; codes: Code[] } | { name: 'loading' } | { name: 'failed' }

// Browse goes through the list without typing: the chapters, a chapter's three-place codes, a code's four-place ones.
function Browse({ api, onSource, onChoose }: { api: ApiClient; onSource: (source: string) => void; onChoose: (c: Code) => void }) {
  const t = useT()
  const { language } = useLanguage()
  const [place, setPlace] = useState<Place>({ name: 'loading' })
  const children = useChildren(api)

  async function go(chapter?: Chapter) {
    setPlace({ name: 'loading' })
    const res = await attempt(api.GET('/terminology/diagnoses/browse', { params: { query: chapter ? { chapter: chapter.number } : {} } }))
    if (!res.ok) return setPlace({ name: 'failed' })
    const source = res.data.diagnoses?.[0]?.source
    if (source) onSource(source)
    setPlace(chapter ? { name: 'chapter', chapter, codes: res.data.diagnoses ?? [] } : { name: 'chapters', chapters: res.data.chapters ?? [] })
  }
  useEffect(() => {
    void go()
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [api])

  const codeRow = (c: Code, depth: number) => (
    <li key={c.code} style={depth ? { marginLeft: 24 } : undefined}>
      <button type="button" className="quiet" onClick={() => onChoose(c)}>
        <strong>{c.code}</strong> {names(c, language).local}
      </button>
      {c.level === 3 && (
        <button type="button" className="quiet" aria-expanded={!!children.open[c.code]} onClick={() => void children.toggle(c.code)}>
          {t(children.open[c.code] ? 'diagnosis.close' : 'diagnosis.open', { code: c.code })}
        </button>
      )}
    </li>
  )
  return (
    <div className="diagnosis-browse stack">
      {place.name === 'failed' && <Alert message={t('diagnosis.failed')} />}
      {place.name === 'chapters' && (
        <ul className="rows" aria-label={t('diagnosis.chapters')}>
          {place.chapters.map((c) => (
            <li key={c.number}>
              <button type="button" className="quiet" onClick={() => void go(c)}>
                {t('diagnosis.chapter', { number: c.number })} {c.name}
              </button>
            </li>
          ))}
        </ul>
      )}
      {place.name === 'chapter' && (
        <>
          <p className="actions">
            <button type="button" className="quiet" onClick={() => void go()}>
              {t('diagnosis.back')}
            </button>
            <strong>{place.chapter.name}</strong>
          </p>
          <ul className="rows" aria-label={place.chapter.name}>
            {place.codes.flatMap((c) => [codeRow(c, 0), ...(children.open[c.code] ?? []).map((k) => codeRow(k, 1))])}
          </ul>
        </>
      )}
    </div>
  )
}

type ChosenProps = { value: Diagnosis[]; onChange: (d: Diagnosis[]) => void; single: boolean; disabled: boolean; favourites: Favourites }

// Chosen is the chosen diagnoses in order, the first the main one: each with its detail text, whether it is only
// suspected, a star for a favourite code, and buttons (or Alt+arrows) to move it.
function Chosen({ value, onChange, single, disabled, favourites }: ChosenProps) {
  const t = useT()
  const [starFailed, setStarFailed] = useState(false)
  return (
    <>
      <ol className="rows diagnosis-chosen" aria-label={t('diagnosis.chosen')}>
        {value.map((d, i) => {
          const name = d.code ? `${d.code} ${d.text}`.trim() : d.text
          const starred = !!d.code && favourites.starred.includes(d.code)
          const onKeyDown = (e: KeyboardEvent) => {
            if (!e.altKey || single || (e.key !== 'ArrowUp' && e.key !== 'ArrowDown')) return
            e.preventDefault()
            onChange(move(value, i, e.key === 'ArrowUp' ? -1 : 1))
          }
          return (
            <li key={`${d.code ?? ''}-${d.text}`} onKeyDown={onKeyDown}>
              <div className="stack">
                <span>
                  {!single && i === 0 && <span className="tag confirmed">{t('diagnosis.main')}</span>} {d.code ? <strong>{d.code}</strong> : <span className="tag unconfirmed">{t('diagnosis.uncoded')}</span>} <span>{d.text}</span>
                </span>
                {!single && (
                  <div className="actions small">
                    <input type="text" aria-label={t('diagnosis.detail', { name })} placeholder={t('diagnosis.detailPlaceholder')} maxLength={200} value={d.detail} disabled={disabled} onChange={(e) => onChange(change(value, i, { detail: e.target.value }))} />
                    <label className="check">
                      <input type="checkbox" aria-label={t('diagnosis.suspectedOf', { name })} checked={d.provisional} disabled={disabled} onChange={(e) => onChange(change(value, i, { provisional: e.target.checked }))} /> {t('diagnosis.suspected')}
                    </label>
                  </div>
                )}
              </div>
              <div className="actions">
                {d.code && (
                  <button
                    type="button"
                    className="quiet"
                    aria-pressed={starred}
                    aria-label={t(starred ? 'diagnosis.unstar' : 'diagnosis.star', { code: d.code })}
                    disabled={disabled}
                    onClick={async () => setStarFailed(!(await favourites.star(d.code!, !starred)))}
                  >
                    <Icon path={star} filled={starred} />
                  </button>
                )}
                {!single && i > 0 && (
                  <button type="button" className="quiet" disabled={disabled} aria-label={t('diagnosis.up', { name })} onClick={() => onChange(move(value, i, -1))}>
                    <Icon path="M10 15V5m-4 4 4-4 4 4" />
                  </button>
                )}
                {!single && i < value.length - 1 && (
                  <button type="button" className="quiet" disabled={disabled} aria-label={t('diagnosis.down', { name })} onClick={() => onChange(move(value, i, 1))}>
                    <Icon path="M10 5v10m-4-4 4 4 4-4" />
                  </button>
                )}
                <button type="button" className="quiet" disabled={disabled} aria-label={t('diagnosis.remove', { name })} onClick={() => onChange(remove(value, i))}>
                  <Icon path="m6 6 8 8m0-8-8 8" />
                </button>
              </div>
            </li>
          )
        })}
      </ol>
      {starFailed && <Alert message={t('diagnosis.starFailed')} />}
    </>
  )
}

const star = 'm10 3.5 1.9 4 4.3.5-3.2 3 .9 4.3L10 13.2l-3.9 2.1.9-4.3-3.2-3 4.3-.5z'

// Icon is one of the picker's few icons, drawn with the app's one stroke.
function Icon({ path, filled = false }: { path: string; filled?: boolean }) {
  return (
    <svg width="18" height="18" viewBox="0 0 20 20" aria-hidden="true" fill={filled ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth={1.6} strokeLinecap="round" strokeLinejoin="round">
      <path d={path} />
    </svg>
  )
}
