<script setup lang="ts">
import type { PropType } from 'vue'
import type { PsychologyResource } from '@/types/resource'

defineProps({
  resource: {
    type: Object as PropType<PsychologyResource>,
    required: true
  }
})

const emit = defineEmits<{
  (event: 'open', id: number): void
}>()
</script>

<template>
  <button class="resource-card" @tap="emit('open', resource.id)">
    <view class="cover" :class="resource.coverTone">
      <text>{{ resource.viewCountText }}</text>
    </view>
    <view class="content">
      <view class="title">{{ resource.title }}</view>
      <view class="summary">{{ resource.summary }}</view>
      <view class="duration">{{ resource.durationText }}</view>
    </view>
    <view class="arrow">›</view>
  </button>
</template>

<style scoped lang="scss">
.resource-card {
  display: grid;
  grid-template-columns: 112rpx 1fr 24rpx;
  gap: 20rpx;
  align-items: center;
  width: 100%;
  padding: 18rpx 0;
  text-align: left;
}

.cover {
  width: 112rpx;
  height: 86rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 12rpx;
  color: #ffffff;
  font-size: 22rpx;
  font-weight: 700;
}

.cover.blue {
  background: linear-gradient(135deg, #6fb0ff, #246bfe);
}

.cover.green {
  background: linear-gradient(135deg, #58ddc7, #22a98f);
}

.cover.orange {
  background: linear-gradient(135deg, #ffd18c, #f18b2b);
}

.cover.purple {
  background: linear-gradient(135deg, #a69bff, #5d67df);
}

.title {
  font-size: 27rpx;
  line-height: 36rpx;
  font-weight: 700;
  color: #172033;
}

.summary {
  margin-top: 5rpx;
  font-size: 22rpx;
  color: #6b7a90;
}

.duration {
  margin-top: 8rpx;
  font-size: 20rpx;
  color: #9aa7bd;
}

.arrow {
  color: #9aa7bd;
  font-size: 40rpx;
}
</style>
