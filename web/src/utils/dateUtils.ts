class InvalidDateError extends Error {
  constructor(message = 'Invalid Date') {
    super(message)
    this.name = 'InvalidDateError'
  }
}

export function formatHeaderDate(date: Date): string {
  return new Intl.DateTimeFormat('it-IT', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
  }).format(date)
}

export function formatDateInput(date: Date | undefined): string {
  if (!(date instanceof Date)) throw new InvalidDateError()
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function getDateKey(value: string | Date): string {
  if (typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return value
  }

  const date = value instanceof Date ? value : new Date(value)
  return Number.isNaN(date.getTime()) ? '' : formatDateInput(date)
}

export function parseDateString(date: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) {
    throw new Error(`Invalid date format: ${date}. Expected format is YYYY-MM-DD.`)
  }

  const [year, month, day] = date.split('-').map(Number)
  if (year && month && day) return new Date(year, month - 1, day)
  throw new Error(`Invalid date components: ${date}.`)
}

export function validateDateInput(date: Date | Date[]) {
    if (date instanceof Array) for (const d of date) validateDate(d)
    else if (date instanceof Date) validateDate(date)
    else throw new InvalidDateError()
}

function validateDate(date: Date) {
  if (Number.isNaN(date.getTime())) {
    throw new InvalidDateError()
  }
  const dateKey = getDateKey(date)
  if (!dateKey) {
    throw new InvalidDateError()
  }
}
