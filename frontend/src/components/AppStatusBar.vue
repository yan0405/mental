<template>
  <view class="status-bar">
    <text class="time">9:41</text>
    <view class="system-icons">
      <view class="signal">
        <view class="signal-bar one" />
        <view class="signal-bar two" />
        <view class="signal-bar three" />
        <view class="signal-bar four" />
      </view>
      <view class="wifi">
        <view class="wifi-line top" />
        <view class="wifi-line mid" />
        <view class="wifi-dot" />
      </view>
      <view class="battery">
        <view class="battery-fill" />
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.status-bar {
  height: 66rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18rpx 12rpx 8rpx;
  color: #0e1526;
}

.time {
  font-size: 22rpx;
  line-height: 28rpx;
  font-weight: 700;
}

.system-icons {
  display: flex;
  align-items: center;
  gap: 9rpx;
}

.signal {
  height: 20rpx;
  display: flex;
  align-items: flex-end;
  gap: 3rpx;
}

.signal-bar {
  width: 4rpx;
  border-radius: 999rpx;
  background: #0e1526;
}

.signal-bar.one {
  height: 7rpx;
}

.signal-bar.two {
  height: 10rpx;
}

.signal-bar.three {
  height: 14rpx;
}

.signal-bar.four {
  height: 18rpx;
}

.wifi {
  position: relative;
  width: 24rpx;
  height: 18rpx;
}

.wifi-line {
  position: absolute;
  left: 50%;
  border: 3rpx solid #0e1526;
  border-bottom: 0;
  border-left-color: transparent;
  border-right-color: transparent;
  transform: translateX(-50%);
}

.wifi-line.top {
  top: 0;
  width: 22rpx;
  height: 11rpx;
  border-radius: 22rpx 22rpx 0 0;
}

.wifi-line.mid {
  top: 7rpx;
  width: 14rpx;
  height: 7rpx;
  border-radius: 14rpx 14rpx 0 0;
}

.wifi-dot {
  position: absolute;
  left: 50%;
  bottom: 0;
  width: 5rpx;
  height: 5rpx;
  border-radius: 50%;
  background: #0e1526;
  transform: translateX(-50%);
}

.battery {
  position: relative;
  width: 34rpx;
  height: 17rpx;
  padding: 2rpx;
  border: 2rpx solid #0e1526;
  border-radius: 5rpx;
}

.battery::after {
  content: '';
  position: absolute;
  right: -5rpx;
  top: 4rpx;
  width: 3rpx;
  height: 7rpx;
  border-radius: 0 3rpx 3rpx 0;
  background: #0e1526;
}

.battery-fill {
  width: 23rpx;
  height: 100%;
  border-radius: 3rpx;
  background: #0e1526;
}
</style>
