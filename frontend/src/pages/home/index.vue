<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AssessmentTaskCard from '@/components/AssessmentTaskCard.vue'
import AppStatusBar from '@/components/AppStatusBar.vue'
import BottomTab from '@/components/BottomTab.vue'
import QuickActions from '@/components/QuickActions.vue'
import StatusSummaryCard from '@/components/StatusSummaryCard.vue'
import { createAssessmentSession } from '@/api/assessment'
import { getHomeOverview } from '@/api/home'
import type { AssessmentTask } from '@/types/assessment'
import type { HomeOverview } from '@/types/home'

const overview = ref<HomeOverview | null>(null)

onLoad(async () => {
  overview.value = await getHomeOverview()
})

async function handleTaskAction(task: AssessmentTask) {
  if (task.status === 'completed') {
    uni.reLaunch({ url: '/pages/report/index' })
    return
  }

  const session = await createAssessmentSession(task.id)
  uni.navigateTo({
    url: `/pages/assessment/question?sessionId=${session.sessionId}`
  })
}
</script>

<template>
  <view class="page safe-bottom">
    <AppStatusBar />
    <template v-if="overview">
      <view class="home-hero">
        <view>
          <view class="hello">你好，{{ overview.user.nickname }}</view>
          <view class="sub">今天也照顾好自己的状态</view>
        </view>
        <view class="settings">
          <view class="settings-core" />
        </view>
      </view>

      <AssessmentTaskCard :task="overview.currentTask" @action="handleTaskAction" />

      <view class="section-title">我的状态</view>
      <StatusSummaryCard
        :score="overview.mentalIndex.score"
        :level-text="overview.mentalIndex.levelText"
        :trend="overview.mentalIndex.trend"
      />

      <QuickActions class="home-block" />

      <view class="privacy card">
        <view class="privacy-icon">隐</view>
        <view>
          <view class="privacy-title">隐私保护说明</view>
          <view class="privacy-text">{{ overview.privacyText }}</view>
        </view>
      </view>
    </template>
    <BottomTab active="home" />
  </view>
</template>

<style scoped lang="scss">
.home-hero {
  position: relative;
  min-height: 136rpx;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding-top: 18rpx;
}

.home-hero::after {
  content: '';
  position: absolute;
  right: 28rpx;
  top: 34rpx;
  width: 126rpx;
  height: 126rpx;
  border-radius: 36rpx 58rpx 44rpx 70rpx;
  background: linear-gradient(135deg, rgba(111, 176, 255, 0.22), rgba(34, 199, 169, 0.12));
  transform: rotate(-16deg);
}

.hello {
  font-size: 38rpx;
  line-height: 52rpx;
  font-weight: 800;
  color: #172033;
}

.sub {
  margin-top: 8rpx;
  font-size: 25rpx;
  color: #6b7a90;
}

.settings {
  position: relative;
  z-index: 1;
  width: 56rpx;
  height: 56rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #ffffff;
  box-shadow: 0 10rpx 28rpx rgba(40, 79, 140, 0.1);
}

.settings::before {
  content: '';
  position: absolute;
  width: 27rpx;
  height: 27rpx;
  border: 4rpx solid #172033;
  border-radius: 50%;
}

.settings::after {
  content: '';
  position: absolute;
  width: 6rpx;
  height: 6rpx;
  border-radius: 50%;
  background: #172033;
}

.settings-core {
  width: 38rpx;
  height: 4rpx;
  border-radius: 999rpx;
  background: #172033;
  transform: rotate(45deg);
}

.home-block {
  margin-top: 24rpx;
}

.privacy {
  display: flex;
  align-items: flex-start;
  gap: 18rpx;
  margin-top: 24rpx;
  padding: 20rpx 22rpx;
  background: #eef5ff;
  box-shadow: none;
}

.privacy-icon {
  width: 34rpx;
  height: 34rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 34rpx;
  border-radius: 50%;
  background: #246bfe;
  color: #ffffff;
  font-size: 18rpx;
  font-weight: 700;
}

.privacy-title {
  font-size: 23rpx;
  color: #246bfe;
  font-weight: 700;
}

.privacy-text {
  margin-top: 5rpx;
  font-size: 21rpx;
  line-height: 30rpx;
  color: #6b7a90;
}
</style>
