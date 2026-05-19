export function fmtTime(s?: string | null): string {
  if (!s) return '-'
  const d = new Date(s)
  if (isNaN(d.getTime())) return s || '-'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function severityLabel(s: string) {
  switch (s) {
    case 'critical':
      return '严重'
    case 'warning':
      return '警告'
    case 'info':
      return '提示'
    default:
      return s
  }
}

export function severityTag(s: string): 'danger' | 'warning' | 'info' | 'primary' {
  switch (s) {
    case 'critical':
      return 'danger'
    case 'warning':
      return 'warning'
    case 'info':
      return 'info'
    default:
      return 'primary'
  }
}

export function connStatusLabel(s: string) {
  switch (s) {
    case 'ok':
      return '在线'
    case 'fail':
      return '异常'
    case 'testing':
      return '检测中'
    default:
      return '未检测'
  }
}

export function connStatusTag(s: string): 'success' | 'danger' | 'warning' | 'info' {
  switch (s) {
    case 'ok':
      return 'success'
    case 'fail':
      return 'danger'
    case 'testing':
      return 'warning'
    default:
      return 'info'
  }
}

export function healthLabel(s: string) {
  switch (s) {
    case 'ok':
      return '正常'
    case 'warning':
      return '警告'
    case 'critical':
      return '严重'
    default:
      return '未知'
  }
}

export function healthTag(s: string): 'success' | 'warning' | 'danger' | 'info' {
  switch (s) {
    case 'ok':
      return 'success'
    case 'warning':
      return 'warning'
    case 'critical':
      return 'danger'
    default:
      return 'info'
  }
}

/** 返回 BMC Web 主入口（用于"打开 BMC"按钮） */
export function bmcWebUrl(bmcIP: string): string {
  if (!bmcIP) return ''
  return `https://${bmcIP}/`
}
