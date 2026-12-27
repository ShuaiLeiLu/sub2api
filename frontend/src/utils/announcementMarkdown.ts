import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { buildApiUrl } from '@/api/url'

const ANNOUNCEMENT_IMAGE_PREFIX = '/api/v1/announcements/images/'

export function renderAnnouncementMarkdown(content: string | null | undefined): string {
  if (!content) return ''

  const html = marked.parse(content, {
    async: false,
    breaks: true,
    gfm: true,
  }) as string

  const sanitized = DOMPurify.sanitize(html)
  if (typeof document === 'undefined' || !sanitized.includes('<img')) {
    return sanitized
  }

  const template = document.createElement('template')
  template.innerHTML = sanitized
  template.content.querySelectorAll('img').forEach((img) => {
    const src = img.getAttribute('src')?.trim() || ''
    if (src.startsWith(ANNOUNCEMENT_IMAGE_PREFIX)) {
      img.setAttribute('src', buildApiUrl(src))
    }
    if (!img.hasAttribute('loading')) {
      img.setAttribute('loading', 'lazy')
    }
  })

  return template.innerHTML
}
