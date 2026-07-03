<script setup lang="ts">
import { computed } from 'vue'
import type { PropType } from 'vue'
import type { ReportTrendPoint } from '@/types/report'

const props = defineProps({
  score: {
    type: Number,
    required: true
  },
  levelText: {
    type: String,
    required: true
  },
  trend: {
    type: Array as PropType<ReportTrendPoint[]>,
    default: () => []
  }
})

const chart = computed(() => {
  const width = 220
  const height = 96
  const values = props.trend.length ? props.trend : []
  const max = Math.max(...values.map((item) => item.score), 100)
  const min = Math.min(...values.map((item) => item.score), 0)
  const range = Math.max(max - min, 1)

  const points = values.map((item, index) => {
    const x = values.length === 1 ? width / 2 : (index / (values.length - 1)) * width
    const y = height - ((item.score - min) / range) * 72 - 12
    return {
      ...item,
      x,
      y
    }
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
  <view class="status-card card">
    <view class="status-left">
      <view class="card-label">我的状态</view>
      <view class="score-row">
        <text class="score-label">综合指数</text>
        <text class="score">{{ score }}</text>
        <text class="score-unit">分</text>
      </view>
      <view class="level">{{ levelText }}</view>
    </view>

    <view class="mini-chart" aria-label="趋势图">
      <view
        v-for="(line, index) in chart.lines"
        :key="`line-${index}`"
        class="chart-line"
        :style="line"
      />
      <view
        v-for="point in chart.points"
        :key="point.date"
        class="chart-dot"
        :style="{ left: `${point.x}rpx`, top: `${point.y}rpx` }"
      />
    </view>
  </view>
</template>

<style scoped lang="scss">
.status-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28rpx;
}

.card-label {
  margin-bottom: 20rpx;
  font-size: 24rpx;
  font-weight: 700;
  color: #172033;
}

.score-row {
  display: flex;
  align-items: baseline;
  gap: 8rpx;
}

.score-label {
  font-size: 24rpx;
  color: #6b7a90;
}

.score {
  font-size: 48rpx;
  line-height: 54rpx;
  font-weight: 800;
  color: #172033;
}

.score-unit {
  font-size: 22rpx;
  color: #172033;
}

.level {
  margin-top: 8rpx;
  font-size: 23rpx;
  color: #6b7a90;
}

.mini-chart {
  position: relative;
  width: 220rpx;
  height: 112rpx;
  padding: 8rpx 0;
}

.chart-line {
  position: absolute;
  height: 4rpx;
  border-radius: 999rpx;
  background: #246bfe;
  transform-origin: 0 50%;
}

.chart-dot {
  position: absolute;
  width: 13rpx;
  height: 13rpx;
  border-radius: 50%;
  background: #246bfe;
  transform: translate(-50%, -50%);
  box-shadow: 0 0 0 6rpx rgba(36, 107, 254, 0.12);
}
</style>
