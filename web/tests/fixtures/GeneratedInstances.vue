<template>
  <p>测试专用：同一应用、同一已确认身份和租户的两个实际生成组件。</p>
  <button type="button" @click="showFirst = false">卸载第一实例</button>
  <button type="button" @click="showFirst = true">挂载第一实例</button>
  <button type="button" @click="refresh">刷新原上下文</button>
  <button type="button" @click="showFirst = false; showSecond = false">卸载全部实例</button>
  <p role="status" data-testid="fixture-status">{{ status }}</p>
  <div class="instances">
    <section v-if="showFirst" data-testid="first-instance" aria-label="第一实例">
      <GeneratedWorkorders :enum-labels="enumLabels" />
    </section>
    <section v-if="showSecond" data-testid="second-instance" aria-label="第二实例">
      <GeneratedWorkorders :enum-labels="enumLabels" />
    </section>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import GeneratedWorkorders from '../../src/view/starter/generated/workorders.vue'
import { refreshContext } from '../../src/starter/context'

const showFirst = ref(true), showSecond = ref(true), status = ref('上下文已确认')
const enumLabels = { status: { open: '待处理', in_progress: '处理中', closed: '已关闭' } }
async function refresh() {
  status.value = '正在刷新上下文'
  try { await refreshContext(); status.value = '上下文已刷新' }
  catch (error) { status.value = error.message }
}
</script>

<style scoped>
.instances { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; }
</style>
