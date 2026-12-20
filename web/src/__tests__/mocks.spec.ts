import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest'
import { setupServer } from 'msw/node'

import { handlers } from '@/mocks/handlers'

const server = setupServer(...handlers)

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('mock workout API', () => {
  it('returns sample workouts for the requested date range', async () => {
    const response = await fetch(
      'http://localhost/api/v1/users/demo/workouts?fromDate=2026-12-20&toDate=2026-12-22',
    )
    const workouts = await response.json()

    expect(response.status).toBe(200)
    expect(workouts).toHaveLength(3)
    expect(workouts[0]).toMatchObject({
      ID: 'demo-workout-1a',
      User: 'demo',
      Title: 'Forza - parte superiore',
      WorkoutNumber: 1,
      Date: '2026-12-20T00:00:00.000Z',
      Sets: [
        { ID: 'demo-set-1', Title: 'Panca piana', SetNumber: 1, Reps: 8 },
        { ID: 'demo-set-2', Title: 'Panca piana', SetNumber: 2, Reps: 6 },
      ],
    })
    expect(workouts[2]).toMatchObject({
      ID: 'demo-workout-2',
      Title: 'Gambe',
      WorkoutNumber: 3,
      Date: '2026-12-22T00:00:00.000Z',
    })
  })
})
