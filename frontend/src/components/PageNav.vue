<script setup lang="ts">
defineProps({
  title: {
    type: String,
    default: ''
  },
  showBack: {
    type: Boolean,
    default: false
  },
  showRightCircle: {
    type: Boolean,
    default: false
  }
})

function goBack() {
  const pages = getCurrentPages()
  if (pages.length > 1) {
    uni.navigateBack()
    return
  }

  uni.reLaunch({ url: '/pages/home/index' })
}
</script>

<template>
  <view class="page-nav">
    <button v-if="showBack" class="nav-button" @tap="goBack">
      <view class="chevron" />
    </button>
    <view v-else class="nav-placeholder" />

    <view class="nav-title">{{ title }}</view>

    <view v-if="showRightCircle" class="right-circle">
      <view class="right-dot" />
    </view>
    <view v-else class="nav-placeholder" />
  </view>
</template>

<style scoped lang="scss">
.page-nav {
  position: relative;
  height: 76rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.nav-title {
  position: absolute;
  left: 96rpx;
  right: 96rpx;
  text-align: center;
  font-size: 30rpx;
  line-height: 40rpx;
  font-weight: 800;
  color: #172033;
}

.nav-button,
.nav-placeholder,
.right-circle {
  width: 58rpx;
  height: 58rpx;
}

.nav-button {
  display: flex;
  align-items: center;
  justify-content: center;
}

.chevron {
  width: 18rpx;
  height: 18rpx;
  border-left: 3rpx solid #172033;
  border-bottom: 3rpx solid #172033;
  transform: rotate(45deg);
}

.right-circle {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #ffffff;
  box-shadow: 0 10rpx 28rpx rgba(43, 83, 140, 0.1);
}

.right-dot {
  width: 18rpx;
  height: 18rpx;
  border: 4rpx solid #172033;
  border-radius: 50%;
}
</style>
