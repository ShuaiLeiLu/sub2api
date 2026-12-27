/**
 * Apple Vibrant Module Color System (DESIGN.md §2.5 & §2.8)
 * Maps routes and sidebar navigation items to their dedicated vibrant fill,
 * accessible text ink (>= 4.5:1 on #F2F2F7), and secondary wash gradient pair.
 */

export interface ModuleTheme {
  fill: string
  ink: string
  secondary: string
  softWash?: boolean
}

export const MODULE_COLORS = {
  blue: { fill: '#0A84FF', ink: '#006CD9', secondary: '#5E5CE6' },
  orange: { fill: '#FF9F0A', ink: '#9E6000', secondary: '#FF375F' },
  cyan: { fill: '#32ADE6', ink: '#1476A3', secondary: '#0A84FF' },
  green: { fill: '#30D158', ink: '#1C7F35', secondary: '#00C7BE' },
  pink: { fill: '#FF375F', ink: '#DF002D', secondary: '#BF5AF2' },
  purple: { fill: '#BF5AF2', ink: '#A921EE', secondary: '#FF375F' },
  mint: { fill: '#00C7BE', ink: '#007A75', secondary: '#32ADE6' },
  yellow: { fill: '#FFCC00', ink: '#876C00', secondary: '#FF9F0A' },
  indigo: { fill: '#5E5CE6', ink: '#5E5CE6', secondary: '#0A84FF' },
  teal: { fill: '#30B0C7', ink: '#217989', secondary: '#0A84FF' },
  red: { fill: '#FF453A', ink: '#DD0C00', secondary: '#FF9F0A' },
  gray: { fill: '#8E8E93', ink: '#6E6E73', secondary: '#AEAEB2', softWash: true }
} as const satisfies Record<string, ModuleTheme>

export const APPLE_CHART_PALETTE = [
  '#0A84FF', // Blue
  '#BF5AF2', // Purple
  '#32ADE6', // Cyan
  '#FF375F', // Pink
  '#00C7BE', // Mint
  '#5E5CE6' // Indigo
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
  { prefix: '/admin/promo-codes', theme: MODULE_COLORS.yellow },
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
