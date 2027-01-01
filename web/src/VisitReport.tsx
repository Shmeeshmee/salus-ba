import { useEffect, useId, useState, type ComponentType } from 'react'
import type { ApiClient } from './api/client'
import type { Bundle, FhirClient } from './api/fhir'
import type { PendingApiClient } from './api/pending'
import { attempt } from './api/result'
import { useT } from './i18n/useT'
import { Alert, Confirm, Notice } from './ui'
import { missingKeys, reportKeys, requiredKeys, useReportDraft, valuesOf, type Diagnosis, type DiagnosisPickerProps, type DraftEvent, type ReportKey, type SaveState, type TextKey } from './visitReport'

type T = ReturnType<typeof useT>

type Props = {
  api: ApiClient
  pending: PendingApiClient
  fhir: FhirClient
  appointmentId: string
  patientId: string
  // Picker is the diagnosis picker of INTERFACES §6; without it the diagnoses are shown, not edited.
  Picker?: ComponentType<DiagnosisPickerProps>
  onFinished: () => void
  saveDelay?: number
}

type Phase =
  | { name: 'finding' }
  | { name: 'start' }
  | { name: 'failed'; message: string }
  | { name: 'open'; draft: DraftEvent }

// VisitReport is the practitioner's report of an in-person visit (SPEC decisions 1 to 5): "Start visit" once the
// patient has arrived, then the report's fields in their fixed order, saved while typing, signed, and the visit
// finished. A visit already started opens its report again, as saved; a signed report is shown read-only.
export function VisitReport({ api, pending, fhir, appointmentId, patientId, Picker, onFinished, saveDelay }: Props) {
  const t = useT()
  const [phase, setPhase] = useState<Phase>({ name: 'finding' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [finished, setFinished] = useState(false)

  async function open(encounter: string) {
    const res = await attempt(pending.POST('/encounters/{id}/visit-report', { params: { path: { id: encounter } } }))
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
        else setPhase({ name: 'start' })
      },
      () => live && setPhase({ name: 'failed', message: t('visitReport.loadFailed') }),
    )
    return () => {
      live = false
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [fhir, pending, appointmentId])

  async function start() {
    setBusy(true)
    setError(undefined)
    const res = await attempt(pending.POST('/clinic/appointments/{id}/visit', { params: { path: { id: appointmentId } } }))
    if (res.ok) await open(res.data.id)
    else setError(t(res.code === 'consent_required' ? 'visitReport.consentRequired' : res.code === 'forbidden' ? 'visitReport.forbidden' : 'visitReport.startFailed'))
    setBusy(false)
  }

  async function finish() {
    setBusy(true)
    setError(undefined)
    const res = await attempt(pending.POST('/clinic/appointments/{id}/visit/finish', { params: { path: { id: appointmentId } } }))
    setBusy(false)
    if (!res.ok) return setError(t('visitReport.finishFailed'))
    setFinished(true)
    onFinished()
  }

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
        </div>
      )}
      {phase.name === 'open' && phase.draft.status !== 'preliminary' && (
        <>
          <SignedReport draft={phase.draft} />
          <Notice message={finished ? t('visitReport.finished') : undefined} />
          {!finished && (
            <div className="actions">
              <button type="button" className="primary" disabled={busy} onClick={finish}>
                {t(busy ? 'visitReport.finishing' : 'visitReport.finish')}
              </button>
            </div>
          )}
        </>
      )}
      {phase.name === 'open' && phase.draft.status === 'preliminary' && (
        <ReportForm
          key={phase.draft.draft_id}
          api={api}
          pending={pending}
          initial={phase.draft}
          patientId={patientId}
          Picker={Picker}
          saveDelay={saveDelay}
          onSigned={(draft) => setPhase({ name: 'open', draft })}
        />
      )}
    </section>
  )
}

type FormProps = {
  api: ApiClient
  pending: PendingApiClient
  initial: DraftEvent
  patientId: string
  Picker?: ComponentType<DiagnosisPickerProps>
  saveDelay?: number
  onSigned: (d: DraftEvent) => void
}

// ReportForm is the open report. A sign needs the required fields, and asks once when the therapy is empty.
function ReportForm({ api, pending, initial, patientId, Picker, saveDelay, onSigned }: FormProps) {
  const t = useT()
  const id = useId()
  const { values, state, change, saveNow, sign } = useReportDraft(api, pending, initial, saveDelay)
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
