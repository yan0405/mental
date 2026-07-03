import { mockSession, mockTasks } from './mock'
import { request, withFallback } from '@/utils/request'
import type { AssessmentSession, AssessmentTask } from '@/types/assessment'

export function getAssessments(status?: string) {
  const url = status && status !== 'all' ? `/assessments?status=${status}` : '/assessments'
  const fallback = status && status !== 'all' ? mockTasks.filter((item) => item.status === status) : mockTasks

  return withFallback(
    () => request<AssessmentTask[]>({ url }),
    fallback
  )
}

export function createAssessmentSession(assessmentId: number) {
  return withFallback(
    () =>
      request<AssessmentSession>({
        url: '/assessment-sessions',
        method: 'POST',
        data: { assessmentId }
      }),
    { ...mockSession, assessmentId, taskId: assessmentId }
  )
}

export function getAssessmentSession(sessionId: string) {
  return withFallback(
    () => request<AssessmentSession>({ url: `/assessment-sessions/${sessionId}` }),
    { ...mockSession, sessionId }
  )
}

export function saveAssessmentAnswer(sessionId: string, questionId: number, optionId: number) {
  return withFallback(
    () =>
      request<{ saved: boolean }>({
        url: `/assessment-sessions/${sessionId}/answers`,
        method: 'PUT',
        data: { questionId, optionId }
      }),
    { saved: true }
  )
}

export function submitAssessmentSession(sessionId: string) {
  return withFallback(
    () =>
      request<{ reportId: number }>({
        url: `/assessment-sessions/${sessionId}/submit`,
        method: 'POST'
      }),
    { reportId: 1 }
  )
}
