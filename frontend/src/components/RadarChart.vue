<script setup lang="ts">
import type { PropType } from 'vue'
import type { ReportDimension } from '@/types/report'

defineProps({
  dimensions: {
    type: Array as PropType<ReportDimension[]>,
    required: true
  }
})
</script>

<template>
  <view class="radar-card card">
    <view class="chart-title">维度分析</view>
    <view class="radar-layout">
      <view class="radar-visual">
        <view class="ring ring-one" />
        <view class="ring ring-two" />
        <view class="ring ring-three" />
        <view class="shape" />
        <view class="axis axis-top" />
        <view class="axis axis-right" />
        <view class="axis axis-left" />
      </view>
      <view class="dimension-list">
        <view v-for="dimension in dimensions" :key="dimension.code" class="dimension-row">
          <view>
            <view class="dimension-name">{{ dimension.name }}</view>
            <view class="dimension-desc">{{ dimension.description }}</view>
          </view>
          <view class="dimension-score">{{ dimension.score }}</view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.radar-card {
  padding: 30rpx;
}

.chart-title {
  margin-bottom: 24rpx;
  font-size: 28rpx;
  font-weight: 700;
  color: #172033;
}

.radar-layout {
  display: grid;
  grid-template-columns: 250rpx 1fr;
  gap: 24rpx;
  align-items: center;
}

.radar-visual {
  position: relative;
  width: 250rpx;
  height: 250rpx;
}

.ring,
.shape,
.axis {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
}

.ring {
  border: 1rpx solid #d8e4ff;
  border-radius: 50%;
}

.ring-one {
  width: 236rpx;
  height: 236rpx;
}

.ring-two {
  width: 160rpx;
  height: 160rpx;
}

.ring-three {
  width: 84rpx;
  height: 84rpx;
}

.shape {
  width: 170rpx;
  height: 170rpx;
  background: rgba(36, 107, 254, 0.35);
  border: 4rpx solid #246bfe;
  clip-path: polygon(50% 4%, 94% 38%, 78% 91%, 20% 82%, 8% 32%);
}

.axis {
  width: 1rpx;
  height: 236rpx;
  background: #d8e4ff;
  transform-origin: center;
}

.axis-top {
  transform: translate(-50%, -50%);
}

.axis-right {
  transform: translate(-50%, -50%) rotate(72deg);
}

.axis-left {
  transform: translate(-50%, -50%) rotate(-72deg);
}

.dimension-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18rpx;
  padding: 12rpx 0;
}

.dimension-name {
  font-size: 24rpx;
  color: #172033;
  font-weight: 700;
}

.dimension-desc {
  margin-top: 4rpx;
  font-size: 21rpx;
  color: #6b7a90;
}

.dimension-score {
  min-width: 46rpx;
  font-size: 26rpx;
  font-weight: 800;
  color: #246bfe;
  text-align: right;
}
</style>
