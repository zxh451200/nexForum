import { defineMock, mockError } from '@/framework/request/mock'

// 仅补合并接口；主题选择与 /topics/:id 校验复用 topic.mock 的演示数据。
defineMock([
  {
    method: 'POST',
    url: '/topics/:id/merge',
    handler: ({ params, body }) => {
      const targetId = String(body?.targetId ?? '')
      if (!targetId) mockError(400, '请选择目标主题')
      if (targetId === params.id) mockError(400, '不能合并到自身')
      return { sourceId: params.id, targetId, movedReplies: 3 }
    },
  },
])
