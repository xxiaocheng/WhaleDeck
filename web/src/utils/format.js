// 通用时间格式化工具
// 统一格式：YYYY/MM/DD HH:mm:ss（受 locale 'zh-CN' 控制，具体字符由浏览器决定）
export function formatTime(input, options = {}) {
  if (input === null || input === undefined || input === '') return '-'
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '-'

  const locale = options.locale || 'zh-CN'
  const fmtOptions = options.format || {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  }
  return date.toLocaleString(locale, fmtOptions)
}

// 相对时间格式化（如：5分钟前）
export function formatFromNow(input) {
  if (input === null || input === undefined || input === '') return '-'
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '-'

  const now = new Date()
  const diffMs = now - date
  const diffSec = Math.floor(diffMs / 1000)
  const diffMin = Math.floor(diffSec / 60)
  const diffHour = Math.floor(diffMin / 60)
  const diffDay = Math.floor(diffHour / 24)

  if (diffSec < 60) return '刚刚'
  if (diffMin < 60) return `${diffMin}分钟前`
  if (diffHour < 24) return `${diffHour}小时前`
  if (diffDay < 30) return `${diffDay}天前`

  return formatTime(input, { format: { year: 'numeric', month: '2-digit', day: '2-digit' } })
}
