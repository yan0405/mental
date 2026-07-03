export type ReportLevel = 'low' | 'normal' | 'medium' | 'high'

export interface ReportDimension {
  code: string
  name: string
  score: number
  level: ReportLevel
  description: string
}

export interface ReportTrendPoint {
  date: string
  score: number
}

export interface Report {
  id: number
  date: string
  assessmentTitle: string
  totalScore: number
  maxScore: number
  levelText: string
  summary: string
  dimensions: ReportDimension[]
  trend: ReportTrendPoint[]
}
