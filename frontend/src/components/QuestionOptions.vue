<script setup lang="ts">
import type { PropType } from 'vue'
import type { AssessmentOption } from '@/types/assessment'

defineProps({
  options: {
    type: Array as PropType<AssessmentOption[]>,
    required: true
  },
  modelValue: {
    type: Number,
    default: 0
  }
})

const emit = defineEmits<{
  (event: 'update:modelValue', value: number): void
}>()
</script>

<template>
  <view class="option-list card">
    <button
      v-for="option in options"
      :key="option.id"
      class="option-item"
      :class="{ active: modelValue === option.id }"
      @tap="emit('update:modelValue', option.id)"
    >
      <view class="radio">
        <view class="radio-dot" />
      </view>
      <view class="option-content">{{ option.content }}</view>
    </button>
  </view>
</template>

<style scoped lang="scss">
.option-list {
  overflow: hidden;
}

.option-item {
  min-height: 96rpx;
  display: flex;
  align-items: center;
  gap: 20rpx;
  padding: 0 28rpx;
  border-bottom: 1rpx solid #edf1f8;
  text-align: left;
}

.option-item:last-child {
  border-bottom: 0;
}

.radio {
  width: 30rpx;
  height: 30rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 30rpx;
  border: 2rpx solid #b9c5d8;
  border-radius: 50%;
}

.radio-dot {
  width: 14rpx;
  height: 14rpx;
  border-radius: 50%;
  background: transparent;
}

.option-content {
  font-size: 27rpx;
  line-height: 38rpx;
  color: #172033;
}

.option-item.active .radio {
  border-color: #246bfe;
}

.option-item.active .radio-dot {
  background: #246bfe;
}

.option-item.active .option-content {
  color: #0e52df;
  font-weight: 700;
}
</style>
