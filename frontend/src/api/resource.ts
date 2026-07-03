import { mockResources, mockServices } from './mock'
import { request, withFallback } from '@/utils/request'
import type { ConsultationService, PsychologyResource } from '@/types/resource'

export function getResources() {
  return withFallback(
    () => request<PsychologyResource[]>({ url: '/resources' }),
    mockResources
  )
}

export function getConsultationServices() {
  return withFallback(
    () => request<ConsultationService[]>({ url: '/consultation/services' }),
    mockServices
  )
}

export function createConsultationAppointment(serviceId: number, appointmentTime: string, remark: string) {
  return withFallback(
    () =>
      request<{ id: number }>({
        url: '/consultation/appointments',
        method: 'POST',
        data: { serviceId, appointmentTime, remark }
      }),
    { id: Date.now() }
  )
}
