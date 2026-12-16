<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  IconDroplet,
  IconHome,
  IconPaw,
  IconVaccine,
  IconChartBar,
  IconUsers,
  IconLogout,
  IconListCheck,
  IconDownload,
  IconCalendarEvent,
  IconCash,
  IconClock,
  IconX,
} from '@tabler/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useInstallPrompt } from '@/composables/useInstallPrompt'

const props = defineProps<{ open?: boolean }>()
const emit = defineEmits<{ close: [] }>()

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { canInstall, isIos, promptInstall } = useInstallPrompt()

const showIosInstallHelp = shallowRef(false)

async function handleInstallClick() {
  if (isIos.value) {
    showIosInstallHelp.value = true
    return
  }
  await promptInstall()
}

// Close drawer when route changes (mobile nav)
watch(
  () => route.path,
  () => {
    if (props.open) emit('close')
  },
)

async function handleLogout() {
  await authStore.logout()
  router.push('/login')
}

const userInitials = computed(() => {
  const name = authStore.user?.name ?? ''
  return name
    .split(' ')
    .slice(0, 2)
    .map((w) => w[0])
    .join('')
    .toUpperCase()
})

const userRole = computed(() =>
  authStore.user?.is_system_user ? 'Administrador' : 'Usuario',
)

const navItems = [
  { to: '/',         name: 'home',     label: 'Inicio',    icon: IconHome },
  { to: '/today',    name: 'today',    label: 'Hoy',       icon: IconCalendarEvent },
  { to: '/pets',     name: 'pets',     label: 'Mascotas',  icon: IconPaw },
  { to: '/vaccines', name: 'vaccines', label: 'Vacunas',   icon: IconVaccine },
  { to: '/reports',  name: 'reports',  label: 'Reportes',  icon: IconChartBar },
  { to: '/expenses', name: 'expenses', label: 'Gastos',    icon: IconCash },
  { to: '/appointments', name: 'appointments', label: 'Citas', icon: IconClock },
]

const adminNavItems = [
  { to: '/users', name: 'users', label: 'Usuarios', icon: IconUsers },
  { to: '/health-catalog', name: 'health-catalog', label: 'Guía de salud', icon: IconListCheck },
]

function isActive(itemName: string): boolean {
  if (route.name === itemName) return true
  return itemName === 'reports' && route.path.startsWith('/reports')
}
</script>

<template>
  <!-- Mobile overlay -->
  <Transition name="overlay">
    <div v-if="open" class="sidebar-overlay" aria-hidden="true" @click="emit('close')" />
  </Transition>

  <aside class="sidebar" :class="{ 'sidebar--open': open }">
    <!-- Brand -->
    <div class="sidebar-brand">
      <div class="brand-icon">
        <IconDroplet :size="22" :stroke-width="2" />
      </div>
      <div class="brand-text">
        <span class="brand-name">My Pets</span>
        <span class="brand-tagline">Bienestar animal</span>
      </div>
    </div>

    <!-- Divider -->
    <div class="sidebar-divider" />

    <!-- Main navigation -->
    <nav class="sidebar-nav">
      <p class="nav-section-label">Principal</p>
      <RouterLink
        v-for="item in navItems"
        :key="item.name"
        :to="item.to"
        class="nav-item"
        :class="{ 'nav-item--active': isActive(item.name) }"
        :aria-current="isActive(item.name) ? 'page' : undefined"
      >
        <span class="nav-icon"><component :is="item.icon" :size="20" :stroke-width="1.75" /></span>
        <span class="nav-label">{{ item.label }}</span>
        <span v-if="isActive(item.name)" class="nav-active-dot" />
      </RouterLink>
    </nav>

    <!-- Admin section (system users only) -->
    <nav v-if="authStore.user?.is_system_user" class="sidebar-nav">
      <p class="nav-section-label">Administración</p>
      <RouterLink
        v-for="item in adminNavItems"
        :key="item.name"
        :to="item.to"
        class="nav-item"
        :class="{ 'nav-item--active': isActive(item.name) }"
        :aria-current="isActive(item.name) ? 'page' : undefined"
      >
        <span class="nav-icon"><component :is="item.icon" :size="20" :stroke-width="1.75" /></span>
        <span class="nav-label">{{ item.label }}</span>
        <span v-if="isActive(item.name)" class="nav-active-dot" />
      </RouterLink>
    </nav>

    <!-- Spacer -->
    <div class="sidebar-spacer" />

    <!-- Bottom: user -->
    <div class="sidebar-bottom">
      <template v-if="canInstall">
        <div class="sidebar-divider" />
        <button type="button" class="sidebar-install" @click="handleInstallClick">
          <span class="install-icon"><IconDownload :size="18" :stroke-width="1.75" /></span>
          <span class="install-label">Instalar app</span>
        </button>
      </template>

      <div class="sidebar-divider" />

      <!-- User profile -->
      <div class="sidebar-user-row">
        <RouterLink
          to="/profile"
          class="sidebar-user"
          :class="{ 'sidebar-user--active': isActive('profile') }"
          :aria-current="isActive('profile') ? 'page' : undefined"
        >
          <div class="user-avatar">{{ userInitials }}</div>
          <div class="user-info">
            <span class="user-name">{{ authStore.user?.name ?? '—' }}</span>
            <span class="user-role">{{ userRole }}</span>
          </div>
        </RouterLink>
        <button type="button" class="user-logout" title="Cerrar sesión" aria-label="Cerrar sesión" @click="handleLogout">
          <IconLogout :size="16" :stroke-width="1.75" />
        </button>
      </div>
    </div>
  </aside>

  <!-- Instrucciones de instalación manual en iOS (no existe beforeinstallprompt) -->
  <Teleport to="body">
    <Transition name="install-modal">
      <div
        v-if="showIosInstallHelp"
        class="install-modal-backdrop"
        @click.self="showIosInstallHelp = false"
      >
        <div
          class="install-modal"
          v-focus-trap
          role="dialog"
          aria-modal="true"
          aria-labelledby="install-modal-title"
        >
          <button
            type="button"
            class="install-modal-close"
            aria-label="Cerrar"
            @click="showIosInstallHelp = false"
          >
            <IconX :size="16" :stroke-width="2.5" />
          </button>

          <div class="install-modal-icon">
            <IconDownload :size="26" :stroke-width="1.75" />
          </div>

          <h2 id="install-modal-title" class="install-modal-title">Instalar My Pets</h2>
          <p class="install-modal-desc">Para instalar la aplicación en tu iPhone o iPad:</p>

          <ol class="install-steps">
            <li>Toca el botón <strong>Compartir</strong> en la barra del navegador.</li>
            <li>Desliza y elige <strong>Añadir a pantalla de inicio</strong>.</li>
            <li>Toca <strong>Añadir</strong> para confirmar.</li>
          </ol>

          <button
            type="button"
            class="install-modal-btn"
            @click="showIosInstallHelp = false"
          >
            Entendido
          </button>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
/* ── Sidebar shell ────────────────────────────────────────── */
.sidebar {
  width: var(--sidebar-width);
  min-height: 100vh;
  background: var(--sidebar-bg);
  border-right: 1px solid var(--sidebar-border);
  display: flex;
  flex-direction: column;
  padding: var(--space-5) 0;
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  z-index: 100;
}

/* ── Brand ────────────────────────────────────────────────── */
.sidebar-brand {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: 0 var(--space-5) var(--space-4);
}

.brand-icon {
  width: 40px;
  height: 40px;
  background: var(--color-accent-light);
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-accent);
  flex-shrink: 0;
}

.brand-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.brand-name {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.2;
}

.brand-tagline {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  letter-spacing: 0.02em;
  font-weight: 400;
}

/* ── Divider ──────────────────────────────────────────────── */
.sidebar-divider {
  height: 1px;
  background: var(--color-border-light);
  margin: var(--space-2) var(--space-4);
}

/* ── Nav ──────────────────────────────────────────────────── */
.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--space-3) var(--space-3);
}

.nav-section-label {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  letter-spacing: 0.08em;
  text-transform: uppercase;
  padding: var(--space-2) var(--space-2) var(--space-1);
}

.nav-item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
  font-weight: 500;
  text-decoration: none;
  transition: background var(--transition-fast), color var(--transition-fast);
  position: relative;
}

.nav-item:hover {
  background: var(--sidebar-item-hover-bg);
  color: var(--color-text-primary);
}

.nav-item--active {
  background: var(--sidebar-item-active-bg);
  color: var(--sidebar-item-active-text);
  font-weight: 600;
}

.nav-item--active:hover {
  background: var(--sidebar-item-active-bg);
  color: var(--sidebar-item-active-text);
}

.nav-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: inherit;
}

.nav-icon :deep(svg) {
  display: block;
}

.nav-label {
  flex: 1;
}

.nav-active-dot {
  width: 6px;
  height: 6px;
  border-radius: var(--radius-full);
  background: var(--color-accent);
  flex-shrink: 0;
}

/* ── Spacer ───────────────────────────────────────────────── */
.sidebar-spacer {
  flex: 1;
}

/* ── Bottom ───────────────────────────────────────────────── */
.sidebar-bottom {
  display: flex;
  flex-direction: column;
  gap: 0;
}

/* ── Install button ───────────────────────────────────────── */
.sidebar-install {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  margin: var(--space-2) var(--space-3);
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-md);
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
  font-size: var(--text-sm);
  font-weight: 500;
  text-align: left;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.sidebar-install:hover {
  background: var(--color-accent);
  color: var(--color-text-on-accent);
}

.install-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.install-icon :deep(svg) {
  display: block;
}

.install-label {
  flex: 1;
}

/* ── User card ────────────────────────────────────────────── */
.sidebar-user-row {
  display: flex;
  align-items: center;
  gap: var(--space-1);
  margin: 0 var(--space-3);
}

.sidebar-user {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  flex: 1;
  min-width: 0;
  border-radius: var(--radius-md);
  transition: background var(--transition-fast);
  text-decoration: none;
  cursor: pointer;
}

.sidebar-user:hover {
  background: var(--sidebar-item-hover-bg);
}

.sidebar-user--active {
  background: var(--sidebar-item-active-bg);
}

.sidebar-user--active .user-name {
  color: var(--sidebar-item-active-text);
}

.sidebar-user--active .user-role {
  color: var(--color-accent-muted);
}

.user-avatar {
  width: 34px;
  height: 34px;
  border-radius: var(--radius-full);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--text-xs);
  font-weight: 600;
  letter-spacing: 0.02em;
  flex-shrink: 0;
}

.user-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.user-name {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-role {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.user-logout {
  background: none;
  border: none;
  color: var(--color-text-tertiary);
  padding: var(--space-1);
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  transition: color var(--transition-fast), background var(--transition-fast);
  cursor: pointer;
  flex-shrink: 0;
}

.user-logout:hover {
  color: var(--color-error);
  background: var(--color-error-light);
}

/* ── Mobile: drawer behavior ──────────────────────────────── */
.sidebar-overlay {
  display: none;
}

@media (max-width: 768px) {
  .sidebar {
    transform: translateX(-100%);
    transition: transform var(--transition-base);
    box-shadow: none;
    top: 0;
  }

  .sidebar--open {
    transform: translateX(0);
    box-shadow: var(--shadow-xl);
  }

  .sidebar-overlay {
    display: block;
    position: fixed;
    inset: 0;
    background: rgba(26, 26, 24, 0.45);
    z-index: 99;
    backdrop-filter: blur(2px);
  }
}

/* ── Overlay transition ───────────────────────────────────── */
.overlay-enter-active,
.overlay-leave-active {
  transition: opacity var(--transition-base);
}
.overlay-enter-from,
.overlay-leave-to {
  opacity: 0;
}

/* ── iOS install instructions modal ───────────────────────── */
.install-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-4);
  background: rgba(26, 26, 24, 0.45);
  backdrop-filter: blur(2px);
}

.install-modal {
  position: relative;
  width: 100%;
  max-width: 360px;
  padding: var(--space-6);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-xl);
  text-align: center;
}

.install-modal-close {
  position: absolute;
  top: var(--space-3);
  right: var(--space-3);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-1);
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--color-text-tertiary);
  transition: background var(--transition-fast), color var(--transition-fast);
}

.install-modal-close:hover {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

.install-modal-icon {
  width: 52px;
  height: 52px;
  margin: 0 auto var(--space-4);
  border-radius: var(--radius-md);
  background: var(--color-accent-light);
  color: var(--color-accent);
  display: flex;
  align-items: center;
  justify-content: center;
}

.install-modal-title {
  font-size: var(--text-xl);
  margin-bottom: var(--space-2);
}

.install-modal-desc {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  margin-bottom: var(--space-4);
}

.install-steps {
  list-style: decimal;
  text-align: left;
  padding-left: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  margin-bottom: var(--space-5);
}

.install-steps strong {
  color: var(--color-text-primary);
  font-weight: 600;
}

.install-modal-btn {
  width: 100%;
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-on-accent);
  font-size: var(--text-sm);
  font-weight: 600;
  transition: background var(--transition-fast);
}

.install-modal-btn:hover {
  background: var(--color-accent-hover);
}

.install-modal-enter-active,
.install-modal-leave-active {
  transition: opacity var(--transition-base);
}
.install-modal-enter-from,
.install-modal-leave-to {
  opacity: 0;
}
</style>
