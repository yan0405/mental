<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps({
  current: {
    type: Number,
    required: true
  },
  total: {
    type: Number,
    required: true
  }
})

const percent = computed(() => {
  if (!props.total) return '0%'
  return `${Math.round((props.current / props.total) * 100)}%`
})
</script>

<template>
  <view class="progress-header">
    <view class="count">
      <text class="current">{{ current }}</text>
      <text class="split">/</text>
      <text class="total">{{ total }}</text>
    </view>
    <view class="track">
      <view class="fill" :style="{ width: percent }" />
    </view>
  </view>
</template>

<style scoped lang="scss">
.progress-header {
  margin-bottom: 54rpx;
}

.count {
  display: flex;
  align-items: baseline;
  gap: 8rpx;
  margin-bottom: 18rpx;
}

.current {
  font-size: 32rpx;
  font-weight: 800;
  color: #172033;
}

.split,
.total {
  font-size: 24rpx;
  color: #6b7a90;
}

.track {
  height: 10rpx;
  overflow: hidden;
  border-radius: 999rpx;
  background: #e3eaf6;
}

.fill {
  height: 100%;
  border-radius: 999rpx;
  background: linear-gradient(90deg, #246bfe, #6fb0ff);
}
</style>
