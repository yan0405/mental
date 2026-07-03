<script setup lang="ts">
import { computed } from 'vue'
import type { PropType } from 'vue'
import type { ReportTrendPoint } from '@/types/report'

const props = defineProps({
  points: {
    type: Array as PropType<ReportTrendPoint[]>,
    required: true
  }
})

const chart = computed(() => {
  const width = 610
  const height = 170
  const max = Math.max(...props.points.map((item) => item.score), 100)
  const min = Math.min(...props.points.map((item) => item.score), 0)
  const range = Math.max(max - min, 1)

  const points = props.points.map((item, index) => {
    const x = props.points.length === 1 ? width / 2 : (index / (props.points.length - 1)) * width
    const y = height - ((item.score - min) / range) * 124 + 18
    return { ...item, x, y }
  })

  const lines = points.slice(0, -1).map((point, index) => {
    const next = points[index + 1]
    const dx = next.x - point.x
    const dy = next.y - point.y
    const length = Math.sqrt(dx * dx + dy * dy)
    const angle = Math.atan2(dy, dx) * (180 / Math.PI)
    return {
      left: `${point.x}rpx`,
      top: `${point.y}rpx`,
      width: `${length}rpx`,
      transform: `rotate(${angle}deg)`
    }
  })

  return { points, lines }
})
</script>

<template>
  <view class="trend-card card">
    <view class="chart-title">趋势变化</view>
    <view class="trend-chart">
      <view class="chart-stage">
        <view
          v-for="(line, index) in chart.lines"
          :key="`line-${index}`"
          class="chart-line"
          :style="line"
        />
        <view
          v-for="point in chart.points"
          :key="point.date"
          class="chart-point"
          :style="{ left: `${point.x}rpx`, top: `${point.y}rpx` }"
        >
          <text class="score">{{ point.score }}</text>
        </view>
      </view>
      <view class="date-row">
        <text v-for="point in points" :key="point.date" class="date">{{ point.date }}</text>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.trend-card {
  padding: 30rpx;
}

.chart-title {
  margin-bottom: 24rpx;
  font-size: 28rpx;
  font-weight: 700;
  color: #172033;
}

.trend-chart {
  height: 250rpx;
}

.chart-stage {
  position: relative;
  height: 190rpx;
  margin: 0 24rpx;
  border-bottom: 1rpx solid #e4ebf6;
}

.chart-line {
  position: absolute;
  height: 4rpx;
  border-radius: 999rpx;
  background: #246bfe;
  transform-origin: 0 50%;
}

.chart-point {
  position: absolute;
  width: 16rpx;
  height: 16rpx;
  border-radius: 50%;
  background: #246bfe;
  transform: translate(-50%, -50%);
  box-shadow: 0 0 0 8rpx rgba(36, 107, 254, 0.12);
}

.score {
  position: absolute;
  left: 50%;
  bottom: 20rpx;
  font-size: 22rpx;
  color: #246bfe;
  font-weight: 700;
  transform: translateX(-50%);
}

.date-row {
  display: flex;
  justify-content: space-between;
  margin-top: 18rpx;
}

.date {
  font-size: 20rpx;
  color: #9aa7bd;
}
</style>
