import type { AssessmentQuestion, AssessmentSession, AssessmentTask } from '@/types/assessment'
import type { HomeOverview } from '@/types/home'
import type { Report } from '@/types/report'
import type { ConsultationService, PsychologyResource } from '@/types/resource'

export const mockTasks: AssessmentTask[] = [
  {
    id: 1,
    title: '职场心理健康测评',
    description: '了解你的工作压力、情绪状态和心理健康水平',
    estimatedMinutes: 6,
    questionCount: 36,
    deadline: '2026.07.15',
    status: 'in_progress',
    progress: 68
  },
  {
    id: 2,
    title: '压力状态测评',
    description: '评估近期压力水平和应对方式',
    estimatedMinutes: 5,
    questionCount: 24,
    deadline: '2026.07.20',
    status: 'not_started',
    progress: 0
  },
  {
    id: 3,
    title: '睡眠恢复力测评',
    description: '了解睡眠质量、恢复状态和疲劳风险',
    estimatedMinutes: 4,
    questionCount: 18,
    deadline: '2026.06.30',
    status: 'completed',
    progress: 100
  }
]

export const mockQuestions: AssessmentQuestion[] = [
  {
    id: 101,
    order: 1,
    content: '过去两周，我感到工作压力较大',
    dimension: 'pressure',
    options: [
      { id: 1, label: 'A', content: '完全不符合', score: 1 },
      { id: 2, label: 'B', content: '比较不符合', score: 2 },
      { id: 3, label: 'C', content: '不确定', score: 3 },
      { id: 4, label: 'D', content: '比较符合', score: 4 },
      { id: 5, label: 'E', content: '完全符合', score: 5 }
    ]
  },
  {
    id: 102,
    order: 2,
    content: '我能在下班后较快从工作状态中恢复',
    dimension: 'recovery',
    options: [
      { id: 6, label: 'A', content: '完全不符合', score: 5 },
      { id: 7, label: 'B', content: '比较不符合', score: 4 },
      { id: 8, label: 'C', content: '不确定', score: 3 },
      { id: 9, label: 'D', content: '比较符合', score: 2 },
      { id: 10, label: 'E', content: '完全符合', score: 1 }
    ]
  },
  {
    id: 103,
    order: 3,
    content: '遇到困难时，我能得到同事或朋友的支持',
    dimension: 'support',
    options: [
      { id: 11, label: 'A', content: '完全不符合', score: 5 },
      { id: 12, label: 'B', content: '比较不符合', score: 4 },
      { id: 13, label: 'C', content: '不确定', score: 3 },
      { id: 14, label: 'D', content: '比较符合', score: 2 },
      { id: 15, label: 'E', content: '完全符合', score: 1 }
    ]
  },
  {
    id: 104,
    order: 4,
    content: '我最近容易因为小事感到烦躁',
    dimension: 'emotion',
    options: [
      { id: 16, label: 'A', content: '完全不符合', score: 1 },
      { id: 17, label: 'B', content: '比较不符合', score: 2 },
      { id: 18, label: 'C', content: '不确定', score: 3 },
      { id: 19, label: 'D', content: '比较符合', score: 4 },
      { id: 20, label: 'E', content: '完全符合', score: 5 }
    ]
  },
  {
    id: 105,
    order: 5,
    content: '我对当前工作仍然保持投入和兴趣',
    dimension: 'burnout',
    options: [
      { id: 21, label: 'A', content: '完全不符合', score: 5 },
      { id: 22, label: 'B', content: '比较不符合', score: 4 },
      { id: 23, label: 'C', content: '不确定', score: 3 },
      { id: 24, label: 'D', content: '比较符合', score: 2 },
      { id: 25, label: 'E', content: '完全符合', score: 1 }
    ]
  }
]

export const mockSession: AssessmentSession = {
  sessionId: 'mock-session-1',
  taskId: 1,
  assessmentId: 1,
  status: 'in_progress',
  currentIndex: 0,
  answers: {
    101: 4
  },
  questions: mockQuestions
}

export const mockHomeOverview: HomeOverview = {
  user: {
    id: 1,
    nickname: '李明',
    avatarUrl: '',
    companyName: '蓝果科技',
    department: '产品部',
    position: '产品经理'
  },
  currentTask: mockTasks[0],
  mentalIndex: {
    score: 78,
    levelText: '总体平稳',
    trend: [
      { date: '06-01', score: 65 },
      { date: '06-08', score: 70 },
      { date: '06-15', score: 72 },
      { date: '06-20', score: 78 }
    ]
  },
  privacyText: '个人结果仅你可见，企业仅查看匿名统计数据'
}

export const mockReport: Report = {
  id: 1,
  date: '2026-06-20',
  assessmentTitle: '职场心理健康测评',
  totalScore: 78,
  maxScore: 100,
  levelText: '总体平稳',
  summary: '近期整体心理状态较稳定，压力处于中等水平。建议继续保持规律作息，并关注工作恢复感。',
  dimensions: [
    { code: 'pressure', name: '压力水平', score: 64, level: 'medium', description: '中等' },
    { code: 'emotion', name: '情绪稳定性', score: 82, level: 'normal', description: '良好' },
    { code: 'recovery', name: '睡眠恢复', score: 58, level: 'medium', description: '偏低' },
    { code: 'burnout', name: '工作倦怠', score: 72, level: 'normal', description: '稳定' },
    { code: 'support', name: '社会支持', score: 86, level: 'normal', description: '良好' }
  ],
  trend: [
    { date: '06-01', score: 65 },
    { date: '06-08', score: 70 },
    { date: '06-15', score: 72 },
    { date: '06-20', score: 78 }
  ]
}

export const mockResources: PsychologyResource[] = [
  {
    id: 1,
    title: '5 分钟呼吸练习',
    summary: '短暂正念，放松身心',
    coverTone: 'blue',
    durationText: '2.3w 人学习',
    viewCountText: '音频',
    type: 'audio'
  },
  {
    id: 2,
    title: '压力管理文章',
    summary: '识别压力，科学应对',
    coverTone: 'orange',
    durationText: '1.8w 阅读',
    viewCountText: '文章',
    type: 'article'
  },
  {
    id: 3,
    title: '改善睡眠指南',
    summary: '提升睡眠质量的小技巧',
    coverTone: 'purple',
    durationText: '3.1w 阅读',
    viewCountText: '指南',
    type: 'guide'
  }
]

export const mockServices: ConsultationService[] = [
  {
    id: 1,
    title: 'EAP 咨询预约',
    summary: '专业心理师提供内部服务',
    actionText: '预约'
  }
]
