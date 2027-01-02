import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { newApiClient } from './api/client'
import { newFhirClient } from './api/fhir'
import { AppointmentDetail } from './AppointmentDetail'
import { renderInLanguage } from './i18n/renderInLanguage'
import { apiError, expectCsrfOnWrites, fakeFetch, fhirJSON, paths, type Route } from './test/fakeFetch'
import { admin, appointment, clinicRoute, patientId, practitioner } from './test/fixtures'
import { visitModeURL } from './visitMode'
import { VisitReport } from './VisitReport'
import { reportKeys, type DiagnosisPickerProps, type DraftEvent } from './visitReport'

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

const appt = 'e1000000-0000-4000-8000-000000000001'
const enc = 'e2000000-0000-4000-8000-000000000001'
const draftId = 'd7000000-0000-4000-8000-000000000001'
const template = 'd8000000-0000-4000-8000-000000000001'

type Field = DraftEvent['fields'][number]

// Synthetic report text: placeholders, not clinical content.
function draft(values: Record<string, string> = {}, patch: Partial<DraftEvent> = {}): DraftEvent {
  const fields: Field[] = reportKeys.map((key) => (key === 'diagnoses' ? { key, value: '', missing: true, diagnoses: [] } : { key, value: values[key] ?? '', missing: !values[key] }))
  return { draft_id: draftId, encounter_id: enc, template_id: template, status: 'preliminary', version_id: 1, fields, ...patch }
}

type SentValue = { key: string; value: string; diagnoses?: Field['diagnoses'] }

function applied(d: DraftEvent, sent: SentValue[]): Field[] {
  return d.fields.map((f) => {
    const v = sent.find((s) => s.key === f.key)
    return v ? { key: f.key, value: v.value, missing: v.value === '' && !v.diagnoses?.length, ...(v.diagnoses ? { diagnoses: v.diagnoses } : {}) } : f
  })
}

// server is the API as far as the report goes: it keeps the draft, refuses a write on an older version (412) and a
// write to a signed report.
function server(start: { encounter?: boolean; stored?: DraftEvent } = {}) {
  const s = { encounter: start.encounter ?? true, current: start.stored ?? draft() }
  const ifMatch = (r: Request) => r.headers.get('If-Match') === `W/"${s.current.version_id}"`
  const routes: Record<string, Route> = {
    'GET /fhir/R4/Encounter': () => fhirJSON({ resourceType: 'Bundle', type: 'searchset', entry: s.encounter ? [{ resource: { resourceType: 'Encounter', id: enc } }] : [] }),
    [`POST /clinic/appointments/${appt}/visit`]: () => {
      s.encounter = true
      return Response.json({ id: enc, appointmentId: appt, class: 'AMB', status: 'in-progress', periodStart: '2026-11-09T08:02:00Z', versionId: 1 })
    },
    [`POST /encounters/${enc}/visit-report`]: () => Response.json(s.current),
    [`PATCH /drafts/${draftId}`]: async (r) => {
      if (s.current.status !== 'preliminary') return apiError(409, 'not_preliminary')
      if (!ifMatch(r)) return apiError(412, 'version_mismatch')
      const { fields } = (await r.json()) as { fields: SentValue[] }
      s.current = { ...s.current, version_id: s.current.version_id! + 1, fields: applied(s.current, fields) }
      return Response.json(s.current)
    },
    [`POST /drafts/${draftId}/sign`]: async (r) => {
      if (!ifMatch(r)) return apiError(412, 'version_mismatch')
      const { fields } = (await r.json()) as { fields: SentValue[] }
      s.current = { ...s.current, status: 'final', version_id: s.current.version_id! + 1, fields: applied(s.current, fields) }
      return Response.json(s.current)
    },
    [`POST /clinic/appointments/${appt}/visit/finish`]: () =>
      Response.json({ id: enc, appointmentId: appt, class: 'AMB', status: 'finished', periodStart: '2026-11-09T08:02:00Z', periodEnd: '2026-11-09T08:25:00Z', versionId: 2 }),
  }
  return { s, routes }
}

// StandIn is a small stand-in for the diagnosis picker of package 1.5, with its props (INTERFACES §6).
function StandIn({ value, onChange, disabled }: DiagnosisPickerProps) {
  return (
    <div>
      <ul>
        {value.map((d) => (
          <li key={d.code ?? d.text}>{d.code ?? d.text}</li>
        ))}
      </ul>
      <button type="button" disabled={disabled} onClick={() => onChange([...value, { code: 'L72.0', text: '', detail: 'Placeholder detail', provisional: false }])}>
        Add stand-in diagnosis
      </button>
    </div>
  )
}

function renderReport(routes: Record<string, Route>, saveDelay?: number, onFinished = () => {}) {
  const fake = fakeFetch(routes)
  const view = renderInLanguage(
    <VisitReport
      api={newApiClient(fake.fetch)}
      fhir={newFhirClient(fake.fetch)}
      appointmentId={appt}
      patientId={patientId}
      Picker={StandIn}
      onFinished={onFinished}
      saveDelay={saveDelay}
    />,
    'en',
  )
  return { ...fake, view }
}

const box = (name: RegExp) => screen.findByRole('textbox', { name })
const type = (el: HTMLElement, value: string) => fireEvent.change(el, { target: { value } })
const status = () => screen.getByRole('status')

describe('VisitReport', () => {
  it('starts an arrived visit and shows the fields in the order of SPEC decision 2', async () => {
    const { routes } = server({ encounter: false })
    const { requests, view } = renderReport(routes)

    fireEvent.click(await screen.findByRole('button', { name: 'Start visit' }))
    await box(/^Anamnesis/)

    const labels = [...view.container.querySelectorAll('label, legend')].map((l) => l.textContent)
    expect(labels).toEqual(['Anamnesis (required)', 'Status (required)', 'Tests', 'Diagnoses (required)', 'Therapy', 'Follow-up', 'Note'])
    expect(paths(requests)).toEqual(['GET /fhir/R4/Encounter', `POST /clinic/appointments/${appt}/visit`, `POST /encounters/${enc}/visit-report`])
    expectCsrfOnWrites(requests)
    expect(status().textContent).toContain('Saved')
  })

  it('saves one second after typing stops, as the draft was read, and shows where it stands', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const { routes } = server()
    const { requests } = renderReport(routes)
    const anamnesis = await box(/^Anamnesis/)

    type(anamnesis, 'Placeholder anamnesis')
    expect(status().textContent).toContain('Not saved yet')
    await act(() => vi.advanceTimersByTimeAsync(900))
    expect(paths(requests)).not.toContain(`PATCH /drafts/${draftId}`)
    await act(() => vi.advanceTimersByTimeAsync(100))
    await waitFor(() => expect(status().textContent).toContain('Saved'))

    const patch = requests.filter((r) => r.method === 'PATCH')
    expect(patch).toHaveLength(1)
    expect(patch[0].headers.get('If-Match')).toBe('W/"1"')
    expect(await patch[0].json()).toEqual({ fields: [{ key: 'anamnesis', value: 'Placeholder anamnesis' }] })
  })

  it('keeps the text over a reload: leaving the page saves it, and the report opens as saved', async () => {
    const { s, routes } = server()
    const first = renderReport(routes)
    type(await box(/^Status/), 'Placeholder status')
    first.view.unmount()
    await waitFor(() => expect(s.current.version_id).toBe(2))

    renderReport(routes)
    expect(((await box(/^Status/)) as HTMLTextAreaElement).value).toBe('Placeholder status')
  })

  it('loses nothing when a save is refused as stale: the typed text stays and saves on the newer version', async () => {
    const { s, routes } = server()
    const { requests } = renderReport(routes, 10)
    const anamnesis = await box(/^Anamnesis/)
    // Another window saves the status meanwhile.
    s.current = draft({ status: 'Placeholder status from elsewhere' }, { version_id: 2 })

    type(anamnesis, 'Placeholder anamnesis typed here')
    await waitFor(() => expect(status().textContent).toContain('The report was changed elsewhere'))
    expect((anamnesis as HTMLTextAreaElement).value).toBe('Placeholder anamnesis typed here')
    expect(((await box(/^Status/)) as HTMLTextAreaElement).value).toBe('Placeholder status from elsewhere')

    fireEvent.click(screen.getByRole('button', { name: 'Save my text' }))
    await waitFor(() => expect(status().textContent).toContain('Saved'))
    const last = requests.filter((r) => r.method === 'PATCH').at(-1)!
    expect(last.headers.get('If-Match')).toBe('W/"2"')
    expect(s.current.fields.find((f) => f.key === 'anamnesis')?.value).toBe('Placeholder anamnesis typed here')
    expect(s.current.fields.find((f) => f.key === 'status')?.value).toBe('Placeholder status from elsewhere')
  })

  it('does not sign over a stale-version conflict until the practitioner saves their text', async () => {
    const withDiagnosis = (d: DraftEvent): DraftEvent => ({
      ...d,
      fields: d.fields.map((f) => (f.key === 'diagnoses' ? { ...f, missing: false, diagnoses: [{ code: 'L72.0' }] } : f)),
    })
    const { s, routes } = server({ stored: withDiagnosis(draft({ status: 'Placeholder status' })) })
    const { requests } = renderReport(routes, 10)
    const anamnesis = await box(/^Anamnesis/)
    // Another window saves the status meanwhile.
    s.current = { ...withDiagnosis(draft({ status: 'Placeholder status from elsewhere' })), version_id: 2 }

    type(anamnesis, 'Placeholder anamnesis typed here')
    await waitFor(() => expect(status().textContent).toContain('The report was changed elsewhere'))
    fireEvent.click(screen.getByRole('button', { name: 'Sign report' }))
    fireEvent.click(within(await screen.findByRole('alertdialog', { name: 'Sign without therapy?' })).getByRole('button', { name: 'Sign without therapy' }))
    expect(await screen.findByText('The report could not be signed.')).toBeTruthy()
    expect(paths(requests)).not.toContain(`POST /drafts/${draftId}/sign`)
    expect(s.current.status).toBe('preliminary')

    fireEvent.click(screen.getByRole('button', { name: 'Save my text' }))
    await waitFor(() => expect(status().textContent).toContain('Saved'))
    fireEvent.click(screen.getByRole('button', { name: 'Sign report' }))
    fireEvent.click(within(await screen.findByRole('alertdialog', { name: 'Sign without therapy?' })).getByRole('button', { name: 'Sign without therapy' }))
    expect(await screen.findByText('Signed. A signed report cannot be changed.')).toBeTruthy()
  })

  it('refuses to sign while a required field is empty, and says which', async () => {
    const { routes } = server()
    const { requests } = renderReport(routes)
    fireEvent.click(await screen.findByRole('button', { name: 'Sign report' }))

    expect(screen.getAllByText('Fill this in before signing.')).toHaveLength(2)
    expect(screen.getByText('Add at least one diagnosis before signing.')).toBeTruthy()
    expect(paths(requests)).not.toContain(`POST /drafts/${draftId}/sign`)
  })

  it('signs, asking once when the therapy is empty, then shows the report read-only and finishes the visit', async () => {
    const { routes } = server()
    const onFinished = vi.fn()
    const { requests } = renderReport(routes, 10, onFinished)
    type(await box(/^Anamnesis/), 'Placeholder anamnesis')
    type(await box(/^Status/), 'Placeholder status')
    fireEvent.click(screen.getByRole('button', { name: 'Add stand-in diagnosis' }))

    fireEvent.click(screen.getByRole('button', { name: 'Sign report' }))
    const question = await screen.findByRole('alertdialog', { name: 'Sign without therapy?' })
    expect(paths(requests)).not.toContain(`POST /drafts/${draftId}/sign`)
    fireEvent.click(within(question).getByRole('button', { name: 'Sign without therapy' }))

    expect(await screen.findByText('Signed. A signed report cannot be changed.')).toBeTruthy()
    expect(screen.queryAllByRole('textbox')).toHaveLength(0)
    const sign = requests.find((r) => r.url.endsWith('/sign'))!
    const body = (await sign.json()) as { fields: SentValue[] }
    expect(body.fields.map((f) => f.key)).toEqual([...reportKeys])
    expect(body.fields.find((f) => f.key === 'diagnoses')).toEqual({ key: 'diagnoses', value: '', diagnoses: [{ code: 'L72.0', detail: 'Placeholder detail' }] })
    expect(body.fields.find((f) => f.key === 'anamnesis')?.value).toBe('Placeholder anamnesis')

    fireEvent.click(screen.getByRole('button', { name: 'Finish visit' }))
    expect(await screen.findByText('The visit is finished.')).toBeTruthy()
    expect(onFinished).toHaveBeenCalledOnce()
    expect(screen.queryByRole('button', { name: 'Finish visit' })).toBeNull()
    expectCsrfOnWrites(requests)
  })

  it('shows a signed report read-only, with nothing to type or sign', async () => {
    const signed = draft({ anamnesis: 'Placeholder signed anamnesis' }, { status: 'final', version_id: 4 })
    signed.fields = signed.fields.map((f) => (f.key === 'diagnoses' ? { ...f, missing: false, diagnoses: [{ code: 'L72.0', provisional: true }] } : f))
    const { routes } = server({ stored: signed })
    renderReport(routes)

    expect(await screen.findByText('Placeholder signed anamnesis')).toBeTruthy()
    expect(screen.getByText('Suspected', { exact: false })).toBeTruthy()
    expect(screen.queryAllByRole('textbox')).toHaveLength(0)
    expect(screen.queryByRole('button', { name: 'Sign report' })).toBeNull()
  })
})

describe('AppointmentDetail with a visit report', () => {
  const inPerson = (status: 'arrived' | 'booked') => ({
    ...appointment(appt, '2026-11-09T08:00:00Z', '2026-11-09T08:30:00Z', { status }, 'Ada Example'),
    extension: [{ url: visitModeURL, valueCode: 'in-person' }],
  })

  function renderDetail(account: typeof practitioner, status: 'arrived' | 'booked') {
    const { routes } = server({ encounter: false })
    const fake = fakeFetch({
      ...clinicRoute,
      ...routes,
      [`GET /fhir/R4/Appointment/${appt}`]: () => fhirJSON(inPerson(status)),
      [`GET /fhir/R4/Patient/${patientId}`]: () => apiError(404, 'not_found'),
      [`GET /appointments/${appt}/consultation`]: () => apiError(404, 'not_found'),
      'GET /fhir/R4/QuestionnaireResponse': () => fhirJSON({ resourceType: 'Bundle', type: 'searchset' }),
      'GET /clinic/noshow-flags': () => Response.json({ flags: [] }),
      'GET /clinic/receipts': () => Response.json([]),
      [`GET /clinic/appointments/${appt}/diagnostic-reports`]: () => Response.json([]),
    })
    renderInLanguage(
      <AppointmentDetail
        api={newApiClient(fake.fetch)}
        fhir={newFhirClient(fake.fetch)}
        account={account}
        id={appt}
        now={() => new Date('2026-11-09T08:05:00Z')}
      />,
      'en',
    )
  }

  it("offers the visit's practitioner to start an arrived in-person visit", async () => {
    renderDetail(practitioner, 'arrived')
    expect(await screen.findByRole('button', { name: 'Start visit' })).toBeTruthy()
  })

  it('offers no report before the patient has arrived, nor to the admin', async () => {
    renderDetail(practitioner, 'booked')
    await screen.findByRole('heading', { level: 1 })
    expect(screen.queryByRole('region', { name: 'Visit report' })).toBeNull()
    cleanup()
    renderDetail(admin, 'arrived')
    await screen.findByRole('heading', { level: 1 })
    expect(screen.queryByRole('region', { name: 'Visit report' })).toBeNull()
  })
})
