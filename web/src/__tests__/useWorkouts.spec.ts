import { afterEach, describe, expect, it, vi } from 'vitest'
import { computed, ref, toValue } from 'vue'
import { useQuery, type UseQueryOptions } from '@tanstack/vue-query'
import { formatDateInput } from '@/utils/dateUtils'
import { useWorkouts, type Workout } from '@/composables/useWorkouts'

vi.mock('@tanstack/vue-query', () => ({
  useQuery: vi.fn(() => ({})),
}))

describe('useWorkouts', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.clearAllMocks()
  })

  it('uses chronological API bounds without reordering the calendar dates', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        json: async () => [],
      }),
    )
    const dates = computed(() => [new Date(2025, 0, 13), new Date(2025, 0, 8)])

    useWorkouts(dates, ref('demo'))

    const options = vi.mocked(useQuery).mock.calls[0]?.[0] as
      | UseQueryOptions<Workout[], Error>
      | undefined
    const queryFn = options ? toValue(options).queryFn : undefined
    if (typeof queryFn !== 'function') throw new Error('Expected a workouts query function')
    await queryFn({} as never)

    expect(dates.value.map(formatDateInput)).toEqual(['2025-01-13', '2025-01-08'])
    expect(fetch).toHaveBeenCalledWith(
      expect.stringContaining('fromDate=2025-01-08&toDate=2025-01-13'),
    )
  })

  it('maps the API workout number to the web workout model', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        json: async () => [
          {
            ID: 'workout-1',
            Title: 'Upper body',
            WorkoutNumber: 4,
            Date: '2025-01-13T00:00:00Z',
            Sets: [],
          },
        ],
      }),
    )
    const dates = computed(() => [new Date(2025, 0, 13)])

    useWorkouts(dates, ref('demo'))

    const options = vi.mocked(useQuery).mock.calls[0]?.[0] as
      | UseQueryOptions<Workout[], Error>
      | undefined
    const queryFn = options ? toValue(options).queryFn : undefined
    if (typeof queryFn !== 'function') throw new Error('Expected a workouts query function')
    const workouts = await queryFn({} as never)

    expect(workouts).toMatchObject([{ id: 'workout-1', workout_number: 4 }])
  })
})
