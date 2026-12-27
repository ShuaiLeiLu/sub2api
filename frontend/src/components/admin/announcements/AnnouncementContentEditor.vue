<template>
  <div
    class="overflow-hidden rounded-xl border transition-colors"
    :class="
      isDragging
        ? 'border-primary-500 ring-2 ring-primary-500/20 dark:border-primary-400'
        : 'border-gray-300 dark:border-dark-600'
    "
    @paste="handlePaste"
    @dragover.prevent="handleDragOver"
    @dragleave="handleDragLeave"
    @drop.prevent="handleDrop"
  >
    <!-- Toolbar -->
    <div
      class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 bg-gray-50/80 px-3 py-2 dark:border-dark-600 dark:bg-dark-800/80"
    >
      <!-- Edit / Preview Tabs -->
      <div class="inline-flex rounded-lg bg-gray-200/70 p-0.5 dark:bg-dark-700">
        <button
          type="button"
          data-testid="announcement-editor-tab-edit"
          class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
          :class="
            activeTab === 'edit'
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-600 dark:text-white'
              : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'
          "
          @click="activeTab = 'edit'"
        >
          {{ t('admin.announcements.form.editTab') }}
        </button>
        <button
          type="button"
          data-testid="announcement-editor-tab-preview"
          class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
          :class="
            activeTab === 'preview'
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-600 dark:text-white'
              : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'
          "
          @click="activeTab = 'preview'"
        >
          {{ t('admin.announcements.form.previewTab') }}
        </button>
      </div>

      <!-- Image Upload Trigger & Status -->
      <div class="flex items-center gap-2">
        <span
          v-if="uploadingCount > 0"
          data-testid="announcement-editor-uploading"
          class="inline-flex items-center gap-1.5 text-xs text-primary-600 dark:text-primary-400"
        >
          <span
            class="h-3 w-3 animate-spin rounded-full border-2 border-primary-600 border-t-transparent dark:border-primary-400"
          ></span>
          {{ t('admin.announcements.form.uploadingImage') }}
        </span>

        <label
          class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-gray-300 bg-white px-2.5 py-1 text-xs font-medium text-gray-700 transition-colors hover:bg-gray-50 dark:border-dark-500 dark:bg-dark-700 dark:text-gray-200 dark:hover:bg-dark-600"
          :class="{ 'pointer-events-none opacity-60': disabled }"
        >
          <input
            ref="fileInputRef"
            data-testid="announcement-image-input"
            type="file"
            accept="image/png,image/jpeg,image/gif,image/webp"
            multiple
            class="hidden"
            :disabled="disabled"
            @change="handleFileSelect"
          />
          <Icon name="upload" size="xs" :stroke-width="2" />
          <span>{{ t('admin.announcements.form.insertImage') }}</span>
        </label>
      </div>
    </div>

    <!-- Edit Pane -->
    <div v-show="activeTab === 'edit'" class="relative bg-white dark:bg-dark-900">
      <textarea
        ref="textareaRef"
        data-testid="announcement-content-textarea"
        :value="modelValue"
        rows="8"
        :required="required && activeTab === 'edit'"
        :disabled="disabled"
        :placeholder="t('admin.announcements.form.contentPlaceholder')"
        class="block w-full resize-y border-0 bg-transparent px-3.5 py-3 text-sm text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-0 dark:text-white dark:placeholder-gray-500"
        @input="handleInput"
      ></textarea>

      <!-- Drag overlay -->
      <div
        v-if="isDragging"
        class="pointer-events-none absolute inset-0 flex items-center justify-center bg-primary-50/80 text-sm font-medium text-primary-700 backdrop-blur-[1px] dark:bg-primary-900/30 dark:text-primary-300"
      >
        {{ t('admin.announcements.form.dropImageHint') }}
      </div>
    </div>

    <!-- Preview Pane -->
    <div
      v-show="activeTab === 'preview'"
      data-testid="announcement-content-preview"
      class="min-h-[208px] max-h-[360px] overflow-y-auto bg-white px-4 py-3 dark:bg-dark-900"
    >
      <div
        v-if="renderedPreview"
        class="markdown-body prose prose-sm max-w-none dark:prose-invert"
        v-html="renderedPreview"
      ></div>
      <div
        v-else
        class="flex h-[184px] items-center justify-center text-sm text-gray-400 dark:text-gray-500"
      >
        {{ t('admin.announcements.form.previewEmpty') }}
      </div>
    </div>

    <!-- Footer Hint -->
    <div
      class="flex items-center justify-between gap-2 border-t border-gray-200 bg-gray-50/60 px-3 py-1.5 text-xs text-gray-500 dark:border-dark-600 dark:bg-dark-800/60 dark:text-gray-400"
    >
      <span>{{ t('admin.announcements.form.pasteImageHint') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import { renderAnnouncementMarkdown } from '@/utils/announcementMarkdown'
import Icon from '@/components/icons/Icon.vue'
import '@/styles/announcement-markdown.css'

const MAX_IMAGE_BYTES = 5 * 1024 * 1024
const ALLOWED_IMAGE_TYPES = new Set([
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp'
])

const props = withDefaults(
  defineProps<{
    modelValue: string
    required?: boolean
    disabled?: boolean
  }>(),
  {
    required: false,
    disabled: false
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'uploading-change': [uploading: boolean]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<'edit' | 'preview'>('edit')
const isDragging = ref(false)
const uploadingCount = ref(0)
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)

// Track latest content locally so concurrent/sequential image uploads never overwrite each other.
const latestContent = ref(props.modelValue)
let uploadSeq = 0

watch(
  () => props.modelValue,
  (val) => {
    latestContent.value = val
  }
)

watch(
  () => uploadingCount.value > 0,
  (uploading) => {
    emit('uploading-change', uploading)
  }
)

const renderedPreview = computed(() => renderAnnouncementMarkdown(props.modelValue))

function updateContent(next: string) {
  latestContent.value = next
  emit('update:modelValue', next)
}

function handleInput(event: Event) {
  const target = event.target as HTMLTextAreaElement
  updateContent(target.value)
}

function sanitizeAltText(filename: string): string {
  const stem = filename.replace(/\.[^.]+$/, '').replace(/[[\]()\r\n]/g, '').trim()
  return stem || 'image'
}

function extractClipboardImageFiles(clipboardData: DataTransfer | null): File[] {
  if (!clipboardData) return []

  const files: File[] = []
  if (clipboardData.items && clipboardData.items.length > 0) {
    for (const item of Array.from(clipboardData.items)) {
      if (item.kind === 'file') {
        const file = item.getAsFile()
        if (file && file.type.startsWith('image/')) {
          files.push(file)
        }
      }
    }
  }

  if (files.length === 0 && clipboardData.files && clipboardData.files.length > 0) {
    for (const file of Array.from(clipboardData.files)) {
      if (file.type.startsWith('image/')) {
        files.push(file)
      }
    }
  }

  return files
}

async function handlePaste(event: ClipboardEvent) {
  if (props.disabled) return
  const imageFiles = extractClipboardImageFiles(event.clipboardData)
  if (imageFiles.length === 0) return

  event.preventDefault()
  await uploadAndInsertImages(imageFiles)
}

function handleDragOver(event: DragEvent) {
  if (props.disabled) return
  if (event.dataTransfer?.types?.includes('Files')) {
    isDragging.value = true
  }
}

function handleDragLeave(event: DragEvent) {
  const current = event.currentTarget as HTMLElement | null
  const related = event.relatedTarget as Node | null
  if (!current || !related || !current.contains(related)) {
    isDragging.value = false
  }
}

async function handleDrop(event: DragEvent) {
  isDragging.value = false
  if (props.disabled) return

  const droppedFiles = Array.from(event.dataTransfer?.files ?? [])
  if (droppedFiles.length === 0) return

  const imageFiles = droppedFiles.filter((file) => file.type.startsWith('image/'))
  if (imageFiles.length === 0) {
    appStore.showError(t('admin.announcements.form.imageUnsupportedType'))
    return
  }

  await uploadAndInsertImages(imageFiles)
}

async function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = ''
  if (files.length === 0 || props.disabled) return

  await uploadAndInsertImages(files)
}

function validateImageFile(file: File): boolean {
  if (!ALLOWED_IMAGE_TYPES.has(file.type)) {
    appStore.showError(t('admin.announcements.form.imageUnsupportedType'))
    return false
  }
  if (file.size > MAX_IMAGE_BYTES) {
    appStore.showError(t('admin.announcements.form.imageTooLarge'))
    return false
  }
  return true
}

function insertTokenAtCursor(token: string): string {
  const current = latestContent.value
  const textarea = textareaRef.value

  const hasCursor =
    activeTab.value === 'edit' &&
    textarea !== null &&
    typeof textarea.selectionStart === 'number' &&
    typeof textarea.selectionEnd === 'number'

  const start = hasCursor ? textarea.selectionStart : current.length
  const end = hasCursor ? textarea.selectionEnd : current.length

  const before = current.slice(0, start)
  const after = current.slice(end)
  const prefix = before.length > 0 && !before.endsWith('\n') ? '\n' : ''
  const suffix = after.length > 0 && !after.startsWith('\n') ? '\n' : ''
  const inserted = `${prefix}${token}${suffix}`

  updateContent(`${before}${inserted}${after}`)

  if (hasCursor) {
    const nextCursor = start + inserted.length
    nextTick(() => {
      textarea.focus()
      textarea.setSelectionRange(nextCursor, nextCursor)
    })
  }

  return inserted
}

async function uploadSingleImage(file: File) {
  if (!validateImageFile(file)) return

  const id = ++uploadSeq
  const placeholder = `![${t('admin.announcements.form.uploadingImage')}](#uploading-${id})`
  const insertedBlock = insertTokenAtCursor(placeholder)

  uploadingCount.value += 1
  try {
    const uploaded = await adminAPI.announcements.uploadImage(file)
    const markdown = `![${sanitizeAltText(file.name)}](${uploaded.url})`
    if (latestContent.value.includes(placeholder)) {
      updateContent(latestContent.value.replace(placeholder, markdown))
    } else {
      const current = latestContent.value
      const sep = current.length > 0 && !current.endsWith('\n') ? '\n' : ''
      updateContent(`${current}${sep}${markdown}`)
    }
  } catch (error: any) {
    if (latestContent.value.includes(insertedBlock)) {
      updateContent(latestContent.value.replace(insertedBlock, ''))
    } else if (latestContent.value.includes(placeholder)) {
      updateContent(latestContent.value.replace(placeholder, ''))
    }
    const detail = error?.response?.data?.detail || error?.response?.data?.message || error?.message
    appStore.showError(detail || t('admin.announcements.form.imageUploadFailed'))
  } finally {
    uploadingCount.value = Math.max(0, uploadingCount.value - 1)
  }
}

async function uploadAndInsertImages(files: File[]) {
  for (const file of files) {
    await uploadSingleImage(file)
  }
}

defineExpose({
  resetTab() {
    activeTab.value = 'edit'
  }
})
</script>
