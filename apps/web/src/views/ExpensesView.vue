<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconPlus, IconCash, IconEdit, IconTrash } from '@tabler/icons-vue'
import AppPagination from '@/components/ui/AppPagination.vue'
import ExpenseFormModal from '@/components/expenses/ExpenseFormModal.vue'
import { useGetPets } from '@/composables/usePets'
import {
  useExpenses,
  useExpenseSummary,
  useDeleteExpense,
} from '@/composables/useExpenses'
import { formatMoney, getExpenseCategoryLabel } from '@/constants/expense'
import { formatDateOnly } from '@/utils/date'
import { PER_PAGE_DEFAULT } from '@/constants/pagination'
import type { Expense, ExpenseCurrencySummary } from '@/types/expense'

function currentMonth(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

function monthRange(month: string): { from: string; to: string } {
  const [y, m] = month.split('-').map(Number)
  const year = y ?? new Date().getFullYear()
  const monthIndex = (m ?? 1) - 1
  const lastDay = new Date(year, monthIndex + 1, 0).getDate()
  const mm = String(monthIndex + 1).padStart(2, '0')
  return {
    from: `${year}-${mm}-01`,
    to: `${year}-${mm}-${String(lastDay).padStart(2, '0')}`,
  }
}

const month = ref(currentMonth())
const petFilter = ref('')
const page = ref(1)
const perPage = ref(PER_PAGE_DEFAULT)

const from = computed(() => monthRange(month.value).from)
const to = computed(() => monthRange(month.value).to)
const petId = computed(() => petFilter.value)

const { data: petsData } = useGetPets()
const pets = computed(() => petsData.value ?? [])
const petNames = computed(() => {
  const map = new Map<string, string>()
  for (const pet of pets.value) map.set(pet.id, pet.name)
  return map
})

const {
  data: summaryData,
  isLoading: summaryLoading,
  isError: summaryError,
  refetch: refetchSummary,
} = useExpenseSummary({ petId, from, to })
const currencies = computed<ExpenseCurrencySummary[]>(() => summaryData.value?.currencies ?? [])

const { data: listData, isLoading, isError, refetch } = useExpenses({
  page, perPage, petId, from, to,
})
const expenses = computed<Expense[]>(() => listData.value?.data ?? [])
const total = computed(() => listData.value?.total ?? 0)
const totalPages = computed(() => listData.value?.total_pages ?? 0)

const deleteMutation = useDeleteExpense()
const showForm = ref(false)
const editing = ref<Expense | null>(null)
const toDelete = ref<Expense | null>(null)

function openCreate() {
  editing.value = null
  showForm.value = true
}

function openEdit(expense: Expense) {
  editing.value = expense
  showForm.value = true
}

function maxCategoryTotal(summary: ExpenseCurrencySummary): number {
  return Math.max(1, ...summary.by_category.map((c) => c.total_cents))
}

function barWidth(totalCents: number, summary: ExpenseCurrencySummary): string {
  return `${Math.max(4, Math.round((totalCents / maxCategoryTotal(summary)) * 100))}%`
}

async function confirmDelete() {
  if (!toDelete.value) return
  await deleteMutation.mutateAsync(toDelete.value.id)
  toDelete.value = null
}

function onMonthChange() {
  page.value = 1
}
</script>

<template>
  <div class="expenses-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">
          <IconCash :size="22" :stroke-width="1.75" />
          Gastos
        </h1>
        <p class="page-subtitle">Control de gastos por mascota y categoría</p>
      </div>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Nuevo gasto
      </button>
    </header>

    <div class="filters">
      <label class="filter-field">
        <span>Mes</span>
        <input v-model="month" type="month" class="filter-input" @change="onMonthChange" />
      </label>
      <label class="filter-field">
        <span>Mascota</span>
        <select v-model="petFilter" class="filter-input" @change="onMonthChange">
          <option value="">Todas</option>
          <option v-for="pet in pets" :key="pet.id" :value="pet.id">{{ pet.name }}</option>
        </select>
      </label>
    </div>

    <section class="summary-section" aria-labelledby="summary-title">
      <h2 id="summary-title" class="section-title">Resumen del mes</h2>
      <p v-if="summaryLoading" class="state-text">Cargando resumen…</p>
      <div v-else-if="summaryError" class="state-text state-text--error">
        No se pudo cargar el resumen.
        <button type="button" class="btn-secondary" @click="refetchSummary()">Reintentar</button>
      </div>
      <div v-else-if="currencies.length === 0" class="summary-empty">
        Sin gastos registrados en el período seleccionado.
      </div>
      <div v-else class="summary-grid">
        <article v-for="summary in currencies" :key="summary.currency" class="summary-card">
          <div class="summary-head">
            <span class="summary-currency">{{ summary.currency }}</span>
            <strong class="summary-total">{{ formatMoney(summary.total_cents, summary.currency) }}</strong>
          </div>
          <ul class="bars">
            <li v-for="item in summary.by_category" :key="item.category" class="bar-row">
              <div class="bar-label-row">
                <span>{{ getExpenseCategoryLabel(item.category) }}</span>
                <span>{{ formatMoney(item.total_cents, summary.currency) }}</span>
              </div>
              <div class="bar-track">
                <div class="bar-fill" :style="{ width: barWidth(item.total_cents, summary) }" />
              </div>
            </li>
          </ul>
        </article>
      </div>
    </section>

    <section class="list-section" aria-labelledby="expenses-list-title">
      <h2 id="expenses-list-title" class="section-title">Movimientos ({{ total }})</h2>

      <div v-if="isLoading" class="state-text">Cargando gastos…</div>
      <div v-else-if="isError" class="state-text state-text--error">
        No se pudieron cargar los gastos.
        <button type="button" class="btn-secondary" @click="refetch()">Reintentar</button>
      </div>
      <div v-else-if="expenses.length === 0" class="summary-empty">
        Todavía no hay gastos para este mes.
      </div>
      <template v-else>
        <div class="expenses-list">
          <div class="expense-row expense-row--head">
            <span>Fecha</span>
            <span>Descripción</span>
            <span>Categoría</span>
            <span>Mascota</span>
            <span class="align-right">Monto</span>
            <span aria-hidden="true" />
          </div>
          <div v-for="expense in expenses" :key="expense.id" class="expense-row">
            <span class="cell-date">{{ formatDateOnly(expense.date) }}</span>
            <span class="cell-desc">{{ expense.description }}</span>
            <span><span class="cat-chip">{{ getExpenseCategoryLabel(expense.category) }}</span></span>
            <span class="cell-pet">{{ expense.pet_id ? (petNames.get(expense.pet_id) ?? '—') : 'General' }}</span>
            <strong class="cell-amount">{{ formatMoney(expense.amount_cents, expense.currency) }}</strong>
            <span class="cell-actions">
              <button type="button" class="icon-btn" :aria-label="`Editar ${expense.description}`" @click="openEdit(expense)">
                <IconEdit :size="16" />
              </button>
              <button type="button" class="icon-btn icon-btn--danger" :aria-label="`Eliminar ${expense.description}`" @click="toDelete = expense">
                <IconTrash :size="16" />
              </button>
            </span>
          </div>
        </div>
        <footer v-if="totalPages > 1" class="list-footer">
          <AppPagination
            :current-page="page"
            :total-pages="totalPages"
            :total-items="total"
            :per-page="perPage"
            @update:page="page = $event"
          />
        </footer>
      </template>
    </section>

    <ExpenseFormModal
      v-if="showForm"
      :expense="editing"
      @close="showForm = false; editing = null"
    />

    <Teleport to="body">
      <div v-if="toDelete" class="modal-backdrop" @click.self="toDelete = null">
        <div class="confirm-modal" v-focus-trap aria-modal="true" role="dialog" aria-label="Eliminar gasto">
          <h3>¿Eliminar este gasto?</h3>
          <p>
            Se eliminará "{{ toDelete.description }}" por
            {{ formatMoney(toDelete.amount_cents, toDelete.currency) }}.
          </p>
          <div class="confirm-actions">
            <button type="button" class="btn-secondary" @click="toDelete = null">Cancelar</button>
            <button type="button" class="btn-danger" :disabled="deleteMutation.isPending.value" @click="confirmDelete">
              Eliminar
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.expenses-view {
  width: 100%;
  padding: var(--space-8) var(--space-10);
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
}
.page-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0 0 var(--space-1);
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 700;
  color: var(--color-text-primary);
}
.page-subtitle {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.btn-add {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  border: none;
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  font-size: var(--text-sm);
  font-weight: 600;
  padding: var(--space-2) var(--space-4);
  cursor: pointer;
}
.filters {
  display: flex;
  align-items: flex-end;
  gap: var(--space-3);
  flex-wrap: wrap;
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-4);
}
.filter-field {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
  flex: 1 1 180px;
  min-width: 0;
}
.filter-input {
  width: 100%;
  padding: var(--space-2) var(--space-3);
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.section-title {
  margin: 0 0 var(--space-3);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: var(--space-4);
}
.summary-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.summary-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}
.summary-currency {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--color-text-tertiary);
  letter-spacing: 0.06em;
}
.summary-total {
  font-size: var(--text-xl);
  font-weight: 700;
  color: var(--color-text-primary);
}
.bars {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.bar-label-row {
  display: flex;
  justify-content: space-between;
  gap: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  margin-bottom: 4px;
}
.bar-track {
  height: 8px;
  border-radius: var(--radius-full);
  background: var(--color-bg-alt);
  overflow: hidden;
}
.bar-fill {
  height: 100%;
  border-radius: var(--radius-full);
  background: var(--color-accent);
}
.summary-empty,
.state-text {
  margin: 0;
  padding: var(--space-5);
  background: var(--color-bg-alt);
  border-radius: var(--radius-lg);
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  text-align: center;
}
.state-text--error {
  color: var(--color-error);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
}
.expenses-list {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  overflow: hidden;
}
.expense-row {
  display: grid;
  grid-template-columns: 110px minmax(0, 2fr) minmax(0, 1fr) minmax(0, 0.9fr) 120px 72px;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  border-bottom: 1px solid var(--color-border-light);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
}
.expense-row:last-child {
  border-bottom: none;
}
.expense-row--head {
  font-size: var(--text-xs);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--color-text-tertiary);
  background: var(--color-bg-alt);
  font-weight: 600;
}
.align-right {
  text-align: right;
}
.cell-desc {
  overflow-wrap: anywhere;
  font-weight: 500;
}
.cell-date,
.cell-pet {
  color: var(--color-text-secondary);
}
.cell-amount {
  text-align: right;
  white-space: nowrap;
}
.cat-chip {
  display: inline-block;
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
  white-space: nowrap;
}
.cell-actions {
  display: flex;
  justify-content: flex-end;
  gap: 2px;
}
.icon-btn {
  border: none;
  background: transparent;
  color: var(--color-text-tertiary);
  cursor: pointer;
  padding: var(--space-1);
  border-radius: var(--radius-sm);
}
.icon-btn:hover {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}
.icon-btn--danger:hover {
  color: var(--color-error);
}
.list-footer {
  display: flex;
  justify-content: center;
  margin-top: var(--space-4);
}
.btn-secondary,
.btn-danger {
  border-radius: var(--radius-md);
  padding: var(--space-2) var(--space-4);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-secondary {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.btn-danger {
  border: none;
  background: var(--color-error);
  color: #fff;
}
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(26, 26, 24, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}
.confirm-modal {
  background: var(--color-surface);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  padding: var(--space-6);
  max-width: 400px;
  width: 100%;
}
.confirm-modal h3 {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--text-lg);
}
.confirm-modal p {
  margin: 0 0 var(--space-4);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: 1.5;
}
.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
}
@media (max-width: 900px) {
  .expense-row {
    grid-template-columns: 1fr auto;
    gap: var(--space-1) var(--space-3);
  }
  .expense-row--head {
    display: none;
  }
  .expense-row > span:nth-child(1) {
    grid-column: 1;
    font-size: var(--text-xs);
  }
  .expense-row > span:nth-child(2) {
    grid-column: 1 / -1;
    grid-row: 2;
  }
  .expense-row > span:nth-child(3),
  .expense-row > span:nth-child(4) {
    grid-column: 1;
    justify-self: start;
  }
  .cell-amount {
    grid-column: 2;
    grid-row: 1;
  }
  .cell-actions {
    grid-column: 2;
    grid-row: 2 / span 2;
    align-self: center;
  }
  .expense-row {
    padding: var(--space-4);
  }
}
@media (max-width: 768px) {
  .expenses-view {
    padding: var(--space-5) var(--space-4);
    gap: var(--space-4);
  }
}
</style>
