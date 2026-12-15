<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, type Component } from 'vue'
import { IconChevronDown } from '@tabler/icons-vue'

withDefaults(
  defineProps<{
    label: string
    text?: string
    icon?: Component
    iconOnly?: boolean
    align?: 'left' | 'right'
    variant?: 'outline' | 'ghost'
  }>(),
  { align: 'right', variant: 'outline' },
)

const open = ref(false)
const rootRef = ref<HTMLElement | null>(null)

function close() {
  open.value = false
}

function toggle() {
  open.value = !open.value
}

function onDocumentClick(event: MouseEvent) {
  if (!open.value) return
  const target = event.target as Node | null
  if (target && rootRef.value && !rootRef.value.contains(target)) {
    close()
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') close()
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick)
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick)
  document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div ref="rootRef" class="action-menu">
    <button
      type="button"
      class="menu-trigger"
      :class="[`menu-trigger--${variant}`, { 'menu-trigger--icon-only': iconOnly }]"
      :aria-label="label"
      :title="iconOnly ? label : undefined"
      aria-haspopup="menu"
      :aria-expanded="open"
      @click="toggle"
    >
      <component :is="icon" v-if="icon" :size="16" :stroke-width="1.75" aria-hidden="true" />
      <span v-if="text">{{ text }}</span>
      <IconChevronDown
        v-if="text"
        :size="14"
        :stroke-width="2"
        class="menu-chevron"
        :class="{ 'menu-chevron--open': open }"
        aria-hidden="true"
      />
    </button>

    <Transition name="menu">
      <div v-if="open" class="menu-panel" :class="`menu-panel--${align}`" role="menu">
        <slot :close="close" />
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.action-menu {
  position: relative;
  display: inline-flex;
}

.menu-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 38px;
  padding: 7px 12px;
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  cursor: pointer;
  transition:
    background var(--transition-fast),
    border-color var(--transition-fast),
    color var(--transition-fast);
}

.menu-trigger--outline {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
}

.menu-trigger--outline:hover {
  background: var(--color-bg-alt);
}

.menu-trigger--ghost {
  background: transparent;
  border: 1px solid transparent;
  color: var(--color-text-tertiary);
}

.menu-trigger--ghost:hover {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

.menu-trigger--icon-only {
  width: 38px;
  padding: 0;
}

.menu-chevron {
  transition: transform var(--transition-fast);
}

.menu-chevron--open {
  transform: rotate(180deg);
}

.menu-panel {
  position: absolute;
  top: calc(100% + 6px);
  z-index: 40;
  min-width: 220px;
  padding: 6px;
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-lg);
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.menu-panel--right {
  right: 0;
}

.menu-panel--left {
  left: 0;
}

.menu-panel :slotted(.menu-item) {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 9px 10px;
  border: none;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--color-text-primary);
  font-family: var(--font-body);
  font-size: var(--text-sm);
  font-weight: 500;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
  white-space: nowrap;
}

.menu-panel :slotted(.menu-item:hover),
.menu-panel :slotted(.menu-item:focus-visible) {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

.menu-panel :slotted(.menu-item--danger) {
  color: var(--color-danger);
}

.menu-panel :slotted(.menu-item--danger:hover) {
  background: var(--color-danger-soft);
  color: var(--color-danger);
}

.menu-enter-active,
.menu-leave-active {
  transition:
    opacity var(--transition-fast),
    transform var(--transition-fast);
}

.menu-enter-from,
.menu-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

@media (max-width: 600px) {
  .menu-trigger {
    min-height: 44px;
  }
  .menu-trigger--icon-only {
    width: 44px;
  }
}
</style>
