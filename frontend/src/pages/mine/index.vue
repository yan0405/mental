<script setup lang="ts">
import AppStatusBar from '@/components/AppStatusBar.vue'
import BottomTab from '@/components/BottomTab.vue'
import PageNav from '@/components/PageNav.vue'
import { useAuthStore } from '@/store/auth'

const authStore = useAuthStore()

async function login() {
  await authStore.login()
  uni.showToast({
    title: '登录成功',
    icon: 'success'
  })
}
</script>

<template>
  <view class="page safe-bottom">
    <AppStatusBar />
    <PageNav title="我的" />
    <view class="profile card">
      <view class="avatar">李</view>
      <view class="profile-info">
        <view class="name">{{ authStore.user?.nickname || '李明' }}</view>
        <view class="meta">蓝果科技 · 产品部</view>
      </view>
    </view>

    <button class="primary-button login-button" @tap="login">微信登录</button>

    <view class="menu card">
      <view class="menu-item">隐私设置</view>
      <view class="menu-item">情绪记录</view>
      <view class="menu-item">咨询预约记录</view>
      <view class="menu-item">关于我们</view>
    </view>
    <BottomTab active="mine" />
  </view>
</template>

<style scoped lang="scss">
.profile {
  display: flex;
  align-items: center;
  gap: 22rpx;
  padding: 30rpx;
}

.avatar {
  width: 96rpx;
  height: 96rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: linear-gradient(135deg, #246bfe, #78c7ff);
  color: #ffffff;
  font-size: 38rpx;
  font-weight: 800;
}

.name {
  font-size: 32rpx;
  font-weight: 800;
  color: #172033;
}

.meta {
  margin-top: 8rpx;
  font-size: 24rpx;
  color: #6b7a90;
}

.login-button {
  margin-top: 26rpx;
}

.menu {
  margin-top: 28rpx;
  padding: 0 28rpx;
}

.menu-item {
  min-height: 96rpx;
  display: flex;
  align-items: center;
  border-bottom: 1rpx solid #edf1f8;
  font-size: 27rpx;
  color: #172033;
}

.menu-item:last-child {
  border-bottom: 0;
}
</style>
