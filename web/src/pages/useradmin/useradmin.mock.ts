import { defineMock, genId, mockError } from '@/framework/request/mock'
import type { SanctionKind, UserSanction, UserWarning } from './api'

/** 与框架 user.mock 的种子 ID 一致，便于在 mock 模式下直接演示。 */
const DEMO_USER_ID = '1800000000000000001'
const at = (d: string) => `${d}T08:30:00.000Z`

const warningStore = new Map<string, UserWarning[]>([
  [
    DEMO_USER_ID,
    [
      {
        id: genId(),
        userId: DEMO_USER_ID,
        reason: 'Repeated off-topic replies after a prior reminder.',
        createdAt: at('2026-05-10'),
        createdBy: 'admin',
      },
    ],
  ],
])

const sanctionStore = new Map<string, UserSanction[]>([
  [
    DEMO_USER_ID,
    [
      {
        id: genId(),
        userId: DEMO_USER_ID,
        kind: 'suspend',
        reason: 'Posting promotional links in multiple topics.',
        createdAt: at('2026-05-12'),
        expiresAt: new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString(),
        createdBy: 'admin',
      },
    ],
  ],
])

const listWarnings = (userId: string) => {
  if (!warningStore.has(userId)) warningStore.set(userId, [])
  return warningStore.get(userId)!
}

const listSanctions = (userId: string) => {
  if (!sanctionStore.has(userId)) sanctionStore.set(userId, [])
  return sanctionStore.get(userId)!
}

const readReason = (body: unknown): string => {
  const reason = typeof (body as { reason?: unknown })?.reason === 'string' ? (body as { reason: string }).reason.trim() : ''
  if (reason.length < 5 || reason.length > 500) mockError(422, 'Reason must be 5-500 characters')
  return reason
}

defineMock([
  {
    method: 'GET',
    url: '/users/:id/warnings',
    handler: ({ params }) => listWarnings(params.id),
  },
  {
    method: 'POST',
    url: '/users/:id/warnings',
    handler: ({ params, body }) => {
      const row: UserWarning = {
        id: genId(),
        userId: params.id,
        reason: readReason(body),
        createdAt: new Date().toISOString(),
        createdBy: 'admin',
      }
      warningStore.set(params.id, [row, ...listWarnings(params.id)])
      return row
    },
  },
  {
    method: 'GET',
    url: '/users/:id/sanctions',
    handler: ({ params }) => listSanctions(params.id),
  },
  {
    method: 'POST',
    url: '/users/:id/sanctions',
    handler: ({ params, body }) => {
      const kind: SanctionKind = body?.kind === 'ban' ? 'ban' : 'suspend'
      const expiresAt = kind === 'suspend' && typeof body?.expiresAt === 'string' ? body.expiresAt : null
      const row: UserSanction = {
        id: genId(),
        userId: params.id,
        kind,
        reason: readReason(body),
        createdAt: new Date().toISOString(),
        expiresAt,
        createdBy: 'admin',
      }
      sanctionStore.set(params.id, [row, ...listSanctions(params.id)])
      return row
    },
  },
  {
    method: 'DELETE',
    url: '/users/:id/sanctions/:sid',
    handler: ({ params }) => {
      const rows = listSanctions(params.id)
      if (!rows.some((row) => row.id === params.sid)) mockError(404, 'Sanction not found')
      sanctionStore.set(params.id, rows.filter((row) => row.id !== params.sid))
      return null
    },
  },
])
