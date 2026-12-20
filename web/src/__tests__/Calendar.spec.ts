import { describe, it, expect, vi, beforeEach } from 'vitest'

import { mount } from '@vue/test-utils'
import CalendarView from '../views/CalendarView.vue'
import { useWorkouts, type Workout } from '@/composables/useWorkouts'
import type { UseQueryReturnType } from '@tanstack/vue-query'
import { ref } from 'vue'
import DatePicker from '@/components/calendar/DatePicker.vue'

vi.mock('@/composables/useWorkouts', () => ({
  useWorkouts: vi.fn(),
}))

describe('CalendarView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    const useQueryMock = [
      {
        id: 'monday-workout',
        title: 'Forza',
        workout_number: 1,
        date: '2025-01-06',
        sets: [
          { id: 'set-2', title: 'Squat', set_number: 2, reps: 5 },
          { id: 'set-1', title: 'Squat', set_number: 1, reps: 8 },
        ],
      },
      {
        id: 'wednesday-workout',
        title: 'Recupero',
        workout_number: 2,
        date: '2025-01-08',
        sets: [],
      },
      {
        id: 'next-week-workout',
        title: 'Settimana successiva',
        workout_number: 3,
        date: '2025-01-13',
        sets: [],
      },
    ]

    vi.mocked(useWorkouts).mockReturnValue({
      data: ref(useQueryMock),
      error: ref(null),
      isLoading: ref(false),
      isError: ref(false),
      isFetching: ref(false),
      refetch: vi.fn(),
    } as unknown as UseQueryReturnType<Workout[], Error>)
  })

  it('renders seven date columns', () => {
    const wrapper = mount(CalendarView)

    expect(wrapper.findAll('thead th')).toHaveLength(7)
    expect(wrapper.findAll('tbody td')).toHaveLength(7)
    expect(wrapper.find('main').exists()).toBe(true)
  })

  it('starts the columns on the selected date and keeps workout cells aligned', async () => {
    const wrapper = mount(CalendarView)

    wrapper.getComponent(DatePicker).vm.$emit('update:modelValue', '2025-01-08')
    await wrapper.vm.$nextTick()

    expect(wrapper.findAll('thead th').map((header) => header.text())).toEqual(
      Array.from({ length: 7 }, (_, index) => `2025-01-${String(8 + index).padStart(2, '0')}`),
    )

    const cells = wrapper.findAll('tbody td')
    const selectedDateCell = cells[0]
    const followingMondayCell = cells[5]
    if (!selectedDateCell || !followingMondayCell) throw new Error('Expected date cells')

    expect(selectedDateCell.text()).toContain('Recupero')
    expect(selectedDateCell.text()).toContain('2.')
    expect(selectedDateCell.text()).not.toContain('Forza')
    expect(followingMondayCell.text()).toContain('Settimana successiva')
    expect(followingMondayCell.text()).not.toContain('Recupero')
  })
})
