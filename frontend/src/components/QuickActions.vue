<script setup lang="ts">
interface QuickAction {
  title: string
  mark: string
  url: string
  tab?: boolean
  tone: 'blue' | 'orange' | 'green' | 'purple'
}

const actions: QuickAction[] = [
  { title: '我的报告', mark: '报', url: '/pages/report/index', tab: true, tone: 'blue' },
  { title: '心理测评', mark: '测', url: '/pages/assessment/index', tab: true, tone: 'orange' },
  { title: '情绪记录', mark: '情', url: '/pages/mine/index', tab: true, tone: 'green' },
  { title: '咨询预约', mark: '咨', url: '/pages/consultation/index', tone: 'purple' }
]

function go(action: QuickAction) {
  if (action.tab) {
    uni.reLaunch({ url: action.url })
    return
  }

  uni.navigateTo({ url: action.url })
}
</script>

<template>
  <view class="quick-card card">
    <view class="quick-title">快捷入口</view>
    <view class="quick-grid">
      <button
        v-for="action in actions"
        :key="action.title"
        class="quick-item"
        @tap="go(action)"
      >
        <view class="quick-icon" :class="action.tone">{{ action.mark }}</view>
        <view class="quick-label">{{ action.title }}</view>
      </button>
    </view>
  </view>
</template>

<style scoped lang="scss">
.quick-card {
  padding: 28rpx;
}

.quick-title {
  margin-bottom: 22rpx;
  font-size: 26rpx;
  font-weight: 700;
  color: #172033;
}

.quick-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 18rpx;
}

.quick-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
}

.quick-icon {
  width: 58rpx;
  height: 58rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16rpx;
  color: #ffffff;
  font-size: 24rpx;
  font-weight: 700;
}

.quick-icon.blue {
  background: #4f8dff;
}

.quick-icon.orange {
  background: #ffb84f;
}

.quick-icon.green {
  background: #2dcab0;
}

.quick-icon.purple {
  background: #8d7bff;
}

.quick-label {
  font-size: 22rpx;
  color: #3c4658;
}
</style>
