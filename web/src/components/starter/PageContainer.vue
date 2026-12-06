<template><section class="starter-page"><header class="starter-page-header"><h1>{{ title }}</h1><p v-if="description">{{ description }}</p><p v-if="notice" role="status" class="starter-success">{{ notice }}</p><slot name="actions" /></header><slot /></section></template>
<script setup>
defineProps({ title: { type: String, required: true }, description: { type: String, default: '' }, notice: { type: String, default: '' } })
</script>
<style>
.starter-page { padding: 1rem; background: var(--el-bg-color); border-radius: var(--el-border-radius-base); }
.starter-page-header { margin-block-end: 1.25rem; }
.starter-page-header h1 { font-size: 1.5rem; line-height: 1.4; font-weight: 600; margin-block-end: .5rem; }
.starter-success { color: var(--el-color-success); }
.starter-page-header p { color: var(--el-text-color-secondary); }
.starter-page .toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: .75rem; margin-block: 1.25rem; }
.starter-page .el-dialog { max-width: calc(100vw - 1.5rem); width: min(38rem, calc(100vw - 1.5rem)); }
</style>
