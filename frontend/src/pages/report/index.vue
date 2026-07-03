<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AppStatusBar from '@/components/AppStatusBar.vue'
import BottomTab from '@/components/BottomTab.vue'
import PageNav from '@/components/PageNav.vue'
import RadarChart from '@/components/RadarChart.vue'
import ScoreSummary from '@/components/ScoreSummary.vue'
import TrendChart from '@/components/TrendChart.vue'
import { getLatestReport } from '@/api/report'
import type { Report } from '@/types/report'

const report = ref<Report | null>(null)

onLoad(async () => {
  report.value = await getLatestReport()
})

function goHistory() {
  uni.navigateTo({ url: '/pages/report/history' })
}
</script>

<template>
  <view class="page safe-bottom">
    <AppStatusBar />
    <PageNav title="我的报告" show-back />
    <view class="page-header">
      <view>
        <view v-if="report" class="page-subtitle">{{ report.date }} 测评报告</view>
      </view>
      <button class="history-button" @tap="goHistory">历史报告</button>
    </view>

    <template v-if="report">
      <ScoreSummary
        :score="report.totalScore"
        :max-score="report.maxScore"
        :level-text="report.levelText"
      />

      <view class="summary card">
        <view class="summary-title">{{ report.assessmentTitle }}</view>
        <view class="summary-text">{{ report.summary }}</view>
      </view>

      <RadarChart class="report-block" :dimensions="report.dimensions" />
      <TrendChart class="report-block" :points="report.trend" />
    </template>
    <BottomTab active="report" />
  </view>
</template>

<style scoped lang="scss">
.history-button {
  min-width: 150rpx;
  height: 56rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1rpx solid #dce5f5;
  border-radius: 999rpx;
  background: #ffffff;
  color: #6b7a90;
  font-size: 23rpx;
  font-weight: 700;
}

.page-header {
  margin-top: 8rpx;
}

.summary {
  margin-top: 24rpx;
  padding: 26rpx;
  box-shadow: none;
}

.summary-title {
  font-size: 26rpx;
  font-weight: 700;
  color: #172033;
}

.summary-text {
  margin-top: 10rpx;
  font-size: 24rpx;
  line-height: 36rpx;
  color: #6b7a90;
}

.report-block {
  margin-top: 24rpx;
}
</style>
