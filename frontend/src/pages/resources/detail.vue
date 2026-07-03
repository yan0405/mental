<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AppStatusBar from '@/components/AppStatusBar.vue'
import PageNav from '@/components/PageNav.vue'

const title = ref('5 分钟呼吸练习')

onLoad((query) => {
  if (query?.id === '2') title.value = '压力管理文章'
  if (query?.id === '3') title.value = '改善睡眠指南'
})
</script>

<template>
  <view class="page">
    <AppStatusBar />
    <PageNav :title="title" show-back />
    <view class="detail-card card">
      <view class="detail-title">内容占位</view>
      <view class="detail-text">
        这里后续接入资源详情、音频播放、文章内容或练习步骤。当前版本先保留页面结构，便于资源列表完成跳转闭环。
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.detail-card {
  margin-top: 28rpx;
  padding: 30rpx;
}

.detail-title {
  font-size: 30rpx;
  font-weight: 800;
  color: #172033;
}

.detail-text {
  margin-top: 18rpx;
  font-size: 25rpx;
  line-height: 40rpx;
  color: #6b7a90;
}
</style>
