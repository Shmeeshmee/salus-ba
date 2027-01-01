import { useEffect, useRef, useState } from 'react'
import type { PendingApiClient } from './api/pending'
import { attempt } from './api/result'
import type { components } from './api/schema'
import type { Language } from './i18n/languages'

// diagnosis.ts holds what DiagnosisPicker.tsx needs besides its markup: the chosen diagnoses' type and their edits,
// the names shown for a code, the highlighting of a match, the nearer spellings of a query that found nothing, the
// rows the box offers, and the hooks that ask the API.

export type Code = components['schemas']['MKB10Diagnosis']
export type Earlier = components['schemas']['EarlierDiagnosis']
type Mine = components['schemas']['MyDiagnoses']

// The search waits this long after the last change before it asks, as the cheatsheet does.
const debounceMs = 150

// Diagnosis is one chosen diagnosis (INTERFACES §6): a code of the list or, without one, a text of its own. A coded
// one carries the name it was chosen by as its text, so the list shows it without asking again.
export type Diagnosis = { code?: string; text: string; detail: string; provisional: boolean }

// names gives a code's Latin name and its local name: the UI language's when the list has one, else the source's
// Serbian (Latin script). The Latin name is empty for the codes the source gives none.
export function names(code: Code, ui: Language): { latin: string; local: string } {
  const label = (language: string) =>
    code.labels.find((l) => l.language === language && l.preferred)?.label ?? code.labels.find((l) => l.language === language)?.label
  return { latin: label('la') ?? '', local: label(ui) ?? label('sr-Latn') ?? '' }
}

export function fromCode(code: Code, ui: Language): Diagnosis {
  return { code: code.code, text: names(code, ui).local, detail: '', provisional: false }
}

// uncoded is the typed text as a diagnosis without a code, or undefined when there is no text.
export function uncoded(text: string): Diagnosis | undefined {
  const t = text.trim()
  return t === '' ? undefined : { text: t, detail: '', provisional: false }
}

// add puts d after the chosen ones, unless its code is chosen already. With max 1 it replaces the one chosen; with
// more chosen than max allows it changes nothing.
export function add(value: Diagnosis[], d: Diagnosis, max: number): Diagnosis[] {
  if (max === 1) return [d]
  if (value.length >= max) return value
  if (d.code && value.some((v) => v.code === d.code)) return value
  if (!d.code && value.some((v) => !v.code && v.text === d.text)) return value
  return [...value, d]
}

// move moves the diagnosis at i by step (-1 up, 1 down); the first one is the main one.
export function move(value: Diagnosis[], i: number, step: -1 | 1): Diagnosis[] {
  const j = i + step
  if (j < 0 || j >= value.length) return value
  const out = [...value]
  ;[out[i], out[j]] = [out[j], out[i]]
  return out
}

export function change(value: Diagnosis[], i: number, patch: Partial<Diagnosis>): Diagnosis[] {
  return value.map((v, k) => (k === i ? { ...v, ...patch } : v))
}

export function remove(value: Diagnosis[], i: number): Diagnosis[] {
  return value.filter((_, k) => k !== i)
}

export type Piece = { text: string; match: boolean }

// fold lowers a character and takes its marks off (č to c, Ž to z), as the search folds both sides.
function fold(c: string): string {
  return c.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}

// highlight cuts text at the places where a word of query matches, ignoring case and marks. Joined, the pieces are
// the text.
export function highlight(text: string, query: string): Piece[] {
  const chars = Array.from(text)
  let folded = ''
  const at: number[] = [] // at[k] is the char of text that folded[k] comes from
  chars.forEach((c, i) => {
    const f = fold(c)
    folded += f
    for (let k = 0; k < f.length; k++) at.push(i)
  })
  const marked = new Array<boolean>(chars.length).fill(false)
  for (const word of query.split(/\s+/).map((w) => Array.from(w).map(fold).join(''))) {
    if (word === '') continue
    for (let k = folded.indexOf(word); k >= 0; k = folded.indexOf(word, k + 1)) {
      for (let m = k; m < k + word.length; m++) marked[at[m]] = true
    }
  }
  const out: Piece[] = []
  chars.forEach((c, i) => {
    const last = out[out.length - 1]
    if (last && last.match === marked[i]) last.text += c
    else out.push({ text: c, match: marked[i] })
  })
  return out
}

// nearer gives the queries worth asking when query found nothing, nearest first: a code written another way
// ("l720", "L72,0" for L72.0), the letters a QWERTZ keyboard swaps (y and z), and the query without each of its
// words. The search already forgives the Latin spellings (§5), so they are not tried again.
export function nearer(query: string): string[] {
  const q = query.trim().replace(/\s+/g, ' ')
  const out: string[] = []
  const code = /^([a-zA-Z])\s*(\d{2})[\s.,]?(\d)?$/.exec(q)
  if (code) out.push(`${code[1].toUpperCase()}${code[2]}${code[3] ? `.${code[3]}` : ''}`)
  if (/[yz]/i.test(q)) out.push(q.replace(/[yzYZ]/g, (c) => ({ y: 'z', z: 'y', Y: 'Z', Z: 'Y' })[c]!))
  const words = q.split(' ')
  if (words.length > 1) for (let i = 0; i < words.length; i++) out.push(words.filter((_, k) => k !== i).join(' '))
  return [...new Set(out)].filter((n) => n !== q && n.length > 0).slice(0, 3)
}

export type Favourites = ReturnType<typeof useMine>

// useMine loads the caller's favourites, recent codes and this patient's earlier diagnoses, and keeps the favourites
// as they are starred and unstarred.
export function useMine(api: PendingApiClient, patientId: string) {
  const [mine, setMine] = useState<Mine | 'failed'>()
  const [starred, setStarred] = useState<string[]>([])
  const known = useRef(new Map<string, Code>())
  useEffect(() => {
    let live = true
    void attempt(api.GET('/me/diagnoses', { params: { query: { patient: patientId || undefined } } })).then((res) => {
      if (!live) return
      if (!res.ok) return setMine('failed')
      for (const c of [...res.data.favourites, ...res.data.recent]) known.current.set(c.code, c)
      setMine(res.data)
      setStarred(res.data.favourites.map((c) => c.code))
    })
    return () => {
      live = false
    }
  }, [api, patientId])

  async function star(code: string, on: boolean): Promise<boolean> {
    const params = { params: { path: { code } } }
    const res = await attempt(on ? api.PUT('/me/diagnoses/favourites/{code}', params) : api.DELETE('/me/diagnoses/favourites/{code}', params))
    if (res.ok) setStarred((s) => (on ? [...s.filter((c) => c !== code), code] : s.filter((c) => c !== code)))
    return res.ok
  }
  const loaded = mine && mine !== 'failed' ? mine : undefined
  return {
    failed: mine === 'failed',
    mine: loaded,
    starred,
    favourites: starred.flatMap((c) => known.current.get(c) ?? []),
    remember: (c: Code) => known.current.set(c.code, c),
    source: [...known.current.values()][0]?.source,
    star,
  }
}

// useChildren opens three-place codes to their four-place ones, asked once per code.
export function useChildren(api: PendingApiClient) {
  const [open, setOpen] = useState<Record<string, Code[]>>({})
  async function toggle(code: string) {
    if (open[code]) return setOpen(({ [code]: _, ...rest }) => rest)
    const res = await attempt(api.GET('/terminology/diagnoses/browse', { params: { query: { parent: code } } }))
    if (res.ok) setOpen((o) => ({ ...o, [code]: res.data.diagnoses ?? [] }))
  }
  return { open, toggle, reset: () => setOpen({}) }
}

export type Row = { key: string; group?: string; depth: 0 | 1; code?: Code; plain?: Diagnosis }
export type Answer = { name: 'none' } | { name: 'found'; codes: Code[]; near: string[] } | { name: 'failed' }

// rowsOf lays the found codes out with the opened ones' children under them, each code once.
export function rowsOf(codes: Code[], open: Record<string, Code[]>): Row[] {
  const under = new Set(Object.values(open).flatMap((cs) => cs.map((c) => c.code)))
  return codes.flatMap((c) => {
    if (under.has(c.code) && open[c.parentCode ?? '']) return []
    const kids = (open[c.code] ?? []).map((k): Row => ({ key: k.code, depth: 1, code: k }))
    return [{ key: c.code, depth: 0 as const, code: c }, ...kids]
  })
}

// startRows is what the box offers before anything is typed. With single, only codes.
export function startRows(f: Favourites, single: boolean, group: (k: string) => string): Row[] {
  const coded = (name: string, cs: Code[]) => cs.map((c): Row => ({ key: `${name}-${c.code}`, group: group(name), depth: 0, code: c }))
  const earlier = (f.mine?.patient ?? []).flatMap((e: Earlier, i): Row[] => {
    const key = `patient-${i}`
    if (e.diagnosis) return [{ key, group: group('patient'), depth: 0, code: e.diagnosis }]
    const plain = e.code ? { code: e.code, text: e.text ?? '', detail: '', provisional: false } : uncoded(e.text ?? '')
    return plain && !(single && !plain.code) ? [{ key, group: group('patient'), depth: 0, plain }] : []
  })
  return [...coded('favourites', f.favourites), ...coded('recent', f.mine?.recent ?? []), ...earlier]
}

export function useSearch(api: PendingApiClient, text: string, onAnswer: () => void) {
  const [answer, setAnswer] = useState<Answer>({ name: 'none' })
  // A change waits out the debounce and cancels the search before it, so a late answer to an older text is dropped.
  useEffect(() => {
    const q = text.trim()
    if (q === '') return setAnswer({ name: 'none' })
    const abort = new AbortController()
    const ask = async (q: string, limit?: number) => {
      const res = await attempt(api.GET('/terminology/diagnoses', { params: { query: { q, limit } }, signal: abort.signal }))
      return res.ok ? res.data.diagnoses : undefined
    }
    const timer = setTimeout(async () => {
      const codes = await ask(q)
      let near: string[] = []
      if (codes?.length === 0) near = (await Promise.all(nearer(q).map(async (n) => ((await ask(n, 1))?.length ? [n] : [])))).flat()
      if (abort.signal.aborted) return
      setAnswer(codes ? { name: 'found', codes, near } : { name: 'failed' })
      onAnswer()
    }, debounceMs)
    return () => {
      clearTimeout(timer)
      abort.abort()
    }
    // onAnswer only resets the finder's own state.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [api, text])
  return answer
}
