<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AppStatusBar from '@/components/AppStatusBar.vue'
import BottomTab from '@/components/BottomTab.vue'
import PageNav from '@/components/PageNav.vue'
import ResourceCard from '@/components/ResourceCard.vue'
import { getConsultationServices, getResources } from '@/api/resource'
import type { ConsultationService, PsychologyResource } from '@/types/resource'

const resources = ref<PsychologyResource[]>([])
const services = ref<ConsultationService[]>([])

onLoad(async () => {
  resources.value = await getResources()
  services.value = await getConsultationServices()
})

function openResource(id: number) {
  uni.navigateTo({ url: `/pages/resources/detail?id=${id}` })
}

function openService(id: number) {
  uni.navigateTo({ url: `/pages/consultation/index?serviceId=${id}` })
}
</script>

<template>
  <view class="page safe-bottom">
    <AppStatusBar />
    <PageNav title="心理资源" />

    <view class="care-card">
      <view>
        <view class="care-title">关爱自己</view>
        <view class="care-subtitle">从每一次呼吸开始</view>
        <button class="care-button" @tap="openResource(1)">立即练习</button>
      </view>
      <view class="care-person" />
    </view>

    <view class="section-title">推荐内容</view>
    <view class="resource-list card">
      <ResourceCard
        v-for="resource in resources"
        :key="resource.id"
        :resource="resource"
        @open="openResource"
      />
    </view>

    <view class="section-title">推荐服务</view>
    <view class="service-card card" v-for="service in services" :key="service.id">
      <view class="service-icon">咨</view>
      <view class="service-info">
        <view class="service-title">{{ service.title }}</view>
        <view class="service-summary">{{ service.summary }}</view>
      </view>
      <button class="service-action" @tap="openService(service.id)">
        {{ service.actionText }}
      </button>
    </view>
    <BottomTab active="resources" />
  </view>
</template>

<style scoped lang="scss">
.care-card {
  min-height: 224rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-radius: 16rpx;
  background: linear-gradient(135deg, #246bfe, #7dd4e8);
  overflow: hidden;
  color: #ffffff;
}

.care-title {
  font-size: 42rpx;
  line-height: 52rpx;
  font-weight: 800;
}

.care-subtitle {
  margin-top: 8rpx;
  font-size: 26rpx;
  opacity: 0.92;
}

.care-button {
  width: 150rpx;
  height: 58rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 26rpx;
  border-radius: 12rpx;
  background: #ffffff;
  color: #246bfe;
  font-size: 23rpx;
  font-weight: 700;
}

.care-person {
  width: 140rpx;
  height: 176rpx;
  flex: 0 0 140rpx;
  border-radius: 70rpx 70rpx 24rpx 24rpx;
  background: linear-gradient(180deg, #31415f 0 36%, #19b99f 36% 100%);
}

.resource-list {
  padding: 0 24rpx;
}

.service-card {
  display: flex;
  align-items: center;
  gap: 18rpx;
  padding: 24rpx;
}

.service-icon {
  width: 64rpx;
  height: 64rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 18rpx;
  background: #eaf2ff;
  color: #246bfe;
  font-size: 24rpx;
  font-weight: 800;
}

.service-info {
  flex: 1;
  min-width: 0;
}

.service-title {
  font-size: 27rpx;
  color: #172033;
  font-weight: 700;
}

.service-summary {
  margin-top: 6rpx;
  font-size: 22rpx;
  color: #6b7a90;
}

.service-action {
  width: 104rpx;
  height: 54rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 999rpx;
  background: #246bfe;
  color: #ffffff;
  font-size: 22rpx;
  font-weight: 700;
}
</style>
