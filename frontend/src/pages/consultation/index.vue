<script setup lang="ts">
import { ref } from 'vue'
import AppStatusBar from '@/components/AppStatusBar.vue'
import PageNav from '@/components/PageNav.vue'
import { createConsultationAppointment } from '@/api/resource'

const appointmentTime = ref('2026-06-21 14:00')
const remark = ref('')

async function submit() {
  await createConsultationAppointment(1, appointmentTime.value, remark.value)
  uni.showToast({
    title: '预约已提交',
    icon: 'success'
  })
}
</script>

<template>
  <view class="page">
    <AppStatusBar />
    <PageNav title="咨询预约" show-back />
    <view class="page-subtitle">提交后将由企业 EAP 服务人员联系确认</view>

    <view class="form card">
      <view class="field">
        <view class="label">预约时间</view>
        <input v-model="appointmentTime" class="input" />
      </view>
      <view class="field">
        <view class="label">备注</view>
        <textarea v-model="remark" class="textarea" placeholder="可简单描述希望咨询的方向" />
      </view>
      <button class="primary-button" @tap="submit">提交预约</button>
    </view>
  </view>
</template>

<style scoped lang="scss">
.form {
  margin-top: 30rpx;
  padding: 30rpx;
}

.field {
  margin-bottom: 28rpx;
}

.label {
  margin-bottom: 12rpx;
  font-size: 25rpx;
  color: #172033;
  font-weight: 700;
}

.input,
.textarea {
  width: 100%;
  border-radius: 14rpx;
  background: #f5f8fd;
  color: #172033;
  font-size: 26rpx;
}

.input {
  height: 82rpx;
  padding: 0 22rpx;
}

.textarea {
  height: 180rpx;
  padding: 22rpx;
}
</style>
