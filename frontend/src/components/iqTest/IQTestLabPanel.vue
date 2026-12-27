<template>
  <div class="grid grid-cols-1 gap-6 lg:grid-cols-12 lg:items-start">
    <!-- Left Column: Test Setup -->
    <section class="card space-y-5 p-5 sm:p-6 lg:col-span-5">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-[17px] font-semibold tracking-tight text-[#1D1D1F]">
          {{ t('iqTest.lab.setupTitle') }}
        </h2>
        <span
          v-if="isAuthenticated && discoveredModels.length > 0"
          class="rounded-full bg-[#30D158]/12 px-2.5 py-0.5 text-[11px] font-semibold text-[#1C7F35]"
        >
          {{ t('iqTest.lab.modelsFound', { count: discoveredModels.length }) }}
        </span>
      </div>

      <!-- Guest Notice -->
      <div
        v-if="!isAuthenticated"
        class="rounded-2xl border border-[#5E5CE6]/20 bg-[#5E5CE6]/[0.05] p-4"
      >
        <p class="text-sm font-semibold text-[#1D1D1F]">
          {{ t('iqTest.lab.guestPromptTitle') }}
        </p>
        <p class="mt-1.5 text-xs leading-relaxed text-[#6E6E73]">
          {{ t('iqTest.lab.guestPromptDesc') }}
        </p>
        <RouterLink
          :to="{ path: '/login', query: { redirect: '/iq-tests' } }"
          class="btn btn-primary btn-sm mt-3.5 inline-flex"
        >
          {{ t('iqTest.lab.signInToTest') }}
        </RouterLink>
      </div>

      <!-- Authenticated Controls -->
      <template v-else>
        <!-- No keys notice -->
        <div
          v-if="!keysLoading && userKeys.length === 0"
          class="rounded-2xl border border-[#FF9F0A]/25 bg-[#FF9F0A]/[0.06] p-4"
        >
          <p class="text-sm font-semibold text-[#1D1D1F]">
            {{ t('iqTest.lab.noKeysTitle') }}
          </p>
          <p class="mt-1 text-xs leading-relaxed text-[#6E6E73]">
            {{ t('iqTest.lab.noKeysDesc') }}
          </p>
          <RouterLink to="/keys" class="btn btn-primary btn-sm mt-3 inline-flex">
            {{ t('iqTest.lab.goCreateKey') }}
          </RouterLink>
        </div>

        <div v-else class="space-y-4">
          <!-- API Key selector -->
          <div>
            <label class="mb-1.5 block text-xs font-medium text-[#6E6E73]">
              {{ t('iqTest.lab.apiKeyLabel') }}
            </label>
            <select
              v-model.number="selectedKeyId"
              class="input w-full text-sm"
              :disabled="keysLoading || running"
              @change="handleKeyChange"
            >
              <option v-for="k in userKeys" :key="k.id" :value="k.id">
                {{ formatKeyOption(k) }}
              </option>
            </select>
          </div>

          <!-- Model selector / input -->
          <div>
            <div class="mb-1.5 flex items-center justify-between gap-2">
              <label class="text-xs font-medium text-[#6E6E73]">
                {{ t('iqTest.lab.modelLabel') }}
              </label>
              <button
                type="button"
                class="text-xs font-medium text-[#006CD9] transition-opacity hover:opacity-75 disabled:opacity-40"
                :disabled="!selectedKeyId || discoveringModels || running"
                @click="discoverModels()"
              >
                {{
                  discoveringModels
                    ? t('iqTest.lab.discoveringModels')
                    : t('iqTest.lab.discoverModels')
                }}
              </button>
            </div>
            <div class="space-y-2">
              <select
                v-if="discoveredModels.length > 0"
                v-model="selectedModel"
                class="input w-full text-sm"
                :disabled="running"
              >
                <option v-for="m in discoveredModels" :key="m" :value="m">
                  {{ m }}
                </option>
              </select>
              <input
                v-model.trim="selectedModel"
                type="text"
                class="input w-full font-mono text-xs"
                :placeholder="t('iqTest.lab.modelPlaceholder')"
                :disabled="running"
              />
            </div>
            <p v-if="discoverError" class="mt-1 text-xs text-[#DD0C00]">
              {{ discoverError }}
            </p>
          </div>

          <!-- Endpoint & Effort -->
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1.5 block text-xs font-medium text-[#6E6E73]">
                {{ t('iqTest.lab.apiModeLabel') }}
              </label>
              <div class="grid grid-cols-2 rounded-xl bg-black/[0.05] p-1">
                <button
                  type="button"
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium transition-all"
                  :class="
                    apiMode === 'responses'
                      ? 'bg-white text-[#1D1D1F] shadow-sm'
                      : 'text-[#6E6E73] hover:text-[#1D1D1F]'
                  "
                  :disabled="running"
                  @click="apiMode = 'responses'"
                >
                  Responses
                </button>
                <button
                  type="button"
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium transition-all"
                  :class="
                    apiMode === 'chat'
                      ? 'bg-white text-[#1D1D1F] shadow-sm'
                      : 'text-[#6E6E73] hover:text-[#1D1D1F]'
                  "
                  :disabled="running"
                  @click="apiMode = 'chat'"
                >
                  Chat
                </button>
              </div>
            </div>

            <div>
              <label class="mb-1.5 block text-xs font-medium text-[#6E6E73]">
                {{ t('iqTest.lab.effortLabel') }}
              </label>
              <select v-model="effort" class="input w-full text-sm" :disabled="running">
                <option value="auto">{{ t('iqTest.lab.effortAuto') }}</option>
                <option value="low">low</option>
                <option value="medium">medium</option>
                <option value="high">high</option>
                <option value="xhigh">xhigh</option>
              </select>
            </div>
          </div>
        </div>
      </template>

      <!-- Question Catalog -->
      <div class="space-y-2.5 border-t border-black/[0.06] pt-4">
        <p class="text-xs font-medium text-[#6E6E73]">
          {{ t('iqTest.lab.questionLabel') }}
        </p>

        <div v-if="questionsLoading" class="space-y-2.5">
          <div v-for="i in 4" :key="i" class="skeleton h-20 w-full rounded-2xl"></div>
        </div>

        <div v-else class="space-y-2.5">
          <label
            v-for="q in questions"
            :key="q.id"
            class="block cursor-pointer rounded-2xl border p-3.5 transition-all"
            :class="
              selectedQuestionId === q.id
                ? 'border-[#5E5CE6]/50 bg-[#5E5CE6]/[0.05] shadow-sm'
                : 'border-black/[0.08] bg-white hover:border-black/[0.16]'
            "
          >
            <div class="flex items-start gap-3">
              <input
                v-model="selectedQuestionId"
                type="radio"
                :value="q.id"
                class="mt-1 h-4 w-4 accent-[#5E5CE6]"
                :disabled="running"
              />
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-[#1D1D1F]">
                    {{ isZh ? q.title : q.title_en }}
                  </span>
                  <span
                    class="rounded-full px-2 py-0.5 text-[10px] font-semibold"
                    :class="categoryBadgeClass(q.category)"
                  >
                    {{ categoryLabel(q.category) }}
                  </span>
                </div>
                <p class="mt-1 text-xs leading-relaxed text-[#6E6E73]">
                  {{ isZh ? q.summary : q.summary_en }}
                </p>

                <!-- Original prompt disclosure -->
                <details class="mt-2 group" @click.stop>
                  <summary
                    class="inline-flex cursor-pointer select-none items-center gap-1 text-xs font-medium text-[#5E5CE6] hover:opacity-80"
                  >
                    <span>{{ t('iqTest.lab.viewOriginalPrompt') }}</span>
                  </summary>
                  <pre
                    class="mt-2 max-h-52 overflow-auto whitespace-pre-wrap rounded-xl border border-black/[0.06] bg-[#F2F2F7] p-3 font-mono text-[11px] leading-relaxed text-[#1D1D1F]"
                  >{{ q.prompt }}</pre>
                </details>

                <!-- Randomized variant toggle -->
                <label
                  v-if="q.supports_randomized && selectedQuestionId === q.id"
                  class="mt-2.5 flex cursor-pointer items-start gap-2 rounded-xl bg-white/80 px-2.5 py-2 text-xs text-[#1D1D1F] ring-1 ring-black/[0.06]"
                  @click.stop
                >
                  <input
                    v-model="randomized"
                    type="checkbox"
                    class="mt-0.5 h-4 w-4 rounded accent-[#5E5CE6]"
                    :disabled="running"
                  />
                  <span class="leading-snug">{{ t('iqTest.lab.randomizedLabel') }}</span>
                </label>
              </div>
            </div>
          </label>
        </div>
      </div>

      <!-- Run CTA (sticky on mobile) -->
      <div class="sticky bottom-3 z-10 pt-1 lg:static">
        <button
          type="button"
          class="btn btn-primary w-full justify-center py-3 text-sm font-semibold shadow-sm disabled:opacity-45"
          :disabled="!canStartTest"
          @click="handleStartTest"
        >
          <span
            v-if="running"
            class="mr-2 inline-block h-4 w-4 animate-spin rounded-full border-2 border-white/30 border-t-white"
          ></span>
          {{
            running
              ? t('iqTest.lab.runningTest', { seconds: elapsedSec })
              : t('iqTest.lab.startTest')
          }}
        </button>
        <p v-if="runError" class="mt-2 text-center text-xs text-[#DD0C00]">
          {{ runError }}
        </p>
      </div>
    </section>

    <!-- Right Column: Live Observation -->
    <section class="space-y-4 lg:col-span-7">
      <div class="card p-5 sm:p-6">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-black/[0.06] pb-3.5">
          <h2 class="text-[17px] font-semibold tracking-tight text-[#1D1D1F]">
            {{ t('iqTest.lab.observationTitle') }}
          </h2>
          <div v-if="activeResult" class="flex flex-wrap items-center gap-2 text-xs text-[#6E6E73]">
            <span class="rounded-full bg-[#F2F2F7] px-2.5 py-0.5 font-mono text-[11px] text-[#1D1D1F]">
              {{ activeResult.model }}
            </span>
            <span class="tabular-nums">{{ formatDuration(activeResult.duration_ms) }}</span>
          </div>
        </div>

        <!-- Running State -->
        <div v-if="running" class="py-12 text-center">
          <div
            class="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-[#5E5CE6]/10"
          >
            <div
              class="h-7 w-7 animate-spin rounded-full border-[3px] border-[#5E5CE6]/25 border-t-[#5E5CE6]"
            ></div>
          </div>
          <h3 class="mt-4 text-base font-semibold text-[#1D1D1F]">
            {{ t('iqTest.lab.runningTitle') }}
          </h3>
          <p class="mx-auto mt-1.5 max-w-md text-xs leading-relaxed text-[#6E6E73]">
            {{ t('iqTest.lab.runningDesc') }}
          </p>
          <p class="mt-3 font-mono text-sm font-semibold tabular-nums text-[#5E5CE6]">
            {{ elapsedSec }}s · {{ selectedModel }}
          </p>
        </div>

        <!-- Empty State -->
        <div v-else-if="!activeResult" class="py-14 text-center">
          <div
            class="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-[#F2F2F7] text-[#5E5CE6]"
          >
            <Icon name="beaker" size="lg" />
          </div>
          <h3 class="mt-4 text-base font-semibold text-[#1D1D1F]">
            {{ t('iqTest.lab.emptyTitle') }}
          </h3>
          <p class="mx-auto mt-1.5 max-w-md text-xs leading-relaxed text-[#6E6E73]">
            {{ t('iqTest.lab.emptyDesc') }}
          </p>
        </div>

        <!-- Result Display -->
        <div v-else class="mt-4 space-y-5">
          <!-- Verdict Banner -->
          <div
            class="rounded-2xl border p-4"
            :class="verdictCardClass(activeResult.verdict)"
          >
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <div class="flex flex-wrap items-center gap-2">
                  <span
                    class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold"
                    :class="verdictPillClass(activeResult.verdict)"
                  >
                    {{ t(`iqTest.lab.verdict.${activeResult.verdict}`) }}
                  </span>
                  <span
                    v-if="activeResult.randomized"
                    class="rounded-full bg-[#5E5CE6]/12 px-2 py-0.5 text-[11px] font-semibold text-[#5E5CE6]"
                  >
                    {{ t('iqTest.lab.randomizedTag') }}
                  </span>
                </div>
                <p class="mt-2 text-xs font-medium text-[#1D1D1F]">
                  {{ activeResult.verdict_reason }}
                </p>
              </div>
            </div>

            <!-- Result Metrics Grid -->
            <div class="mt-3.5 grid grid-cols-2 gap-2.5 sm:grid-cols-4">
              <div class="rounded-xl bg-white/85 px-3 py-2 ring-1 ring-black/[0.05]">
                <div class="text-[11px] text-[#6E6E73]">{{ t('iqTest.lab.standardAnswer') }}</div>
                <div class="mt-0.5 truncate font-mono text-sm font-semibold tabular-nums text-[#1D1D1F]">
                  {{ activeResult.expected_answer || '—' }}
                </div>
              </div>
              <div class="rounded-xl bg-white/85 px-3 py-2 ring-1 ring-black/[0.05]">
                <div class="text-[11px] text-[#6E6E73]">{{ t('iqTest.lab.modelAnswer') }}</div>
                <div class="mt-0.5 truncate font-mono text-sm font-semibold tabular-nums text-[#1D1D1F]">
                  {{ activeResult.extracted_answer || '—' }}
                </div>
              </div>
              <div class="rounded-xl bg-white/85 px-3 py-2 ring-1 ring-black/[0.05]">
                <div class="text-[11px] text-[#6E6E73]">{{ t('iqTest.lab.duration') }}</div>
                <div class="mt-0.5 font-mono text-sm font-semibold tabular-nums text-[#1D1D1F]">
                  {{ formatDuration(activeResult.duration_ms) }}
                </div>
              </div>
              <div class="rounded-xl bg-white/85 px-3 py-2 ring-1 ring-black/[0.05]">
                <div class="text-[11px] text-[#6E6E73]">{{ t('iqTest.lab.tokens') }}</div>
                <div class="mt-0.5 font-mono text-sm font-semibold tabular-nums text-[#1D1D1F]">
                  {{
                    activeResult.input_tokens || activeResult.output_tokens
                      ? `${activeResult.input_tokens ?? 0} / ${activeResult.output_tokens ?? 0}`
                      : '—'
                  }}
                </div>
              </div>
            </div>
          </div>

          <!-- Interactive Canvas Sandbox Preview -->
          <div v-if="activeResult.sandbox_html" class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="inline-flex rounded-xl bg-black/[0.05] p-1">
                <button
                  type="button"
                  class="rounded-lg px-3 py-1 text-xs font-medium transition-all"
                  :class="
                    sandboxTab === 'preview'
                      ? 'bg-white text-[#1D1D1F] shadow-sm'
                      : 'text-[#6E6E73]'
                  "
                  @click="sandboxTab = 'preview'"
                >
                  {{ t('iqTest.lab.sandboxPreviewTab') }}
                </button>
                <button
                  type="button"
                  class="rounded-lg px-3 py-1 text-xs font-medium transition-all"
                  :class="
                    sandboxTab === 'code'
                      ? 'bg-white text-[#1D1D1F] shadow-sm'
                      : 'text-[#6E6E73]'
                  "
                  @click="sandboxTab = 'code'"
                >
                  {{ t('iqTest.lab.sandboxCodeTab') }}
                </button>
              </div>
              <button
                v-if="sandboxTab === 'preview'"
                type="button"
                class="btn btn-secondary btn-xs"
                @click="sandboxSeed++"
              >
                {{ t('iqTest.lab.reloadSandbox') }}
              </button>
            </div>

            <div v-if="sandboxTab === 'preview'" class="space-y-1.5">
              <iframe
                :key="`${activeResult.tested_at}-${sandboxSeed}`"
                :srcdoc="sandboxSrcdoc"
                sandbox="allow-scripts"
                class="h-[420px] w-full rounded-2xl border border-black/[0.1] bg-[#0B0D17]"
                title="IQ Test Interactive Canvas Sandbox"
              ></iframe>
              <p class="text-[11px] text-[#6E6E73]">
                {{ t('iqTest.lab.sandboxHint') }}
              </p>
            </div>
            <pre
              v-else
              class="max-h-[420px] overflow-auto rounded-2xl border border-black/[0.08] bg-[#F2F2F7] p-4 font-mono text-[11px] leading-relaxed text-[#1D1D1F]"
            >{{ activeResult.sandbox_html }}</pre>
          </div>

          <!-- Reasoning / Thinking Process -->
          <details
            v-if="activeResult.reasoning"
            class="rounded-2xl border border-black/[0.08] bg-[#F2F2F7]/70 p-3.5"
          >
            <summary class="cursor-pointer select-none text-xs font-semibold text-[#1D1D1F]">
              {{ t('iqTest.lab.reasoningTitle') }}
            </summary>
            <pre
              class="mt-2.5 max-h-64 overflow-auto whitespace-pre-wrap font-mono text-xs leading-relaxed text-[#424245]"
            >{{ activeResult.reasoning }}</pre>
          </details>

          <!-- Full Model Reply -->
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-semibold text-[#1D1D1F]">
                {{ t('iqTest.lab.replyTitle') }}
              </span>
              <button
                type="button"
                class="text-xs font-medium text-[#006CD9] hover:opacity-75"
                @click="copyReply(activeResult.reply)"
              >
                {{ copied ? t('iqTest.lab.copied') : t('iqTest.lab.copyReply') }}
              </button>
            </div>
            <pre
              class="max-h-80 overflow-auto whitespace-pre-wrap rounded-2xl border border-black/[0.08] bg-[#F2F2F7] p-4 font-mono text-xs leading-relaxed text-[#1D1D1F]"
            >{{ activeResult.reply || '—' }}</pre>
          </div>

          <!-- Actual Prompt Sent -->
          <details class="rounded-2xl border border-black/[0.08] bg-white p-3.5">
            <summary class="cursor-pointer select-none text-xs font-medium text-[#6E6E73]">
              {{ t('iqTest.lab.actualPromptTitle') }}
            </summary>
            <pre
              class="mt-2.5 max-h-56 overflow-auto whitespace-pre-wrap rounded-xl bg-[#F2F2F7] p-3 font-mono text-[11px] leading-relaxed text-[#1D1D1F]"
            >{{ activeResult.prompt }}</pre>
          </details>
        </div>
      </div>

      <!-- Session Run History Strip -->
      <div v-if="sessionResults.length > 1" class="card p-4 sm:p-5">
        <p class="mb-3 text-xs font-semibold text-[#6E6E73]">
          {{ t('iqTest.lab.sessionHistoryTitle') }} ({{ sessionResults.length }})
        </p>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <button
            v-for="(item, idx) in sessionResults"
            :key="`${item.tested_at}-${idx}`"
            type="button"
            class="flex items-center justify-between gap-2 rounded-xl border px-3 py-2.5 text-left transition-all"
            :class="
              activeResult === item
                ? 'border-[#5E5CE6]/50 bg-[#5E5CE6]/[0.06]'
                : 'border-black/[0.08] bg-white hover:border-black/[0.18]'
            "
            @click="activeResult = item"
          >
            <div class="min-w-0">
              <div class="truncate text-xs font-semibold text-[#1D1D1F]">
                {{ item.question_title }} · {{ item.model }}
              </div>
              <div class="mt-0.5 text-[11px] tabular-nums text-[#6E6E73]">
                {{ formatDuration(item.duration_ms) }}
                <span v-if="item.randomized"> · {{ t('iqTest.lab.randomizedTag') }}</span>
              </div>
            </div>
            <span
              class="shrink-0 rounded-full px-2 py-0.5 text-[10px] font-semibold"
              :class="verdictPillClass(item.verdict)"
            >
              {{ item.verdict === 'correct' ? '✓' : item.verdict === 'wrong' ? '✕' : '!' }}
            </span>
          </button>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import {
  discoverIQTestModels,
  getMyIQTestKeys,
  runLiveIQTest,
  type IQTestQuestion,
  type IQTestRunResult,
  type IQTestUserKey
} from '@/api/iqTest'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{
  questions: IQTestQuestion[]
  questionsLoading: boolean
}>()

const { t, locale } = useI18n()
const authStore = useAuthStore()

const isAuthenticated = computed(() => authStore.isAuthenticated)
const isZh = computed(() => locale.value.toLowerCase().startsWith('zh'))

const userKeys = ref<IQTestUserKey[]>([])
const keysLoading = ref(false)
const selectedKeyId = ref<number>(0)

const discoveredModels = ref<string[]>([])
const discoveringModels = ref(false)
const discoverError = ref('')
const selectedModel = ref('')

const apiMode = ref<'responses' | 'chat'>('responses')
const effort = ref<'auto' | 'low' | 'medium' | 'high' | 'xhigh'>('medium')
const selectedQuestionId = ref('candy_drawer')
const randomized = ref(true)

const running = ref(false)
const elapsedSec = ref(0)
const runError = ref('')
const activeResult = ref<IQTestRunResult | null>(null)
const sessionResults = ref<IQTestRunResult[]>([])

const sandboxTab = ref<'preview' | 'code'>('preview')
const sandboxSeed = ref(0)
const copied = ref(false)

let timer: ReturnType<typeof setInterval> | null = null

const selectedQuestion = computed(() =>
  props.questions.find((q) => q.id === selectedQuestionId.value)
)

const canStartTest = computed(
  () =>
    isAuthenticated.value &&
    !running.value &&
    selectedKeyId.value > 0 &&
    selectedModel.value.trim().length > 0 &&
    selectedQuestionId.value.length > 0
)

const sandboxSrcdoc = computed(() => {
  const html = activeResult.value?.sandbox_html || ''
  if (!html) return ''
  // Propagate current document CSP nonce into sandboxed inline <script> tags if present
  const nonce =
    typeof document !== 'undefined'
      ? document.querySelector('script[nonce]')?.getAttribute('nonce') ||
        (document.querySelector('script[nonce]') as HTMLScriptElement | null)?.nonce ||
        ''
      : ''
  if (!nonce) return html
  return html.replace(/<script(\s|>)/gi, `<script nonce="${nonce}"$1`)
})

watch(
  () => props.questions,
  (list) => {
    if (list.length > 0 && !list.some((q) => q.id === selectedQuestionId.value)) {
      selectedQuestionId.value = list[0].id
    }
  },
  { immediate: true }
)

watch(isAuthenticated, (authed) => {
  if (authed) {
    void loadUserKeys()
  } else {
    userKeys.value = []
    selectedKeyId.value = 0
    discoveredModels.value = []
  }
})

onMounted(() => {
  if (isAuthenticated.value) {
    void loadUserKeys()
  }
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})

function formatKeyOption(k: IQTestUserKey): string {
  const groupPart = k.group_name ? ` [${k.group_name}]` : ''
  return `${k.name}${groupPart} · ${k.masked_key}`
}

async function loadUserKeys() {
  keysLoading.value = true
  try {
    userKeys.value = await getMyIQTestKeys()
    if (userKeys.value.length > 0) {
      selectedKeyId.value = userKeys.value[0].id
      await discoverModels()
    }
  } catch {
    userKeys.value = []
  } finally {
    keysLoading.value = false
  }
}

function handleKeyChange() {
  void discoverModels()
}

async function discoverModels() {
  if (!selectedKeyId.value) return
  discoveringModels.value = true
  discoverError.value = ''
  try {
    const models = await discoverIQTestModels(selectedKeyId.value)
    discoveredModels.value = models
    if (models.length > 0 && !models.includes(selectedModel.value)) {
      selectedModel.value = models[0]
    }
  } catch (err: unknown) {
    discoveredModels.value = []
    discoverError.value = extractApiError(err)
  } finally {
    discoveringModels.value = false
  }
}

async function handleStartTest() {
  if (!canStartTest.value) return
  running.value = true
  runError.value = ''
  elapsedSec.value = 0
  sandboxTab.value = 'preview'
  const startedAt = Date.now()
  if (timer) clearInterval(timer)
  timer = setInterval(() => {
    elapsedSec.value = Math.floor((Date.now() - startedAt) / 1000)
  }, 500)

  try {
    const res = await runLiveIQTest({
      api_key_id: selectedKeyId.value,
      model: selectedModel.value.trim(),
      api: apiMode.value,
      effort: effort.value,
      question_id: selectedQuestionId.value,
      randomized: Boolean(selectedQuestion.value?.supports_randomized && randomized.value)
    })
    activeResult.value = res
    sessionResults.value = [res, ...sessionResults.value].slice(0, 8)
  } catch (err: unknown) {
    runError.value = extractApiError(err)
  } finally {
    running.value = false
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  }
}

function extractApiError(err: unknown): string {
  if (err && typeof err === 'object') {
    const e = err as { response?: { data?: { message?: string; error?: string } }; message?: string }
    return e.response?.data?.message || e.response?.data?.error || e.message || 'Request failed'
  }
  return 'Request failed'
}

function formatDuration(ms: number): string {
  if (!ms || ms < 0) return '—'
  if (ms < 1000) return `${ms} ms`
  return `${(ms / 1000).toFixed(2)} s`
}

function categoryLabel(category: string): string {
  const key = `iqTest.lab.categories.${category}`
  const translated = t(key)
  return translated === key ? category : translated
}

function categoryBadgeClass(category: string): string {
  switch (category) {
    case 'reasoning':
      return 'bg-[#5E5CE6]/12 text-[#5E5CE6]'
    case 'planning':
      return 'bg-[#0A84FF]/12 text-[#006CD9]'
    case 'combinatorics':
      return 'bg-[#BF5AF2]/12 text-[#A921EE]'
    case 'instruction':
      return 'bg-[#00C7BE]/14 text-[#007A75]'
    case 'coding':
      return 'bg-[#FF375F]/12 text-[#DF002D]'
    default:
      return 'bg-black/[0.06] text-[#6E6E73]'
  }
}

function verdictCardClass(verdict: IQTestRunResult['verdict']): string {
  switch (verdict) {
    case 'correct':
      return 'border-[#30D158]/30 bg-[#30D158]/[0.06]'
    case 'wrong':
      return 'border-[#FF453A]/30 bg-[#FF453A]/[0.06]'
    default:
      return 'border-[#FF9F0A]/30 bg-[#FF9F0A]/[0.07]'
  }
}

function verdictPillClass(verdict: IQTestRunResult['verdict']): string {
  switch (verdict) {
    case 'correct':
      return 'bg-[#30D158]/15 text-[#1C7F35]'
    case 'wrong':
      return 'bg-[#FF453A]/15 text-[#DD0C00]'
    default:
      return 'bg-[#FF9F0A]/18 text-[#9E6000]'
  }
}

async function copyReply(text: string) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 1800)
  } catch {
    // ignore clipboard failures in restricted contexts
  }
}
</script>
