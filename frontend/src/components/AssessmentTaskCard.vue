<script setup lang="ts">
import type { PropType } from 'vue'
import type { AssessmentTask } from '@/types/assessment'
import { formatPercent, statusButtonText } from '@/utils/format'

defineProps({
  task: {
    type: Object as PropType<AssessmentTask>,
    required: true
  },
  compact: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits<{
  (event: 'action', task: AssessmentTask): void
}>()
</script>

<template>
  <view class="task-card card" :class="{ compact }">
    <view class="task-head">
      <view>
        <view class="task-eyebrow">当前测评任务</view>
        <view class="task-title">{{ task.title }}</view>
      </view>
      <view class="task-target">
        <view class="target-dot" />
      </view>
    </view>

    <view class="task-desc">{{ task.description }}</view>

    <view class="meta-grid">
      <view class="meta-item">
        <text class="meta-label">预计时间</text>
        <text class="meta-value">{{ task.estimatedMinutes }} 分钟</text>
      </view>
      <view class="meta-item">
        <text class="meta-label">题目数量</text>
        <text class="meta-value">{{ task.questionCount }} 题</text>
      </view>
      <view class="meta-item">
        <text class="meta-label">截止时间</text>
        <text class="meta-value">{{ task.deadline }}</text>
      </view>
    </view>

    <view v-if="!compact" class="progress-row">
      <view class="progress-track">
        <view class="progress-fill" :style="{ width: formatPercent(task.progress) }" />
      </view>
      <text class="progress-text">{{ formatPercent(task.progress) }}</text>
    </view>

    <button class="primary-button task-button" @tap="emit('action', task)">
      {{ statusButtonText(task.status) }}
    </button>
  </view>
</template>

<style scoped lang="scss">
.task-card {
  position: relative;
  padding: 28rpx;
}

.task-card.compact {
  box-shadow: none;
}

.task-head {
  display: flex;
  justify-content: space-between;
  gap: 20rpx;
}

.task-target {
  position: relative;
  width: 46rpx;
  height: 46rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 46rpx;
  border-radius: 50%;
  background: #edf4ff;
}

.task-target::before {
  content: '';
  position: absolute;
  width: 26rpx;
  height: 26rpx;
  border: 4rpx solid #246bfe;
  border-radius: 50%;
}

.target-dot {
  width: 9rpx;
  height: 9rpx;
  border-radius: 50%;
  background: #246bfe;
}

.task-eyebrow {
  margin-bottom: 8rpx;
  font-size: 22rpx;
  color: #6b7a90;
}

.task-title {
  font-size: 30rpx;
  line-height: 42rpx;
  font-weight: 700;
  color: #172033;
}

.task-desc {
  margin-top: 12rpx;
  font-size: 24rpx;
  line-height: 34rpx;
  color: #6b7a90;
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14rpx;
  margin-top: 28rpx;
}

.meta-item {
  min-width: 0;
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

.progress-row {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-top: 24rpx;
}

.progress-track {
  flex: 1;
  height: 10rpx;
  overflow: hidden;
  border-radius: 999rpx;
  background: #e7edf7;
}

.progress-fill {
  height: 100%;
  border-radius: 999rpx;
  background: linear-gradient(90deg, #246bfe, #59a2ff);
}

.progress-text {
  width: 72rpx;
  text-align: right;
  font-size: 22rpx;
  color: #172033;
}

.task-button {
  margin-top: 26rpx;
}
</style>
