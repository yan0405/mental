import { mockReport } from './mock'
import { request, withFallback } from '@/utils/request'
import type { Report } from '@/types/report'

export function getLatestReport() {
  return withFallback(
    () => request<Report>({ url: '/reports/latest' }),
    mockReport
  )
}

export function getReports() {
  return withFallback(
    () => request<Report[]>({ url: '/reports' }),
    [mockReport]
  )
}
