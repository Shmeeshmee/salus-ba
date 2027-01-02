import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { ConsultSide } from './ConsultPanels'
import { Documents } from './Documents'
import type { Code } from './diagnosis'
import { useConsult, type DraftEvent, type Template } from './consult'
import { renderInLanguage } from './i18n/renderInLanguage'
import { newApiClient, type ApiClient } from './api/client'
import { newFhirClient } from './api/fhir'
import { allergiesOf, type PatientEntries } from './entries'
import { consultSocket } from './live'
import { allergyBundle, ownAllergy } from './test/entries'
import { draft, fakeActions, fakeLive, segment, templates } from './test/fakeConsult'
import { fakeFetch, fhirJSON } from './test/fakeFetch'
import { ExplanationsProvider } from './terminology/Explain'
import type { Explanation } from './terminology/terms'

afterEach(cleanup)

const id = 'e1000000-0000-4000-8000-000000000001'
const summary = templates[0]

let scrolled: Element[]
const scrollIntoView = Element.prototype.scrollIntoView
afterEach(() => {
  Element.prototype.scrollIntoView = scrollIntoView
})
beforeEach(() => {
  scrolled = []
  Element.prototype.scrollIntoView = function (this: Element) {
    scrolled.push(this)
  }
})

type Fake = ReturnType<typeof fakeLive>

function Side({ fake, actions }: { fake: Fake; actions: ReturnType<typeof fakeActions>['actions'] }) {
  const [state, dispatch] = useConsult(fake.live, id, true)
  return <ConsultSide appointmentId={id} state={state} dispatch={dispatch} actions={actions} zone="Europe/Sarajevo" />
}

// openDocuments renders the side panel on the Documents tab.
function openDocuments(options: Parameters<typeof fakeActions>[0] = {}, explanations: Explanation[] = []) {
  const fake = fakeLive()
  const acts = fakeActions(options)
  const api = newApiClient(fakeFetch({ 'GET /terminology/explanations': () => Response.json({ explanations }) }).fetch)
  renderInLanguage(
    <ExplanationsProvider api={api}>
      <Side fake={fake} actions={acts.actions} />
    </ExplanationsProvider>,
    'en',
  )
  fireEvent.click(screen.getByRole('tab', { name: 'Documents' }))
  return {
    ...fake,
    ...acts,
    emit: (...m: Parameters<Fake['emit']>) => act(() => fake.emit(...m)),
    answer: (...d: Parameters<typeof acts.answer>) => act(async () => void acts.answer(...d)),
  }
}

// generated picks the visit summary, generates it and answers with its stored draft.
async function generated(options: Parameters<typeof fakeActions>[0] = {}, explanations: Explanation[] = []) {
  const docs = openDocuments(options, explanations)
  fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: summary.id } })
  fireEvent.click(screen.getByRole('button', { name: 'Generate' }))
  await screen.findByText('Generating the draft from the transcript…')
  await docs.answer(draft())
  await screen.findByRole('textbox', { name: 'Placeholder reason' })
  return docs
}

const redraft = (version: number, plan: string) =>
  draft({ version_id: version, fields: [{ key: 'reason', value: 'Placeholder new reason', missing: false, source_segment_ids: ['s'] }, { key: 'plan', value: plan, missing: false, source_segment_ids: ['s'] }] })

const field = (name: string) => screen.getByRole('textbox', { name }) as HTMLTextAreaElement

describe('Documents: templates', () => {
  it("offers the clinic's templates in the UI language, and Generate once one is chosen", async () => {
    const { languages } = openDocuments()

    expect(screen.getByText('Loading the templates…')).toBeTruthy()
    const select = (await screen.findByRole('combobox', { name: 'Template' })) as HTMLSelectElement
    expect([...select.options].map((o) => o.textContent)).toEqual(['Choose a template', 'Placeholder visit summary', 'Placeholder referral'])
    expect((screen.getByRole('button', { name: 'Generate' }) as HTMLButtonElement).disabled).toBe(true)
    fireEvent.change(select, { target: { value: summary.id } })
    expect((screen.getByRole('button', { name: 'Generate' }) as HTMLButtonElement).disabled).toBe(false)
    expect(languages).toEqual(['en'])
  })

  it('says when the clinic has none', async () => {
    openDocuments({ templates: [] })
    expect(await screen.findByText('This clinic has no document templates yet.')).toBeTruthy()
  })

  it('says when they cannot be loaded', async () => {
    openDocuments({ templates: 'fail' })
    expect(await screen.findByText('The templates could not be loaded. Try again later.')).toBeTruthy()
  })
})

describe('Documents: the draft', () => {
  it('generates the chosen template for this appointment in its language and shows its fields once stored', async () => {
    const { generated: calls } = await generated()

    expect(calls).toEqual([[id, summary.id, 'en']])
    expect(screen.queryByText('Generating the draft from the transcript…')).toBeNull()
    expect(screen.getByText('Drafted from the transcript. Check every field before you sign.')).toBeTruthy()
    expect(field('Placeholder reason').value).toBe('Placeholder reason for the visit')
    expect(field('Placeholder plan').value).toBe('')
  })

  it('flags a field the conversation has not covered yet', async () => {
    await generated()

    const plan = field('Placeholder plan')
    const flag = document.getElementById(plan.getAttribute('aria-describedby') ?? '')
    expect(flag?.textContent).toBe('Not covered in the conversation yet')
    expect(field('Placeholder reason').getAttribute('aria-describedby')).toBeNull()
  })

  it("shows a field's source lines in the transcript", async () => {
    const { emit } = await generated()
    emit(segment({ segment_id: 'a1000000-0000-4000-8000-000000000001', original: 'Placeholder cited line' }))

    fireEvent.click(screen.getByRole('button', { name: 'Show the source line' }))

    expect(screen.getByRole('tab', { name: 'Transcript' }).getAttribute('aria-selected')).toBe('true')
    const line = within(screen.getByRole('list', { name: 'Transcript' })).getByRole('listitem')
    expect(line.getAttribute('aria-current')).toBe('true')
    expect(scrolled).toEqual([line])
  })

  it('drops the sources and the flag of a field the practitioner edits', async () => {
    await generated()

    fireEvent.change(field('Placeholder reason'), { target: { value: 'Placeholder typed reason' } })
    fireEvent.change(field('Placeholder plan'), { target: { value: 'Placeholder typed plan' } })

    expect(screen.queryByRole('button', { name: 'Show the source line' })).toBeNull()
    expect(screen.queryByText('Not covered in the conversation yet')).toBeNull()
  })

  it('says when the draft cannot be generated', async () => {
    openDocuments({ failGenerate: true })
    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: summary.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))

    expect((await screen.findByRole('alert')).textContent).toBe('The draft could not be generated. Try again.')
    expect(screen.queryByText('Generating the draft from the transcript…')).toBeNull()
  })

  // SAL-12: without the patient's transcription consent nothing is drafted, and the practitioner is told why.
  it('says why when the patient has not agreed to transcription and AI assistance', async () => {
    openDocuments({ failGenerate: 'declined' })
    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: summary.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))

    expect((await screen.findByRole('alert')).textContent).toBe(
      'The patient has not agreed to transcription and AI assistance, so no draft can be generated.',
    )
  })
})

describe('Documents: two templates', () => {
  it("keeps each draft's edits to itself when the practitioner switches templates", async () => {
    const { emit } = await generated()
    fireEvent.change(field('Placeholder reason'), { target: { value: 'Placeholder typed reason' } })

    const select = screen.getByRole('combobox', { name: 'Template' })
    fireEvent.change(select, { target: { value: templates[1].id } })
    emit(
      draft({
        draft_id: 'c1000000-0000-4000-8000-000000000002',
        template_id: templates[1].id,
        fields: [{ key: 'reason', value: 'Placeholder other reason', missing: false, source_segment_ids: ['s'] }],
      }),
    )
    expect((await screen.findByRole('textbox', { name: 'reason' }) as HTMLTextAreaElement).value).toBe('Placeholder other reason')

    fireEvent.change(select, { target: { value: summary.id } })
    expect(field('Placeholder reason').value).toBe('Placeholder typed reason')
  })
})

describe('Documents: regenerate', () => {
  it('regenerates at once when nothing was edited, and shows the new draft once stored', async () => {
    const { answer, generated: calls } = await generated()

    fireEvent.click(screen.getByRole('button', { name: 'Regenerate' }))

    expect(await screen.findByText('Generating the draft from the transcript…')).toBeTruthy()
    expect(calls).toHaveLength(2)
    await answer(redraft(2, 'Placeholder new plan'))
    expect(await screen.findByDisplayValue('Placeholder new plan')).toBeTruthy()
    expect(screen.queryByText('Generating the draft from the transcript…')).toBeNull()
  })

  it('keeps generating through an event of the previous draft, and shows the redraft whichever comes first', async () => {
    const { emit, answer } = await generated()
    fireEvent.click(screen.getByRole('button', { name: 'Regenerate' }))
    await screen.findByText('Generating the draft from the transcript…')

    emit(draft()) // the previous version again: a replay after a reconnect
    expect(screen.getByText('Generating the draft from the transcript…')).toBeTruthy()
    expect(screen.queryByRole('textbox')).toBeNull()

    emit(redraft(2, 'Placeholder new plan')) // the redraft's own event, before its answer
    await answer(redraft(2, 'Placeholder new plan'))
    emit(draft()) // and the previous version once more, late
    expect(screen.queryByText('Generating the draft from the transcript…')).toBeNull()
    expect(field('Placeholder plan').value).toBe('Placeholder new plan')
  })

  it('asks first when it would replace edits, and keeps them on cancel', async () => {
    const { answer, generated: calls } = await generated()
    fireEvent.change(field('Placeholder reason'), { target: { value: 'Placeholder typed reason' } })

    fireEvent.click(screen.getByRole('button', { name: 'Regenerate' }))
    const ask = screen.getByRole('alertdialog', { name: 'Regenerate the draft?' })
    expect(ask.textContent).toContain('Your changes to its fields are replaced by a new draft from the transcript.')
    fireEvent.click(within(ask).getByRole('button', { name: 'Keep editing' }))
    expect(calls).toHaveLength(1)
    expect(field('Placeholder reason').value).toBe('Placeholder typed reason')

    fireEvent.click(screen.getByRole('button', { name: 'Regenerate' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Regenerate' }))
    await screen.findByText('Generating the draft from the transcript…')
    expect(calls).toHaveLength(2)
    await answer(draft({ version_id: 2 }))
    await screen.findByText('Drafted from the transcript. Check every field before you sign.')
    expect(field('Placeholder reason').value).toBe('Placeholder reason for the visit')
  })
})

describe('Documents: sign', () => {
  it('asks to confirm, saying how many fields are empty, then signs the fields as edited', async () => {
    const { signed } = await generated()
    fireEvent.change(field('Placeholder reason'), { target: { value: 'Placeholder typed reason' } })

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    const ask = screen.getByRole('alertdialog', { name: 'Sign this document?' })
    expect(ask.textContent).toContain('Once signed, it is final and can no longer be edited.')
    expect(ask.textContent).toContain('1 field is empty and stays empty.')
    fireEvent.click(within(ask).getByRole('button', { name: 'Sign' }))

    expect(await screen.findByText('Signed. This document is final.')).toBeTruthy()
    expect(signed).toEqual([
      [
        'c1000000-0000-4000-8000-000000000001',
        1,
        [
          { key: 'reason', value: 'Placeholder typed reason' },
          { key: 'plan', value: '' },
        ],
      ],
    ])
    expect(screen.queryByRole('textbox')).toBeNull()
    expect(screen.getByText('Placeholder typed reason')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Regenerate' })).toBeNull()
  })

  it('does not mention empty fields when every field is filled', async () => {
    await generated()
    fireEvent.change(field('Placeholder plan'), { target: { value: 'Placeholder typed plan' } })

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))

    expect(screen.getByRole('alertdialog').textContent).not.toContain('empty')
  })

  it('keeps the draft editable and says so when it cannot be signed', async () => {
    await generated({ failSign: true })

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Sign' }))

    expect((await screen.findByRole('alert')).textContent).toBe('The document could not be signed. Try again.')
    expect(field('Placeholder reason').readOnly).toBe(false)
  })

  it('blocks the sign while a required field is empty, saying how many, and flags it', async () => {
    const { signed } = await generated()
    fireEvent.change(field('Placeholder reason'), { target: { value: ' ' } })

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))

    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect((await screen.findByRole('alert')).textContent).toBe('1 required field is empty. Fill it in before you sign.')
    expect(field('Placeholder reason').getAttribute('aria-invalid')).toBe('true')
    expect(field('Placeholder plan').getAttribute('aria-invalid')).toBeNull()
    expect(signed).toEqual([])

    fireEvent.change(field('Placeholder reason'), { target: { value: 'Placeholder typed reason' } })
    expect(screen.queryByRole('alert')).toBeNull()
    expect(field('Placeholder reason').getAttribute('aria-invalid')).toBeNull()
  })

  it('flags the fields a refused sign names as required and empty', async () => {
    await generated({ failSign: { keys: ['plan'] } })

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Sign' }))

    expect((await screen.findByRole('alert')).textContent).toBe('1 required field is empty. Fill it in before you sign.')
    expect(field('Placeholder plan').getAttribute('aria-invalid')).toBe('true')
    expect(field('Placeholder reason').readOnly).toBe(false)
  })

  it('shows a draft signed elsewhere as final', async () => {
    const { emit } = await generated()
    emit(draft({ status: 'final', version_id: 2 }))
    expect(await screen.findByText('Signed. This document is final.')).toBeTruthy()
    expect(screen.queryByRole('textbox')).toBeNull()
  })
})

describe('Documents: explained terms', () => {
  it('explains the tagged terms of a signed document, which is shown as it was signed', async () => {
    const draftId = 'c1000000-0000-4000-8000-000000000001'
    const visit: Explanation = { termId: 't-visit', language: 'en', text: 'Placeholder explanation of a visit.', reviewStatus: 'approved' }
    const terms = { [draftId]: { sections: [{ key: 'reason', lines: [[{ term_id: 't-visit', start: 27, end: 32 }]] }, { key: 'plan', lines: [] }] } }
    const { emit, termsAsked } = await generated({ terms }, [visit])
    expect(termsAsked).toEqual([])
    emit(draft({ status: 'final', version_id: 2 }))
    const term = await screen.findByText('visit')
    const tip = document.getElementById(term.getAttribute('aria-describedby')!)!
    expect(tip.textContent).toBe('Placeholder explanation of a visit.Informational, not a diagnosis')
    expect(termsAsked).toEqual([draftId])
    expect(term.closest('dd')!.textContent!.startsWith('Placeholder reason for the visit')).toBe(true)
  })
})

describe('Documents: diagnosis codes', () => {
  const note: Template = {
    id: 'd1000000-0000-4000-8000-000000000003',
    title: 'Placeholder diagnosis note',
    language: 'en',
    fields: [{ key: 'diagnosis', label: 'Placeholder diagnosis', required: false, type: 'coded' }],
  }

  // Synthetic codes in the shape of the MKB-10 list; the names are placeholders for the test, not medical advice.
  const chapter = { number: 10, name: 'Placeholder chapter' }
  const code = (c: string, local: string, latin: string): Code => ({
    code: c,
    level: 4,
    parentCode: c.slice(0, 3),
    chapter,
    labels: [
      { language: 'sr-Latn', label: local, preferred: true },
      { language: 'la', label: latin, preferred: true },
    ],
    source: 'Batut',
  })
  const j069 = code('J06.9', 'Placeholder upper infection', 'Placeholder infectio superior')
  const j189 = code('J18.9', 'Placeholder pneumonia', 'Placeholder pneumonia latina')
  const j450 = code('J45.0', 'Placeholder asthma', 'Placeholder asthma latina')
  const found: Record<string, Code[]> = { 'J06.9': [code('J06.8', 'Placeholder other', 'Placeholder alia'), j069], 'J18.9': [j189], astma: [j450] }

  function Coded({ fake, actions, api, saveDelay }: { fake: Fake; actions: ReturnType<typeof fakeActions>['actions']; api: ApiClient; saveDelay?: number }) {
    const [state, dispatch] = useConsult(fake.live, id, true)
    return <Documents appointmentId={id} drafts={state.drafts} dispatch={dispatch} actions={actions} onSources={() => undefined} api={api} patientId="p-1" saveDelay={saveDelay} />
  }

  // suggested generates the diagnosis note with the code the drafting suggested, the picker on a fake list.
  async function suggested(options: Parameters<typeof fakeActions>[0] = {}) {
    const fake = fakeLive()
    const acts = fakeActions({ templates: [note], ...options })
    const list = fakeFetch({
      'GET /me/diagnoses': () => Response.json({ favourites: [], recent: [], patient: [] }),
      'GET /terminology/diagnoses': (r) => Response.json({ diagnoses: found[new URL(r.url).searchParams.get('q') ?? ''] ?? [] }),
    })
    renderInLanguage(<Coded fake={fake} actions={acts.actions} api={newApiClient(list.fetch)} />, 'en')
    const template = (options.templates as Template[] | undefined)?.[0].id ?? note.id
    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: template } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await act(async () =>
      void acts.answer(draft({ template_id: note.id, fields: [{ key: 'diagnosis', value: 'J06.9', missing: false, source_segment_ids: ['a1000000-0000-4000-8000-000000000001'] }] })),
    )
    await screen.findByRole('group', { name: 'Placeholder diagnosis' })
    return { ...acts, list, emit: (...m: Parameters<Fake['emit']>) => act(() => fake.emit(...m)) }
  }

  const chosen = () => screen.queryByRole('list', { name: 'Chosen diagnoses' })?.textContent ?? ''
  const confirmBox = () => screen.getByRole('checkbox', { name: 'I confirm this diagnosis code' }) as HTMLInputElement
  const signNow = () => {
    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Sign' }))
  }

  it('shows a drafted code with its name from the list, in the picker in place of a text box', async () => {
    const { list } = await suggested()
    await waitFor(() => expect(chosen()).toContain('Placeholder upper infection'))
    expect(chosen()).toContain('J06.9')
    expect(screen.queryByRole('textbox', { name: 'Placeholder diagnosis' })).toBeNull()
    expect(screen.getByRole('combobox', { name: 'Search the MKB-10 list by code or name' })).toBeTruthy()
    expect(list.requests.map((r) => new URL(r.url).search)).toContain('?q=J06.9&limit=5')
  })

  it('asks to confirm a drafted code before the sign, then signs it as confirmed', async () => {
    const { signed } = await suggested()
    expect(confirmBox().checked).toBe(false)

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect((await screen.findByRole('alert')).textContent).toBe('Confirm each diagnosis code before you sign.')
    expect(signed).toEqual([])

    fireEvent.click(confirmBox())
    expect(screen.queryByRole('alert')).toBeNull()
    signNow()
    await screen.findByText('Signed. This document is final.')
    expect(signed).toEqual([['c1000000-0000-4000-8000-000000000001', 1, [{ key: 'diagnosis', value: 'J06.9', confirmed: true }]]])
  })

  it('replaces the drafted code with one chosen by name, which counts as confirmed', async () => {
    const { signed } = await suggested()
    fireEvent.change(screen.getByRole('combobox', { name: 'Search the MKB-10 list by code or name' }), { target: { value: 'astma' } })
    fireEvent.click(await screen.findByRole('option', { name: 'J45.0 Placeholder asthma' }))

    await waitFor(() => expect(chosen()).toContain('J45.0'))
    expect(chosen()).toContain('Placeholder asthma')
    expect(chosen()).not.toContain('J06.9')
    expect(confirmBox().checked).toBe(true)
    signNow()
    await screen.findByText('Signed. This document is final.')
    expect(signed[0][2]).toEqual([{ key: 'diagnosis', value: 'J45.0', confirmed: true }])
  })

  it('empties the field when the code is removed, and asks for no confirmation of it', async () => {
    const { signed } = await suggested()
    fireEvent.click(screen.getByRole('button', { name: /^Remove J06\.9/ }))
    expect(chosen()).toBe('')
    expect(screen.queryByRole('checkbox')).toBeNull()
    signNow()
    await screen.findByText('Signed. This document is final.')
    expect(signed[0][2]).toEqual([{ key: 'diagnosis', value: '', confirmed: false }])
  })

  it('flags the codes a refused sign names as unconfirmed', async () => {
    await suggested({ failSign: { unconfirmed: ['diagnosis'] } })
    fireEvent.click(confirmBox())
    signNow()

    expect((await screen.findByRole('alert')).textContent).toBe('Confirm each diagnosis code before you sign.')
    const group = screen.getByRole('group', { name: 'Placeholder diagnosis' })
    expect(group.getAttribute('aria-invalid')).toBe('true')
    expect(confirmBox().checked).toBe(false)

    fireEvent.click(confirmBox())
    expect(screen.queryByRole('alert')).toBeNull()
    expect(group.getAttribute('aria-invalid')).toBeNull()
  })

  it('takes back a confirmation when the code changes under it, and names the new code', async () => {
    const { emit } = await suggested()
    fireEvent.click(confirmBox())
    emit(draft({ template_id: note.id, version_id: 2, fields: [{ key: 'diagnosis', value: 'J18.9', missing: false, source_segment_ids: ['a1000000-0000-4000-8000-000000000001'] }] }))
    await waitFor(() => expect(chosen()).toContain('Placeholder pneumonia'))
    expect(confirmBox().checked).toBe(false)
  })

  it('asks to confirm a code the server takes as a diagnosis though the template no longer says so', async () => {
    const plain: Template = { ...note, fields: [{ key: 'diagnosis', label: 'Placeholder diagnosis', required: false, type: 'text' }] }
    const fake = fakeLive()
    const acts = fakeActions({ templates: [plain], failSign: { unconfirmed: ['diagnosis'] } })
    const list = fakeFetch({
      'GET /me/diagnoses': () => Response.json({ favourites: [], recent: [], patient: [] }),
      'GET /terminology/diagnoses': () => Response.json({ diagnoses: [j069] }),
    })
    renderInLanguage(<Coded fake={fake} actions={acts.actions} api={newApiClient(list.fetch)} />, 'en')
    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: plain.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await act(async () => void acts.answer(draft({ template_id: plain.id, fields: [{ key: 'diagnosis', value: 'J06.9', missing: false }] })))
    await screen.findByRole('textbox', { name: 'Placeholder diagnosis' })
    expect(screen.queryByRole('checkbox')).toBeNull()
    signNow()

    expect(await screen.findByRole('checkbox', { name: 'I confirm this diagnosis code' })).toBeTruthy()
    expect(screen.getByRole('group', { name: 'Placeholder diagnosis' })).toBeTruthy()
  })

  // The visit report of a video visit (SPEC decision 1): its diagnoses field is the picker's list, signed as such.
  it('signs the diagnoses of a visit report chosen with the picker, and blocks the sign while there are none', async () => {
    const report: Template = {
      id: 'd1000000-0000-4000-8000-000000000004',
      title: 'Placeholder visit report',
      language: 'en',
      fields: [{ key: 'diagnoses', label: 'Placeholder diagnoses', required: true, type: 'diagnoses' }],
    }
    const fake = fakeLive()
    const acts = fakeActions({ templates: [report] })
    const list = fakeFetch({
      'GET /me/diagnoses': () => Response.json({ favourites: [], recent: [], patient: [] }),
      'GET /terminology/diagnoses': (r) => Response.json({ diagnoses: found[new URL(r.url).searchParams.get('q') ?? ''] ?? [] }),
    })
    renderInLanguage(<Coded fake={fake} actions={acts.actions} api={newApiClient(list.fetch)} />, 'en')
    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: report.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await act(async () => void acts.answer(draft({ template_id: report.id, fields: [{ key: 'diagnoses', value: '', missing: true }] })))
    const group = await screen.findByRole('group', { name: 'Placeholder diagnoses' })
    expect(screen.queryByRole('textbox', { name: 'Placeholder diagnoses' })).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect(group.getAttribute('aria-invalid')).toBe('true')

    fireEvent.change(screen.getByRole('combobox', { name: 'Search the MKB-10 list by code or name' }), { target: { value: 'astma' } })
    fireEvent.click(await screen.findByRole('option', { name: 'J45.0 Placeholder asthma' }))
    await waitFor(() => expect(chosen()).toContain('J45.0'))
    expect(screen.queryByRole('checkbox', { name: 'I confirm this diagnosis code' })).toBeNull()
    signNow()
    await screen.findByText('Signed. This document is final.')
    expect(acts.signed[0][2]).toEqual([{ key: 'diagnoses', value: '', diagnoses: [{ code: 'J45.0', text: 'Placeholder asthma' }] }])
    expect(screen.getByText('J45.0 Placeholder asthma')).toBeTruthy()
  })

  // The visit report of a video visit is saved while typing, like an in-person one: a reload loses nothing.
  it('saves the edits and diagnoses of a visit report while typing, as the draft was read', async () => {
    const report: Template = {
      id: 'd1000000-0000-4000-8000-000000000004',
      title: 'Placeholder visit report',
      language: 'en',
      fields: [
        { key: 'anamnesis', label: 'Placeholder anamnesis', required: true },
        { key: 'diagnoses', label: 'Placeholder diagnoses', required: true, type: 'diagnoses' },
      ],
    }
    const fake = fakeLive()
    const acts = fakeActions({ templates: [report] })
    const fields = [
      { key: 'anamnesis', value: '', missing: true },
      { key: 'diagnoses', value: '', missing: true },
    ]
    let version = 1
    const list = fakeFetch({
      'GET /me/diagnoses': () => Response.json({ favourites: [], recent: [], patient: [] }),
      'GET /terminology/diagnoses': (r) => Response.json({ diagnoses: found[new URL(r.url).searchParams.get('q') ?? ''] ?? [] }),
      'PATCH /drafts/c1000000-0000-4000-8000-000000000001': () => {
        version++
        return Response.json(draft({ template_id: report.id, version_id: version, fields }).payload)
      },
    })
    renderInLanguage(<Coded fake={fake} actions={acts.actions} api={newApiClient(list.fetch)} saveDelay={10} />, 'en')
    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: report.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await act(async () => void acts.answer(draft({ template_id: report.id, fields })))

    fireEvent.change(await screen.findByRole('textbox', { name: 'Placeholder anamnesis' }), { target: { value: 'Placeholder anamnesis typed' } })
    const patches = () => list.requests.filter((r) => r.method === 'PATCH')
    await waitFor(() => expect(patches()).toHaveLength(1))
    expect(patches()[0].headers.get('If-Match')).toBe('W/"1"')
    expect(await patches()[0].clone().json()).toEqual({ fields: [{ key: 'anamnesis', value: 'Placeholder anamnesis typed' }] })

    fireEvent.change(screen.getByRole('combobox', { name: 'Search the MKB-10 list by code or name' }), { target: { value: 'astma' } })
    fireEvent.click(await screen.findByRole('option', { name: 'J45.0 Placeholder asthma' }))
    await waitFor(() => expect(patches()).toHaveLength(2))
    expect(patches()[1].headers.get('If-Match')).toBe('W/"2"')
    expect(await patches()[1].clone().json()).toEqual({
      fields: [
        { key: 'anamnesis', value: 'Placeholder anamnesis typed' },
        { key: 'diagnoses', value: '', diagnoses: [{ code: 'J45.0', text: 'Placeholder asthma' }] },
      ],
    })
  })
})

// ADR 0014 "No AI": the allergy warning is shown above the drafting editor and never sent. The drafting runs
// on the real actions (live.ts) over a fake API, so every request they make is read.
describe('Documents: the allergy warning (SAL-41)', () => {
  const encounter = 'e2000000-0000-4000-8000-000000000001'
  const stored = draft().payload as DraftEvent
  const templateRow = {
    id: summary.id,
    title: summary.title,
    language: 'en',
    status: 'active',
    typeCode: '11488-4',
    fields: summary.fields.map((f) => ({ ...f, type: 'text' })),
    translations: [],
    lastUpdated: '2026-11-09T09:00:00Z',
    versionId: 1,
  }

  function Drafting({ fake, failed = false }: { fake: ReturnType<typeof fakeFetch>; failed?: boolean }) {
    const [{ live, actions }] = useState(() => consultSocket({ api: newApiClient(fake.fetch), fhir: newFhirClient(fake.fetch), open: () => ({ close() {} }) as unknown as WebSocket }))
    const [state, dispatch] = useConsult(live, id, false)
    const entries: PatientEntries = { entries: { allergies: allergiesOf(allergyBundle(ownAllergy())), medications: [] }, failed: false, reload() {} }
    return <ConsultSide appointmentId={id} state={state} dispatch={dispatch} actions={actions} zone="Europe/Sarajevo" entries={{ state: failed ? { failed: true, reload() {} } : entries, panel: null }} />
  }

  it('says above the editor when the allergies could not be loaded', () => {
    const fake = fakeFetch({ 'GET /document-templates': () => Response.json({ templates: [templateRow] }) })
    renderInLanguage(<Drafting fake={fake} failed />, 'en')
    fireEvent.click(screen.getByRole('tab', { name: 'Documents' }))
    const panel = screen.getByRole('tabpanel', { name: 'Documents' })
    expect(within(panel).getByRole('alert').textContent).toContain('Allergies could not be loaded. Do not assume the patient has none.')
  })

  it('is shown above the editor and is in no drafting request', async () => {
    const fake = fakeFetch({
      'GET /document-templates': () => Response.json({ templates: [templateRow] }),
      'GET /fhir/R4/Encounter': () => fhirJSON({ resourceType: 'Bundle', type: 'searchset', entry: [{ fullUrl: `Encounter/${encounter}`, resource: { id: encounter } }] }),
      [`POST /encounters/${encounter}/drafts`]: () => Response.json(stored),
      [`POST /drafts/${stored.draft_id}/sign`]: () => Response.json({ ...stored, status: 'final', version_id: 2 }),
      [`GET /compositions/${stored.draft_id}/terms`]: () => Response.json({ sections: [] }),
      'GET /terminology/explanations': () => Response.json({ explanations: [] }),
    })
    renderInLanguage(<Drafting fake={fake} />, 'en')
    fireEvent.click(screen.getByRole('tab', { name: 'Documents' }))
    const panel = screen.getByRole('tabpanel', { name: 'Documents' })
    expect(within(panel).getByRole('region', { name: 'Active allergies' }).textContent).toContain('Placeholder substance A')

    fireEvent.change(await screen.findByRole('combobox', { name: 'Template' }), { target: { value: summary.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Generate' }))
    fireEvent.change(await screen.findByRole('textbox', { name: 'Placeholder reason' }), { target: { value: 'Placeholder reason typed' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign' }))
    fireEvent.click(within(screen.getByRole('alertdialog', { name: 'Sign this document?' })).getByRole('button', { name: 'Sign' }))
    await screen.findByText('Signed. This document is final.')
    expect(within(panel).getByRole('region', { name: 'Active allergies' })).toBeTruthy()

    const sent = await Promise.all(fake.requests.map(async (r) => `${r.url} ${await r.text()}`))
    expect(sent.filter((s) => s.includes('/drafts')).length).toBe(2)
    for (const s of sent) {
      expect(s).not.toContain('Placeholder substance A')
      expect(s).not.toContain('Placeholder reaction')
      expect(s).not.toContain('J01CA04')
    }
  })
})
