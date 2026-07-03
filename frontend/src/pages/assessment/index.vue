<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AssessmentListCard from '@/components/AssessmentListCard.vue'
import AppStatusBar from '@/components/AppStatusBar.vue'
import BottomTab from '@/components/BottomTab.vue'
import PageNav from '@/components/PageNav.vue'
import { createAssessmentSession, getAssessments } from '@/api/assessment'
import type { AssessmentTask } from '@/types/assessment'

interface TabItem {
  label: string
  value: string
}

const tabs: TabItem[] = [
  { label: '全部', value: 'all' },
  { label: '未开始', value: 'not_started' },
  { label: '进行中', value: 'in_progress' },
  { label: '已完成', value: 'completed' }
]

const activeTab = ref('all')
const tasks = ref<AssessmentTask[]>([])

onLoad(loadTasks)

async function loadTasks() {
  tasks.value = await getAssessments(activeTab.value)
}

async function switchTab(value: string) {
  activeTab.value = value
  await loadTasks()
}

async function handleTaskAction(task: AssessmentTask) {
  if (task.status === 'completed') {
    uni.reLaunch({ url: '/pages/report/index' })
    return
  }

  const session = await createAssessmentSession(task.id)
  uni.navigateTo({
    url: `/pages/assessment/question?sessionId=${session.sessionId}`
  })
}
</script>

<template>
  <view class="page safe-bottom">
    <AppStatusBar />
    <PageNav title="测评中心" show-right-circle />

    <view class="tabs">
      <button
        v-for="tab in tabs"
        :key="tab.value"
        class="tab"
        :class="{ active: activeTab === tab.value }"
        @tap="switchTab(tab.value)"
      >
        {{ tab.label }}
      </button>
    </view>

    <view class="task-list">
      <AssessmentListCard
        v-for="task in tasks"
        :key="task.id"
        :task="task"
        @action="handleTaskAction"
      />
    </view>

    <view v-if="tasks.length === 0" class="empty card">
      暂无该状态的测评任务
    </view>
    <BottomTab active="assessment" />
  </view>
</template>

<style scoped lang="scss">
.tabs {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 10rpx 0 24rpx;
  border-bottom: 1rpx solid #e5ecf7;
}

.tab {
  position: relative;
  height: 68rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 10rpx;
  color: #6b7a90;
  font-size: 24rpx;
  font-weight: 700;
}

.tab.active {
  color: #246bfe;
}

.tab.active::after {
  content: '';
  position: absolute;
  left: 12rpx;
  right: 12rpx;
  bottom: -1rpx;
  height: 4rpx;
  border-radius: 999rpx;
  background: #246bfe;
}

.empty {
  padding: 70rpx 24rpx;
  text-align: center;
  font-size: 26rpx;
  color: #6b7a90;
}
</style>
