<template>
  <AppLayout>
    <div class="w-full min-w-0 space-y-6 pb-8">
      <header class="card p-5 sm:p-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="flex items-center gap-2.5 text-xl font-bold tracking-tight text-[#1D1D1F]">
              <span class="module-tile module-tile-md bg-[#FF9F0A]">
                <Icon name="gift" size="sm" class="text-white" />
              </span>
              {{ t('games.admin.title') }}
            </h1>
            <p class="mt-1.5 text-xs text-[#6E6E73]">
              {{ t('games.admin.description') }}
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <span
              class="badge px-3 py-1"
              :class="engineStatus.running ? 'badge-success' : 'badge-danger'"
            >
              <span
                class="h-2 w-2 rounded-full"
                :class="engineStatus.running ? 'bg-[#34C759]' : 'bg-[#FF3B30]'"
              />
              {{
                engineStatus.running
                  ? t('games.admin.engineOnline')
                  : t('games.admin.engineOffline')
              }}
            </span>
            <RouterLink to="/games" class="btn btn-tinted btn-sm">
              {{ t('games.admin.openHall') }}
            </RouterLink>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="loading"
              @click="refreshCurrentTab"
            >
              {{ t('common.refresh') }}
            </button>
          </div>
        </div>

        <div class="mt-4 overflow-x-auto border-t border-black/[0.08] pt-4">
          <div class="tabs inline-flex flex-nowrap gap-1" role="tablist">
            <button
              v-for="tab in tabs"
              :key="tab.key"
              type="button"
              role="tab"
              class="tab"
              :class="activeTab === tab.key ? 'tab-active' : ''"
              :aria-selected="activeTab === tab.key"
              @click="switchTab(tab.key)"
            >
              {{ t(tab.labelKey) }}
              <span
                v-if="tab.key === 'reviews' && pendingReviewCount > 0"
                class="ml-1.5 rounded-full bg-[#FF9500] px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-white"
              >
                {{ pendingReviewCount }}
              </span>
            </button>
          </div>
        </div>
      </header>

      <!-- Tab 1: Point Rules -->
      <section v-if="activeTab === 'rules'" class="card p-5 sm:p-6">
        <h2 class="text-base font-semibold text-[#1D1D1F]">
          {{ t('games.admin.rules.heading') }}
        </h2>
        <p class="mt-1 text-xs text-[#6E6E73]">
          {{ t('games.admin.rules.hint') }}
        </p>

        <div class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <div
            v-for="gameKey in gameKeys"
            :key="gameKey"
            class="flex items-center justify-between gap-3 rounded-[14px] bg-[#F2F2F7]/80 p-4"
          >
            <div class="min-w-0">
              <div class="text-sm font-semibold text-[#1D1D1F]">
                {{ t(`games.names.${gameKey}`) }}
              </div>
              <div class="text-xs text-[#6E6E73]">
                {{
                  gameKey === 'ddz'
                    ? t('games.admin.rules.ddzUnit')
                    : t('games.admin.rules.boardUnit')
                }}
              </div>
            </div>
            <div class="flex items-center gap-2">
              <input
                v-model.number="ruleDrafts[gameKey]"
                type="number"
                min="0"
                step="1"
                class="input h-9 w-20 text-center text-sm tabular-nums"
              />
              <button
                type="button"
                class="btn btn-primary btn-sm"
                :disabled="savingRule === gameKey"
                @click="saveRule(gameKey)"
              >
                {{ t('common.save') }}
              </button>
            </div>
          </div>
        </div>
      </section>

      <!-- Tab 2: Player Points -->
      <section v-else-if="activeTab === 'users'" class="space-y-4">
        <div class="card p-5 sm:p-6">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="text-base font-semibold text-[#1D1D1F]">
                {{ t('games.admin.users.heading') }}
              </h2>
              <p class="mt-1 text-xs text-[#6E6E73]">
                {{ t('games.admin.users.hint') }}
              </p>
            </div>
            <form class="flex items-center gap-2" @submit.prevent="loadUsers(false)">
              <input
                v-model="userSearch"
                type="search"
                class="input h-9 w-56 text-sm"
                :placeholder="t('games.admin.users.searchPlaceholder')"
              />
              <button type="submit" class="btn btn-primary btn-sm">
                {{ t('common.search') }}
              </button>
            </form>
          </div>

          <div class="mt-4 overflow-x-auto">
            <table class="w-full text-left text-sm">
              <thead class="border-b border-black/[0.08] text-xs text-[#6E6E73]">
                <tr>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.users.colId') }}</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.users.colName') }}</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.users.colBalance') }}</th>
                  <th class="py-2.5 text-right font-medium">{{ t('common.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-black/[0.06]">
                <tr v-for="u in users" :key="u.id">
                  <td class="py-3 pr-4 font-mono text-xs tabular-nums text-[#6E6E73]">#{{ u.id }}</td>
                  <td class="py-3 pr-4 font-medium text-[#1D1D1F]">{{ u.name || `ID ${u.id}` }}</td>
                  <td class="py-3 pr-4 font-semibold tabular-nums text-[#1D1D1F]">{{ u.balance }}</td>
                  <td class="py-3 text-right">
                    <button
                      type="button"
                      class="btn btn-secondary btn-sm"
                      @click="openAdjustUser(u)"
                    >
                      {{ t('games.admin.users.adjust') }}
                    </button>
                  </td>
                </tr>
                <tr v-if="!users.length">
                  <td colspan="4" class="py-8 text-center text-xs text-[#6E6E73]">
                    {{ t('games.admin.users.empty') }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="usersMore" class="mt-4 text-center">
            <button type="button" class="btn btn-secondary btn-sm" @click="loadUsers(true)">
              {{ t('games.admin.loadMore') }}
            </button>
          </div>
        </div>

        <!-- Inline adjustment drawer card -->
        <div v-if="selectedUser" class="card p-5 sm:p-6">
          <div class="flex items-start justify-between gap-4">
            <div>
              <h3 class="text-base font-semibold text-[#1D1D1F]">
                {{ t('games.admin.users.adjustTitle', { name: selectedUser.name || `#${selectedUser.id}`, id: selectedUser.id }) }}
              </h3>
              <p class="mt-1 text-xs text-[#6E6E73]">
                {{ t('games.admin.users.currentBalance', { balance: selectedUser.balance }) }}
              </p>
            </div>
            <button type="button" class="btn btn-secondary btn-sm" @click="selectedUser = null">
              {{ t('common.close') }}
            </button>
          </div>

          <form class="mt-4 grid gap-3 sm:grid-cols-4" @submit.prevent="submitAdjustment">
            <div>
              <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                {{ t('games.admin.users.deltaLabel') }}
              </label>
              <input
                v-model.number="adjustDelta"
                type="number"
                step="1"
                required
                class="input h-9 w-full text-sm"
                placeholder="+10 / -10"
              />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                {{ t('games.admin.users.reasonLabel') }}
              </label>
              <input
                v-model="adjustReason"
                type="text"
                maxlength="200"
                required
                class="input h-9 w-full text-sm"
                :placeholder="t('games.admin.users.reasonPlaceholder')"
              />
            </div>
            <div class="flex items-end">
              <button
                type="submit"
                class="btn btn-primary h-9 w-full text-sm"
                :disabled="adjusting"
              >
                {{ t('games.admin.users.submitAdjust') }}
              </button>
            </div>
          </form>

          <div class="mt-5 border-t border-black/[0.08] pt-4">
            <h4 class="text-xs font-semibold uppercase tracking-wide text-[#6E6E73]">
              {{ t('games.admin.users.recentAdjustments') }}
            </h4>
            <ul class="mt-2 divide-y divide-black/[0.06] text-xs">
              <li
                v-for="(item, idx) in adjustments"
                :key="idx"
                class="flex flex-wrap items-center justify-between gap-2 py-2"
              >
                <span class="text-[#1D1D1F]">
                  <strong
                    class="tabular-nums"
                    :class="item.delta > 0 ? 'text-[#1D7F38]' : 'text-[#C4271E]'"
                  >
                    {{ item.delta > 0 ? `+${item.delta}` : item.delta }}
                  </strong>
                  · {{ item.reason }}
                </span>
                <span class="tabular-nums text-[#6E6E73]">
                  {{ t('games.admin.users.afterBalance', { balance: item.balance }) }} · Admin #{{ item.admin_id }} · {{ formatTime(item.created_at) }}
                </span>
              </li>
              <li v-if="!adjustments.length" class="py-3 text-[#6E6E73]">
                {{ t('games.admin.users.noAdjustments') }}
              </li>
            </ul>
          </div>
        </div>
      </section>

      <!-- Tab 3: Prizes & Orders -->
      <section v-else-if="activeTab === 'prizes'" class="space-y-6">
        <div class="card p-5 sm:p-6">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="text-base font-semibold text-[#1D1D1F]">
                {{ t('games.admin.prizes.heading') }}
              </h2>
              <p class="mt-1 text-xs text-[#6E6E73]">
                {{ t('games.admin.prizes.hint') }}
              </p>
            </div>
            <button type="button" class="btn btn-primary btn-sm" @click="startEditPrize(null)">
              {{ t('games.admin.prizes.addPrize') }}
            </button>
          </div>

          <!-- Prize editor form -->
          <form
            v-if="editingPrize"
            class="mt-4 space-y-3 rounded-[14px] bg-[#F2F2F7]/80 p-4"
            @submit.prevent="submitPrize"
          >
            <div class="flex items-center justify-between">
              <h3 class="text-sm font-semibold text-[#1D1D1F]">
                {{
                  prizeForm.id
                    ? t('games.admin.prizes.editTitle')
                    : t('games.admin.prizes.createTitle')
                }}
              </h3>
              <button type="button" class="btn btn-secondary btn-sm" @click="editingPrize = false">
                {{ t('common.cancel') }}
              </button>
            </div>

            <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <div>
                <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                  {{ t('games.admin.prizes.category') }}
                </label>
                <input
                  v-model="prizeForm.category"
                  list="game-prize-categories"
                  required
                  maxlength="40"
                  class="input h-9 w-full text-sm"
                  placeholder="兑换券 / 实物"
                />
                <datalist id="game-prize-categories">
                  <option value="兑换券" />
                  <option value="实物" />
                  <option value="权益" />
                </datalist>
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                  {{ t('games.admin.prizes.name') }}
                </label>
                <input
                  v-model="prizeForm.name"
                  maxlength="80"
                  class="input h-9 w-full text-sm"
                  :placeholder="t('games.admin.prizes.namePlaceholder')"
                />
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                  {{ t('games.admin.prizes.cost') }}
                </label>
                <input
                  v-model.number="prizeForm.cost"
                  type="number"
                  min="1"
                  required
                  class="input h-9 w-full text-sm"
                />
              </div>
              <div v-if="prizeForm.category.trim() !== '兑换券'">
                <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                  {{ t('games.admin.prizes.stock') }}
                </label>
                <input
                  v-model="prizeForm.stockText"
                  type="number"
                  min="0"
                  class="input h-9 w-full text-sm"
                  :placeholder="t('games.admin.prizes.unlimited')"
                />
              </div>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                {{ t('games.admin.prizes.description') }}
              </label>
              <input
                v-model="prizeForm.description"
                maxlength="500"
                class="input h-9 w-full text-sm"
              />
            </div>

            <div v-if="prizeForm.category.trim() === '兑换券'">
              <label class="mb-1 block text-xs font-medium text-[#6E6E73]">
                {{ t('games.admin.prizes.codesLabel') }}
              </label>
              <textarea
                v-model="prizeForm.codesText"
                rows="4"
                class="input w-full py-2 font-mono text-xs"
                :placeholder="t('games.admin.prizes.codesPlaceholder')"
              />
            </div>

            <div class="flex items-center justify-between pt-1">
              <label class="inline-flex items-center gap-2 text-xs font-medium text-[#1D1D1F]">
                <input v-model="prizeForm.active" type="checkbox" class="rounded" />
                {{ t('games.admin.prizes.activeLabel') }}
              </label>
              <button type="submit" class="btn btn-primary btn-sm" :disabled="savingPrize">
                {{ t('common.save') }}
              </button>
            </div>
          </form>

          <div class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            <div
              v-for="p in prizes"
              :key="p.id"
              class="flex flex-col justify-between gap-3 rounded-[14px] bg-[#F2F2F7]/80 p-4"
            >
              <div>
                <div class="flex items-center justify-between gap-2">
                  <span class="text-xs font-medium text-[#6E6E73]">{{ p.category }}</span>
                  <span
                    class="badge"
                    :class="p.active ? 'badge-success' : 'badge-gray'"
                  >
                    <span
                      class="h-1.5 w-1.5 rounded-full"
                      :class="p.active ? 'bg-[#34C759]' : 'bg-[#8E8E93]'"
                    />
                    {{ p.active ? t('games.admin.prizes.active') : t('games.admin.prizes.inactive') }}
                  </span>
                </div>
                <div class="mt-1 text-sm font-semibold text-[#1D1D1F]">{{ p.name }}</div>
                <p v-if="p.description" class="mt-1 text-xs text-[#6E6E73]">{{ p.description }}</p>
                <div class="mt-2 text-xs font-semibold tabular-nums text-[#1D1D1F]">
                  {{ p.cost }} {{ t('games.admin.prizes.pointsUnit') }}
                  <span class="font-normal text-[#6E6E73]">
                    ·
                    {{
                      p.stock === null
                        ? t('games.admin.prizes.unlimited')
                        : `${t('games.admin.prizes.remaining')} ${p.stock}`
                    }}
                  </span>
                </div>
              </div>
              <div class="flex justify-end">
                <button type="button" class="btn btn-secondary btn-sm" @click="startEditPrize(p)">
                  {{ t('common.edit') }}
                </button>
              </div>
            </div>
            <div v-if="!prizes.length" class="col-span-full py-6 text-center text-xs text-[#6E6E73]">
              {{ t('games.admin.prizes.empty') }}
            </div>
          </div>
        </div>

        <!-- Redemption Orders -->
        <div class="card p-5 sm:p-6">
          <h2 class="text-base font-semibold text-[#1D1D1F]">
            {{ t('games.admin.orders.heading') }}
          </h2>
          <div class="mt-4 overflow-x-auto">
            <table class="w-full text-left text-sm">
              <thead class="border-b border-black/[0.08] text-xs text-[#6E6E73]">
                <tr>
                  <th class="py-2.5 pr-4 font-medium">#</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.orders.colUser') }}</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.orders.colPrize') }}</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.orders.colCost') }}</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.orders.colStatus') }}</th>
                  <th class="py-2.5 pr-4 font-medium">{{ t('games.admin.orders.colTime') }}</th>
                  <th class="py-2.5 text-right font-medium">{{ t('common.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-black/[0.06]">
                <tr v-for="o in orders" :key="o.id">
                  <td class="py-3 pr-4 font-mono text-xs text-[#6E6E73]">#{{ o.id }}</td>
                  <td class="py-3 pr-4 font-mono text-xs text-[#1D1D1F]">#{{ o.user_id }}</td>
                  <td class="py-3 pr-4">
                    <span class="font-medium text-[#1D1D1F]">{{ o.name }}</span>
                    <span class="ml-1.5 text-xs text-[#6E6E73]">({{ o.category }})</span>
                  </td>
                  <td class="py-3 pr-4 font-semibold tabular-nums text-[#1D1D1F]">{{ o.cost }}</td>
                  <td class="py-3 pr-4">
                    <span
                      class="badge"
                      :class="o.fulfilled_at ? 'badge-success' : 'badge-warning'"
                    >
                      <span
                        class="h-1.5 w-1.5 rounded-full"
                        :class="o.fulfilled_at ? 'bg-[#34C759]' : 'bg-[#FF9500]'"
                      />
                      {{
                        o.fulfilled_at
                          ? t('games.admin.orders.fulfilled')
                          : o.category === '兑换券'
                            ? t('games.admin.orders.waitingCodes')
                            : t('games.admin.orders.pending')
                      }}
                    </span>
                  </td>
                  <td class="py-3 pr-4 text-xs text-[#6E6E73]">{{ formatTime(o.created_at) }}</td>
                  <td class="py-3 text-right">
                    <button
                      v-if="!o.fulfilled_at && o.category !== '兑换券'"
                      type="button"
                      class="btn btn-secondary btn-sm"
                      @click="fulfill(o.id)"
                    >
                      {{ t('games.admin.orders.markFulfilled') }}
                    </button>
                  </td>
                </tr>
                <tr v-if="!orders.length">
                  <td colspan="7" class="py-8 text-center text-xs text-[#6E6E73]">
                    {{ t('games.admin.orders.empty') }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-if="ordersMore" class="mt-4 text-center">
            <button type="button" class="btn btn-secondary btn-sm" @click="loadOrders(true)">
              {{ t('games.admin.loadMore') }}
            </button>
          </div>
        </div>
      </section>

      <!-- Tab 4: Anti-Cheat Score Reviews -->
      <section v-else-if="activeTab === 'reviews'" class="card p-5 sm:p-6">
        <h2 class="text-base font-semibold text-[#1D1D1F]">
          {{ t('games.admin.reviews.heading') }}
        </h2>
        <p class="mt-1 text-xs text-[#6E6E73]">
          {{ t('games.admin.reviews.hint') }}
        </p>

        <div class="mt-4 divide-y divide-black/[0.08]">
          <div
            v-for="r in reviews"
            :key="r.id"
            class="flex flex-wrap items-start justify-between gap-4 py-4 first:pt-2 last:pb-1"
          >
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-[#1D1D1F]">
                  {{ t(`games.names.${r.game}`) }}
                </span>
                <span
                  class="badge"
                  :class="
                    r.approved === null
                      ? 'badge-warning'
                      : r.approved
                        ? 'badge-success'
                        : 'badge-gray'
                  "
                >
                  <span
                    class="h-1.5 w-1.5 rounded-full"
                    :class="
                      r.approved === null
                        ? 'bg-[#FF9500]'
                        : r.approved
                          ? 'bg-[#34C759]'
                          : 'bg-[#8E8E93]'
                    "
                  />
                  {{
                    r.approved === null
                      ? t('games.admin.reviews.pending')
                      : r.approved
                        ? t('games.admin.reviews.approved')
                        : t('games.admin.reviews.rejected')
                  }}
                </span>
                <span class="text-xs tabular-nums text-[#6E6E73]">
                  {{ t('games.admin.reviews.roomMeta', { room: r.room || '—', seconds: r.seconds }) }} · {{ formatTime(r.finishedAt) }}
                </span>
              </div>
              <div class="text-xs text-[#1D1D1F]">
                {{
                  r.players
                    .map((p) => `${p.name} (#${p.id}${p.won ? ` · ${t('games.admin.reviews.won')}` : ''})`)
                    .join(' vs ')
                }}
              </div>
              <div class="text-xs font-medium text-[#AD5700]">
                {{ r.reasons.map((code) => t(`games.admin.reviews.reasons.${code}`)).join('、') }}
              </div>
              <div v-if="r.evidence" class="text-xs tabular-nums text-[#6E6E73]">
                <span
                  v-for="(pair, idx) in r.evidence.repeatPairs || []"
                  :key="`rp-${idx}`"
                  class="mr-3"
                >
                  #{{ pair.winner }} → #{{ pair.opponent }} ({{ pair.matches }})
                </span>
                <span
                  v-for="(burst, idx) in r.evidence.winBursts || []"
                  :key="`wb-${idx}`"
                  class="mr-3"
                >
                  #{{ burst.winner }} ({{ burst.matches }})
                </span>
              </div>
            </div>

            <div v-if="r.approved === null" class="flex items-center gap-2">
              <button
                type="button"
                class="btn btn-primary btn-sm"
                @click="decideReview(r.id, true)"
              >
                {{ t('games.admin.reviews.approve') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-sm"
                @click="decideReview(r.id, false)"
              >
                {{ t('games.admin.reviews.reject') }}
              </button>
            </div>
          </div>

          <div v-if="!reviews.length" class="py-8 text-center text-xs text-[#6E6E73]">
            {{ t('games.admin.reviews.empty') }}
          </div>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import gamesAdminAPI, {
  type GameEngineStatus,
  type GamePointAdjustment,
  type GamePointUser,
  type GamePrize,
  type GameRewardOrder,
  type GameScoreReview
} from '@/api/admin/games'

const { t } = useI18n()
const appStore = useAppStore()

type TabKey = 'rules' | 'users' | 'prizes' | 'reviews'
const tabs: Array<{ key: TabKey; labelKey: string }> = [
  { key: 'rules', labelKey: 'games.admin.tabs.rules' },
  { key: 'users', labelKey: 'games.admin.tabs.users' },
  { key: 'prizes', labelKey: 'games.admin.tabs.prizes' },
  { key: 'reviews', labelKey: 'games.admin.tabs.reviews' }
]
const gameKeys = ['gomoku', 'go', 'xiangqi', 'junqi', 'ddz'] as const

const activeTab = ref<TabKey>('rules')
const loading = ref(false)
const engineStatus = ref<GameEngineStatus>({
  running: false,
  managed: false,
  instance_id: '',
  endpoint: ''
})

// Tab 1: Point rules
const ruleDrafts = reactive<Record<string, number>>({
  gomoku: 1,
  go: 10,
  xiangqi: 10,
  junqi: 1,
  ddz: 1
})
const savingRule = ref<string | null>(null)

// Tab 2: Users
const userSearch = ref('')
const users = ref<GamePointUser[]>([])
const usersMore = ref(false)
const selectedUser = ref<GamePointUser | null>(null)
const adjustments = ref<GamePointAdjustment[]>([])
const adjustDelta = ref<number>(0)
const adjustReason = ref('')
const adjusting = ref(false)

// Tab 3: Prizes & Orders
const prizes = ref<GamePrize[]>([])
const orders = ref<GameRewardOrder[]>([])
const ordersMore = ref(false)
const editingPrize = ref(false)
const savingPrize = ref(false)
const prizeForm = reactive({
  id: null as number | null,
  version: null as number | null,
  category: '兑换券',
  name: '',
  description: '',
  cost: 10,
  stockText: '',
  active: true,
  codesText: ''
})

// Tab 4: Reviews
const reviews = ref<GameScoreReview[]>([])
const pendingReviewCount = computed(() => reviews.value.filter((r) => r.approved === null).length)

function randomHex32(): string {
  const bytes = new Uint8Array(16)
  crypto.getRandomValues(bytes)
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}

function formatTime(value: string | number): string {
  return new Date(value).toLocaleString('zh-CN', {
    dateStyle: 'short',
    timeStyle: 'short',
    timeZone: 'Asia/Shanghai'
  })
}

async function loadEngineStatus() {
  try {
    engineStatus.value = await gamesAdminAPI.engineStatus()
  } catch {
    engineStatus.value.running = false
  }
}

async function loadRules() {
  const rules = await gamesAdminAPI.getPointRules()
  for (const key of gameKeys) {
    if (typeof rules[key] === 'number') ruleDrafts[key] = rules[key]
  }
}

async function saveRule(gameKey: string) {
  savingRule.value = gameKey
  try {
    await gamesAdminAPI.savePointRule(gameKey, Number(ruleDrafts[gameKey] ?? 0))
    appStore.showSuccess(t('games.admin.messages.saved'))
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  } finally {
    savingRule.value = null
  }
}

async function loadUsers(append: boolean) {
  const after = append && users.value.length ? users.value[users.value.length - 1].id : undefined
  const res = await gamesAdminAPI.listPointUsers(userSearch.value, after)
  users.value = append ? users.value.concat(res.users) : res.users
  usersMore.value = res.more
}

async function openAdjustUser(user: GamePointUser) {
  selectedUser.value = user
  adjustDelta.value = 0
  adjustReason.value = ''
  try {
    adjustments.value = await gamesAdminAPI.listPointAdjustments(user.id)
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  }
}

async function submitAdjustment() {
  if (!selectedUser.value) return
  adjusting.value = true
  try {
    const res = await gamesAdminAPI.adjustPoints(selectedUser.value.id, {
      request: randomHex32(),
      delta: Number(adjustDelta.value),
      reason: adjustReason.value.trim()
    })
    selectedUser.value.balance = res.balance
    const target = users.value.find((u) => u.id === selectedUser.value?.id)
    if (target) target.balance = res.balance
    adjustDelta.value = 0
    adjustReason.value = ''
    adjustments.value = await gamesAdminAPI.listPointAdjustments(selectedUser.value.id)
    appStore.showSuccess(t('games.admin.messages.adjusted'))
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  } finally {
    adjusting.value = false
  }
}

async function loadPrizes() {
  const data = await gamesAdminAPI.listPrizes()
  prizes.value = data.prizes || []
}

async function loadOrders(append: boolean) {
  const before = append && orders.value.length ? orders.value[orders.value.length - 1].id : undefined
  const res = await gamesAdminAPI.listOrders(before)
  orders.value = append ? orders.value.concat(res.orders) : res.orders
  ordersMore.value = res.more
}

function startEditPrize(prize: GamePrize | null) {
  editingPrize.value = true
  if (prize) {
    prizeForm.id = prize.id
    prizeForm.version = prize.version
    prizeForm.category = prize.category
    prizeForm.name = prize.name
    prizeForm.description = prize.description
    prizeForm.cost = prize.cost
    prizeForm.stockText = prize.stock === null ? '' : String(prize.stock)
    prizeForm.active = prize.active
    prizeForm.codesText = ''
  } else {
    prizeForm.id = null
    prizeForm.version = null
    prizeForm.category = '兑换券'
    prizeForm.name = ''
    prizeForm.description = ''
    prizeForm.cost = 10
    prizeForm.stockText = ''
    prizeForm.active = true
    prizeForm.codesText = ''
  }
}

async function submitPrize() {
  savingPrize.value = true
  try {
    const isVoucher = prizeForm.category.trim() === '兑换券'
    const codes = isVoucher
      ? prizeForm.codesText
          .split(/\r?\n/)
          .map((s) => s.trim())
          .filter(Boolean)
      : []
    const stock =
      isVoucher || prizeForm.stockText === '' ? null : Number(prizeForm.stockText)
    const res = await gamesAdminAPI.savePrize({
      id: prizeForm.id,
      version: prizeForm.version,
      category: prizeForm.category.trim(),
      name: prizeForm.name.trim(),
      description: prizeForm.description.trim(),
      cost: Number(prizeForm.cost),
      stock,
      active: prizeForm.active,
      codes
    })
    editingPrize.value = false
    appStore.showSuccess(
      res.imported
        ? t('games.admin.messages.savedWithCodes', { count: res.imported })
        : t('games.admin.messages.saved')
    )
    await Promise.all([loadPrizes(), loadOrders(false)])
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  } finally {
    savingPrize.value = false
  }
}

async function fulfill(orderId: number) {
  try {
    await gamesAdminAPI.fulfillOrder(orderId)
    appStore.showSuccess(t('games.admin.messages.fulfilled'))
    await loadOrders(false)
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  }
}

async function loadReviews() {
  reviews.value = await gamesAdminAPI.listScoreReviews()
}

async function decideReview(id: string, approve: boolean) {
  try {
    await gamesAdminAPI.reviewScore(id, approve)
    appStore.showSuccess(
      approve ? t('games.admin.messages.reviewApproved') : t('games.admin.messages.reviewRejected')
    )
    await loadReviews()
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  }
}

async function refreshCurrentTab() {
  loading.value = true
  try {
    await loadEngineStatus()
    if (activeTab.value === 'rules') await loadRules()
    else if (activeTab.value === 'users') await loadUsers(false)
    else if (activeTab.value === 'prizes') await Promise.all([loadPrizes(), loadOrders(false)])
    else if (activeTab.value === 'reviews') await loadReviews()
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('common.error'))
  } finally {
    loading.value = false
  }
}

function switchTab(tab: TabKey) {
  activeTab.value = tab
  void refreshCurrentTab()
}

onMounted(async () => {
  await Promise.all([loadEngineStatus(), loadRules(), loadReviews()])
})
</script>
