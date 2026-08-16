<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import RepairBoard from '../components/RepairBoard.vue'
import { useRepairsStore } from '../stores/repairs'
const route = useRoute()
const repairs = useRepairsStore()
onMounted(() => repairs.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作社区</h1><el-input v-model="repairs.query" placeholder="搜索标题、正文或标签" @keyup.enter="repairs.search(String(route.params.id))"/></header><RepairBoard :repairs="repairs.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
