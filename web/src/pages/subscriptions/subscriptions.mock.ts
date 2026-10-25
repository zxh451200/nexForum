import { defineMock } from '@/framework/request/mock'
import type { SubscriptionItem, SubscriptionStatus } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: SubscriptionItem[] = [
  {
    targetType: 'topic',
    targetId: '1880000000000000101',
    title: 'How do you organize a large community forum?',
    createdAt: T,
  },
  {
    targetType: 'category',
    targetId: '1880000000000000102',
    title: 'Announcements',
    createdAt: T,
  },
]

defineMock([
  {
    method: 'GET',
    url: '/subscriptions/mine',
    handler: ({ query }): SubscriptionItem[] => {
      const type = typeof query.targetType === 'string' ? query.targetType : ''
      return items.filter((item) => !type || item.targetType === type)
    },
  },
  {
    method: 'GET',
    url: '/subscriptions/status',
    handler: ({ query }): SubscriptionStatus => ({
      subscribed: items.some(
        (item) => item.targetType === query.targetType && item.targetId === query.targetId,
      ),
    }),
  },
  {
    method: 'PUT',
    url: '/subscriptions',
    handler: ({ body }): SubscriptionStatus => {
      const targetType = String(body?.targetType ?? '')
      const targetId = String(body?.targetId ?? '')
      if (!items.some((item) => item.targetType === targetType && item.targetId === targetId)) {
        items = [
          {
            targetType,
            targetId,
            title: targetType === 'category' ? 'Category' : 'Topic',
            createdAt: new Date().toISOString(),
          },
          ...items,
        ]
      }
      return { subscribed: true }
    },
  },
  {
    method: 'DELETE',
    url: '/subscriptions',
    handler: ({ query }): SubscriptionStatus => {
      items = items.filter(
        (item) => item.targetType !== query.targetType || item.targetId !== query.targetId,
      )
      return { subscribed: false }
    },
  },
])
