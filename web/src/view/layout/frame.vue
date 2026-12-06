<template>
  <div class="bg-gray-50 text-slate-700 dark:text-slate-300 dark:bg-slate-800 w-screen h-screen">
    <div ref="header"><slot name="header" /></div>
    <div class="flex flex-row w-full gva-container box-border !h-full" :style="{ paddingBlockStart: headerHeight + 'px' }">
      <slot name="aside" />
      <div class="flex-1 w-0 h-full flex flex-col">
        <slot name="tabs" />
        <div class="overflow-auto px-2 flex-1 min-h-0 pt-1"><slot /></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
const header = ref(); const headerHeight = ref(64)
let observer
onMounted(() => {
  const chrome = header.value.querySelector('header')
  if (chrome) { observer = new ResizeObserver(() => { headerHeight.value = chrome.getBoundingClientRect().height }); observer.observe(chrome) }
})
onUnmounted(() => observer?.disconnect())
</script>
