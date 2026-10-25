import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'leaderboard',
    component: lazy(() => import('./LeaderboardPage')),
    menu: { title: 'leaderboard.menu', icon: 'Trophy', order: 150, group: 'content' },
  },
]
