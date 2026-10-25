const TZ_KEY = 'nex-timezone'

/** 用户偏好时区（个人中心写入 localStorage）；非法值回退浏览器时区。 */
export function activeTimeZone(): string | undefined {
  if (typeof window === 'undefined') return undefined
  const value = localStorage.getItem(TZ_KEY)?.trim()
  if (!value) return undefined
  try {
    new Intl.DateTimeFormat('en-US', { timeZone: value })
    return value
  } catch {
    return undefined
  }
}

/** 统一按用户时区格式化绝对时间；无效值返回占位符。 */
export function formatDateTimeLocalized(
  locale: string | undefined,
  value: string | null | undefined,
  options: Intl.DateTimeFormatOptions,
): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat(locale, { ...options, timeZone: activeTimeZone() }).format(date)
}

export { TZ_KEY }
