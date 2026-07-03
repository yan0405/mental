import { defineStore } from 'pinia'

export const useAssessmentStore = defineStore('assessment', {
  state: () => ({
    draftAnswers: {} as Record<number, number>
  }),
  actions: {
    setDraftAnswer(questionId: number, optionId: number) {
      this.draftAnswers[questionId] = optionId
      uni.setStorageSync('assessment_draft_answers', this.draftAnswers)
    },
    restoreDraft() {
      this.draftAnswers = uni.getStorageSync('assessment_draft_answers') || {}
    },
    clearDraft() {
      this.draftAnswers = {}
      uni.removeStorageSync('assessment_draft_answers')
    }
  }
})
