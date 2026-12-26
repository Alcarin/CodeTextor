<script setup lang="ts">
import { Copy, Minus, Square, X } from '@lucide/vue';
import { Window } from '@wailsio/runtime';
import { onMounted, onUnmounted, ref } from 'vue';

const isMaximised = ref(false);

async function syncMaximisedState() {
  try {
    if (typeof Window?.IsMaximised === 'function') {
      isMaximised.value = await Window.IsMaximised();
    }
  } catch {
    // Ignore outside Wails runtime (e.g., browser dev / unit tests)
  }
}

async function handleMinimise() {
  try {
    await Window.Minimise();
  } catch {
    // Ignore outside Wails runtime
  }
}

async function handleToggleMaximise() {
  try {
    await Window.ToggleMaximise();
    await syncMaximisedState();
  } catch {
    // Ignore outside Wails runtime
  }
}

async function handleClose() {
  try {
    await Window.Close();
  } catch {
    // Ignore outside Wails runtime
  }
}

onMounted(() => {
  syncMaximisedState();
  window.addEventListener('resize', syncMaximisedState);
});

onUnmounted(() => {
  window.removeEventListener('resize', syncMaximisedState);
});
</script>

<template>
  <div
    class="titlebar-no-drag flex h-full shrink-0 items-center"
    aria-label="Window controls"
  >
    <button
      type="button"
      aria-label="Minimize window"
      title="Minimize"
      class="inline-flex h-full w-11 items-center justify-center text-text-secondary transition-colors hover:bg-surface-elevated hover:text-text-primary cursor-pointer"
      @click="handleMinimise"
    >
      <Minus class="h-3.5 w-3.5" aria-hidden="true" />
    </button>

    <button
      type="button"
      :aria-label="isMaximised ? 'Restore window' : 'Maximize window'"
      :title="isMaximised ? 'Restore' : 'Maximize'"
      class="inline-flex h-full w-11 items-center justify-center text-text-secondary transition-colors hover:bg-surface-elevated hover:text-text-primary cursor-pointer"
      @click="handleToggleMaximise"
    >
      <Copy v-if="isMaximised" class="h-3 w-3" aria-hidden="true" />
      <Square v-else class="h-3 w-3" aria-hidden="true" />
    </button>

    <button
      type="button"
      aria-label="Close window"
      title="Close"
      class="inline-flex h-full w-11 items-center justify-center text-text-secondary transition-colors hover:bg-danger hover:text-text-inverse cursor-pointer"
      @click="handleClose"
    >
      <X class="h-3.5 w-3.5" aria-hidden="true" />
    </button>
  </div>
</template>
