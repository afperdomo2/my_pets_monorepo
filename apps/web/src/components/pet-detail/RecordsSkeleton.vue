<script setup lang="ts">
withDefaults(
  defineProps<{
    count?: number
  }>(),
  {
    count: 3,
  },
)
</script>

<template>
  <div class="records-skeleton" role="status" aria-live="polite">
    <span class="sr-only">Cargando registros…</span>
    <div v-for="n in count" :key="n" class="skeleton-card" aria-hidden="true">
      <div class="skeleton-card__header">
        <span class="skeleton skeleton--icon" />
        <div class="skeleton-card__heading">
          <span class="skeleton skeleton--title" />
          <span class="skeleton skeleton--text" />
        </div>
        <span class="skeleton skeleton--pill" />
      </div>
      <div class="skeleton-card__meta">
        <span class="skeleton skeleton--meta" />
        <span class="skeleton skeleton--meta" />
        <span class="skeleton skeleton--meta" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.records-skeleton {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.skeleton-card {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--space-4) var(--space-5);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-xs);
}

.skeleton-card__header {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
}

.skeleton-card__heading {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  padding-top: 2px;
}

.skeleton-card__meta {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-3);
  padding-top: var(--space-3);
  border-top: 1px solid var(--color-border-light);
}

.skeleton {
  display: block;
  border-radius: var(--radius-sm);
  background: linear-gradient(
    90deg,
    var(--color-bg-alt) 0%,
    #ebe9e3 50%,
    var(--color-bg-alt) 100%
  );
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}

.skeleton--icon {
  width: 40px;
  height: 40px;
  border-radius: var(--radius-md);
  flex-shrink: 0;
}

.skeleton--title {
  width: 45%;
  height: 14px;
}

.skeleton--text {
  width: 70%;
  height: 11px;
}

.skeleton--pill {
  width: 76px;
  height: 22px;
  border-radius: var(--radius-full);
  flex-shrink: 0;
}

.skeleton--meta {
  width: 80%;
  height: 12px;
}

@keyframes shimmer {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .skeleton {
    animation: none;
  }
}

@container health-panel (max-width: 640px) {
  .skeleton-card {
    padding: var(--space-4);
  }

  .skeleton-card__meta {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
