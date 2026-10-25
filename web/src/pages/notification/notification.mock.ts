import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { Notification, NotificationForm } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: Notification[] = [
  {
    id: '1880000000000000001',
    title: 'Title 1',
    content: 'Content 1',
    type: 'Type 1',
    isRead: false,
    recipientId: '',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000002',
    title: 'Title 2',
    content: 'Content 2',
    type: 'Type 2',
    isRead: true,
    recipientId: '',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000003',
    title: 'Title 3',
    content: 'Content 3',
    type: 'Type 3',
    isRead: false,
    recipientId: '',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000004',
    title: 'Title 4',
    content: 'Content 4',
    type: 'Type 4',
    isRead: true,
    recipientId: '',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000005',
    title: 'Title 5',
    content: 'Content 5',
    type: 'Type 5',
    isRead: false,
    recipientId: '',
    createdAt: T,
    updatedAt: T,
  },
]

const find = (id: string) => items.find((x) => x.id === id) ?? mockError(404, 'Not found')
const order = (a: Notification, b: Notification) => b.id.localeCompare(a.id)

// 固定路径必须先于 /:id 注册
defineMock([
  {
    method: 'GET',
    url: '/notifications',
    handler: ({ query }) => {
      let rows = items.slice()
      const kw = String(query.keyword ?? '').trim().toLowerCase()
      if (kw) rows = rows.filter((x) => x.title.toLowerCase().includes(kw) || x.type.toLowerCase().includes(kw))
      if (query.recipientId) rows = rows.filter((x) => x.recipientId === query.recipientId)
      rows.sort(order)
      const page = Number(query.page ?? 1)
      const pageSize = Number(query.pageSize ?? 10)
      return { list: rows.slice((page - 1) * pageSize, page * pageSize), total: rows.length, page, pageSize }
    },
  },
  { method: 'GET', url: '/notifications/:id', handler: ({ params }) => find(params.id) },
  {
    method: 'POST',
    url: '/notifications',
    handler: ({ body }) => {
      const now = new Date().toISOString()
      const f = body as NotificationForm
      const row: Notification = { ...f, id: genId(), createdAt: now, updatedAt: now }
      items = [...items, row]
      return row
    },
  },
  {
    method: 'PUT',
    url: '/notifications/:id',
    handler: ({ params, body }) => {
      const cur = find(params.id)
      const next: Notification = { ...cur, ...(body as NotificationForm), id: cur.id, updatedAt: new Date().toISOString() }
      items = items.map((x) => (x.id === cur.id ? next : x))
      return next
    },
  },
  {
    method: 'DELETE',
    url: '/notifications/:id',
    handler: ({ params }) => {
      items = items.filter((x) => x.id !== params.id)
      return null
    },
  },
  {
    method: 'DELETE',
    url: '/notifications',
    handler: ({ query }) => {
      const ids = String(query.ids ?? '').split(',')
      items = items.filter((x) => !ids.includes(x.id))
      return null
    },
  },
])
