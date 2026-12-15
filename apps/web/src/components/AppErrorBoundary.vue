<script setup lang="ts">
import { onErrorCaptured, shallowRef } from 'vue'
import { IconAlertTriangle } from '@tabler/icons-vue'

const hasError = shallowRef(false)

function retry() {
  hasError.value = false
}

function reloadPage() {
  window.location.reload()
}

onErrorCaptured((error, _instance, info) => {
  console.error('[ErrorBoundary] Error de render:', error, info)
  hasError.value = true
  return false
})
</script>

<template>
  <div v-if="hasError" class="error-boundary" role="alert">
    <div class="error-boundary__card">
      <div class="error-boundary__icon" aria-hidden="true">
        <IconAlertTriangle :size="28" :stroke-width="1.75" />
      </div>
      <h1 class="error-boundary__title">Algo salió mal</h1>
      <p class="error-boundary__text">
        Ocurrió un error inesperado al mostrar esta sección. Podés reintentar o recargar la página.
      </p>
      <div class="error-boundary__actions">
        <button type="button" class="error-boundary__btn error-boundary__btn--primary" @click="retry">
          Reintentar
        </button>
        <button type="button" class="error-boundary__btn" @click="reloadPage">
          Recargar página
        </button>
      </div>
    </div>
  </div>
  <slot v-else />
</template>

<style scoped>
.error-boundary {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 60vh;
  padding: var(--space-8) var(--space-4);
}

.error-boundary__card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
  width: 100%;
  max-width: 460px;
  padding: var(--space-8) var(--space-6);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-md);
  text-align: center;
}

.error-boundary__icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 56px;
  background: var(--color-secondary-light);
  color: var(--color-secondary);
  border-radius: var(--radius-full);
}

.error-boundary__title {
  font-size: var(--text-2xl);
}

.error-boundary__text {
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
}

.error-boundary__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--space-3);
  margin-top: var(--space-2);
}

.error-boundary__btn {
  padding: var(--space-2) var(--space-5);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: 600;
  transition: background var(--transition-fast), border-color var(--transition-fast);
}

.error-boundary__btn:hover {
  background: var(--color-bg-alt);
}

.error-boundary__btn--primary {
  border-color: var(--color-accent);
  background: var(--color-accent);
  color: var(--color-text-inverse);
}

.error-boundary__btn--primary:hover {
  border-color: var(--color-accent-hover);
  background: var(--color-accent-hover);
}

@media (max-width: 30em) {
  .error-boundary__actions {
    flex-direction: column;
    width: 100%;
  }

  .error-boundary__btn {
    width: 100%;
  }
}
</style>
