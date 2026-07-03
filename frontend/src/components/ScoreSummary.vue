<script setup lang="ts">
defineProps({
  score: {
    type: Number,
    required: true
  },
  maxScore: {
    type: Number,
    default: 100
  },
  levelText: {
    type: String,
    required: true
  }
})
</script>

<template>
  <view class="score-card card">
    <view>
      <view class="label">综合指数</view>
      <view class="score-row">
        <text class="score">{{ score }}</text>
        <text class="max">/{{ maxScore }}</text>
      </view>
      <view class="level">{{ levelText }}</view>
    </view>
    <view class="face">
      <view class="eye left" />
      <view class="eye right" />
      <view class="mouth" />
    </view>
  </view>
</template>

<style scoped lang="scss">
.score-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 30rpx;
  background: linear-gradient(135deg, #effcf8, #eaf3ff);
}

.label {
  font-size: 24rpx;
  font-weight: 700;
  color: #172033;
}

.score-row {
  display: flex;
  align-items: baseline;
  margin-top: 10rpx;
}

.score {
  font-size: 66rpx;
  line-height: 72rpx;
  font-weight: 800;
  color: #172033;
}

.max {
  margin-left: 6rpx;
  font-size: 24rpx;
  color: #172033;
}

.level {
  margin-top: 8rpx;
  font-size: 24rpx;
  color: #18a989;
  font-weight: 700;
}

.face {
  position: relative;
  width: 104rpx;
  height: 104rpx;
  border-radius: 50%;
  background: #ffc94a;
  box-shadow: inset -8rpx -10rpx 0 rgba(184, 117, 0, 0.12);
}

.eye {
  position: absolute;
  top: 36rpx;
  width: 12rpx;
  height: 16rpx;
  border-radius: 50%;
  background: #5f3a09;
}

.eye.left {
  left: 30rpx;
}

.eye.right {
  right: 30rpx;
}

.mouth {
  position: absolute;
  left: 32rpx;
  bottom: 30rpx;
  width: 42rpx;
  height: 22rpx;
  border-bottom: 6rpx solid #5f3a09;
  border-radius: 0 0 40rpx 40rpx;
}
</style>
