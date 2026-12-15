<script setup lang="ts">
import { RouterView } from 'vue-router'
import { useInstallPrompt } from '@/composables/useInstallPrompt'

// Inicializa la escucha temprana de `beforeinstallprompt` antes de navegar.
useInstallPrompt()
</script>

<template>
  <RouterView />
</template>
