<script setup lang="ts">
import AppStatusBar from '@/components/AppStatusBar.vue'

function goReport() {
  uni.reLaunch({ url: '/pages/report/index' })
}

function goHome() {
  uni.reLaunch({ url: '/pages/home/index' })
}
</script>
<template>
  <view class="page complete-page">
    <AppStatusBar />
    <view class="illustration">
      <view class="check">✓</view>
      <view class="person" />
    </view>

    <view class="title">你已完成本次测评</view>
    <view class="subtitle">感谢你的认真作答</view>

    <view class="status-card card">
      <view class="status-title">你的报告正在生成中</view>
      <view class="status-desc">预计需要 10-30 秒</view>
    </view>

    <button class="primary-button action" @tap="goReport">查看我的报告</button>
    <button class="secondary-button action" @tap="goHome">返回首页</button>

    <view class="privacy-note">
      个人详细报告仅你可见，企业仅能查看匿名汇总趋势
    </view>
  </view>
</template>

<style scoped lang="scss">
.complete-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.illustration {
  position: relative;
  width: 300rpx;
  height: 240rpx;
  margin-bottom: 30rpx;
}

.check {
  position: absolute;
  left: 24rpx;
  top: 10rpx;
  width: 108rpx;
  height: 108rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: linear-gradient(135deg, #22c7a9, #19b38e);
  color: #ffffff;
  font-size: 64rpx;
  font-weight: 800;
}

.person {
  position: absolute;
  right: 20rpx;
  top: 54rpx;
  width: 118rpx;
  height: 160rpx;
  border-radius: 60rpx 60rpx 28rpx 28rpx;
  background: linear-gradient(180deg, #354464 0 32%, #1fb89f 32% 100%);
}

.title {
  margin-top: 16rpx;
  font-size: 38rpx;
  line-height: 52rpx;
  font-weight: 800;
  color: #172033;
}

.subtitle {
  margin-top: 10rpx;
  font-size: 25rpx;
  color: #6b7a90;
}

.status-card {
  width: 100%;
  margin-top: 46rpx;
  padding: 28rpx;
}

.status-title {
  font-size: 28rpx;
  font-weight: 700;
  color: #172033;
}

.status-desc {
  margin-top: 8rpx;
  font-size: 24rpx;
  color: #6b7a90;
}

.action {
  width: 100%;
  margin-top: 24rpx;
}

.privacy-note {
  margin-top: auto;
  padding: 54rpx 30rpx;
  text-align: center;
  font-size: 23rpx;
  line-height: 34rpx;
  color: #8b98ac;
}
</style>
