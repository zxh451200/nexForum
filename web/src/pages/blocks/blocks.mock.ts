import { defineMock } from '@/framework/request/mock'
import type { BlockedUser, BlockStatus } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: BlockedUser[] = [
  { userId: '1880000000000000011', createdAt: T },
  { userId: '1880000000000000012', createdAt: T },
]

// 固定路径必须先于 /:userId 注册。
defineMock([
  {
    method: 'GET',
    url: '/blocks/mine',
    handler: () => items.slice(),
  },
  {
    method: 'GET',
    url: '/blocks/status/:userId',
    handler: ({ params }): BlockStatus => ({
      blocked: items.some((item) => item.userId === params.userId),
    }),
  },
  {
    method: 'PUT',
    url: '/blocks/:userId',
    handler: ({ params }): BlockStatus => {
      if (!items.some((item) => item.userId === params.userId)) {
        items = [{ userId: params.userId, createdAt: new Date().toISOString() }, ...items]
      }
      return { blocked: true }
    },
  },
  {
    method: 'DELETE',
    url: '/blocks/:userId',
    handler: ({ params }): BlockStatus => {
      items = items.filter((item) => item.userId !== params.userId)
      return { blocked: false }
    },
  },
])
