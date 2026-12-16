<script setup lang="ts">
import { RouterView } from 'vue-router'
import { useInstallPrompt } from '@/composables/useInstallPrompt'
import AppErrorBoundary from '@/components/AppErrorBoundary.vue'

// Inicializa la escucha temprana de `beforeinstallprompt` antes de navegar.
useInstallPrompt()
</script>

<template>
  <AppErrorBoundary>
    <RouterView />
  </AppErrorBoundary>
</template>
