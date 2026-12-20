import { parseDateString } from '@/utils/dateUtils'
import type { ComputedRef, Ref } from 'vue'
import { computed } from 'vue'

export function computeWeekDates(selectedDate: Ref<string, string>, numberOfDays?: number): ComputedRef<Date[]> {
  return computed(() => {
    const date = parseDateString(selectedDate.value)
    numberOfDays = Math.max(1, numberOfDays || 1)

    if (Number.isNaN(date.getTime())) return []

    return Array.from({ length: numberOfDays }, (_, index) => {
      const weekDate = new Date(date)
      weekDate.setDate(date.getDate() + index)
      return weekDate
    })
  })
}
