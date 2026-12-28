/**
 * Centralized platform color definitions.
 *
 * All components that need platform-specific styling should import from here
 * instead of defining their own color mappings. Platforms registered only on
 * the server (see constants/platformCatalog) use the neutral *_DEFAULT styles.
 */

import { getPlatformSpec } from '@/constants/platformCatalog'

export type Platform =
  | 'anthropic'
  | 'openai'
  | 'antigravity'
  | 'gemini'
  | 'grok'
  | 'kimi'
  | 'zhipu'
  | 'deepseek'
  | 'minimax'
  | 'opencode_go'
  | 'typesafe'
  | 'command_code'
  | 'cline'
  | 'ollama_cloud'
  | 'composite'

// ── macOS 26 Liquid Glass Restrained Platform Palette ───────────────
// Keeps multi-platform views (Model Plaza, Channels, Keys, Plans)
// clean and calm with monochrome glass neutrals + single Apple Blue accent.

const NEUTRAL_BADGE = 'bg-black/[0.045] text-[#424245] border-black/[0.08]'
const NEUTRAL_BADGE_LIGHT = 'bg-black/[0.05] text-[#424245]'
const NEUTRAL_BORDER = 'border-black/[0.07]'
const NEUTRAL_BORDER_STRONG = 'border-black/[0.11]'
const ACCENT_DEFAULT = '#0071E3'
const ACCENT_BAR_DEFAULT = 'bg-[#1D1D1F]/12'
const TEXT_DEFAULT = 'text-[#1D1D1F]'
const ICON_DEFAULT = 'text-[#0071E3]'
const BUTTON_DEFAULT = 'bg-[#0071E3] text-white hover:bg-[#005BB5] active:bg-[#004C99]'
const DISCOUNT_DEFAULT = 'bg-[#0071E3]/10 text-[#0066CC]'
const GRADIENT_DEFAULT = 'from-[#2C2C2E] to-[#1D1D1F]'
const GRADIENT_TEXT_DEFAULT = 'text-white/85'
const GRADIENT_SUBTEXT_DEFAULT = 'text-white/65'

// ── Public API ──────────────────────────────────────────────────────

export function platformBadgeClass(_p: string): string {
  return NEUTRAL_BADGE
}

export function platformBadgeLightClass(_p: string): string {
  return NEUTRAL_BADGE_LIGHT
}

export function platformBorderClass(_p: string): string {
  return NEUTRAL_BORDER
}

export function platformBorderStrongClass(_p: string): string {
  return NEUTRAL_BORDER_STRONG
}

export function platformAccentColor(_p: string): string {
  return ACCENT_DEFAULT
}

export function platformAccentBarClass(_p: string): string {
  return ACCENT_BAR_DEFAULT
}

export function platformTextClass(_p: string): string {
  return TEXT_DEFAULT
}

export function platformIconClass(_p: string): string {
  return ICON_DEFAULT
}

export function platformButtonClass(_p: string): string {
  return BUTTON_DEFAULT
}

export function platformDiscountClass(_p: string): string {
  return DISCOUNT_DEFAULT
}

export function platformGradientClass(_p: string): string {
  return GRADIENT_DEFAULT
}

export function platformGradientTextClass(_p: string): string {
  return GRADIENT_TEXT_DEFAULT
}

export function platformGradientSubtextClass(_p: string): string {
  return GRADIENT_SUBTEXT_DEFAULT
}

/** 平台展示名：来自平台清单（后端 domain/platforms.go），新登记的平台同样适用。 */
export function platformLabel(p: string): string {
  if (p === 'composite') return 'Composite'
  return getPlatformSpec(p)?.display_name ?? (p || 'API')
}
