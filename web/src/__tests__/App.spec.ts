import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import App from '../App.vue'

describe('App', () => {
  it('renders the main menu and toggles the dark theme', async () => {
    document.documentElement.classList.remove('dark')

    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        {
          path: '/calendar',
          component: { template: '<main>Calendario</main>' },
        },
      ],
    })

    await router.push('/calendar')
    await router.isReady()

    const wrapper = mount(App, {
      global: {
        plugins: [router],
      },
    })

    expect(wrapper.get('nav').text()).toContain('e-roga')
    expect(wrapper.get('nav').text()).toContain('Calendar')

    await wrapper.get('button').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })
})
