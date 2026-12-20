import { useDark, useToggle } from '@vueuse/core'

export function useTheme() {
  const isDark = useDark({
    selector: 'html',
    attribute: 'class',
    valueDark: 'dark',
    valueLight: 'light',
    storageKey: 'e-roga-theme',
  })

  return {
    isDark,
    toggleTheme: useToggle(isDark),
  }
}
