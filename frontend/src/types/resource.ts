export interface PsychologyResource {
  id: number
  title: string
  summary: string
  coverTone: 'blue' | 'green' | 'orange' | 'purple'
  durationText: string
  viewCountText: string
  type: 'audio' | 'article' | 'guide'
}

export interface ConsultationService {
  id: number
  title: string
  summary: string
  actionText: string
}
