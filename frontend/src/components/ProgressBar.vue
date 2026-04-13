<!--
  File: components/ProgressBar.vue
  Purpose: Shared progress bar component with premium aesthetics.
  Author: CodeTextor project
-->

<script setup lang="ts">
interface Props {
  progress: number; // 0 to 100
  isIndexing?: boolean;
  height?: string;
  showText?: boolean;
}

withDefaults(defineProps<Props>(), {
  isIndexing: false,
  height: '8px',
  showText: false
});
</script>

<template>
  <div class="progress-container">
    <div class="progress-bar" :style="{ height }">
      <div
        class="progress-fill"
        :class="{ 'is-indexing': isIndexing }"
        :style="{ width: `${progress}%` }"
      ></div>
    </div>
    <span v-if="showText" class="progress-text">{{ Math.round(progress) }}%</span>
  </div>
</template>

<style scoped>
.progress-container {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  width: 100%;
}

.progress-bar {
  flex: 1;
  background: #1e1e1e;
  border-radius: 999px;
  overflow: hidden;
  border: 1px solid #3e3e42;
  position: relative;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #007acc 0%, #00a8ff 100%);
  transition: width 0.3s ease;
  border-radius: 999px;
}

.progress-fill.is-indexing {
  animation: progress-pulse 2s infinite ease-in-out;
  background-size: 200% 100%;
  background-image: linear-gradient(
    90deg, 
    #007acc 0%, 
    #4ec9b0 50%, 
    #007acc 100%
  );
}

.progress-text {
  font-size: 0.75rem;
  font-weight: 600;
  color: #d4d4d4;
  min-width: 2.5rem;
  text-align: right;
}

@keyframes progress-pulse {
  0% {
    background-position: 100% 0%;
    opacity: 0.8;
  }
  50% {
    background-position: 0% 0%;
    opacity: 1;
  }
  100% {
    background-position: -100% 0%;
    opacity: 0.8;
  }
}
</style>
