import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { Tag, TagForm } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: Tag[] = [
  {
    id: '1880000000000000001',
    name: 'Name 1',
    description: 'Description 1',
    color: 'Color 1',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000002',
    name: 'Name 2',
    description: 'Description 2',
    color: 'Color 2',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000003',
    name: 'Name 3',
    description: 'Description 3',
    color: 'Color 3',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000004',
    name: 'Name 4',
    description: 'Description 4',
    color: 'Color 4',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000005',
    name: 'Name 5',
    description: 'Description 5',
    color: 'Color 5',
    createdAt: T,
    updatedAt: T,
  },
]

const find = (id: string) => items.find((x) => x.id === id) ?? mockError(404, 'Not found')
const order = (a: Tag, b: Tag) => b.id.localeCompare(a.id)

// 固定路径必须先于 /:id 注册
defineMock([
  {
    method: 'GET',
    url: '/tags',
    handler: ({ query }) => {
      let rows = items.slice()
      const kw = String(query.keyword ?? '').trim().toLowerCase()
      if (kw) rows = rows.filter((x) => x.name.toLowerCase().includes(kw) || x.color.toLowerCase().includes(kw))
      rows.sort(order)
      const page = Number(query.page ?? 1)
      const pageSize = Number(query.pageSize ?? 10)
      return { list: rows.slice((page - 1) * pageSize, page * pageSize), total: rows.length, page, pageSize }
    },
  },
  { method: 'GET', url: '/tags/:id', handler: ({ params }) => find(params.id) },
  {
    method: 'POST',
    url: '/tags',
    handler: ({ body }) => {
      const now = new Date().toISOString()
      const f = body as TagForm
      const row: Tag = { ...f, id: genId(), createdAt: now, updatedAt: now }
      items = [...items, row]
      return row
    },
  },
  {
    method: 'PUT',
    url: '/tags/:id',
    handler: ({ params, body }) => {
      const cur = find(params.id)
      const next: Tag = { ...cur, ...(body as TagForm), id: cur.id, updatedAt: new Date().toISOString() }
      items = items.map((x) => (x.id === cur.id ? next : x))
      return next
    },
  },
  {
    method: 'DELETE',
    url: '/tags/:id',
    handler: ({ params }) => {
      items = items.filter((x) => x.id !== params.id)
      return null
    },
  },
  {
    method: 'DELETE',
    url: '/tags',
    handler: ({ query }) => {
      const ids = String(query.ids ?? '').split(',')
      items = items.filter((x) => !ids.includes(x.id))
      return null
    },
  },
])
