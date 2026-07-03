import type { AssessmentTask } from './assessment'
import type { ReportTrendPoint } from './report'
import type { UserProfile } from './user'

export interface HomeOverview {
  user: UserProfile
  currentTask: AssessmentTask
  mentalIndex: {
    score: number
    levelText: string
    trend: ReportTrendPoint[]
  }
  privacyText: string
}
