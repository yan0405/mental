export function formatPercent(value: number) {
  return `${Math.round(value)}%`
}

export function statusText(status: string) {
  const map: Record<string, string> = {
    not_started: '未开始',
    in_progress: '进行中',
    completed: '已完成'
  }
  return map[status] || status
}

export function statusButtonText(status: string) {
  if (status === 'in_progress') return '继续测评'
  if (status === 'completed') return '查看报告'
  return '开始测评'
}
