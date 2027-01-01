import { describe, expect, it } from 'vitest'
import { fakeFetch } from '../test/fakeFetch'
import { newPendingApiClient } from './pending'

describe('newPendingApiClient', () => {
  it('calls the pending routes on the same origin, with X-Salus-CSRF: 1 on writes only', async () => {
    const { fetch, requests } = fakeFetch({
      'GET /terminology/diagnoses': () => Response.json({ diagnoses: [] }),
      'PUT /me/diagnoses/favourites/L72.0': () => new Response(null, { status: 204 }),
    })
    const api = newPendingApiClient(fetch)

    const { data } = await api.GET('/terminology/diagnoses', { params: { query: { q: 'aterom' } } })
    await api.PUT('/me/diagnoses/favourites/{code}', { params: { path: { code: 'L72.0' } } })

    expect(data?.diagnoses).toEqual([])
    expect(new URL(requests[0].url).origin).toBe(globalThis.location.origin)
    expect(requests[0].headers.get('X-Salus-CSRF')).toBeNull()
    expect(requests[1].headers.get('X-Salus-CSRF')).toBe('1')
  })
})
