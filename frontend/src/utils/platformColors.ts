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

// ── macOS 26 Tahoe Liquid Glass Harmonious 4-Family Palette ─────────
// Soft translucent glass tints (4 calm families: Glacier Blue, Emerald Mint,
// Soft Periwinkle, Soft Sand) — lively and scannable without neon clutter.

type PaletteFamily = 'emerald' | 'blue' | 'indigo' | 'amber' | 'slate'

function familyOf(p: string): PaletteFamily {
  switch (p) {
    case 'openai':
    case 'deepseek':
      return 'emerald'
    case 'anthropic':
    case 'opencode_go':
      return 'amber'
    case 'antigravity':
    case 'zhipu':
    case 'kimi':
    case 'cline':
      return 'indigo'
    case 'grok':
    case 'ollama_cloud':
    case 'command_code':
      return 'slate'
    default:
      return 'blue'
  }
}

const BADGE_BY_FAMILY: Record<PaletteFamily, string> = {
  emerald: 'bg-emerald-500/[0.09] text-emerald-800 border-emerald-500/20',
  blue: 'bg-[#0071E3]/[0.09] text-[#0066CC] border-[#0071E3]/20',
  indigo: 'bg-indigo-500/[0.09] text-indigo-700 border-indigo-500/20',
  amber: 'bg-amber-500/[0.10] text-amber-800 border-amber-500/20',
  slate: 'bg-slate-500/[0.09] text-slate-700 border-slate-500/20',
}

const BADGE_LIGHT_BY_FAMILY: Record<PaletteFamily, string> = {
  emerald: 'bg-emerald-500/[0.10] text-emerald-700',
  blue: 'bg-[#0071E3]/[0.09] text-[#0066CC]',
  indigo: 'bg-indigo-500/[0.09] text-indigo-700',
  amber: 'bg-amber-500/[0.10] text-amber-800',
  slate: 'bg-slate-500/[0.09] text-slate-700',
}

const ACCENT_BY_FAMILY: Record<PaletteFamily, string> = {
  emerald: '#0D9488',
  blue: '#0071E3',
  indigo: '#4F46E5',
  amber: '#D97706',
  slate: '#475569',
}

const TEXT_BY_FAMILY: Record<PaletteFamily, string> = {
  emerald: 'text-emerald-700',
  blue: 'text-[#0066CC]',
  indigo: 'text-indigo-700',
  amber: 'text-amber-700',
  slate: 'text-slate-700',
}

const NEUTRAL_BORDER = 'border-white/75'
const NEUTRAL_BORDER_STRONG = 'border-white/85'
const ACCENT_BAR_DEFAULT = 'bg-gradient-to-r from-[#38BDF8]/70 to-[#0071E3]/80'
const ICON_DEFAULT = 'text-[#0071E3]'
const BUTTON_DEFAULT = 'bg-gradient-to-b from-[#1D90FF] to-[#0071E3] text-white shadow-[0_4px_12px_rgba(0,113,227,0.24)] hover:from-[#0F82F5] hover:to-[#0062C9]'
const DISCOUNT_DEFAULT = 'bg-[#0071E3]/[0.10] text-[#0066CC]'
const GRADIENT_DEFAULT = 'from-[#0F7AE5] to-[#005BB5]'
const GRADIENT_TEXT_DEFAULT = 'text-sky-100'
const GRADIENT_SUBTEXT_DEFAULT = 'text-sky-200'

// ── Public API ──────────────────────────────────────────────────────

export function platformBadgeClass(p: string): string {
  return BADGE_BY_FAMILY[familyOf(p)]
}

export function platformBadgeLightClass(p: string): string {
  return BADGE_LIGHT_BY_FAMILY[familyOf(p)]
}

export function platformBorderClass(_p: string): string {
  return NEUTRAL_BORDER
}

export function platformBorderStrongClass(_p: string): string {
  return NEUTRAL_BORDER_STRONG
}

export function platformAccentColor(p: string): string {
  return ACCENT_BY_FAMILY[familyOf(p)]
}

export function platformAccentBarClass(_p: string): string {
  return ACCENT_BAR_DEFAULT
}

export function platformTextClass(p: string): string {
  return TEXT_BY_FAMILY[familyOf(p)]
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
