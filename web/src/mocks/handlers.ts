import { http, HttpResponse } from 'msw'

const mockWorkouts = [
  {
    id: 'demo-workout-1a',
    title: 'Forza - parte superiore',
    workoutNumber: 1,
    dayOffset: 0,
    sets: [
      { ID: 'demo-set-1', Title: 'Panca piana', SetNumber: 1, Reps: 8 },
      { ID: 'demo-set-2', Title: 'Panca piana', SetNumber: 2, Reps: 6 },
    ],
  },
  {
    id: 'demo-workout-1b',
    title: 'Forza - parte inferiore',
    workoutNumber: 2,
    dayOffset: 0,
    sets: [
      { ID: 'demo-set-1', Title: 'Squat', SetNumber: 1, Reps: 8 },
      { ID: 'demo-set-2', Title: 'Stacchi', SetNumber: 2, Reps: 6 },
    ],
  },
  {
    id: 'demo-workout-2',
    title: 'Gambe',
    workoutNumber: 1,
    dayOffset: 2,
    sets: [{ ID: 'demo-set-3', Title: 'Squat', SetNumber: 1, Reps: 8 }],
  },
  {
    id: 'demo-workout-3',
    title: 'Recupero attivo',
    workoutNumber: 1,
    dayOffset: 4,
    sets: [],
  },
]

function parseDate(value: string | null): Date | null {
  if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return null

  const date = new Date(`${value}T00:00:00.000Z`)
  return Number.isNaN(date.getTime()) || date.toISOString().slice(0, 10) !== value ? null : date
}

export const handlers = [
  http.get('*/api/v1/users/:userId/workouts', ({ params, request }) => {
    const url = new URL(request.url)
    const fromDate = parseDate(url.searchParams.get('fromDate'))
    const toDate = parseDate(url.searchParams.get('toDate'))

    if (!fromDate || !toDate) {
      return HttpResponse.json({ error: 'invalid date format' }, { status: 400 })
    }

    const workouts = mockWorkouts.flatMap((workout) => {
      const date = new Date(fromDate)
      date.setUTCDate(date.getUTCDate() + workout.dayOffset)

      if (date < fromDate || date > toDate) return []

      return [
        {
          ID: workout.id,
          User: params.userId,
          Title: workout.title,
          WorkoutNumber: workout.workoutNumber,
          Notes: '',
          Date: date.toISOString(),
          Sets: workout.sets,
        },
      ]
    })

    return HttpResponse.json(workouts)
  }),
]
