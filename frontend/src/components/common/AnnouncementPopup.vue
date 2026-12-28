<template>
  <Teleport to="body">
    <Transition name="popup-fade">
      <div
        v-if="displayedAnnouncement"
        class="fixed inset-0 z-[120] flex items-start justify-center overflow-y-auto bg-black/30 p-4 pt-[8vh] backdrop-blur-md"
      >
        <div
          class="glass-card w-full max-w-[680px] overflow-hidden rounded-[22px] shadow-overlay"
          @click.stop
        >
          <!-- Clean Liquid Glass Header -->
          <div class="border-b border-black/[0.07] px-8 py-6">
            <!-- Icon and badge -->
            <div class="mb-3 flex items-center gap-2.5">
              <div class="module-tile module-tile-md text-[#1D1D1F]">
                <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.75">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                </svg>
              </div>
              <span class="inline-flex items-center gap-1.5 rounded-full bg-[#0071E3]/10 px-2.5 py-0.5 text-xs font-medium text-[#0066CC]">
                <span class="h-1.5 w-1.5 rounded-full bg-[#0071E3]"></span>
                {{ t('announcements.unread') }}
              </span>
            </div>

            <!-- Title -->
            <h2 class="mb-2 text-2xl font-bold leading-tight tracking-tight text-[#1D1D1F]">
              {{ displayedAnnouncement.title }}
            </h2>

            <!-- Time -->
            <div class="flex items-center gap-1.5 text-xs text-[#6E6E73]">
              <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <time>{{ formatRelativeWithDateTime(displayedAnnouncement.created_at) }}</time>
            </div>
          </div>

          <!-- Body -->
          <div class="max-h-[50vh] overflow-y-auto bg-white/85 px-8 py-7">
            <div
              class="markdown-body prose prose-sm max-w-none"
              v-html="renderedContent"
              @click="handleContentClick"
            ></div>
          </div>

          <!-- Footer -->
          <div class="border-t border-black/[0.07] bg-black/[0.02] px-8 py-4">
            <div class="flex items-center justify-end">
              <button
                @click="handleDismiss"
                data-testid="announcement-popup-dismiss"
                class="btn btn-primary btn-md"
              >
                <svg v-if="preview" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                </svg>
                <svg v-else class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                </svg>
                {{ preview ? t('common.close') : t('announcements.markRead') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>

  <!-- Image Lightbox -->
  <Teleport to="body">
    <Transition name="popup-fade">
      <div
        v-if="lightboxImage"
        data-testid="announcement-image-lightbox"
        class="fixed inset-0 z-[140] flex items-center justify-center bg-black/85 p-4 backdrop-blur-sm"
        @click="lightboxImage = null"
      >
        <button
          type="button"
          class="absolute right-4 top-4 flex h-10 w-10 items-center justify-center rounded-full bg-white/15 text-white transition-colors hover:bg-white/25"
          :aria-label="t('common.close')"
          @click.stop="lightboxImage = null"
        >
          <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
        <img
          :src="lightboxImage.src"
          :alt="lightboxImage.alt"
          class="max-h-[90vh] max-w-[92vw] rounded-xl object-contain shadow-2xl"
          @click.stop
        />
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeWithDateTime } from '@/utils/format'
import { renderAnnouncementMarkdown } from '@/utils/announcementMarkdown'
import type { Announcement, UserAnnouncement } from '@/types'
import '@/styles/announcement-markdown.css'

type PreviewAnnouncement = Pick<Announcement | UserAnnouncement, 'title' | 'content' | 'created_at'>

const props = withDefaults(defineProps<{
  announcement?: PreviewAnnouncement | null
  preview?: boolean
}>(), {
  announcement: null,
  preview: false,
})

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const announcementStore = useAnnouncementStore()
const displayedAnnouncement = computed(() => (
  props.preview ? props.announcement : announcementStore.currentPopup
))
const lightboxImage = ref<{ src: string; alt: string } | null>(null)

const renderedContent = computed(() => renderAnnouncementMarkdown(displayedAnnouncement.value?.content))

function handleContentClick(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  if (target && target.tagName === 'IMG') {
    const img = target as HTMLImageElement
    const src = img.getAttribute('src')
    if (src) {
      lightboxImage.value = { src, alt: img.alt || '' }
    }
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && lightboxImage.value) {
    lightboxImage.value = null
  }
}

function handleDismiss() {
  lightboxImage.value = null
  if (props.preview) {
    emit('close')
    return
  }
  announcementStore.dismissPopup()
}

// Manage body overflow — only set, never unset (bell component handles restore)
watch(
  displayedAnnouncement,
  (popup) => {
    if (!popup) {
      lightboxImage.value = null
    }
    if (popup) {
      document.body.style.overflow = 'hidden'
    } else if (props.preview) {
      document.body.style.overflow = ''
    }
  },
  { immediate: true },
)

onMounted(() => {
  document.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleKeydown)
  if (props.preview) {
    document.body.style.overflow = ''
  }
})
</script>

<style scoped>
.popup-fade-enter-active {
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}

.popup-fade-leave-active {
  transition: all 0.2s cubic-bezier(0.4, 0, 1, 1);
}

.popup-fade-enter-from,
.popup-fade-leave-to {
  opacity: 0;
}

.popup-fade-enter-from > div {
  transform: scale(0.94) translateY(-12px);
  opacity: 0;
}

.popup-fade-leave-to > div {
  transform: scale(0.96) translateY(-8px);
  opacity: 0;
}

/* Scrollbar Styling */
.overflow-y-auto::-webkit-scrollbar {
  width: 8px;
}

.overflow-y-auto::-webkit-scrollbar-track {
  background: transparent;
}

.overflow-y-auto::-webkit-scrollbar-thumb {
  background: linear-gradient(to bottom, #cbd5e1, #94a3b8);
  border-radius: 4px;
}

.dark .overflow-y-auto::-webkit-scrollbar-thumb {
  background: linear-gradient(to bottom, #4b5563, #374151);
}
</style>
