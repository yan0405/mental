export type AssessmentStatus = 'not_started' | 'in_progress' | 'completed'

export interface AssessmentTask {
  id: number
  title: string
  description: string
  estimatedMinutes: number
  questionCount: number
  deadline: string
  status: AssessmentStatus
  progress: number
}

export interface AssessmentOption {
  id: number
  label: string
  content: string
  score: number
}

export interface AssessmentQuestion {
  id: number
  order: number
  content: string
  dimension: string
  options: AssessmentOption[]
}

export interface AssessmentSession {
  sessionId: string
  taskId: number
  assessmentId: number
  status: AssessmentStatus
  currentIndex: number
  answers: Record<number, number>
  questions: AssessmentQuestion[]
}
