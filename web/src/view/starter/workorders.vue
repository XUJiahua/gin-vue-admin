<template>
  <GeneratedWorkorders :enum-labels="enumLabels" />
</template>

<script setup>
import GeneratedWorkorders from './generated/workorders.vue'

// Business captions belong to this ordinary page, not the domain manifest.
const enumLabels = { status: { open: '待处理', in_progress: '处理中', closed: '已关闭' } }
</script>
