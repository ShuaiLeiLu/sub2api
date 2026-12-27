import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import AnnouncementContentEditor from '../AnnouncementContentEditor.vue'

const { uploadImage, showError } = vi.hoisted(() => ({
  uploadImage: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    announcements: {
      uploadImage
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError
  })
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

enableAutoUnmount(afterEach)

function createMockImageFile(name = 'screenshot.png', type = 'image/png', sizeBytes = 128): File {
  const content = new Uint8Array(sizeBytes)
  return new File([content], name, { type })
}

describe('AnnouncementContentEditor', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('uploads pasted image from clipboardData.items and inserts markdown at cursor', async () => {
    let resolveUpload!: (val: any) => void
    uploadImage.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveUpload = resolve
        })
    )

    const wrapper = mount(AnnouncementContentEditor, {
      props: {
        modelValue: 'Hello world'
      },
      global: {
        stubs: { Icon: true }
      }
    })

    const textarea = wrapper.get('[data-testid="announcement-content-textarea"]')
      .element as HTMLTextAreaElement
    textarea.selectionStart = 5
    textarea.selectionEnd = 5

    const file = createMockImageFile('clip.png', 'image/png')
    const pasteEvent = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(pasteEvent, 'clipboardData', {
      value: {
        items: [
          {
            kind: 'file',
            type: 'image/png',
            getAsFile: () => file
          }
        ],
        files: [file]
      }
    })

    textarea.dispatchEvent(pasteEvent)
    await wrapper.vm.$nextTick()

    expect(pasteEvent.defaultPrevented).toBe(true)
    expect(uploadImage).toHaveBeenCalledTimes(1)
    expect(uploadImage).toHaveBeenCalledWith(file)

    // Placeholder inserted while uploading
    const emittedBefore = wrapper.emitted('update:modelValue')
    expect(emittedBefore?.[0]?.[0]).toContain('![admin.announcements.form.uploadingImage](#uploading-1)')
    expect(wrapper.emitted('uploading-change')?.[0]).toEqual([true])

    // Sync v-model prop like parent would
    await wrapper.setProps({ modelValue: emittedBefore![0][0] as string })

    resolveUpload({
      url: '/api/v1/announcements/images/20261227_abc.png',
      filename: '20261227_abc.png',
      content_type: 'image/png',
      size: 128
    })
    await flushPromises()

    const emittedAfter = wrapper.emitted('update:modelValue')!
    const finalContent = emittedAfter[emittedAfter.length - 1][0] as string
    expect(finalContent).toBe('Hello\n![clip](/api/v1/announcements/images/20261227_abc.png)\n world')
    expect(wrapper.emitted('uploading-change')?.slice(-1)[0]).toEqual([false])
  })

  it('supports pasting image from clipboardData.files when items is empty', async () => {
    uploadImage.mockResolvedValue({
      url: '/api/v1/announcements/images/20261227_files.webp',
      filename: '20261227_files.webp',
      content_type: 'image/webp',
      size: 256
    })

    const wrapper = mount(AnnouncementContentEditor, {
      props: { modelValue: '' },
      global: { stubs: { Icon: true } }
    })

    const file = createMockImageFile('banner.webp', 'image/webp', 256)
    const pasteEvent = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(pasteEvent, 'clipboardData', {
      value: {
        items: [],
        files: [file]
      }
    })

    wrapper.get('[data-testid="announcement-content-textarea"]').element.dispatchEvent(pasteEvent)
    await flushPromises()

    expect(pasteEvent.defaultPrevented).toBe(true)
    expect(uploadImage).toHaveBeenCalledWith(file)
    const updates = wrapper.emitted('update:modelValue')!
    expect(updates[updates.length - 1][0]).toBe(
      '![banner](/api/v1/announcements/images/20261227_files.webp)'
    )
  })

  it('does not intercept plain text paste', async () => {
    const wrapper = mount(AnnouncementContentEditor, {
      props: { modelValue: '' },
      global: { stubs: { Icon: true } }
    })

    const pasteEvent = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(pasteEvent, 'clipboardData', {
      value: {
        items: [{ kind: 'string', type: 'text/plain', getAsFile: () => null }],
        files: []
      }
    })

    wrapper.get('[data-testid="announcement-content-textarea"]').element.dispatchEvent(pasteEvent)
    await flushPromises()

    expect(pasteEvent.defaultPrevented).toBe(false)
    expect(uploadImage).not.toHaveBeenCalled()
  })

  it('rejects unsupported file types and oversized images', async () => {
    const wrapper = mount(AnnouncementContentEditor, {
      props: { modelValue: '' },
      global: { stubs: { Icon: true } }
    })

    const svgFile = createMockImageFile('vector.svg', 'image/svg+xml', 64)
    const svgPaste = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(svgPaste, 'clipboardData', {
      value: { items: [], files: [svgFile] }
    })
    wrapper.get('[data-testid="announcement-content-textarea"]').element.dispatchEvent(svgPaste)
    await flushPromises()

    expect(uploadImage).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledWith('admin.announcements.form.imageUnsupportedType')

    showError.mockClear()

    const hugeFile = createMockImageFile('huge.png', 'image/png', 6 * 1024 * 1024)
    const hugePaste = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(hugePaste, 'clipboardData', {
      value: { items: [], files: [hugeFile] }
    })
    wrapper.get('[data-testid="announcement-content-textarea"]').element.dispatchEvent(hugePaste)
    await flushPromises()

    expect(uploadImage).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledWith('admin.announcements.form.imageTooLarge')
  })

  it('removes placeholder and reports error when upload fails', async () => {
    uploadImage.mockRejectedValue({
      response: { data: { detail: 'disk full' } }
    })

    const wrapper = mount(AnnouncementContentEditor, {
      props: { modelValue: 'Keep me' },
      global: { stubs: { Icon: true } }
    })

    const file = createMockImageFile('err.png', 'image/png')
    const pasteEvent = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(pasteEvent, 'clipboardData', {
      value: { items: [], files: [file] }
    })

    wrapper.get('[data-testid="announcement-content-textarea"]').element.dispatchEvent(pasteEvent)
    await flushPromises()

    const updates = wrapper.emitted('update:modelValue')!
    expect(updates[updates.length - 1][0]).toBe('Keep me')
    expect(showError).toHaveBeenCalledWith('disk full')
  })

  it('renders markdown images in preview tab', async () => {
    const wrapper = mount(AnnouncementContentEditor, {
      props: {
        modelValue: '![poster](/api/v1/announcements/images/20261227_poster.png)'
      },
      global: { stubs: { Icon: true } }
    })

    await wrapper.get('[data-testid="announcement-editor-tab-preview"]').trigger('click')
    const img = wrapper.get('[data-testid="announcement-content-preview"] img')
    expect(img.attributes('src')).toBe('/api/v1/announcements/images/20261227_poster.png')
    expect(img.attributes('alt')).toBe('poster')
  })
})
