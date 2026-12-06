<template><div class="entity-id"><code>{{ value }}</code><el-button link :aria-label="`复制标识 ${value}`" @click="copy">复制</el-button><span role="status">{{ feedback }}</span></div></template>
<script setup>
import { ref } from 'vue'
const props = defineProps({ value: { type: String, required: true } })
const feedback = ref('')
async function copy() { try { await navigator.clipboard.writeText(props.value); feedback.value = '已复制' } catch { feedback.value = '请选中完整标识复制' } }
</script>
<style scoped>.entity-id { display: flex; flex-wrap: wrap; align-items: center; gap: .5rem; } code { overflow-wrap: anywhere; font-size: .8rem; }</style>
