import { useEffect, useId, useRef, useState, type ComponentType, type KeyboardEvent } from 'react'
import type { ApiClient } from './api/client'
import type { Bundle, FhirClient } from './api/fhir'
import { attempt } from './api/result'
import type { components } from './api/schema'
import { useT } from './i18n/useT'
import { Alert, Confirm, Notice } from './ui'
import { missingKeys, reportKeys, requiredKeys, useReportDraft, valuesOf, type Diagnosis, type DiagnosisPickerProps, type DraftEvent, type ReportKey, type SaveState, type TextKey } from './visitReport'

type T = ReturnType<typeof useT>
type Outcome = components['schemas']['VisitOutcome']
type Reason = NonNullable<Outcome['closedReason']>

type Props = {
  api: ApiClient
  fhir: FhirClient
  appointmentId: string
  patientId: string
  // Picker is the diagnosis picker of INTERFACES §6; without it the diagnoses are shown, not edited.
  Picker?: ComponentType<DiagnosisPickerProps>
  // ended: the appointment is already fulfilled, so a visit not found is not started here (nothing is shown).
  ended?: boolean
  // onFinished follows a finish and a close: both mark the appointment fulfilled.
  onFinished: () => void
  onNoShow: () => void
  saveDelay?: number
}

type Phase =
  | { name: 'finding' }
  | { name: 'start' }
  | { name: 'none' }
  | { name: 'failed'; message: string }
  | { name: 'open'; draft: DraftEvent }

// VisitReport is the practitioner's report of an in-person visit (visit-record SPEC decisions 1 to 5, visit-close
// SPEC): "Start visit" once the patient has arrived, or "Did not come" for a no-show; then the report's fields in
// their fixed order, saved while typing, signed, and the visit finished, which needs the signed report. Without one
// the visit is closed with a reason; its report stays open to write and sign after, and the reason stays on show. A
// visit already started opens its report again, as saved; a signed report is shown read-only.
export function VisitReport({ api, fhir, appointmentId, patientId, Picker, ended = false, onFinished, onNoShow, saveDelay }: Props) {
  const t = useT()
  const [phase, setPhase] = useState<Phase>({ name: 'finding' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [outcome, setOutcome] = useState<Outcome>()
  const [done, setDone] = useState<'finished' | 'closed'>()
  const [closing, setClosing] = useState(false)

  async function open(encounter: string) {
    const [res, read] = await Promise.all([
      attempt(api.POST('/encounters/{id}/visit-report', { params: { path: { id: encounter } } })),
      attempt(api.GET('/clinic/appointments/{id}/visit', { params: { path: { id: appointmentId } } })),
    ])
    if (read.ok) setOutcome(read.data)
    if (res.ok) setPhase({ name: 'open', draft: res.data })
    else setPhase({ name: 'failed', message: t(res.response?.status === 403 ? 'visitReport.forbidden' : 'visitReport.loadFailed') })
  }

  useEffect(() => {
    let live = true
    fhir.get<Bundle<{ id: string }>>(`Encounter?appointment=${encodeURIComponent(appointmentId)}`).then(
      (b) => {
        if (!live) return
        const id = b.entry?.[0]?.resource.id
        if (id) void open(id)
        else setPhase(ended ? { name: 'none' } : { name: 'start' })
      },
      () => live && setPhase({ name: 'failed', message: t('visitReport.loadFailed') }),
    )
    return () => {
      live = false
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [fhir, api, appointmentId])

  async function start() {
    setBusy(true)
    setError(undefined)
    const res = await attempt(api.POST('/clinic/appointments/{id}/visit', { params: { path: { id: appointmentId } } }))
    if (res.ok) await open(res.data.id)
    else setError(t(res.code === 'consent_required' ? 'visitReport.consentRequired' : res.code === 'forbidden' ? 'visitReport.forbidden' : 'visitReport.startFailed'))
    setBusy(false)
  }

  async function finish() {
    setBusy(true)
    setError(undefined)
    const res = await attempt(api.POST('/clinic/appointments/{id}/visit/finish', { params: { path: { id: appointmentId } } }))
    setBusy(false)
    if (!res.ok) return setError(t(finishMessages[res.code ?? ''] ?? 'visitReport.finishFailed'))
    setOutcome((o) => ({ ...o, reportSigned: true, status: 'finished' }))
    setDone('finished')
    onFinished()
  }

  async function noShow() {
    setBusy(true)
    setError(undefined)
    const res = await attempt(api.POST('/appointments/{id}/status', { params: { path: { id: appointmentId } }, body: { status: 'noshow' } }))
    setBusy(false)
    if (res.ok) return onNoShow()
    setError(t(noShowMessages[res.code ?? ''] ?? 'visitReport.noShowFailed'))
  }

  function closed(reason: Reason, note?: string) {
    setClosing(false)
    setOutcome((o) => ({ reportSigned: o?.reportSigned ?? false, status: 'finished', closedReason: reason, closedNote: note }))
    setDone('closed')
    onFinished()
  }

  if (phase.name === 'none') return null
  const signed = phase.name === 'open' && phase.draft.status !== 'preliminary'
  const over = done !== undefined || (outcome ? outcome.status === 'finished' : ended)
  return (
    <section className="visit-report" aria-label={t('visitReport.title')}>
      <h2>{t('visitReport.title')}</h2>
      <Alert message={error} />
      {phase.name === 'finding' && <p className="muted">{t('visitReport.loading')}</p>}
      {phase.name === 'failed' && <Alert message={phase.message} />}
      {phase.name === 'start' && (
        <div className="actions">
          <button type="button" className="primary" disabled={busy} onClick={start}>
            {t(busy ? 'visitReport.starting' : 'visitReport.start')}
          </button>
          <button type="button" disabled={busy} onClick={noShow}>
            {t('visitReport.didNotCome')}
          </button>
        </div>
      )}
      <Notice message={done ? t(`visitReport.${done}`) : undefined} />
      {phase.name === 'open' && <ClosedReason outcome={outcome} />}
      {phase.name === 'open' && signed && <SignedReport draft={phase.draft} />}
      {phase.name === 'open' && !signed && (
        <ReportForm
          key={phase.draft.draft_id}
          api={api}
          initial={phase.draft}
          patientId={patientId}
          Picker={Picker}
          saveDelay={saveDelay}
          onSigned={(draft) => setPhase({ name: 'open', draft })}
        />
      )}
      {phase.name === 'open' && !over && !closing && <VisitEnd signed={signed} busy={busy} onFinish={finish} onClose={() => setClosing(true)} />}
      {phase.name === 'open' && !over && closing && <CloseDialog api={api} appointmentId={appointmentId} onClosed={closed} onCancel={() => setClosing(false)} />}
    </section>
  )
}

// The messages of the API's refusals by code. report_required, invalid_reason and visit_started are not in the
// generated client's list of codes yet, so they are looked up by their text.
const finishMessages: Record<string, string> = { report_required: 'visitReport.reportRequired' }
const closeMessages: Record<string, string> = { invalid_reason: 'visitReport.close.invalid', forbidden: 'visitReport.forbidden' }
const noShowMessages: Record<string, string> = {
  appointment_not_started: 'visitReport.noShowTooEarly',
  visit_started: 'visitReport.visitStarted',
  forbidden: 'visitReport.forbidden',
}

// VisitEnd ends a visit still in progress: "Finish visit" once its report is signed, off until then with the line
// that says why; "Close without a report" is the quieter way out (visit-close SPEC decisions 1 and 2).
function VisitEnd({ signed, busy, onFinish, onClose }: { signed: boolean; busy: boolean; onFinish: () => void; onClose: () => void }) {
  const t = useT()
  const id = useId()
  return (
    <div className="visit-end">
      <div className="actions">
        <button type="button" className="primary" disabled={busy || !signed} aria-describedby={signed ? undefined : id} onClick={onFinish}>
          {t(busy ? 'visitReport.finishing' : 'visitReport.finish')}
        </button>
        {!signed && (
          <button type="button" className="quiet" disabled={busy} onClick={onClose}>
            {t('visitReport.close.open')}
          </button>
        )}
      </div>
      {!signed && (
        <p className="hint" id={id}>
          {t('visitReport.finishNeedsReport')}
        </p>
      )}
    </div>
  )
}

const maxNote = 200

type CloseProps = { api: ApiClient; appointmentId: string; onClosed: (reason: Reason, note?: string) => void; onCancel: () => void }

// CloseDialog asks for the reason a visit is closed without its signed report: the patient left, or another reason
// in 1 to 200 characters. It is a small dialog in place; Escape or Cancel closes it, and a refusal stays inside it.
function CloseDialog({ api, appointmentId, onClosed, onCancel }: CloseProps) {
  const t = useT()
  const id = useId()
  const first = useRef<HTMLInputElement>(null)
  const [reason, setReason] = useState<Reason>('patient_left')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  useEffect(() => first.current?.focus(), [])
  const ready = reason === 'patient_left' || note.trim() !== ''

  async function submit() {
    setBusy(true)
    setError(undefined)
    const body = reason === 'other' ? { reason, note: note.trim() } : { reason }
    const res = await attempt(api.POST('/clinic/appointments/{id}/visit/close', { params: { path: { id: appointmentId } }, body }))
    setBusy(false)
    if (res.ok) return onClosed(reason, body.note)
    setError(t(closeMessages[res.code ?? ''] ?? 'visitReport.close.failed'))
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === 'Escape' && !busy) onCancel()
  }

  return (
    <div className="confirm close-visit" role="dialog" aria-labelledby={`${id}-q`} onKeyDown={onKeyDown}>
      <p className="strong" id={`${id}-q`}>
        {t('visitReport.close.title')}
      </p>
      <fieldset className="choice">
        <legend>{t('visitReport.close.reason')}</legend>
        {(['patient_left', 'other'] as const).map((r) => (
          <label key={r}>
            <input ref={r === 'patient_left' ? first : undefined} type="radio" name={`${id}-reason`} checked={reason === r} disabled={busy} onChange={() => setReason(r)} />
            {t(`visitReport.reason.${r}`)}
          </label>
        ))}
      </fieldset>
      {reason === 'other' && (
        <div className="field">
          <label htmlFor={`${id}-note`}>{t('visitReport.close.note')}</label>
          <textarea id={`${id}-note`} rows={2} maxLength={maxNote} value={note} disabled={busy} aria-describedby={`${id}-hint`} onChange={(e) => setNote(e.target.value)} />
          <p className="hint" id={`${id}-hint`}>
            {t('visitReport.close.noteHint', { max: maxNote })}
          </p>
        </div>
      )}
      <Alert message={error} />
      <div className="actions">
        <button type="button" className="primary" disabled={busy || !ready} onClick={() => void submit()}>
          {t(busy ? 'visitReport.close.closing' : 'visitReport.close.confirm')}
        </button>
        <button type="button" disabled={busy} onClick={onCancel}>
          {t('visitReport.close.cancel')}
        </button>
      </div>
    </div>
  )
}

// ClosedReason says why the visit was closed without its signed report, to its practitioner and the clinic's
// administrator only (visit-close SPEC decision 4); nothing for a visit finished with its report.
function ClosedReason({ outcome }: { outcome?: Outcome }) {
  const t = useT()
  if (!outcome?.closedReason) return null
  return (
    <p className="closed-reason">
      {outcome.closedReason === 'other' ? t('visitReport.closedOther', { note: outcome.closedNote ?? '' }) : t('visitReport.closedPatientLeft')}
    </p>
  )
}

// VisitOutcome is the clinic administrator's view of an in-person visit (GET /clinic/appointments/{id}/visit): its
// state, the reason it was closed without a report, and whether the report is signed; nothing of the report.
// Nothing before the visit was started or when it cannot be read.
export function VisitOutcome({ api, appointmentId }: { api: ApiClient; appointmentId: string }) {
  const t = useT()
  const [outcome, setOutcome] = useState<Outcome>()
  useEffect(() => {
    let live = true
    void attempt(api.GET('/clinic/appointments/{id}/visit', { params: { path: { id: appointmentId } } })).then((res) => {
      if (live && res.ok) setOutcome(res.data)
    })
    return () => {
      live = false
    }
  }, [api, appointmentId])
  if (!outcome) return null
  return (
    <section className="visit-outcome" aria-label={t('visitReport.outcome.title')}>
      <h2>{t('visitReport.outcome.title')}</h2>
      <p>{t(outcomeLine(outcome))}</p>
      <ClosedReason outcome={outcome} />
      {outcome.closedReason && <p className="muted">{t(outcome.reportSigned ? 'visitReport.outcome.signedAfter' : 'visitReport.outcome.notSigned')}</p>}
    </section>
  )
}

function outcomeLine(o: Outcome): string {
  if (o.status === 'in-progress') return 'visitReport.outcome.inProgress'
  return o.closedReason ? 'visitReport.outcome.closed' : 'visitReport.outcome.finished'
}

type FormProps = {
  api: ApiClient
  initial: DraftEvent
  patientId: string
  Picker?: ComponentType<DiagnosisPickerProps>
  saveDelay?: number
  onSigned: (d: DraftEvent) => void
}

// ReportForm is the open report. A sign needs the required fields, and asks once when the therapy is empty.
function ReportForm({ api, initial, patientId, Picker, saveDelay, onSigned }: FormProps) {
  const t = useT()
  const id = useId()
  const { values, state, change, saveNow, sign } = useReportDraft(api, initial, saveDelay)
  const [missing, setMissing] = useState<string[]>([])
  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  async function doSign() {
    setAsking(false)
    setBusy(true)
    setError(undefined)
    const res = await sign()
    setBusy(false)
    if (res.ok) return onSigned(res.draft)
    if (res.missing) setMissing(res.missing)
    else setError(t('visitReport.signFailed'))
  }

  function askSign() {
    const empty = missingKeys(values)
    setMissing(empty)
    if (empty.length > 0) return
    if (values.texts.therapy.trim() === '') return setAsking(true)
    void doSign()
  }

  const shownMissing = new Set(missing.filter((k) => missingKeys(values).includes(k as ReportKey)))
  return (
    <div className="report-form">
      <SaveStatus state={state} onSave={() => void saveNow()} />
      {reportKeys.map((key) =>
        key === 'diagnoses' ? (
          <fieldset key={key} className="field draft-field" aria-describedby={shownMissing.has(key) ? `${id}-${key}-missing` : undefined}>
            <legend>{label(t, key)}</legend>
            {Picker ? (
              <Picker value={values.diagnoses} onChange={(diagnoses) => change({ diagnoses })} patientId={patientId} api={api} disabled={busy} max={Number.POSITIVE_INFINITY} />
            ) : (
              <DiagnosisList diagnoses={values.diagnoses} />
            )}
            {shownMissing.has(key) && <p className="hint alert" id={`${id}-${key}-missing`}>{t('visitReport.diagnosesMissing')}</p>}
          </fieldset>
        ) : (
          <div key={key} className={`field draft-field${shownMissing.has(key) ? ' missing' : ''}`}>
            <label htmlFor={`${id}-${key}`}>{label(t, key)}</label>
            <textarea
              id={`${id}-${key}`}
              rows={key === 'note' || key === 'follow_up' ? 2 : 4}
              value={values.texts[key]}
              aria-required={requiredKeys.includes(key) || undefined}
              aria-invalid={shownMissing.has(key) || undefined}
              aria-describedby={shownMissing.has(key) ? `${id}-${key}-missing` : undefined}
              disabled={busy}
              onChange={(e) => change({ [key]: e.target.value })}
            />
            {shownMissing.has(key) && <p className="hint alert" id={`${id}-${key}-missing`}>{t('visitReport.fieldMissing')}</p>}
          </div>
        ),
      )}
      <Alert message={error} />
      {asking ? (
        <Confirm
          question={t('visitReport.therapyQuestion')}
          lines={[t('visitReport.therapyLine')]}
          confirm={t('visitReport.signWithoutTherapy')}
          cancel={t('visitReport.addTherapy')}
          busy={busy}
          onConfirm={() => void doSign()}
          onCancel={() => setAsking(false)}
        />
      ) : (
        <div className="actions">
          <button type="button" className="primary" disabled={busy} onClick={askSign}>
            {t(busy ? 'visitReport.signing' : 'visitReport.sign')}
          </button>
        </div>
      )}
    </div>
  )
}

function label(t: T, key: ReportKey): string {
  const text = t(`visitReport.field.${key}`)
  return requiredKeys.includes(key) ? t('visitReport.requiredLabel', { label: text }) : text
}

// SaveStatus says where the typed text stands; a save refused as stale offers to save what is on the screen.
function SaveStatus({ state, onSave }: { state: SaveState; onSave: () => void }) {
  const t = useT()
  return (
    <div className="save-status">
      <p className={state === 'failed' || state === 'conflict' ? 'alert' : 'muted'} role="status">
        {t(`visitReport.state.${state}`)}
      </p>
      {state === 'conflict' && (
        <div className="actions">
          <button type="button" onClick={onSave}>
            {t('visitReport.saveMine')}
          </button>
        </div>
      )}
    </div>
  )
}

// SignedReport is a signed report, read-only: a signed report never changes (SPEC decision 5).
function SignedReport({ draft }: { draft: DraftEvent }) {
  const t = useT()
  const values = valuesOf(draft)
  return (
    <div className="signed-report">
      <p className="muted">{t('visitReport.signed')}</p>
      <dl>
        {reportKeys.map((key) => (
          <div key={key}>
            <dt>{t(`visitReport.field.${key}`)}</dt>
            <dd>{key === 'diagnoses' ? <DiagnosisList diagnoses={values.diagnoses} /> : values.texts[key as TextKey] || t('visitReport.empty')}</dd>
          </div>
        ))}
      </dl>
    </div>
  )
}

// DiagnosisList shows diagnoses in order, the main one first, each marked when suspected.
function DiagnosisList({ diagnoses }: { diagnoses: Diagnosis[] }) {
  const t = useT()
  if (diagnoses.length === 0) return <p className="muted">{t('visitReport.noDiagnoses')}</p>
  return (
    <ol className="diagnosis-list">
      {diagnoses.map((d, i) => (
        <li key={`${i}-${d.code ?? d.text}`}>
          {i === 0 && diagnoses.length > 1 && <span className="tag">{t('visitReport.main')}</span>} {[d.code, d.text].filter(Boolean).join(' ')}
          {d.provisional && <span className="tag"> {t('visitReport.provisional')}</span>}
          {d.detail && <span className="muted"> {d.detail}</span>}
        </li>
      ))}
    </ol>
  )
}
