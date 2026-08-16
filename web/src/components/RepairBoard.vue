<script setup lang="ts">
import type { Repair } from '../types'
defineProps<{ repairs: Repair[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="repair in repairs" :key="repair.id" :span="8">
      <el-repair class="idea-repair">
        <template #header><strong>{{ repair.title }}</strong></template>
        <p>{{ repair.body }}</p>
        <el-tag>{{ repair.visibility }}</el-tag>
        <el-tag type="success">{{ repair.status }}</el-tag>
      </el-repair>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-repair { margin-bottom: 16px; min-height: 180px }</style>
