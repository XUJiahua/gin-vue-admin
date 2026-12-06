<template>
  <div class="bg-gray-50 text-slate-700 dark:text-slate-300 dark:bg-slate-800 w-screen h-screen">
    <slot name="header" />
    <div class="flex flex-row w-full gva-container pt-16 box-border !h-full">
      <slot name="aside" />
      <div class="flex-1 w-0 h-full flex flex-col">
        <slot name="tabs" />
        <div class="overflow-auto px-2 flex-1 min-h-0 pt-1"><slot /></div>
      </div>
    </div>
  </div>
</template>
