<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AppStatusBar from '@/components/AppStatusBar.vue'
import PageNav from '@/components/PageNav.vue'
import { getReports } from '@/api/report'
import type { Report } from '@/types/report'

const reports = ref<Report[]>([])

onLoad(async () => {
  reports.value = await getReports()
})
</script>

<template>
  <view class="page">
    <AppStatusBar />
    <PageNav title="历史报告" show-back />
    <view class="history-list">
      <view v-for="report in reports" :key="report.id" class="history-card card">
        <view>
          <view class="history-title">{{ report.assessmentTitle }}</view>
          <view class="history-date">{{ report.date }}</view>
        </view>
        <view class="history-score">{{ report.totalScore }}</view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.history-list {
  margin-top: 28rpx;
}

.history-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 22rpx;
  padding: 28rpx;
}

.history-title {
  font-size: 28rpx;
  font-weight: 700;
  color: #172033;
}

.history-date {
  margin-top: 8rpx;
  font-size: 23rpx;
  color: #6b7a90;
}

.history-score {
  font-size: 44rpx;
  font-weight: 800;
  color: #246bfe;
}
</style>
