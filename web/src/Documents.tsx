import { useEffect, useId, useMemo, useState, type Dispatch } from 'react'
import { newApiClient, type ApiClient } from './api/client'
import { attempt } from './api/result'
import { DiagnosisUnconfirmed, SignRefused, TranscriptionDeclined, type ConsultActions, type ConsultMessage, type DocumentTerms, type DraftEvent, type DraftField, type Template } from './consult'
import { DiagnosisPicker } from './DiagnosisPicker'
import { names, type Diagnosis } from './diagnosis'
import { useLanguage, useT } from './i18n/useT'
import { TermTextLines } from './terminology/Explain'
import { Alert, Confirm } from './ui'
import { fromDiagnosis, ifMatch, toDiagnosis } from './visitReport'

type Props = {
  appointmentId: string
  drafts: DraftEvent[]
  dispatch: Dispatch<ConsultMessage>
  actions: ConsultActions
  onSources: (ids: string[]) => void
  // api is the client of the diagnosis list's routes (the page's own when absent), and patientId the patient whose
  // earlier diagnoses the picker offers (none when absent).
  api?: ApiClient
  patientId?: string
  // saveDelay is how long after the last edit a visit report's draft is saved, in milliseconds.
  saveDelay?: number
}

type Templates = { state: 'loading' } | { state: 'failed' } | { state: 'ready'; list: Template[] }

// Asking is the confirmation on screen: before a sign, or before a regenerate that would replace edits.
type Asking = 'sign' | 'regenerate'

// Documents drafts a clinic document during the call: pick a template, generate it from the transcript, read the
// filled fields with their sources and the flags on what the conversation has not covered, edit, and sign. A
// generation answers with the stored draft, which also comes on the live source (and again on every change); the
// edits stay on this page until it is signed, except a visit report's, saved while typing as the in-person one is. A sign needs every required field filled, and every filled coded field
// (an MKB-10 diagnosis, chosen with the picker) confirmed by the practitioner: a code they chose counts as confirmed, a
// drafted one needs their tick (SAL-19).
export function Documents({ appointmentId, drafts, dispatch, actions, onSources, api: given, patientId = '', saveDelay = 1000 }: Props) {
  const t = useT()
  const { language } = useLanguage()
  const id = useId()
  const [templates, setTemplates] = useState<Templates>({ state: 'loading' })
  const [chosen, setChosen] = useState('')
  // waiting is the template being generated, until the generation answers: an event of its draft meanwhile may
  // be the previous version (a replay), so only the answer ends it.
  const [waiting, setWaiting] = useState<string>()
  // refused are the required fields a sign found empty, by key.
  const [refused, setRefused] = useState<string[]>([])
  // edits are the practitioner's field values by draft, then by field key, so no edit reaches another draft.
  const [edits, setEdits] = useState<Record<string, Record<string, string>>>({})
  // confirmed are the codes the practitioner confirmed, by draft, then by field key: a field is confirmed while its
  // value is the one confirmed, so a code that changes under the tick (a live update) is not.
  const [confirmed, setConfirmed] = useState<Record<string, Record<string, string>>>({})
  // picked are the diagnoses fields' lists (a visit report's) as the practitioner chose them, by draft, then by key.
  const [picked, setPicked] = useState<Record<string, Record<string, Diagnosis[]>>>({})
  // asked are the coded fields of a draft a sign found unconfirmed, blocked here or refused by the server.
  const [asked, setAsked] = useState<{ draft: string; keys: string[] }>()
  const [asking, setAsking] = useState<Asking>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const api = useMemo(() => given ?? newApiClient(), [given])

  useEffect(() => {
    let open = true
    actions.templates(language).then(
      (list) => open && setTemplates({ state: 'ready', list }),
      () => open && setTemplates({ state: 'failed' }),
    )
    return () => {
      open = false
    }
  }, [actions, language])

  // A visit report (a template with a diagnoses field) is saved delay after the last edit: every field edited here,
  // as the draft was last read (If-Match). The saved draft comes back as the page's; the edits stay over it.
  const report =
    templates.state === 'ready' && waiting !== chosen && templates.list.find((x) => x.id === chosen)?.fields.some((f) => f.type === 'diagnoses')
      ? latest(drafts, chosen)
      : undefined
  const reportTexts = report && edits[report.draft_id]
  const reportLists = report && picked[report.draft_id]
  useEffect(() => {
    if (!report || report.status !== 'preliminary' || (!reportTexts && !reportLists)) return
    const timer = setTimeout(() => {
      const fields = [
        ...Object.entries(reportTexts ?? {}).map(([key, value]) => ({ key, value })),
        ...Object.entries(reportLists ?? {}).map(([key, list]) => ({ key, value: '', diagnoses: list.map(fromDiagnosis) })),
      ]
      void attempt(
        api.PATCH('/drafts/{id}', { params: { path: { id: report.draft_id }, header: { 'If-Match': ifMatch(report) } }, body: { fields } }),
      ).then((res) => res.ok && dispatch({ type: 'draft', version: 1, payload: res.data }))
    }, saveDelay)
    return () => clearTimeout(timer)
    // Only an edit saves: the saved draft coming back (a new version) must not save again.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [reportTexts, reportLists])

  if (templates.state === 'loading') return <p className="muted">{t('consultation.live.loadingTemplates')}</p>
  if (templates.state === 'failed') return <p className="muted">{t('consultation.live.templatesFailed')}</p>
  if (templates.list.length === 0) return <p className="muted">{t('consultation.live.noTemplates')}</p>

  const template = templates.list.find((x) => x.id === chosen)
  const current = latest(drafts, chosen)
  const generating = waiting === chosen
  const draft = generating ? undefined : current

  async function generate() {
    if (!template) return
    setAsking(undefined)
    setError(undefined)
    setRefused([])
    setAsked(undefined)
    if (current) {
      setEdits((e) => without(e, current.draft_id))
      setConfirmed((c) => without(c, current.draft_id))
      setPicked((p) => without(p, current.draft_id))
    }
    setWaiting(template.id)
    try {
      const stored = await actions.generate(appointmentId, template.id, template.language)
      dispatch({ type: 'draft', version: 1, payload: stored })
    } catch (e) {
      setError(t(e instanceof TranscriptionDeclined ? 'consultation.live.transcriptionConsentRequired' : 'consultation.live.generateFailed'))
    }
    setWaiting((w) => (w === template.id ? undefined : w))
  }

  async function sign(d: DraftEvent) {
    setBusy(true)
    setError(undefined)
    try {
      const values = d.fields.map((f) =>
        listed.has(f.key)
          ? { key: f.key, value: '', diagnoses: listOf(d, f).map(fromDiagnosis) }
          : coded.has(f.key)
            ? { key: f.key, value: valueOf(d, f), confirmed: confirmed[d.draft_id]?.[f.key] === valueOf(d, f) }
            : { key: f.key, value: valueOf(d, f) },
      )
      const signed = await actions.sign(d, values)
      dispatch({ type: 'draft', version: 1, payload: signed })
      setEdits((e) => without(e, d.draft_id))
      setConfirmed((c) => without(c, d.draft_id))
      setPicked((p) => without(p, d.draft_id))
    } catch (e) {
      if (e instanceof SignRefused) setRefused(e.keys)
      else if (e instanceof DiagnosisUnconfirmed) {
        // The server's word: those codes are unconfirmed, whatever the page thought.
        setConfirmed((c) => ({ ...c, [d.draft_id]: Object.fromEntries(Object.entries(c[d.draft_id] ?? {}).filter(([k]) => !e.keys.includes(k))) }))
        setAsked({ draft: d.draft_id, keys: e.keys })
      }
      else setError(t('consultation.live.signFailed'))
    }
    setBusy(false)
    setAsking(undefined)
  }

  const labels = new Map(template?.fields.map((f) => [f.key, f.label]))
  const own = (draft && edits[draft.draft_id]) ?? {}
  const valueOf = (d: DraftEvent, f: DraftField) => edits[d.draft_id]?.[f.key] ?? f.value
  // listed are the diagnoses fields (a visit report's): the picker's list, never a text, and no confirmation to tick.
  const listed = new Set(template?.fields.filter((f) => f.type === 'diagnoses').map((f) => f.key))
  const ownList = (draft && picked[draft.draft_id]) ?? {}
  const listOf = (d: DraftEvent, f: DraftField) => picked[d.draft_id]?.[f.key] ?? (f.diagnoses ?? []).map(toDiagnosis)
  const blank = (f: DraftField) =>
    listed.has(f.key) ? !(ownList[f.key] ?? (f.diagnoses ?? []).map(toDiagnosis)).some((x) => x.code || x.text.trim()) : (own[f.key] ?? f.value).trim() === ''
  const required = new Set([...(template?.fields.filter((f) => f.required).map((f) => f.key) ?? []), ...refused])
  // unfilled are the required fields of the draft still empty: they block a sign.
  const unfilled = new Set(draft?.fields.filter((f) => required.has(f.key) && blank(f)).map((f) => f.key))
  const shownUnfilled = new Set([...unfilled].filter((k) => refused.includes(k)))
  const askedHere = draft && asked?.draft === draft.draft_id ? asked.keys : []
  // coded are the diagnosis fields: the template's, and any the server named as one (a template changed since).
  const coded = new Set([...(template?.fields.filter((f) => f.type === 'coded').map((f) => f.key) ?? []), ...askedHere.filter((k) => !listed.has(k))])
  const isConfirmed = (f: DraftField) => draft !== undefined && confirmed[draft.draft_id]?.[f.key] === valueOf(draft, f)
  // unconfirmed are the filled coded fields of the draft not confirmed at their value: they block a sign.
  const unconfirmed = new Set(draft?.fields.filter((f) => coded.has(f.key) && !blank(f) && !isConfirmed(f)).map((f) => f.key))
  const shownUnconfirmed = new Set([...unconfirmed].filter((k) => askedHere.includes(k)))

  function ask(a: Asking | undefined) {
    if (a === 'sign' && unfilled.size > 0) {
      setRefused([...unfilled])
      return
    }
    if (a === 'sign' && draft && unconfirmed.size > 0) {
      setAsked({ draft: draft.draft_id, keys: [...unconfirmed] })
      return
    }
    if (a === 'regenerate' && Object.keys(own).length === 0 && Object.keys(ownList).length === 0) return void generate()
    setAsking(a)
  }

  return (
    <div className="documents">
      <div className="documents-pick">
        <label htmlFor={`${id}-template`}>{t('consultation.live.template')}</label>
        <select id={`${id}-template`} value={chosen} onChange={(e) => setChosen(e.target.value)}>
          <option value="">{t('consultation.live.chooseTemplate')}</option>
          {templates.list.map((x) => (
            <option key={x.id} value={x.id}>
              {x.title}
            </option>
          ))}
        </select>
        {!current && !generating && (
          <button type="button" className="primary" disabled={!chosen} onClick={() => void generate()}>
            {t('consultation.live.generate')}
          </button>
        )}
      </div>
      <Alert
        message={
          error ??
          (shownUnfilled.size > 0
            ? t('consultation.live.requiredEmpty', { count: shownUnfilled.size })
            : shownUnconfirmed.size > 0
              ? t('consultation.live.diagnosisUnconfirmed')
              : undefined)
        }
      />
      {generating && (
        <p className="muted" role="status">
          {t('consultation.live.generating')}
        </p>
      )}
      {draft?.status === 'final' && <Signed draft={draft} labels={labels} listed={listed} actions={actions} />}
      {draft && draft.status !== 'final' && (
        <>
          <p className="note">{t('consultation.live.draftNote')}</p>
          {draft.fields.map((f) => (
            <FieldEdit
              key={f.key}
              field={f}
              label={labels.get(f.key) ?? f.key}
              edited={listed.has(f.key) ? (ownList[f.key] ? '' : undefined) : own[f.key]}
              invalid={shownUnfilled.has(f.key) || shownUnconfirmed.has(f.key)}
              code={coded.has(f.key) ? { api, patientId, disabled: busy } : undefined}
              list={
                listed.has(f.key)
                  ? { value: listOf(draft, f), api, patientId, disabled: busy, onChange: (d) => setPicked((p) => ({ ...p, [draft.draft_id]: { ...p[draft.draft_id], [f.key]: d } })) }
                  : undefined
              }
              confirm={
                coded.has(f.key) && !blank(f)
                  ? { checked: isConfirmed(f), onChange: (v) => setConfirmed((c) => withCode(c, draft.draft_id, f.key, v ? valueOf(draft, f) : undefined)) }
                  : undefined
              }
              onEdit={(value) => {
                setEdits((e) => ({ ...e, [draft.draft_id]: { ...e[draft.draft_id], [f.key]: value } }))
                // A code the practitioner chose is theirs: confirmed; an emptied field confirms nothing.
                if (coded.has(f.key)) setConfirmed((c) => withCode(c, draft.draft_id, f.key, value === '' ? undefined : value))
              }}
              onSources={onSources}
            />
          ))}
          <DraftActions
            asking={asking}
            busy={busy}
            empty={draft.fields.filter(blank).length}
            onAsk={ask}
            onSign={() => void sign(draft)}
            onRegenerate={() => void generate()}
          />
        </>
      )}
    </div>
  )
}

// without is edits less one draft's.
function without<T>(edits: Record<string, Record<string, T>>, draftId: string) {
  const rest = { ...edits }
  delete rest[draftId]
  return rest
}

// withCode is confirmed with the draft's field confirmed at value, or not at all (undefined).
function withCode(confirmed: Record<string, Record<string, string>>, draftId: string, key: string, value: string | undefined) {
  const fields = { ...confirmed[draftId] }
  if (value === undefined) delete fields[key]
  else fields[key] = value
  return { ...confirmed, [draftId]: fields }
}

// latest is the template's last draft not entered in error (a loop, as Array.prototype.findLast is missing in
// some browsers the app supports).
function latest(drafts: DraftEvent[], template: string): DraftEvent | undefined {
  for (let i = drafts.length - 1; i >= 0; i--) {
    if (drafts[i].template_id === template && drafts[i].status !== 'entered-in-error') return drafts[i]
  }
  return undefined
}

type ActionsProps = {
  asking?: Asking
  busy: boolean
  empty: number
  onAsk: (a: Asking | undefined) => void
  onSign: () => void
  onRegenerate: () => void
}

// DraftActions are Sign and Regenerate, each confirmed in place: a sign always, a regenerate only when it
// would replace the practitioner's edits (the caller decides).
function DraftActions({ asking, busy, empty, onAsk, onSign, onRegenerate }: ActionsProps) {
  const t = useT()
  if (asking === 'sign') {
    return (
      <Confirm
        question={t('consultation.live.signQuestion')}
        lines={[t('consultation.live.signFinal'), ...(empty > 0 ? [t('consultation.live.signEmpty', { count: empty })] : [])]}
        confirm={t('consultation.live.sign')}
        cancel={t('consultation.live.keepEditing')}
        busy={busy}
        onConfirm={onSign}
        onCancel={() => onAsk(undefined)}
      />
    )
  }
  if (asking === 'regenerate') {
    return (
      <Confirm
        question={t('consultation.live.regenerateQuestion')}
        lines={[t('consultation.live.regenerateReplaces')]}
        confirm={t('consultation.live.regenerate')}
        cancel={t('consultation.live.keepEditing')}
        onConfirm={onRegenerate}
        onCancel={() => onAsk(undefined)}
      />
    )
  }
  return (
    <div className="actions">
      <button type="button" className="primary" onClick={() => onAsk('sign')}>
        {t('consultation.live.sign')}
      </button>
      <button type="button" onClick={() => onAsk('regenerate')}>
        {t('consultation.live.regenerate')}
      </button>
    </div>
  )
}

type FieldProps = {
  field: DraftField
  label: string
  edited?: string
  invalid: boolean
  // code makes the field a coded one (a diagnosis): the picker with one code in place of the text box.
  code?: { api: ApiClient; patientId: string; disabled: boolean }
  // list makes the field a diagnoses one (a visit report's): the picker with any number of diagnoses, the first main.
  list?: { value: Diagnosis[]; api: ApiClient; patientId: string; disabled: boolean; onChange: (d: Diagnosis[]) => void }
  // confirm is the confirmation of a filled coded field (a diagnosis code); absent for any other field.
  confirm?: { checked: boolean; onChange: (checked: boolean) => void }
  onEdit: (value: string) => void
  onSources: (ids: string[]) => void
}

// FieldEdit is one field of the draft. Once the practitioner types in it, its sources and its flag no longer
// describe it, so both go.
// invalid marks a required field a sign found empty, or a diagnosis code it found unconfirmed.
function FieldEdit({ field, label, edited, invalid, code, list, confirm, onEdit, onSources }: FieldProps) {
  const t = useT()
  const id = useId()
  const value = edited ?? field.value
  const sources = edited === undefined ? (field.source_segment_ids ?? []) : []
  const missing = edited === undefined && field.missing
  return (
    <div className={missing ? 'draft-field missing' : 'draft-field'}>
      {code || list ? (
        <div role="group" aria-labelledby={`${id}-label`} aria-invalid={invalid || undefined} aria-describedby={missing ? `${id}-flag` : undefined}>
          <span id={`${id}-label`} className="label">
            {label}
          </span>
          {list ? (
            <DiagnosisPicker value={list.value} onChange={list.onChange} patientId={list.patientId} api={list.api} disabled={list.disabled} max={Number.POSITIVE_INFINITY} />
          ) : (
            code && <CodeEdit value={value} {...code} onEdit={onEdit} />
          )}
        </div>
      ) : (
        <>
          <label htmlFor={id}>{label}</label>
          <textarea
            id={id}
            rows={2}
            value={value}
            aria-invalid={invalid || undefined}
            aria-describedby={missing ? `${id}-flag` : undefined}
            onChange={(e) => onEdit(e.target.value)}
          />
        </>
      )}
      {confirm && (
        <label className="confirm-code">
          <input type="checkbox" checked={confirm.checked} onChange={(e) => confirm.onChange(e.target.checked)} />
          {t('consultation.live.confirmDiagnosis')}
        </label>
      )}
      {missing && (
        <p className="flag" id={`${id}-flag`}>
          {t('consultation.live.missing')}
        </p>
      )}
      {sources.length > 0 && (
        <button type="button" className="quiet" onClick={() => onSources(sources)}>
          {t('consultation.live.sources', { count: sources.length })}
        </button>
      )}
    </div>
  )
}

type CodeProps = { value: string; api: ApiClient; patientId: string; disabled: boolean; onEdit: (code: string) => void }

// CodeEdit is a coded field's one code in the picker (max 1): the code with its name, which the field does not hold,
// so a drafted code's name is looked up in the list; a code the practitioner chooses brings its own. Choosing
// replaces the code, removing it empties the field.
function CodeEdit({ value, api, patientId, disabled, onEdit }: CodeProps) {
  const { language } = useLanguage()
  const code = value.trim()
  const [named, setNamed] = useState<Record<string, string>>({})
  const known = code === '' || code in named
  useEffect(() => {
    if (known) return
    let open = true
    void attempt(api.GET('/terminology/diagnoses', { params: { query: { q: code, limit: 5 } } })).then((res) => {
      const found = res.ok ? res.data.diagnoses.find((c) => c.code === code) : undefined
      // A code the list does not have, or one whose lookup failed, shows alone.
      if (open && (found || res.ok)) setNamed((n) => ({ ...n, [code]: found ? names(found, language).local : '' }))
    })
    return () => {
      open = false
    }
  }, [api, code, known, language])
  return (
    <DiagnosisPicker
      value={code === '' ? [] : [{ code, text: named[code] ?? '', detail: '', provisional: false }]}
      onChange={(d) => {
        const chosen = d[0]?.code ?? ''
        if (d[0]?.code) setNamed((n) => ({ ...n, [chosen]: d[0].text }))
        onEdit(chosen)
      }}
      patientId={patientId}
      api={api}
      disabled={disabled}
      max={1}
    />
  )
}

// Signed is a signed draft, read only, with its explained terms (SAL-13) marked once they are read: an overlay, the
// fields are shown as they were signed. Without the terms (not read yet, or not readable) they are plain text.
function Signed({ draft, labels, listed, actions }: { draft: DraftEvent; labels: Map<string, string>; listed: Set<string>; actions: ConsultActions }) {
  const t = useT()
  const [terms, setTerms] = useState<DocumentTerms>()
  useEffect(() => {
    let open = true
    actions.terms(draft.draft_id).then(
      (got) => open && setTerms(got),
      () => undefined,
    )
    return () => {
      open = false
    }
  }, [actions, draft.draft_id, draft.version_id])
  const lines = new Map(terms?.sections.map((s) => [s.key, s.lines]))
  return (
    <>
      <p className="note signed">{t('consultation.live.signed')}</p>
      <dl className="draft-signed">
        {draft.fields.map((f) => (
          <div key={f.key}>
            <dt>{labels.get(f.key) ?? f.key}</dt>
            <dd>
              {listed.has(f.key) ? (
                <ul className="rows">
                  {(f.diagnoses ?? []).map((d, i) => (
                    <li key={i}>{[d.code, d.text].filter(Boolean).join(' ')}</li>
                  ))}
                </ul>
              ) : (
                <TermTextLines text={f.value} lines={lines.get(f.key)} />
              )}
            </dd>
          </div>
        ))}
      </dl>
    </>
  )
}
