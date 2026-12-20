<script setup lang="ts">
import { computed, ref, type ComputedRef } from 'vue'
import { formatDateInput } from '@/utils/dateUtils'
import { computeWeekDates } from '@/composables/useDates'
import { useWorkouts, type Workout } from '@/composables/useWorkouts'
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Label } from '@/components/ui/label'
import { Item, ItemContent, ItemGroup, ItemTitle } from '@/components/ui/item'
import { DatePicker } from '@/components/calendar'
import { Field } from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'

import { IconSquarePlus } from '@tabler/icons-vue'

type CalendarRow = {
  id: string
  workouts: Workout[]
}

const selectedDate = ref(formatDateInput(new Date()))
const user = ref(import.meta.env.DEV || import.meta.env.MODE === 'preview' ? 'demo' : '')

const weekDates = computeWeekDates(selectedDate, 7)
const { data } = useWorkouts(weekDates, user)

const dateKeys = computed(() => weekDates.value.map((date) => formatDateInput(date)))

const calendarRows: ComputedRef<CalendarRow[]> = computed(() => {
  const workoutsByDate: CalendarRow[] = []

  for (const dateKey of dateKeys.value) {
    workoutsByDate.push({
      id: `row-${dateKey}`,
      workouts:
        data.value
          ?.filter((workout) => formatDateInput(new Date(workout.date)) === dateKey)
          .sort((a, b) => a.workout_number - b.workout_number) ?? [],
    })
  }

  return workoutsByDate
})
</script>

<template>
  <main>
    <div class="mx-auto flex justify-start pb-6">
      <Field class="w-auto pr-6">
        <Label for="calendar-date">Seleziona una data</Label>
        <DatePicker v-model="selectedDate" id="calendar-date" />
      </Field>
      <Field class="w-auto">
        <Label for="user">Inserisci l'utente</Label>
        <Select id="user" :modelValue="user">
          <SelectTrigger>
            <SelectValue placeholder="Choose department" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="demo"> demo </SelectItem>
          </SelectContent>
        </Select>
      </Field>
    </div>

    <div
      class="overflow-x-auto [&_tr]:hover:bg-transparent [&_tr]:focus:outline-none [&_tr]:focus-visible:ring-0 [&_tr]:data-[state=selected]:bg-transparent [&_tr]:data-highlighted:bg-transparent [&_th]:focus:outline-none [&_th]:focus-visible:ring-0 [&_td]:focus:outline-none [&_td]:focus-visible:ring-0"
    >
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead v-for="dateKey in dateKeys" :key="dateKey" class="w-1/7 text-center">
              {{ dateKey }}
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow>
            <TableCell v-for="row in calendarRows" :key="row.id" class="align-top">
              <ItemGroup class="gap-1.5">
                <Item v-for="workout in row.workouts" :key="workout.id" variant="outline" size="sm">
                  <ItemContent>
                    <ItemTitle>
                      <span v-if="workout.workout_number > 0">{{ workout.workout_number }}.</span>
                      {{ workout.title ?? workout.id }}
                    </ItemTitle>
                  </ItemContent>
                </Item>
              </ItemGroup>
            </TableCell>
          </TableRow>
        </TableBody>
        <TableFooter>
          <TableRow>
            <TableCell v-for="dateKey in dateKeys" :key="dateKey" class="text-center">
              <Button variant="outline" size="icon-sm" aria-label="Add Workout">
                <IconSquarePlus />
              </Button>
            </TableCell>
          </TableRow>
        </TableFooter>
      </Table>
    </div>
  </main>
</template>
