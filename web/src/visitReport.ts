import { useEffect, useRef, useState } from 'react'
import type { ApiClient } from './api/client'
import { attempt } from './api/result'
import type { components } from './api/schema'

export type DraftEvent = components['schemas']['DraftEvent']
type DraftValue = components['schemas']['DraftValue']
type VisitDiagnosis = components['schemas']['VisitDiagnosis']

// Diagnosis is one diagnosis of the report as the picker holds it (INTERFACES §6): a code of the list, or no code and
// a text of its own; the main one first.
export type Diagnosis = { code?: string; text: string; detail: string; provisional: boolean }

// DiagnosisPickerProps are the picker's props (INTERFACES §6), so the report takes the picker of package 1.5.
export type DiagnosisPickerProps = {
  value: Diagnosis[]
  onChange: (d: Diagnosis[]) => void
  patientId: string
  api: ApiClient
  disabled: boolean
  max: number
}

// reportKeys are the report's fields in the order of SPEC decision 2.
export const reportKeys = ['anamnesis', 'status', 'tests', 'diagnoses', 'therapy', 'follow_up', 'note'] as const
export type ReportKey = (typeof reportKeys)[number]
export type TextKey = Exclude<ReportKey, 'diagnoses'>
export const requiredKeys: ReportKey[] = ['anamnesis', 'status', 'diagnoses']

export type Values = { texts: Record<TextKey, string>; diagnoses: Diagnosis[] }

export function toDiagnosis(v: VisitDiagnosis): Diagnosis {
  return { code: v.code || undefined, text: v.text ?? '', detail: v.detail ?? '', provisional: !!v.provisional }
}

export function fromDiagnosis(d: Diagnosis): VisitDiagnosis {
  const out: VisitDiagnosis = {}
  if (d.code) out.code = d.code
  if (d.text.trim()) out.text = d.text
  if (d.detail.trim()) out.detail = d.detail
  if (d.provisional) out.provisional = true
  return out
}

// valuesOf is the draft's values by field; a field the draft lacks is empty.
export function valuesOf(d: DraftEvent): Values {
  const byKey = new Map(d.fields.map((f) => [f.key, f]))
  const texts = Object.fromEntries(reportKeys.filter((k) => k !== 'diagnoses').map((k) => [k, byKey.get(k)?.value ?? ''])) as Record<TextKey, string>
  return { texts, diagnoses: (byKey.get('diagnoses')?.diagnoses ?? []).map(toDiagnosis) }
}

// draftValues are the values of keys as the API takes them: a diagnoses field has an empty value and its diagnoses.
export function draftValues(v: Values, keys: readonly ReportKey[]): DraftValue[] {
  return keys.map((key) => (key === 'diagnoses' ? { key, value: '', diagnoses: v.diagnoses.map(fromDiagnosis) } : { key, value: v.texts[key] }))
}

// missingKeys are the required fields still empty: a diagnosis with neither a code nor a text does not count.
export function missingKeys(v: Values): ReportKey[] {
  return requiredKeys.filter((k) => (k === 'diagnoses' ? !v.diagnoses.some((d) => d.code || d.text.trim()) : v.texts[k].trim() === ''))
}

// merge is the server's values with the fields typed here and not saved yet laid over them.
function merge(server: Values, local: Values, dirty: Set<ReportKey>): Values {
  const texts = { ...server.texts }
  for (const k of dirty) if (k !== 'diagnoses') texts[k] = local.texts[k]
  return { texts, diagnoses: dirty.has('diagnoses') ? local.diagnoses : server.diagnoses }
}

export const ifMatch = (d: DraftEvent) => `W/"${d.version_id ?? 0}"`

export type SaveState = 'saved' | 'unsaved' | 'saving' | 'failed' | 'conflict'

export type SignResult = { ok: true; draft: DraftEvent } | { ok: false; missing?: string[] }

type Shared = { draft: DraftEvent; values: Values; dirty: Set<ReportKey>; conflict: boolean; queue: Promise<void> }

// useReportDraft keeps the report as typed and saves the fields changed, delay after typing stops, when the page is
// hidden and when the report leaves the screen. A save refused as stale (412) reads the report again, keeps what was
// typed here over it, and waits for the practitioner: the next keystroke or saveNow saves on the new version.
export function useReportDraft(api: ApiClient, initial: DraftEvent, delay = 1000) {
  const [draft, setDraft] = useState(initial)
  const [values, setValues] = useState(() => valuesOf(initial))
  const [state, setState] = useState<SaveState>('saved')
  const shared = useRef<Shared>({ draft: initial, values: valuesOf(initial), dirty: new Set(), conflict: false, queue: Promise.resolve() })
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)

  function take(d: DraftEvent) {
    shared.current.draft = d
    setDraft(d)
  }

  async function reopen() {
    const s = shared.current
    const res = await attempt(api.POST('/encounters/{id}/visit-report', { params: { path: { id: s.draft.encounter_id } } }))
    if (!res.ok) return setState('failed')
    s.values = merge(valuesOf(res.data), s.values, s.dirty)
    setValues(s.values)
    take(res.data)
    s.conflict = true
    setState('conflict')
  }

  async function saveOnce(): Promise<void> {
    const s = shared.current
    if (s.dirty.size === 0 || s.conflict || s.draft.status !== 'preliminary') return
    const keys = [...s.dirty]
    s.dirty = new Set()
    setState('saving')
    const res = await attempt(
      api.PATCH('/drafts/{id}', {
        params: { path: { id: s.draft.draft_id }, header: { 'If-Match': ifMatch(s.draft) } },
        body: { fields: draftValues(s.values, keys) },
      }),
    )
    if (res.ok) {
      take(res.data)
      return setState(s.dirty.size > 0 ? 'unsaved' : 'saved')
    }
    for (const k of keys) s.dirty.add(k)
    if (res.response?.status === 412 || res.response?.status === 409) return reopen()
    setState('failed')
  }

  function save(): Promise<void> {
    clearTimeout(timer.current)
    const s = shared.current
    s.queue = s.queue.then(saveOnce, saveOnce)
    return s.queue
  }

  function change(next: Partial<Values['texts']> | { diagnoses: Diagnosis[] }) {
    const s = shared.current
    if ('diagnoses' in next) s.values = { ...s.values, diagnoses: next.diagnoses }
    else s.values = { ...s.values, texts: { ...s.values.texts, ...next } }
    for (const k of Object.keys(next)) s.dirty.add(k as ReportKey)
    s.conflict = false
    setValues(s.values)
    setState('unsaved')
    clearTimeout(timer.current)
    timer.current = setTimeout(() => void save(), delay)
  }

  function saveNow() {
    shared.current.conflict = false
    return save()
  }

  // sign waits for a save on its way, then signs every field as typed here, as the draft was last read. While a stale
  // save waits for the practitioner (a conflict), it signs nothing: saveNow or the next keystroke resolves it first.
  async function sign(): Promise<SignResult> {
    clearTimeout(timer.current)
    const s = shared.current
    await s.queue
    if (s.conflict) return { ok: false }
    const { data, error, response } = await api.POST('/drafts/{id}/sign', {
      params: { path: { id: s.draft.draft_id }, header: { 'If-Match': ifMatch(s.draft) } },
      body: { fields: draftValues(s.values, reportKeys) },
    })
    if (response.ok && data) {
      s.dirty = new Set()
      take(data)
      return { ok: true, draft: data }
    }
    if (response.status === 412) await reopen()
    const missing = response.status === 422 && error && 'keys' in error ? error.keys : undefined
    return { ok: false, missing }
  }

  useEffect(() => {
    const onHide = () => document.visibilityState === 'hidden' && void save()
    document.addEventListener('visibilitychange', onHide)
    return () => {
      document.removeEventListener('visibilitychange', onHide)
      void save()
    }
    // save reads everything it needs from refs: it is the same on every render.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return { draft, values, state, change, saveNow, sign }
}
