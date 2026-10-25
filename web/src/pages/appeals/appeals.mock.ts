import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { AdminAppeal, AppealCandidate, AppealStatus, AppealView, MyAppeal } from './api'

const T = '2026-09-20T08:30:00.000Z'
const T2 = '2026-09-22T14:10:00.000Z'
const ME = '1880000000000000700'

let candidates: AppealCandidate[] = [
  {
    reportId: '1880000000000000901',
    targetType: 'topic',
    targetId: '1880000000000000101',
    title: '如何理解多租户隔离的数据访问边界？',
    actionTaken: 'hide',
    resolution: '内容包含未脱敏的内部信息，先隐藏等待作者修改。',
    decidedAt: T,
    appealStatus: '',
  },
  {
    reportId: '1880000000000000902',
    targetType: 'reply',
    targetId: '1880000000000000102',
    title: '我补充一下配置示例，供大家参考……',
    actionTaken: 'delete',
    resolution: '被判定为重复灌水。',
    decidedAt: T,
    appealStatus: 'pending',
  },
  {
    reportId: '1880000000000000903',
    targetType: 'topic',
    targetId: '1880000000000000103',
    title: '关于插件机制与权限边界的讨论',
    actionTaken: 'hide',
    resolution: '存在争议内容，暂时隐藏。',
    decidedAt: T2,
    appealStatus: '',
  },
]

let appeals: AdminAppeal[] = [
  {
    id: '1880000000000000801',
    reportId: '1880000000000000902',
    userId: ME,
    reason: '这段回复是配置示例，不是重复灌水，请管理员复核。',
    status: 'pending',
    resolution: '',
    resolvedBy: '',
    targetType: 'reply',
    targetId: '1880000000000000102',
    targetTitle: '我补充一下配置示例，供大家参考……',
    targetAuthorId: ME,
    reporterId: '1880000000000000601',
    actionTaken: 'delete',
    createdAt: T2,
    updatedAt: T2,
  },
  {
    id: '1880000000000000802',
    reportId: '1880000000000000904',
    userId: ME,
    reason: '主题内容已经修改，相关敏感信息已移除，申请恢复。',
    status: 'accepted',
    resolution: '复核后确认已修正，内容已恢复。',
    resolvedBy: '1880000000000000501',
    targetType: 'topic',
    targetId: '1880000000000000104',
    targetTitle: '生产环境部署检查清单',
    targetAuthorId: ME,
    reporterId: '1880000000000000602',
    actionTaken: 'hide',
    createdAt: T,
    updatedAt: T2,
  },
]

function paginate<T>(rows: T[], query: Record<string, unknown>) {
  const page = Math.max(1, Number(query.page) || 1)
  const pageSize = Math.max(1, Number(query.pageSize) || 10)
  return {
    list: rows.slice((page - 1) * pageSize, page * pageSize),
    total: rows.length,
    page,
    pageSize,
  }
}

function toMine(row: AdminAppeal): MyAppeal {
  return {
    id: row.id,
    reportId: row.reportId,
    reason: row.reason,
    status: row.status,
    resolution: row.resolution,
    resolvedBy: row.resolvedBy,
    targetType: row.targetType,
    targetId: row.targetId,
    targetTitle: row.targetTitle,
    createdAt: row.createdAt,
    updatedAt: row.updatedAt,
  }
}

function findAppeal(id: string): AdminAppeal {
  return appeals.find((row) => row.id === id) ?? mockError(404, 'Appeal not found')
}

// 固定路径必须先于参数路径注册；这里的路径段数不同，顺序不会互相遮挡。
defineMock([
  {
    method: 'GET',
    url: '/report-appeals/candidates',
    handler: () => candidates,
  },
  {
    method: 'GET',
    url: '/report-appeals/mine',
    handler: ({ query }) => paginate(appeals.filter((row) => row.userId === ME).map(toMine), query),
  },
  {
    method: 'GET',
    url: '/report-appeals',
    handler: ({ query }) => {
      const status = String(query.status ?? '')
      const rows = status ? appeals.filter((row) => row.status === status) : appeals
      return paginate(rows, query)
    },
  },
  {
    method: 'POST',
    url: '/reports/:id/appeal',
    handler: ({ params, body }) => {
      const item = candidates.find((row) => row.reportId === params.id)
      if (!item) mockError(404, 'Report not found')
      if (item.appealStatus) mockError(409, 'Appeal already submitted')
      const reason = String(body?.reason ?? '').trim()
      const count = Array.from(reason).length
      if (count < 10) mockError(400, 'Appeal reason must be at least 10 characters')
      if (count > 2000) mockError(400, 'Appeal reason cannot exceed 2000 characters')

      const now = new Date().toISOString()
      const row: AdminAppeal = {
        id: genId(),
        reportId: item.reportId,
        userId: ME,
        reason,
        status: 'pending',
        resolution: '',
        resolvedBy: '',
        targetType: item.targetType,
        targetId: item.targetId,
        targetTitle: item.title,
        targetAuthorId: ME,
        reporterId: '1880000000000000601',
        actionTaken: item.actionTaken,
        createdAt: now,
        updatedAt: now,
      }
      appeals = [row, ...appeals]
      candidates = candidates.map((c) =>
        c.reportId === item.reportId ? { ...c, appealStatus: 'pending' as AppealStatus } : c,
      )
      const view: AppealView = {
        id: row.id,
        reportId: row.reportId,
        userId: row.userId,
        reason: row.reason,
        status: row.status,
        resolvedBy: row.resolvedBy,
        resolution: row.resolution,
        createdAt: row.createdAt,
        updatedAt: row.updatedAt,
      }
      return view
    },
  },
  {
    method: 'POST',
    url: '/report-appeals/:id/decide',
    handler: ({ params, body }) => {
      const row = findAppeal(params.id)
      if (row.status !== 'pending') mockError(409, 'Appeal already decided')
      const decision = String(body?.decision ?? '')
      if (decision !== 'accept' && decision !== 'reject') mockError(400, 'Unsupported decision')
      const nextStatus: AppealStatus = decision === 'accept' ? 'accepted' : 'rejected'
      const now = new Date().toISOString()
      const resolution = String(body?.resolution ?? '').trim()
      if (Array.from(resolution).length > 2000) mockError(400, 'Resolution cannot exceed 2000 characters')

      appeals = appeals.map((item) =>
        item.id === row.id
          ? { ...item, status: nextStatus, resolution, resolvedBy: '1880000000000000501', updatedAt: now }
          : item,
      )
      candidates = candidates.map((c) =>
        c.reportId === row.reportId ? { ...c, appealStatus: nextStatus } : c,
      )
      const updated = findAppeal(row.id)
      const view: AppealView = {
        id: updated.id,
        reportId: updated.reportId,
        userId: updated.userId,
        reason: updated.reason,
        status: updated.status,
        resolvedBy: updated.resolvedBy,
        resolution: updated.resolution,
        createdAt: updated.createdAt,
        updatedAt: updated.updatedAt,
      }
      return view
    },
  },
])
