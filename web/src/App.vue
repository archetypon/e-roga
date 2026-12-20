<script setup lang="ts">
import { useTheme } from '@/composables/useTheme'
import { Button } from '@/components/ui/button'

import { IconSunMoon } from '@tabler/icons-vue'

const { isDark, toggleTheme } = useTheme()
</script>

<template>
  <div class="min-h-screen bg-background text-foreground">
    <header class="border-b">
      <nav
        class="mx-auto flex h-14 items-center justify-between px-4"
        aria-label="Navigazione principale"
      >
        <Menubar>
          <MenubarMenu >
            <MenubarTrigger class="px-6">
              <RouterLink to="/calendar" class="font-semibold"> e-roga </RouterLink>
            </MenubarTrigger>
            <MenubarTrigger >
              <RouterLink
                to="/calendar"
                class="text-sm text-muted-foreground hover:text-foreground"
                active-class="text-foreground"
              >
                Calendar
              </RouterLink>
            </MenubarTrigger>
          </MenubarMenu>
        </Menubar>

        <Button
          variant="outline"
          class="rounded-full"
          size="icon-sm"
          :aria-label="isDark ? 'Attiva tema chiaro' : 'Attiva tema scuro'"
          @click="toggleTheme()"
        >
          <IconSunMoon />
        </Button>
      </nav>
    </header>

    <RouterView class="px-4 py-6" />
  </div>
</template>
