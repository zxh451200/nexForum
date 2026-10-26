/** 通知标题/内容本地化：moderation.decision 的 content 存稳定动作码。 */
export function isModerationNotice(type: string): boolean {
  return type === 'moderation.decision'
}

export function moderationContentKey(content: string): string {
  switch (content) {
    case 'hide':
      return 'notification.moderation.hide'
    case 'delete':
      return 'notification.moderation.delete'
    case 'reject':
      return 'notification.moderation.reject'
    default:
      return 'notification.moderation.resolve'
  }
}
