import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { Reply, ReplyForm } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: Reply[] = [
  {
    id: '1880000000000000001',
    topicId: '',
    authorId: '',
    content: 'Content 1',
    parentId: '',
    status: 'Status 1',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000002',
    topicId: '',
    authorId: '',
    content: 'Content 2',
    parentId: '',
    status: 'Status 2',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000003',
    topicId: '',
    authorId: '',
    content: 'Content 3',
    parentId: '',
    status: 'Status 3',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000004',
    topicId: '',
    authorId: '',
    content: 'Content 4',
    parentId: '',
    status: 'Status 4',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000005',
    topicId: '',
    authorId: '',
    content: 'Content 5',
    parentId: '',
    status: 'Status 5',
    createdAt: T,
    updatedAt: T,
  },
]

const find = (id: string) => items.find((x) => x.id === id) ?? mockError(404, 'Not found')
const order = (a: Reply, b: Reply) => b.id.localeCompare(a.id)

// 固定路径必须先于 /:id 注册
defineMock([
  {
    method: 'GET',
    url: '/replies',
    handler: ({ query }) => {
      let rows = items.slice()
      const kw = String(query.keyword ?? '').trim().toLowerCase()
      if (kw) rows = rows.filter((x) => x.status.toLowerCase().includes(kw))
      if (query.topicId) rows = rows.filter((x) => x.topicId === query.topicId)
      if (query.authorId) rows = rows.filter((x) => x.authorId === query.authorId)
      if (query.parentId) rows = rows.filter((x) => x.parentId === query.parentId)
      rows.sort(order)
      const page = Number(query.page ?? 1)
      const pageSize = Number(query.pageSize ?? 10)
      return { list: rows.slice((page - 1) * pageSize, page * pageSize), total: rows.length, page, pageSize }
    },
  },
  { method: 'GET', url: '/replies/:id', handler: ({ params }) => find(params.id) },
  {
    method: 'POST',
    url: '/replies',
    handler: ({ body }) => {
      const now = new Date().toISOString()
      const f = body as ReplyForm
      const row: Reply = { ...f, id: genId(), createdAt: now, updatedAt: now }
      items = [...items, row]
      return row
    },
  },
  {
    method: 'PUT',
    url: '/replies/:id',
    handler: ({ params, body }) => {
      const cur = find(params.id)
      const next: Reply = { ...cur, ...(body as ReplyForm), id: cur.id, updatedAt: new Date().toISOString() }
      items = items.map((x) => (x.id === cur.id ? next : x))
      return next
    },
  },
  {
    method: 'DELETE',
    url: '/replies/:id',
    handler: ({ params }) => {
      items = items.filter((x) => x.id !== params.id)
      return null
    },
  },
  {
    method: 'DELETE',
    url: '/replies',
    handler: ({ query }) => {
      const ids = String(query.ids ?? '').split(',')
      items = items.filter((x) => !ids.includes(x.id))
      return null
    },
  },
])
