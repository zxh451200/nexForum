import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { Report, ReportForm } from './api'

const T = '2025-03-01T10:00:00.000Z'

let items: Report[] = [
  {
    id: '1880000000000000001',
    targetType: 'Target Type 1',
    targetId: 10,
    reasonCode: 'Reason Code 1',
    reasonText: 'Reason Text 1',
    status: 'Status 1',
    reporterId: '',
    resolvedBy: '',
    resolution: 'Resolution 1',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000002',
    targetType: 'Target Type 2',
    targetId: 20,
    reasonCode: 'Reason Code 2',
    reasonText: 'Reason Text 2',
    status: 'Status 2',
    reporterId: '',
    resolvedBy: '',
    resolution: 'Resolution 2',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000003',
    targetType: 'Target Type 3',
    targetId: 30,
    reasonCode: 'Reason Code 3',
    reasonText: 'Reason Text 3',
    status: 'Status 3',
    reporterId: '',
    resolvedBy: '',
    resolution: 'Resolution 3',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000004',
    targetType: 'Target Type 4',
    targetId: 40,
    reasonCode: 'Reason Code 4',
    reasonText: 'Reason Text 4',
    status: 'Status 4',
    reporterId: '',
    resolvedBy: '',
    resolution: 'Resolution 4',
    createdAt: T,
    updatedAt: T,
  },
  {
    id: '1880000000000000005',
    targetType: 'Target Type 5',
    targetId: 50,
    reasonCode: 'Reason Code 5',
    reasonText: 'Reason Text 5',
    status: 'Status 5',
    reporterId: '',
    resolvedBy: '',
    resolution: 'Resolution 5',
    createdAt: T,
    updatedAt: T,
  },
]

const find = (id: string) => items.find((x) => x.id === id) ?? mockError(404, 'Not found')
const order = (a: Report, b: Report) => b.id.localeCompare(a.id)

// 固定路径必须先于 /:id 注册
defineMock([
  {
    method: 'GET',
    url: '/reports',
    handler: ({ query }) => {
      let rows = items.slice()
      const kw = String(query.keyword ?? '').trim().toLowerCase()
      if (kw) rows = rows.filter((x) => x.targetType.toLowerCase().includes(kw) || x.reasonCode.toLowerCase().includes(kw) || x.status.toLowerCase().includes(kw))
      if (query.reporterId) rows = rows.filter((x) => x.reporterId === query.reporterId)
      if (query.resolvedBy) rows = rows.filter((x) => x.resolvedBy === query.resolvedBy)
      rows.sort(order)
      const page = Number(query.page ?? 1)
      const pageSize = Number(query.pageSize ?? 10)
      return { list: rows.slice((page - 1) * pageSize, page * pageSize), total: rows.length, page, pageSize }
    },
  },
  { method: 'GET', url: '/reports/:id', handler: ({ params }) => find(params.id) },
  {
    method: 'POST',
    url: '/reports',
    handler: ({ body }) => {
      const now = new Date().toISOString()
      const f = body as ReportForm
      const row: Report = { ...f, id: genId(), createdAt: now, updatedAt: now }
      items = [...items, row]
      return row
    },
  },
  {
    method: 'PUT',
    url: '/reports/:id',
    handler: ({ params, body }) => {
      const cur = find(params.id)
      const next: Report = { ...cur, ...(body as ReportForm), id: cur.id, updatedAt: new Date().toISOString() }
      items = items.map((x) => (x.id === cur.id ? next : x))
      return next
    },
  },
  {
    method: 'DELETE',
    url: '/reports/:id',
    handler: ({ params }) => {
      items = items.filter((x) => x.id !== params.id)
      return null
    },
  },
  {
    method: 'DELETE',
    url: '/reports',
    handler: ({ query }) => {
      const ids = String(query.ids ?? '').split(',')
      items = items.filter((x) => !ids.includes(x.id))
      return null
    },
  },
])
