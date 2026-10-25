import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'assistant',
    component: lazy(() => import('./AssistantPage')),
    menu: { title: 'assistant.menu', icon: 'Sparkles', order: 140, group: 'content' },
  },
]
