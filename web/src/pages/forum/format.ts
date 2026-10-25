import type { CategoryNode } from './api'
import { activeTimeZone } from '@/lib/timezone'

/** 按界面语言格式化绝对时间；无效值返回占位符。 */
export function formatDateTime(locale: string, value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: activeTimeZone() }).format(date)
}

/** 从 HTML / 纯文本内容提取可读摘要，用于卡片预览（渲染端仍会转义）。 */
export function plainText(value: string): string {
  if (!value) return ''
  if (typeof DOMParser === 'undefined') return value.replace(/<[^>]*>/g, ' ')
  const doc = new DOMParser().parseFromString(value, 'text/html')
  return doc.body.textContent ?? ''
}

/** 在分类树中按 id 找名称。 */
export function findCategoryName(nodes: CategoryNode[], id?: string): string | undefined {
  if (!id) return undefined
  for (const node of nodes) {
    if (node.id === id) return node.name
    const hit = findCategoryName(node.children ?? [], id)
    if (hit) return hit
  }
  return undefined
}

/** 按界面语言格式化附件大小；无效值返回占位符。 */
export function formatFileSize(bytes: number, locale?: string): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes < 1024) return `${Math.round(bytes)} B`
  const units = ['KB', 'MB', 'GB', 'TB'] as const
  let value = bytes / 1024
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit += 1
  }
  const formatted = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(value)
  return `${formatted} ${units[unit]}`
}

