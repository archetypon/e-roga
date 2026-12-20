import { formatDateInput, validateDateInput } from '@/utils/dateUtils'
import { useQuery, type UseQueryReturnType } from '@tanstack/vue-query'
import type { ComputedRef, Ref } from 'vue'

export type WorkoutSet = {
  id: string
  title: string
  set_number: number
  reps: number
}

export type Workout = {
  id: string
  title: string
  workout_number: number
  date: string | Date
  sets: WorkoutSet[] | null
}

type ApiWorkoutSet = {
  ID: string
  Title: string
  SetNumber: number
  Reps: number
}

type ApiWorkout = {
  ID: string
  Title: string
  WorkoutNumber: number
  Date: string
  Sets: ApiWorkoutSet[] | null
}

export function useWorkouts(
  date: ComputedRef<Date[]>,
  user: Ref<string, string>,
): UseQueryReturnType<Workout[], Error> {
  return useQuery({
    queryKey: ['workouts', date, user],
    queryFn: async () => {
      if (!date.value || date.value.length === 0) {
        throw new Error('No date provided')
      }
      const workouts: Workout[] = []

      try {
        validateDateInput(date.value)
        const sortedDates = [...date.value].sort((a, b) => a.getTime() - b.getTime())
        workouts.push(
          ...(await readWorkoutsFromApi(
            user.value,
            formatDateInput(sortedDates[0]),
            formatDateInput(sortedDates[sortedDates.length - 1]),
          )),
        )
      } catch (err: unknown) {
        // TODO this should show a popup
        console.error(err)
      } finally {
        return workouts
      }
    },
    staleTime: 1000 * 60 * 5,
  })
}

async function readWorkoutsFromApi(
  user: string,
  fromDate: string,
  toDate: string,
): Promise<Workout[]> {
  let response: Response
  try {
    response = await fetch(
      '/api/v1/users/' +
        encodeURIComponent(user) +
        '/workouts?fromDate=' +
        fromDate +
        '&toDate=' +
        toDate,
    )
  } catch (error) {
    console.error('Error fetching workouts:', error)
    return []
  }
  const data = (await response.json()) as ApiWorkout[]
  return data.map((workout) => ({
    id: workout.ID,
    title: workout.Title,
    workout_number: workout.WorkoutNumber,
    date: workout.Date,
    sets:
      workout.Sets?.map((set) => ({
        id: set.ID,
        title: set.Title,
        set_number: set.SetNumber,
        reps: set.Reps,
      })) ?? null,
  }))
}
