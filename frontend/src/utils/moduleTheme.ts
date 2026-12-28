/**
 * macOS 26 Liquid Glass Restrained Theme System
 * Keeps the interface calm, monochrome-first, with a single Apple Blue accent
 * and zero multi-color rainbow page washes.
 */

export interface ModuleTheme {
  fill: string
  ink: string
  secondary: string
  softWash?: boolean
}

const NEUTRAL_GLASS_THEME: ModuleTheme = {
  fill: '#6E6E73',
  ink: '#1D1D1F',
  secondary: '#0071E3',
  softWash: true
}

export const MODULE_COLORS = {
  blue: { fill: '#0071E3', ink: '#0066CC', secondary: '#8E8E93', softWash: true },
  orange: NEUTRAL_GLASS_THEME,
  cyan: NEUTRAL_GLASS_THEME,
  green: NEUTRAL_GLASS_THEME,
  pink: NEUTRAL_GLASS_THEME,
  purple: NEUTRAL_GLASS_THEME,
  mint: NEUTRAL_GLASS_THEME,
  yellow: NEUTRAL_GLASS_THEME,
  indigo: NEUTRAL_GLASS_THEME,
  teal: NEUTRAL_GLASS_THEME,
  red: NEUTRAL_GLASS_THEME,
  gray: NEUTRAL_GLASS_THEME
} as const satisfies Record<string, ModuleTheme>

export const APPLE_CHART_PALETTE = [
  '#0071E3', // Apple Blue
  '#64748B', // Cool Slate
  '#38BDF8', // Soft Sky
  '#5E5CE6', // Subtle Indigo
  '#10B981', // Clean Emerald
  '#94A3B8'  // Light Mist
] as const

const ROUTE_THEMES: Array<{ prefix: string; theme: ModuleTheme }> = [
  // Admin routes (longest / most specific first)
  { prefix: '/admin/group-monitor', theme: MODULE_COLORS.pink },
  { prefix: '/admin/games', theme: MODULE_COLORS.orange },
  { prefix: '/admin/channel-monitor', theme: MODULE_COLORS.mint },
  { prefix: '/admin/ops', theme: MODULE_COLORS.mint },
  { prefix: '/admin/dashboard', theme: MODULE_COLORS.indigo },
  { prefix: '/admin/accounts', theme: { ...MODULE_COLORS.blue, softWash: true } },
  { prefix: '/admin/users', theme: { ...MODULE_COLORS.orange, softWash: true } },
  { prefix: '/admin/groups', theme: MODULE_COLORS.purple },
  { prefix: '/admin/channels', theme: MODULE_COLORS.teal },
  { prefix: '/admin/orders', theme: MODULE_COLORS.green },
  { prefix: '/admin/payment', theme: MODULE_COLORS.green },
  { prefix: '/admin/subscriptions', theme: MODULE_COLORS.pink },
  { prefix: '/admin/usage', theme: MODULE_COLORS.cyan },
  { prefix: '/admin/proxies', theme: { ...MODULE_COLORS.cyan, softWash: true } },
  { prefix: '/admin/redeem', theme: MODULE_COLORS.red },
  { prefix: '/admin/announcements', theme: MODULE_COLORS.yellow },
  { prefix: '/admin/affiliates', theme: MODULE_COLORS.yellow },
  { prefix: '/admin/risk-control', theme: MODULE_COLORS.red },
  { prefix: '/admin/audit-logs', theme: MODULE_COLORS.gray },
  { prefix: '/admin/backup', theme: MODULE_COLORS.gray },
  { prefix: '/admin/plugins', theme: MODULE_COLORS.purple },
  { prefix: '/admin/settings', theme: MODULE_COLORS.gray },

  // User routes
  { prefix: '/dashboard', theme: MODULE_COLORS.blue },
  { prefix: '/keys', theme: MODULE_COLORS.orange },
  { prefix: '/usage', theme: MODULE_COLORS.cyan },
  { prefix: '/payment', theme: MODULE_COLORS.green },
  { prefix: '/purchase', theme: MODULE_COLORS.green },
  { prefix: '/orders', theme: MODULE_COLORS.green },
  { prefix: '/subscriptions', theme: MODULE_COLORS.pink },
  { prefix: '/model-plaza', theme: MODULE_COLORS.purple },
  { prefix: '/iq-tests', theme: MODULE_COLORS.indigo },
  { prefix: '/games', theme: MODULE_COLORS.orange },
  { prefix: '/channel-status', theme: MODULE_COLORS.mint },
  { prefix: '/available-channels', theme: MODULE_COLORS.mint },
  { prefix: '/affiliate', theme: MODULE_COLORS.yellow },
  { prefix: '/redeem', theme: MODULE_COLORS.red },
  { prefix: '/settings/mcp', theme: MODULE_COLORS.teal },
  { prefix: '/batch-image', theme: MODULE_COLORS.purple },
  { prefix: '/profile', theme: MODULE_COLORS.gray }
]

export function resolveModuleTheme(path: string): ModuleTheme {
  for (const entry of ROUTE_THEMES) {
    if (path === entry.prefix || path.startsWith(entry.prefix + '/')) {
      return entry.theme
    }
  }
  return MODULE_COLORS.blue
}

export function isWhiteCanvasRoute(path: string): boolean {
  return (
    path === '/' ||
    path === '/home' ||
    path.startsWith('/legal') ||
    path.startsWith('/key-usage') ||
    path.startsWith('/login') ||
    path.startsWith('/register') ||
    path.startsWith('/forgot-password') ||
    path.startsWith('/reset-password') ||
    path.startsWith('/email-verify') ||
    path.startsWith('/setup')
  )
}
