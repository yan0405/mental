<script setup lang="ts">
import type { PropType } from 'vue'
import type { AssessmentTask } from '@/types/assessment'
import { statusButtonText, statusText } from '@/utils/format'

defineProps({
  task: {
    type: Object as PropType<AssessmentTask>,
    required: true
  }
})

const emit = defineEmits<{
  (event: 'action', task: AssessmentTask): void
}>()
</script>

<template>
  <view class="assessment-card card">
    <view class="assessment-head">
      <view>
        <view class="assessment-title">{{ task.title }}</view>
        <view class="assessment-desc">{{ task.description }}</view>
      </view>
      <view class="tag">{{ statusText(task.status) }}</view>
    </view>

    <view class="assessment-meta">
      <view>
        <text class="meta-label">预计时间</text>
        <text class="meta-value">{{ task.estimatedMinutes }} 分钟</text>
      </view>
      <view>
        <text class="meta-label">题目数量</text>
        <text class="meta-value">{{ task.questionCount }} 题</text>
      </view>
      <view>
        <text class="meta-label">截止时间</text>
        <text class="meta-value">{{ task.deadline }}</text>
      </view>
    </view>

    <button class="primary-button" @tap="emit('action', task)">
      {{ statusButtonText(task.status) }}
    </button>
  </view>
</template>

<style scoped lang="scss">
.assessment-card {
  padding: 28rpx;
  margin-bottom: 24rpx;
}

.assessment-head {
  display: flex;
  justify-content: space-between;
  gap: 18rpx;
}

.assessment-title {
  font-size: 30rpx;
  line-height: 42rpx;
  font-weight: 700;
  color: #172033;
}

.assessment-desc {
  margin-top: 8rpx;
  font-size: 23rpx;
  line-height: 34rpx;
  color: #6b7a90;
}

.assessment-meta {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16rpx;
  margin: 30rpx 0 26rpx;
}

.meta-label {
  display: block;
  font-size: 21rpx;
  color: #9aa7bd;
}

.meta-value {
  display: block;
  margin-top: 8rpx;
  font-size: 25rpx;
  font-weight: 700;
  color: #172033;
}
</style>
