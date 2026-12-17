import { createRouter } from 'sv-router'

import Home from './pages/Home.svelte'
import Charts from './pages/Charts.svelte'
import Live from './pages/Live.svelte'

export const { p, navigate, isActive, route } = createRouter({
  '/': Home,
  '/charts': Charts,
  '/live': Live
})
