<script setup lang="ts">
type TabKey = 'home' | 'assessment' | 'report' | 'resources' | 'mine'

defineProps({
  active: {
    type: String,
    required: true
  }
})

const tabs: Array<{ key: TabKey; label: string; url: string }> = [
  { key: 'home', label: '首页', url: '/pages/home/index' },
  { key: 'assessment', label: '测评', url: '/pages/assessment/index' },
  { key: 'report', label: '报告', url: '/pages/report/index' },
  { key: 'resources', label: '资源', url: '/pages/resources/index' },
  { key: 'mine', label: '我的', url: '/pages/mine/index' }
]

function go(url: string) {
  uni.reLaunch({ url })
}
</script>

<template>
  <view class="tab-shell">
    <view class="tab-bar">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="tab-item"
        :class="{ active: active === tab.key }"
        @tap="go(tab.url)"
      >
        <view class="tab-icon" :class="tab.key">
          <view class="icon-shape" />
        </view>
        <text class="tab-label">{{ tab.label }}</text>
      </button>
    </view>
  </view>
</template>

<style scoped lang="scss">
.tab-shell {
  position: fixed;
  left: var(--window-margin, 0);
  right: var(--window-margin, 0);
  bottom: 0;
  z-index: 20;
  padding: 10rpx 20rpx calc(12rpx + env(safe-area-inset-bottom));
  background: rgba(255, 255, 255, 0.94);
  border-top: 1rpx solid #e8edf6;
  backdrop-filter: blur(20rpx);
}

.tab-bar {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
}

.tab-item {
  height: 82rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 7rpx;
  color: #9aa7bd;
}

.tab-label {
  font-size: 20rpx;
  line-height: 24rpx;
  font-weight: 700;
}

.tab-icon {
  position: relative;
  width: 32rpx;
  height: 32rpx;
}

.icon-shape,
.icon-shape::before,
.icon-shape::after {
  position: absolute;
  content: '';
  box-sizing: border-box;
}

.home .icon-shape {
  left: 7rpx;
  top: 13rpx;
  width: 18rpx;
  height: 15rpx;
  border: 3rpx solid currentColor;
  border-top: 0;
  border-radius: 3rpx;
}

.home .icon-shape::before {
  left: -2rpx;
  top: -10rpx;
  width: 19rpx;
  height: 19rpx;
  border-left: 3rpx solid currentColor;
  border-top: 3rpx solid currentColor;
  transform: rotate(45deg);
}

.assessment .icon-shape {
  left: 6rpx;
  top: 4rpx;
  width: 20rpx;
  height: 24rpx;
  border: 3rpx solid currentColor;
  border-radius: 5rpx;
}

.assessment .icon-shape::before {
  left: 4rpx;
  top: 6rpx;
  width: 11rpx;
  height: 7rpx;
  border-left: 3rpx solid currentColor;
  border-bottom: 3rpx solid currentColor;
  transform: rotate(-45deg);
}

.report .icon-shape {
  left: 7rpx;
  top: 4rpx;
  width: 19rpx;
  height: 24rpx;
  border: 3rpx solid currentColor;
  border-radius: 4rpx;
}

.report .icon-shape::before,
.report .icon-shape::after {
  left: 4rpx;
  width: 8rpx;
  height: 3rpx;
  background: currentColor;
}

.report .icon-shape::before {
  top: 6rpx;
}

.report .icon-shape::after {
  top: 13rpx;
}

.resources .icon-shape {
  left: 5rpx;
  top: 6rpx;
  width: 22rpx;
  height: 20rpx;
  border: 3rpx solid currentColor;
  border-radius: 4rpx;
}

.resources .icon-shape::before {
  left: 8rpx;
  top: -3rpx;
  width: 3rpx;
  height: 20rpx;
  background: currentColor;
}

.mine .icon-shape {
  left: 9rpx;
  top: 3rpx;
  width: 14rpx;
  height: 14rpx;
  border: 3rpx solid currentColor;
  border-radius: 50%;
}

.mine .icon-shape::after {
  left: -7rpx;
  top: 17rpx;
  width: 28rpx;
  height: 12rpx;
  border: 3rpx solid currentColor;
  border-radius: 16rpx 16rpx 4rpx 4rpx;
}

.tab-item.active {
  color: #246bfe;
}
</style>
