import { mockHomeOverview } from './mock'
import { request, withFallback } from '@/utils/request'
import type { HomeOverview } from '@/types/home'

export function getHomeOverview() {
  return withFallback(
    () => request<HomeOverview>({ url: '/home/overview' }),
    mockHomeOverview
  )
}
