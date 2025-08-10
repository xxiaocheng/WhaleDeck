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
 

