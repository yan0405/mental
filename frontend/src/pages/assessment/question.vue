<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AppStatusBar from '@/components/AppStatusBar.vue'
import PageNav from '@/components/PageNav.vue'
import ProgressHeader from '@/components/ProgressHeader.vue'
import QuestionOptions from '@/components/QuestionOptions.vue'
import {
  getAssessmentSession,
  saveAssessmentAnswer,
  submitAssessmentSession
} from '@/api/assessment'
import { useAssessmentStore } from '@/store/assessment'
import type { AssessmentQuestion, AssessmentSession } from '@/types/assessment'

const store = useAssessmentStore()
const session = ref<AssessmentSession | null>(null)
const currentIndex = ref(0)
const sessionId = ref('')
const answers = ref<Record<number, number>>({})

const currentQuestion = computed<AssessmentQuestion | null>(() => {
  if (!session.value) return null
  return session.value.questions[currentIndex.value] || null
})

const selectedOptionId = computed({
  get() {
    const question = currentQuestion.value
    return question ? answers.value[question.id] || 0 : 0
  },
  set(value: number) {
    const question = currentQuestion.value
    if (!question) return
    answers.value[question.id] = value
    store.setDraftAnswer(question.id, value)
  }
})

const total = computed(() => session.value?.questions.length || 0)

onLoad(async (query) => {
  store.restoreDraft()
  sessionId.value = String(query?.sessionId || 'mock-session-1')
  session.value = await getAssessmentSession(sessionId.value)
  currentIndex.value = session.value.currentIndex || 0
  answers.value = {
    ...session.value.answers,
    ...store.draftAnswers
  }
})

async function saveCurrentAnswer() {
  const question = currentQuestion.value
  const optionId = selectedOptionId.value

  if (!question || !optionId) {
    uni.showToast({
      title: '请选择一个答案',
      icon: 'none'
    })
    return false
  }

  await saveAssessmentAnswer(sessionId.value, question.id, optionId)
  return true
}

async function goPrev() {
  if (currentIndex.value > 0) {
    currentIndex.value -= 1
  }
}

async function goNext() {
  const saved = await saveCurrentAnswer()
  if (!saved) return

  if (currentIndex.value < total.value - 1) {
    currentIndex.value += 1
    return
  }

  uni.showLoading({ title: '提交中' })
  await submitAssessmentSession(sessionId.value)
  store.clearDraft()
  uni.hideLoading()
  uni.redirectTo({
    url: '/pages/assessment/complete?reportId=1'
  })
}
</script>

<template>
  <view class="page question-page">
    <AppStatusBar />
    <PageNav show-back />
    <template v-if="currentQuestion">
      <ProgressHeader :current="currentIndex + 1" :total="total" />

      <view class="question-title">{{ currentQuestion.content }}</view>

      <QuestionOptions v-model="selectedOptionId" :options="currentQuestion.options" />

      <view class="question-actions">
        <button class="secondary-button" :class="{ disabled: currentIndex === 0 }" @tap="goPrev">
          上一题
        </button>
        <button class="primary-button" @tap="goNext">
          {{ currentIndex === total - 1 ? '提交' : '下一题' }}
        </button>
      </view>

      <view class="question-tip">
        请根据你最近两周的真实感受作答，没有标准答案，也不会影响你的绩效评价
      </view>
    </template>
  </view>
</template>

<style scoped lang="scss">
.question-page {
  min-height: 100vh;
}

.question-title {
  margin-bottom: 34rpx;
  font-size: 32rpx;
  line-height: 48rpx;
  font-weight: 800;
  color: #172033;
}

.question-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 28rpx;
  margin-top: 56rpx;
}

.disabled {
  opacity: 0.45;
}

.question-tip {
  margin-top: 54rpx;
  padding: 0 24rpx;
  text-align: center;
  font-size: 22rpx;
  line-height: 34rpx;
  color: #8b98ac;
}
</style>
