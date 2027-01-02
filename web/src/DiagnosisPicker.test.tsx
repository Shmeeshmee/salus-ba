import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { newApiClient } from './api/client'
import { DiagnosisPicker } from './DiagnosisPicker'
import { highlight, nearer, type Code, type Diagnosis } from './diagnosis'
import { renderInLanguage } from './i18n/renderInLanguage'
import { expectCsrfOnWrites, fakeFetch, paths, type Route } from './test/fakeFetch'

afterEach(cleanup)

// Synthetic codes in the shape of the list; the names are placeholders for the test, not medical advice.
const skin = { number: 12, name: 'Bolesti kože i potkožnog tkiva' }
function code(c: string, local: string, latin?: string): Code {
  const level = c.includes('.') ? 4 : 3
  const labels = [{ language: 'sr-Latn' as const, label: local, preferred: true }, ...(latin ? [{ language: 'la' as const, label: latin, preferred: true }] : [])]
  return { code: c, level, parentCode: level === 4 ? c.slice(0, 3) : undefined, chapter: skin, labels, source: 'Batut' }
}
const l72 = code('L72', 'Folikularne ciste kože', 'Cystes folliculares cutis')
const l720 = code('L72.0', 'Epidermalna cista', 'Cystis epidermalis')
const l721 = code('L72.1', 'Trihodermalna cista', 'Cystis trichodermalis')
const l400 = code('L40.0', 'Obična psorijaza', 'Psoriasis vulgaris')

const mine = { favourites: [l400], recent: [l72], patient: [{ text: 'Osip bez šifre', recordedAt: '2026-11-02T10:00:00Z', provisional: true }] }

function routes(extra: Record<string, Route> = {}): Record<string, Route> {
  return {
    'GET /me/diagnoses': () => Response.json(mine),
    'GET /terminology/diagnoses': (r) => {
      const q = new URL(r.url).searchParams.get('q')
      if (q === 'cist') return Response.json({ diagnoses: [l72, l400] })
      if (q === 'L72.0') return Response.json({ diagnoses: [l720] })
      return Response.json({ diagnoses: [] })
    },
    'GET /terminology/diagnoses/browse': (r) => {
      const p = new URL(r.url).searchParams
      if (p.get('parent') === 'L72') return Response.json({ diagnoses: [l720, l721] })
      if (p.get('chapter') === '12') return Response.json({ diagnoses: [l400, l72] })
      return Response.json({ chapters: [{ number: 1, name: 'Zarazne bolesti' }, skin] })
    },
    ...extra,
  }
}

function renderPicker(opts: { value?: Diagnosis[]; max?: number; routes?: Record<string, Route> } = {}) {
  const fake = fakeFetch(opts.routes ?? routes())
  const changes: Diagnosis[][] = []
  const api = newApiClient(fake.fetch)
  function Harness() {
    const [value, setValue] = useState<Diagnosis[]>(opts.value ?? [])
    const onChange = (d: Diagnosis[]) => {
      changes.push(d)
      setValue(d)
    }
    return <DiagnosisPicker value={value} onChange={onChange} patientId="p-1" api={api} disabled={false} max={opts.max} />
  }
  renderInLanguage(<Harness />, 'en')
  return { fake, changes, last: () => changes[changes.length - 1], box: () => screen.getByRole('combobox', { name: 'Search the MKB-10 list by code or name' }) }
}

function type(box: HTMLElement, text: string) {
  fireEvent.change(box, { target: { value: text } })
}

function key(box: HTMLElement, k: string, extra: object = {}) {
  fireEvent.keyDown(box, { key: k, ...extra })
}

const chosen = () => within(screen.getByRole('list', { name: 'Chosen diagnoses' }))

describe('DiagnosisPicker', () => {
  it('chooses a four-place code with the keyboard alone, opening its three-place code', async () => {
    const { last, box, fake } = renderPicker()
    box().focus()
    type(box(), 'cist')
    const first = await screen.findByRole('option', { name: /L72 / })
    expect(first.getAttribute('aria-selected')).toBe('true')
    expect(within(first).getByText('Cystes folliculares cutis')).toBeTruthy()
    expect(within(first).getByText('cist', { selector: 'mark' })).toBeTruthy()

    key(box(), 'ArrowRight')
    await screen.findByRole('option', { name: /L72\.0/ })
    expect(screen.getAllByRole('option').map((o) => o.getAttribute('data-code'))).toEqual(['L72', 'L72.0', 'L72.1', 'L40.0'])
    key(box(), 'ArrowDown')
    key(box(), 'Enter')

    expect(last()).toEqual([{ code: 'L72.0', text: 'Epidermalna cista', detail: '', provisional: false }])
    expect(document.activeElement).toBe(box())
    expect((box() as HTMLInputElement).value).toBe('')
    expect(paths(fake.requests)).toContain('GET /terminology/diagnoses/browse')
  })

  it('offers the favourites, the recent codes and the patient’s earlier diagnoses before anything is typed', async () => {
    const { fake, last, box } = renderPicker()
    expect(await screen.findByRole('group', { name: 'Favourites' })).toBeTruthy()
    expect(within(screen.getByRole('group', { name: 'Recent' })).getByRole('option', { name: /L72/ })).toBeTruthy()
    expect(within(screen.getByRole('group', { name: 'This patient’s earlier diagnoses' })).getByRole('option', { name: /Osip bez šifre/ })).toBeTruthy()
    expect(new URL(fake.requests[0].url).searchParams.get('patient')).toBe('p-1')

    key(box(), 'Enter')
    expect(last()).toEqual([{ code: 'L40.0', text: 'Obična psorijaza', detail: '', provisional: false }])
  })

  it('browses to a code without typing: a chapter, a three-place code, then a four-place one', async () => {
    const { fake, last } = renderPicker()
    fireEvent.click(screen.getByRole('button', { name: 'Browse' }))
    fireEvent.click(await screen.findByRole('button', { name: /Bolesti kože/ }))
    fireEvent.click(await screen.findByRole('button', { name: 'Show the codes under L72' }))
    fireEvent.click(await screen.findByRole('button', { name: /L72\.0 Epidermalna cista/ }))

    expect(last()).toEqual([{ code: 'L72.0', text: 'Epidermalna cista', detail: '', provisional: false }])
    expect(paths(fake.requests)).not.toContain('GET /terminology/diagnoses')
    const asked = fake.requests.filter((r) => r.url.includes('/browse')).map((r) => new URL(r.url).search)
    expect(asked).toEqual(['', '?chapter=12', '?parent=L72'])
  })

  it('with max 1 holds one confirmed code: a new choice replaces it, and nothing uncoded is offered', async () => {
    const { last, box } = renderPicker({ max: 1, value: [{ code: 'L40.0', text: 'Obična psorijaza', detail: '', provisional: false }] })
    await screen.findByRole('group', { name: 'Favourites' })
    expect(screen.queryByRole('group', { name: 'This patient’s earlier diagnoses' })).toBeNull()
    expect(chosen().queryByLabelText(/Suspected/)).toBeNull()
    expect(chosen().queryByRole('button', { name: /Move/ })).toBeNull()

    type(box(), 'nothing like it')
    expect(await screen.findByText('No diagnosis found.')).toBeTruthy()
    expect(screen.queryByRole('button', { name: /without a code/ })).toBeNull()

    type(box(), 'cist')
    await screen.findByRole('option', { name: /L72 / })
    key(box(), 'Enter')
    expect(last()).toEqual([{ code: 'L72', text: 'Folikularne ciste kože', detail: '', provisional: false }])
  })

  it('turns the typed text into a diagnosis without a code when the list has none', async () => {
    const { last, box } = renderPicker()
    type(box(), 'rijetki osip')
    fireEvent.click(await screen.findByRole('button', { name: 'Use “rijetki osip” without a code' }))
    expect(last()).toEqual([{ text: 'rijetki osip', detail: '', provisional: false }])
    expect(chosen().getByText('No code')).toBeTruthy()
  })

  it('suggests a nearer spelling that finds something', async () => {
    const { box } = renderPicker()
    type(box(), 'l720')
    fireEvent.click(await screen.findByRole('button', { name: 'L72.0' }))
    expect((box() as HTMLInputElement).value).toBe('L72.0')
    expect(await screen.findByRole('option', { name: /L72\.0/ })).toBeTruthy()
  })

  it('reorders the chosen ones, the first being the main one, and edits detail and suspicion', async () => {
    const a = { code: 'L40.0', text: 'Obična psorijaza', detail: '', provisional: false }
    const b = { text: 'Osip', detail: '', provisional: false }
    const { last } = renderPicker({ value: [a, b] })
    const items = () => chosen().getAllByRole('listitem')
    expect(within(items()[0]).getByText('Main')).toBeTruthy()

    fireEvent.click(chosen().getByRole('button', { name: 'Move Osip up' }))
    expect(last()).toEqual([b, a])
    expect(within(items()[0]).getByText('Main')).toBeTruthy()
    expect(within(items()[0]).getByText('Osip')).toBeTruthy()

    fireEvent.keyDown(chosen().getByRole('button', { name: 'Move Osip down' }), { key: 'ArrowDown', altKey: true })
    expect(last()).toEqual([a, b])

    fireEvent.change(chosen().getByLabelText('Detail of L40.0 Obična psorijaza'), { target: { value: 'lijevi lakat' } })
    fireEvent.click(chosen().getByLabelText('Suspected: L40.0 Obična psorijaza'))
    expect(last()[0]).toEqual({ ...a, detail: 'lijevi lakat', provisional: true })

    fireEvent.click(chosen().getByRole('button', { name: 'Remove Osip' }))
    expect(last()).toHaveLength(1)
  })

  it('stars a chosen code as a favourite', async () => {
    const put = vi.fn(() => new Response(null, { status: 204 }))
    const { fake } = renderPicker({
      value: [{ code: 'L72.0', text: 'Epidermalna cista', detail: '', provisional: false }],
      routes: routes({ 'PUT /me/diagnoses/favourites/L72.0': put }),
    })
    await screen.findByRole('group', { name: 'Favourites' })
    fireEvent.click(chosen().getByRole('button', { name: 'Add L72.0 to the favourites' }))
    expect(await chosen().findByRole('button', { name: 'Remove L72.0 from the favourites' })).toBeTruthy()
    expect(put).toHaveBeenCalledOnce()
    expectCsrfOnWrites(fake.requests)
  })

  it('ignores a late answer to an older query', async () => {
    let answerOld: (r: Response) => void = () => {}
    const { box, fake } = renderPicker({
      routes: routes({
        'GET /terminology/diagnoses': (r) => {
          const q = new URL(r.url).searchParams.get('q')
          if (q === 'psor') return new Promise<Response>((resolve) => (answerOld = resolve))
          return Response.json({ diagnoses: [l72] })
        },
      }),
    })
    type(box(), 'psor')
    await waitFor(() => expect(fake.requests.some((r) => r.url.includes('q=psor'))).toBe(true))
    type(box(), 'cist')
    await screen.findByRole('option', { name: /L72 / })
    await act(async () => answerOld(Response.json({ diagnoses: [l400] })))
    expect(screen.queryByRole('option', { name: /L40\.0/ })).toBeNull()
    expect(screen.getAllByRole('option')).toHaveLength(1)
  })

  it('names the source of the list in a tooltip', async () => {
    renderPicker()
    await screen.findByRole('group', { name: 'Favourites' })
    const tag = screen.getByText('MKB-10')
    expect(document.getElementById(tag.getAttribute('aria-describedby')!)?.textContent).toBe('The MKB-10 list from Batut.')
  })

  it('names the source from a search or a browse when the caller has no favourites or recent codes yet', async () => {
    const empty = routes({ 'GET /me/diagnoses': () => Response.json({ favourites: [], recent: [], patient: [] }) })
    const sourceTip = () => document.getElementById(screen.getByText('MKB-10').getAttribute('aria-describedby')!)?.textContent
    const { box } = renderPicker({ routes: empty })
    type(box(), 'cist')
    await screen.findByRole('option', { name: /L72 / })
    expect(sourceTip()).toBe('The MKB-10 list from Batut.')
    cleanup()

    renderPicker({ routes: empty })
    fireEvent.click(screen.getByRole('button', { name: 'Browse' }))
    fireEvent.click(await screen.findByRole('button', { name: /Bolesti kože/ }))
    await screen.findByRole('button', { name: /L72 Folikularne/ })
    expect(sourceTip()).toBe('The MKB-10 list from Batut.')
  })
})

describe('highlight', () => {
  it('marks every word of the query, ignoring case and marks', () => {
    expect(highlight('Obična psorijaza', 'obicna PSOR')).toEqual([
      { text: 'Obična', match: true },
      { text: ' ', match: false },
      { text: 'psor', match: true },
      { text: 'ijaza', match: false },
    ])
    expect(highlight('L72.0', 'x')).toEqual([{ text: 'L72.0', match: false }])
  })
})

describe('nearer', () => {
  it('writes a code the list’s way, swaps y and z, and drops a word at a time', () => {
    expect(nearer('l720')).toEqual(['L72.0'])
    expect(nearer('L72,0')).toEqual(['L72.0'])
    expect(nearer('psoriayis')).toEqual(['psoriazis'])
    expect(nearer('rijetki  osip')).toEqual(['osip', 'rijetki'])
    expect(nearer('osip')).toEqual([])
  })
})
