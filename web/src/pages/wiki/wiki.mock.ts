import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { Wiki, WikiForm } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: Wiki[] = [
  {
    id: '1880000000000000001',
    title: 'Title 1',
    slug: 'Slug 1',
    categoryId: '',
    content: 'Content 1',
    status: 'Status 1',
    version: 10,
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000002',
    title: 'Title 2',
    slug: 'Slug 2',
    categoryId: '',
    content: 'Content 2',
    status: 'Status 2',
    version: 20,
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000003',
    title: 'Title 3',
    slug: 'Slug 3',
    categoryId: '',
    content: 'Content 3',
    status: 'Status 3',
    version: 30,
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000004',
    title: 'Title 4',
    slug: 'Slug 4',
    categoryId: '',
    content: 'Content 4',
    status: 'Status 4',
    version: 40,
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000005',
    title: 'Title 5',
    slug: 'Slug 5',
    categoryId: '',
    content: 'Content 5',
    status: 'Status 5',
    version: 50,
    createdAt: T,
    updatedAt: T,
  },
]

const find = (id: string) => items.find((x) => x.id === id) ?? mockError(404, 'Not found')
const order = (a: Wiki, b: Wiki) => b.id.localeCompare(a.id)

// 固定路径必须先于 /:id 注册
defineMock([
  {
    method: 'GET',
    url: '/wikis',
    handler: ({ query }) => {
      let rows = items.slice()
      const kw = String(query.keyword ?? '').trim().toLowerCase()
      if (kw) rows = rows.filter((x) => x.title.toLowerCase().includes(kw) || x.slug.toLowerCase().includes(kw) || x.status.toLowerCase().includes(kw))
      if (query.categoryId) rows = rows.filter((x) => x.categoryId === query.categoryId)
      rows.sort(order)
      const page = Number(query.page ?? 1)
      const pageSize = Number(query.pageSize ?? 10)
      return { list: rows.slice((page - 1) * pageSize, page * pageSize), total: rows.length, page, pageSize }
    },
  },
  { method: 'GET', url: '/wikis/:id', handler: ({ params }) => find(params.id) },
  {
    method: 'POST',
    url: '/wikis',
    handler: ({ body }) => {
      const now = new Date().toISOString()
      const f = body as WikiForm
      const row: Wiki = { ...f, id: genId(), createdAt: now, updatedAt: now }
      items = [...items, row]
      return row
    },
  },
  {
    method: 'PUT',
    url: '/wikis/:id',
    handler: ({ params, body }) => {
      const cur = find(params.id)
      const next: Wiki = { ...cur, ...(body as WikiForm), id: cur.id, updatedAt: new Date().toISOString() }
      items = items.map((x) => (x.id === cur.id ? next : x))
      return next
    },
  },
  {
    method: 'DELETE',
    url: '/wikis/:id',
    handler: ({ params }) => {
      items = items.filter((x) => x.id !== params.id)
      return null
    },
  },
  {
    method: 'DELETE',
    url: '/wikis',
    handler: ({ query }) => {
      const ids = String(query.ids ?? '').split(',')
      items = items.filter((x) => !ids.includes(x.id))
      return null
    },
  },
])
