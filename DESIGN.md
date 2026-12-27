# Sub2API 前端设计规范（`DESIGN.md`）

> **这份文档是什么**：Sub2API 前端（`frontend/`，Vue 3 + TypeScript + Tailwind CSS 3 + Pinia + Chart.js）全量重构的设计规范，是重构期间所有页面和组件的唯一依据。
> **怎么来的**：这是为这次重构新写的文档，不是原 Sub2API 仓库自带的。内容依据 Apple Human Interface Guidelines（`apple-hig-design`）、Apple Web 设计规范（`apple-web-design`）、Apple 流畅交互原则（`apple-design`）和移动端原生化基线（`mobile-native`）制定，并根据评审意见做过修订。
> **适用范围**：全部页面与组件，覆盖桌面端和移动端浏览器（含 PWA），支持中文和英文（`:lang(zh)` / `:lang(en)`）。

### 已确认的设计决策

| 决策 | 结论 |
| :--- | :--- |
| 整体风格 | **苹果多彩活力**：底色干净，不同栏目用不同的高饱和颜色，类似 Apple Music、健身圆环、iOS 26 液态玻璃 |
| 布局排版 | **保持现有布局排版不变**：不改动页面信息架构与主排版，专注视觉体系升级、轻量化去冗余与移动端原生化适配 |
| 外观模式 | **只做浅色模式**，不做深色模式 |
| 品牌色 | **Spark 品牌渐变**（青 → 蓝 → 紫 → 粉），只用在限定位置 |
| 操作色 | **电光蓝 `#0A6CFF`**，全站唯一的可点击颜色 |
| 栏目色 | 每个栏目一个专属颜色，用于图标方块、顶部氛围光、Tab 选中色 |

---

## 1. 设计总纲

### 1.1 一句话定义

**干净的白和浅灰做底 + 每个栏目一种鲜亮的专属色 + 一个统一的电光蓝操作色 + 只在浮层上用的毛玻璃 + 移动端原生的底部导航和 Sheet 交互。**

活力来自颜色的种类和亮度，而不是满屏铺色：大面积依然是白色和浅灰，颜色集中在图标方块、页面顶部的氛围光、圆环和按钮上。

### 1.2 两类页面（不要混用）

| 类型 | 页面 | 底色 | 布局原则 |
| :--- | :--- | :--- | :--- |
| **A. 展示页** | `HomeView`、`ModelPlazaView`（公开访问时）、`KeyUsageView`、`LegalDocumentView` | 纯白 `#FFFFFF`，可与 `#F5F5F7` 浅灰带交替 | 一个明确的视觉焦点（大标题 + 品牌渐变光），不堆卡片，用大字号对比、留白和发丝线分隔 |
| **B. 控制台页** | `AppLayout` 里的所有用户端和管理端页面，以及 `AuthLayout` | 浅灰 `#F2F2F7` 画布 + 白色面板 | iOS / macOS 系统应用的质感：彩色图标侧边栏（桌面）↔ 底部 Tab Bar（移动端），内容用分组列表和指标带组织，不做卡片套卡片 |

### 1.3 当前代码里必须清除的写法

1. **青绿主色与装饰效果**（`tailwind.config.js`、`style.css`、`AuthLayout.vue`、`HomeView.vue`）：
   - 青绿 `#14B8A6` 主色（白字只有 2.49:1，且和“正常”的绿色几乎分不开）。
   - `bg-mesh-gradient`、随处可见的模糊光球（`blur-3xl`）、64px 网格背景线。
   - 按钮渐变（`bg-gradient-to-r`）、彩色发光阴影（`shadow-glow`、`shadow-primary-500/25`）、渐变文字 `.text-gradient`。
   - 注意：Spark 品牌渐变和顶部氛围光是新规范允许的，但只能出现在第 2.3、2.5 节规定的位置。
2. **深色模式**（`main.ts`、`AppSidebar.vue`、`HomeView.vue` 等）：去掉主题切换按钮和深色逻辑，详见第 2.9 节。
3. **卡片堆叠和双重描边**（`style.css`、`GroupMonitorView.vue`、`DataTable.vue`）：有阴影的卡片上不再叠 `border` 和 `ring-1`；几个统计数字不再拆成几张卡片。
4. **移动端“网页感”问题**（`index.html`、`tailwind.config.js`、`style.css`、`AppHeader.vue`、`BaseDialog.vue`）：
   - `index.html` 缺少 `viewport-fit=cover` 和 `theme-color`。
   - 手机点击后 hover 样式粘住不退（Tailwind 未开启 `hoverOnlyWhenSupported`）。
   - 输入框 14px，iOS Safari 聚焦时会自动放大页面。
   - 移动端隐藏了页面标题，只有汉堡菜单，没有底部 Tab Bar。
   - 弹窗在手机上仍然垂直居中，而不是从底部弹出的 Sheet。
   - `min-h-screen`（`100vh`）让底部按钮被浏览器地址栏挡住。

---

## 2. 色彩与设计令牌

所有颜色通过 CSS 变量使用，组件里不写死色值。下面所有对比度都按 WCAG 公式算过。

### 2.1 中性色（底色、文字、分隔线）

| Token | 值 | 用途 |
| :--- | :--- | :--- |
| `--bg-canvas` | `#FFFFFF` | 展示页画布 |
| `--bg-grouped` | `#F2F2F7` | 控制台画布 |
| `--bg-band-alt` | `#F5F5F7` | 展示页交替浅灰带 |
| `--bg-surface` | `#FFFFFF` | 面板、列表、卡片 |
| `--bg-fill` | `rgba(120, 120, 128, 0.12)` | 输入框、次要按钮、分段控件轨道 |
| `--bg-fill-strong` | `rgba(120, 120, 128, 0.20)` | 按压态、开关关闭态 |
| `--label-primary` | `#1D1D1F` | 标题、正文 |
| `--label-secondary` | `rgba(60, 60, 67, 0.73)` | 副标题、说明、表头（在 `#F2F2F7` 上 ≥ 4.5:1） |
| `--label-tertiary` | `rgba(60, 60, 67, 0.36)` | 箭头等装饰，**不能用于文字** |
| `--label-placeholder` | `rgba(60, 60, 67, 0.62)` | 输入框占位符 |
| `--separator` | `rgba(60, 60, 67, 0.14)` | 行间发丝线 |
| `--separator-strong` | `rgba(60, 60, 67, 0.24)` | 模块顶线、表头底线 |

### 2.2 颜色的三层结构

| 层 | 颜色 | 能用在哪 | 不能用在哪 |
| :--- | :--- | :--- | :--- |
| **品牌层** | Spark 渐变 | Logo、首页主视觉、登录页、AI 相关的少量高亮 | 按钮、表格、普通卡片、大面积背景 |
| **操作层** | 电光蓝 | 所有可点击的东西：主按钮、选中状态、链接、复选框、焦点环 | 装饰、图标方块、氛围光 |
| **栏目层** | 12 种栏目色 | 图标方块、页面顶部氛围光、Tab 选中色、该栏目的进度条和图表 | 按钮、状态提示（状态有专用颜色，见 2.6） |

### 2.3 品牌层：Spark 渐变

```css
--brand-spark: linear-gradient(110deg, #00C2FF 0%, #2F6BFF 34%, #8A3FFC 66%, #FF4FA3 100%);
```

- **含义**：Sub2API 把多家模型汇到同一个入口，几种颜色汇成一道光，表达“多模型汇聚”，也接近 Apple Intelligence 的彩色光感。
- **允许的位置（只有这些）**：
  1. Logo 底色。
  2. 首页大标题背后的柔光（模糊 30px 以上，不透明度 ≤ 35%）。
  3. 首页大标题里**一个**核心短语的渐变文字（每页最多一处）。
  4. 登录页和注册页背景的柔光。
  5. AI 相关的少量强调，例如“推荐模型”的小标记。
- **禁止**：渐变按钮、渐变卡片、渐变表头、整块渐变背景、正文渐变文字。

### 2.4 操作层：电光蓝

| Token | 值 | 对比度 | 用途 |
| :--- | :--- | :--- | :--- |
| `--accent-fill` | `#0A6CFF` | 白字 4.56:1 | 主按钮底色、选中的复选框和单选框 |
| `--accent-fill-pressed` | `#005CE6` | 白字 5.72:1 | 主按钮按压态 |
| `--accent-text` | `#005CE6` | 在 `#F2F2F7` 上 5.12:1，在白色上 5.72:1 | 链接、次强调按钮文字、文字按钮 |
| `--accent` | `#0A6CFF` | — | 焦点环、选中图标、滑块 |
| `--accent-tint` | `rgba(10, 108, 255, 0.10)` | — | 选中行底色、次强调按钮底色 |

> **注意**：`#0A6CFF` 当文字时，在 `#F2F2F7` 上只有 4.09:1，不达标。所以**按钮底色用 `#0A6CFF`，文字一律用 `#005CE6`**。

**Tailwind `primary` 色阶**（直接替换 `tailwind.config.js` 里的青绿色，现有的 `primary-*` 类名立即生效）：

| 色阶 | 值 | 白字对比度 | 用途 |
| :---: | :---: | :---: | :--- |
| 50 | `#EEF5FF` | — | 选中行底色 |
| 100 | `#DCEAFF` | — | 徽章底色 |
| 200 | `#B8D4FF` | — | 高亮边框 |
| 300 | `#85B5FF` | — | 装饰 |
| 400 | `#4D92FF` | 3.06 ✗ | 装饰，不放白字、不当文字 |
| 500 | `#2A7DFF` | 3.83 ✗ | 焦点环，不放白字、不当文字 |
| **600** | **`#0A6CFF`** | **4.56 ✓** | **主按钮底色**（`bg-primary-600`） |
| **700** | **`#005CE6`** | **5.72 ✓** | **链接和文字**（`text-primary-700`）、按压态；在 `primary-50` 上 5.21:1 |
| 800 | `#004BBD` | 7.66 ✓ | 极少用 |
| 900 | `#003D99` | 9.87 ✓ | 极少用 |
| 950 | `#00255E` | 14.72 ✓ | 极少用 |

> Phase 0 需要全局把 `text-primary-600` / `text-primary-500` 替换为 `text-primary-700`。

### 2.5 栏目层：12 种栏目色

每种颜色有两个值：**填充色**（图标方块、圆环、进度条、氛围光）和**文字色**（需要用这个颜色写字时，例如 Tab 选中的文字、彩色小标签，在 `#F2F2F7` 上 ≥ 4.5:1）。**填充色不能直接当文字用**（例如黄色在白底上几乎看不见）。

| 名称 | 填充色 | 文字色 | 用户端栏目 | 管理端栏目 |
| :--- | :---: | :---: | :--- | :--- |
| Blue | `#0A84FF` | `#006CD9` | 总览 | 账号 |
| Orange | `#FF9F0A` | `#9E6000` | API 密钥 | 用户 |
| Cyan | `#32ADE6` | `#1476A3` | 用量统计 | 代理 |
| Green | `#30D158` | `#1C7F35` | 充值 / 钱包 | 订单 |
| Pink | `#FF375F` | `#DF002D` | 订阅 | 分组监测 |
| Purple | `#BF5AF2` | `#A921EE` | 模型广场 | 分组 |
| Mint | `#00C7BE` | `#007A75` | 通道状态 | — |
| Yellow | `#FFCC00` | `#876C00` | 推广返利 | 公告 |
| Indigo | `#5E5CE6` | `#5E5CE6` | — | 概览 |
| Teal | `#30B0C7` | `#217989` | MCP / 接入 | 渠道 |
| Red | `#FF453A` | `#DD0C00` | 兑换码 | 风控 |
| Gray | `#8E8E93` | `#6E6E73` | 个人资料 | 系统设置、备份、插件 |

规则：

- 同一个栏目在所有地方（侧边栏、Tab、页面顶部、快捷入口）都用同一种颜色。
- 图标方块里的图标一律是白色线条图标。
- 新增栏目时从表里挑一个和相邻栏目差异最大的颜色，不新增颜色。

### 2.6 状态色（和栏目色严格分开）

| 状态 | 圆点 | 文字 | 底色 | 典型场景 |
| :--- | :---: | :---: | :---: | :--- |
| 正常 / 成功 | `#34C759` | `#1D7F38` | `rgba(52, 199, 89, 0.14)` | 没降智、启用、支付成功 |
| 警告 / 降级 | `#FF9500` | `#AD5700` | `rgba(255, 149, 0, 0.14)` | 请求失败、余额不足、即将过期 |
| 错误 / 危险 | `#FF3B30` | `#C4271E` | `rgba(255, 59, 48, 0.10)` | 降智、停用、支付失败、删除 |
| 中性 / 未知 | `#AEAEB2` | `rgba(60,60,67,0.73)` | `rgba(120,120,128,0.12)` | 暂无样本、已停用 |

**区分规则**：栏目色里也有橙、绿、红，为了不让人误读：

- **状态永远用“圆点 + 文字”的胶囊徽章**表示，不能只靠颜色。
- **栏目色永远不做成“圆点 + 文字”的样式**，只出现在图标方块、氛围光、圆环和进度条上。
- 危险按钮底色用 `#DE332A`（白字 4.55:1），不用 `#FF3B30`（白字只有 3.55:1）。

### 2.7 健身圆环（签名组件）

用户总览里的“订阅额度 / 今日用量 / 本月请求”用 Apple 健身圆环表现，放在**全站唯一一张黑底卡片**上（和 Apple 健身一样，霓虹色只有在黑底上才好看）。

| 圆环 | 颜色 | 底轨 |
| :--- | :---: | :--- |
| 外圈 · 订阅额度 | `#FA114F` | 同色 25% 不透明度 |
| 中圈 · 今日用量 | `#A6FF00` | 同色 22% 不透明度 |
| 内圈 · 本月请求 | `#00E5FF` | 同色 22% 不透明度 |

- 圆环旁边必须有文字和数字说明，不能只靠圆环表达。
- 黑底卡片只用于这一处，其他地方不要出现黑底卡片。
- 卡片外的其他进度条使用对应栏目的填充色。

### 2.8 顶部氛围光

控制台每个页面的顶部，用当前栏目的颜色画一层柔和的光（像 iOS 26 透过玻璃看到的彩色壁纸）：

```css
.page-wash {
  position: absolute; inset: 0 0 auto 0; height: 300px; z-index: -1; pointer-events: none;
  background:
    radial-gradient(60% 90% at 18% 0%, color-mix(in srgb, var(--module) 26%, transparent), transparent 70%),
    radial-gradient(50% 80% at 85% 10%, color-mix(in srgb, var(--module-2) 20%, transparent), transparent 70%);
}
```

- 只在页面顶部约 300px 内，向下渐隐到画布色。
- 第二种颜色用色相相邻的栏目色（例如密钥用橙 + 粉，充值用绿 + 薄荷）。
- 表格、表单密集的页面（如系统设置、账号管理）不透明度减半。
- `prefers-reduced-transparency: reduce` 时去掉氛围光。

### 2.9 只做浅色模式

HIG 建议应用同时支持浅色和深色（`dark-mode.md`），这里明确选择**只做浅色**，需要处理好以下几点：

- `index.html` 声明 `<meta name="color-scheme" content="light">`，CSS 写 `:root { color-scheme: light; }`。这样即使用户系统开着深色模式，输入框、下拉框、滚动条也保持浅色，不会出现半黑半白。
- 删除主题切换按钮（`AppSidebar` 底部、`HomeView` 顶栏），删除 `main.ts` 里读取 `localStorage` 和 `prefers-color-scheme` 加 `dark` 类的逻辑，启动时顺便清除旧的主题存储值。
- `tailwind.config.js` 去掉 `darkMode: 'class'`（或保留但永远不加 `dark` 类）。现有 326 个文件里的 `dark:` 类名不会生效，**不在 Phase 0 批量删除**，在各页面重构时顺手清理，避免一次性大改。
- 代码里所有判断 `classList.contains('dark')` 的地方（图表、Stripe 支付、内嵌页面）会自动走浅色分支；Stripe 的 `appearance.theme` 固定为浅色。

### 2.10 材质与毛玻璃

毛玻璃只用在**浮在内容上方、下面有内容滚过**的导航和控制层上（HIG `materials.md › Liquid Glass`），不用在内容区和固定侧边栏上。

| 层级 | 配方 | 用在哪 |
| :--- | :--- | :--- |
| **导航玻璃** | `rgba(255,255,255,0.68)` + `blur(22px) saturate(180%)` + `inset 0 1px 0 rgba(255,255,255,0.7)` | 吸顶顶栏、底部 Tab Bar、首页悬浮导航胶囊 |
| **浮层玻璃** | `rgba(255,255,255,0.84)` + `blur(24px) saturate(180%)` + 浮层阴影 | 下拉菜单、Popover、Tooltip、Toast |
| **弹窗实底** | `#FFFFFF` 不透明 + `rgba(0,0,0,0.32)` 遮罩 | 弹窗、移动端 Sheet、确认框 |
| **降级** | `prefers-reduced-transparency: reduce` 时去掉模糊，改为不透明白底 + `1px` 分隔线 | 全部 |

顶部氛围光的作用之一，就是让顶栏和 Tab Bar 的毛玻璃“透出颜色”，玻璃才有存在感。

### 2.11 排版

- **字体**（不加载外部字体；SF Pro 只能通过系统字体调用）：
  - 默认：`-apple-system, BlinkMacSystemFont, system-ui, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif`
  - 中文（`:lang(zh)`）：`-apple-system, BlinkMacSystemFont, system-ui, "PingFang SC", "Hiragino Sans GB", "Segoe UI", "Microsoft YaHei", "Noto Sans SC", "Noto Sans CJK SC", sans-serif`
  - 等宽（API Key、模型 ID、金额明细）：`ui-monospace, "SF Mono", Menlo, Monaco, Consolas, monospace`
- **字重**：只用 `400 / 500 / 600 / 700`。
- **数字**：金额、Token 数、百分比、时间、分页一律 `font-variant-numeric: tabular-nums`。
- **中英文行高**：`:lang(en)` 标题 1.08、正文 1.55；`:lang(zh)` 标题 1.18、正文 1.75。

| 层级 | 桌面 | 移动端 | 字重 | 字距 | 用途 |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **Display** | `clamp(2.25rem, 5vw, 3.5rem)` | `2.125rem` (34px) | 700 | `-0.035em` | 只用于首页主标题 |
| **Large Title** | `1.75rem` (28px) | `2.125rem` (34px) | 700 | `-0.025em` | 页面标题（移动端滚动后收进顶栏） |
| **Title 2** | `1.25rem` (20px) | `1.375rem` (22px) | 600 | `-0.015em` | 分区标题、弹窗标题 |
| **Headline** | `0.9375rem` (15px) | `1.0625rem` (17px) | 600 | `-0.01em` | 列表主行、卡片标题 |
| **Body** | `0.875rem` (14px) | `1.0625rem` (17px) | 400 | `0` | 正文、列表行文字 |
| **Subhead** | `0.8125rem` (13px) | `0.9375rem` (15px) | 400 | `0` | 紧凑列表的次要信息 |
| **Input** | `0.875rem` (14px) | **`1rem` (16px)** | 400 | `0` | 所有输入框（移动端必须 ≥ 16px） |
| **Footnote** | `0.8125rem` (13px) | `0.8125rem` (13px) | 400 | `0` | 辅助说明 |
| **Caption** | `0.75rem` (12px) | `0.75rem` (12px) | 500 | `+0.01em` | 徽章、表头（最小 11px） |

- 字号、间距用 `rem`；顶栏、Tab Bar、列表行用 `min-height`，用户把浏览器字号调到 200% 时布局不能挤坏。

### 2.12 圆角与阴影

- **同心圆角**：嵌套元素圆角 = `max(6px, 外层圆角 - 内边距)`。
- **圆角阶梯**：

| Token | 值 | 用途 |
| :--- | :---: | :--- |
| `--radius-pill` | `9999px` | 按钮、分段控件、徽章、搜索框 |
| `--radius-tile-sm` | `6px` | 侧边栏 24px 图标方块 |
| `--radius-tile` | `7px` / `10px` | 28px / 40px 图标方块（约为边长的 1/4） |
| `--radius-sm` | `10px` | 输入框、侧边栏选中项 |
| `--radius-md` | `14px` | 分组列表、菜单 |
| `--radius-lg` | `18px` | 面板、圆环卡片、桌面弹窗 |
| `--radius-sheet` | `24px` | 移动端 Sheet 顶部 |

- **阴影**：`--shadow-card: 0 1px 2px rgba(0,0,0,0.04), 0 8px 24px rgba(0,0,0,0.05)`，有阴影就不加外边框；浮层用 `0 2px 8px rgba(0,0,0,0.08), 0 24px 64px rgba(0,0,0,0.18)`。禁止彩色发光阴影。

---

## 3. 响应式与移动端基线

### 3.1 断点

| 断点 | 宽度 | 布局 | 导航 |
| :--- | :--- | :--- | :--- |
| **手机** | `< 768px` | 单列、分组列表、底部 Sheet | 大标题顶栏 + 底部 Tab Bar |
| **平板** | `768px – 1023px` | 双列自适应 | 顶栏 + 可唤出的侧边栏抽屉（盖在内容上时用浮层玻璃） |
| **桌面** | `≥ 1024px` | 固定侧边栏（`240px` / 折叠 `68px`）+ 内容区（最宽 `1360px`） | 彩色图标侧边栏 + 吸顶玻璃顶栏 |

### 3.2 移动端十条硬性要求

Phase 0 落地到 `frontend/index.html`、`tailwind.config.js` 和 `src/style.css`：

1. **视口与状态栏**：
   ```html
   <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover, interactive-widget=resizes-content" />
   <meta name="theme-color" content="#F2F2F7" />
   <meta name="color-scheme" content="light" />
   ```
   不能设置 `user-scalable=no` 或 `maximum-scale=1`。展示页（底色纯白）切换路由时把 `theme-color` 改为 `#FFFFFF`。
2. **不用 `100vh`**：控制台外壳、抽屉、Sheet 用 `100dvh`；首页首屏用 `100svh`。
3. **去掉粘住的 hover**：Tailwind 开启 `future: { hoverOnlyWhenSupported: true }`；自定义 `:hover` 写在 `@media (hover: hover) and (pointer: fine)` 里。
4. **去掉点击灰块**：`html { -webkit-tap-highlight-color: transparent; -webkit-text-size-adjust: 100%; }`，所有可点元素有 `:active` 反馈。
5. **点击零延迟**：`button, a, [role="button"]` 设置 `touch-action: manipulation` 和 `user-select: none`（正文不能设）；按下瞬间 `scale(0.97)`，100ms。
6. **输入框不放大**：移动端所有输入框 16px；金额 `inputmode="decimal"`，验证码 `inputmode="numeric"`，搜索 `enterkeyhint="search"`。
7. **滚动不穿透**：控制台根容器 `overscroll-behavior: none`，侧边栏、Sheet、表格等内部滚动区 `overscroll-behavior: contain`。
8. **安全区**：顶栏 `padding-top: env(safe-area-inset-top)`；Tab Bar、Sheet、底部操作栏 `padding-bottom: max(12px, env(safe-area-inset-bottom))`。
9. **触控区 ≥ 44×44px**：图标可以是 20px，靠透明内边距撑开；桌面可以紧凑到 32–36px。
10. **横向滑动**：筛选条用原生 `overflow-x: auto` + `scroll-snap-type: x proximity`，不拦截纵向滚动。

---

## 4. 导航

### 4.1 桌面端：彩色图标侧边栏 + 玻璃顶栏

- **侧边栏（`AppSidebar`）**：
  - 宽 `240px`（折叠 `68px`），底色与画布一致（`#F2F2F7`，不透明），右侧 `1px` 分隔线。
  - 每个菜单项前是 **24px 栏目色图标方块**（白色图标，圆角 6px），像 iOS 设置。
  - 选中项：白色圆角底（`10px`）+ 轻阴影 + 文字加粗；不再用蓝色底色或左侧竖条。
  - 最多两级：分组小标题 + 菜单项。
  - Logo 用 Spark 渐变底，去掉 `shadow-glow`。
- **顶栏（`AppHeader`）**：高度至少 `56px`，导航玻璃；页面滚动超过 4px 后才出现底部发丝线。左侧页面标题，右侧最多 4 项（公告、模型广场、余额胶囊、头像）。

### 4.2 移动端：底部 Tab Bar + 大标题

- **Tab Bar**：至少 `49px` 高 + 底部安全区，导航玻璃 + 顶部发丝线。
  - 选中 Tab：图标用**该栏目的填充色**，文字用**该栏目的文字色**；未选中用 `--label-secondary`。
  - 不设“更多”Tab（`tab-bars.md › Avoid overflow tabs`）。第 5 个 Tab 是一个有名字的栏目，里面用 iOS 设置那样的彩色图标分组列表。
  - Tab 不隐藏、不禁用；功能没开时，进入后说明原因。只有全屏 Sheet 打开时 Tab Bar 才被盖住。

| 角色 | Tab 1 | Tab 2 | Tab 3 | Tab 4 | Tab 5 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **普通用户** | 总览 · Blue | 密钥 · Orange | 用量 · Cyan | 充值 · Green | **我的** · Gray：个人资料、订阅、订单、兑换码、推广返利、模型广场、通道状态、语言、退出登录 |
| **管理员** | 概览 · Indigo | 账号 · Blue | 分组 · Purple | 监测 · Pink | **系统** · Gray：用户、渠道、订单、用量、代理、风控、公告、兑换码、备份、插件、系统设置、切换到个人账号 |

- **顶部**：页面顶部是 34px 大标题，右侧最多一个主操作（如“+”新建、“同步”）；向下滚动超过约 36px 后，标题收进居中的玻璃顶栏。
- **余额**：用户端直接在总览和充值页顶部显示，不再藏在头像菜单里。

---

## 5. 组件

### 5.1 按钮

| 类型 | 样式 | 规则 |
| :--- | :--- | :--- |
| **主按钮** | `#0A6CFF` 实心 + 白字，胶囊形（表格内可用 `10px` 圆角）；无渐变、无发光 | 每个页面或弹窗最多一个 |
| **次强调** | `--accent-tint` 底 + `#005CE6` 字 | 辅助操作，如“同步分组”“账单” |
| **次要** | `--bg-fill` 底 + 主文字色，无边框 | 取消、筛选、工具按钮 |
| **危险** | 列表内用红色文字；确认框里用 `#DE332A` 实心 + 白字 | 能撤销的操作优先给“撤销”提示，不弹确认框；只有不可逆操作（删除账号、吊销密钥、清空数据）才弹确认，且默认焦点在“取消” |
| **文字按钮** | 透明底 + `#005CE6` | 导航栏动作、行内操作 |

### 5.2 栏目图标方块

- 尺寸：`24px`（侧边栏）、`28px`（列表行）、`40px`（快捷入口、首页特性）。
- 圆角约为边长的 1/4；底色为栏目填充色；图标为白色线条图标，线宽统一。
- 上游模型厂商（Claude、GPT、Gemini 等）在模型广场和调用记录里用厂商自己的品牌色方块，不占用栏目色。

### 5.3 统计指标

- 优先用**指标带**：3–4 个指标放在同一个面板里，用竖向发丝线隔开，大号数字在上，13px 说明文字在下。
- 移动端折成 2×2 网格，不要竖着堆 4 张整屏宽的卡片。
- 用户总览的额度类指标用健身圆环（2.7 节）。

### 5.4 表格 `DataTable.vue`

- **桌面端**：单个白色面板（`14px` 圆角）包住整张表；表头 12px、500 字重、`--label-secondary`，不用全大写；行间发丝线，不用斑马纹；hover 只在支持 hover 的设备上生效；操作列最多 1–2 个常用图标按钮 + “…”菜单。
- **移动端**：改成 **iOS 分组列表**：
  - 第 1 行：名称（17px）+ 右侧状态徽章。
  - 第 2 行：最多 2–3 个关键指标（15px，等宽数字）。
  - 点整行进入详情或打开 Sheet；其余操作放进“…”操作菜单。
- 新增 `#mobile-row` 插槽 / `mobileSummaryKeys` 参数，老页面不改也能用。优先接入：`KeysView`、`UsageView`、`UsersView`、`AccountsView`、`GroupsView`、`GroupMonitorView`。

### 5.5 弹窗 `BaseDialog.vue`

- **桌面**：居中，`18px` 圆角，白底；右上角 32px 圆形关闭按钮。
- **移动端**：从底部弹出的 **iOS Sheet**：
  - 顶部 `24px` 圆角，顶部中间 36×5px 拖拽条，最高 `92dvh`。
  - 头部固定，正文独立滚动（`overscroll-behavior: contain`），底部按钮栏固定并留出安全区。
  - **必须有按钮出口**（`sheets.md`）：表单类左上“取消”、右上“完成/保存”；展示类右上“关闭”。不能只靠下滑关闭。
  - 下滑或快速下拉可以关闭，过程中可以随时反向拖回；**有未保存修改时，下滑先询问“放弃修改 / 继续编辑”**。
  - **同一时间只显示一个 Sheet**（`sheets.md`）。现在 161 个文件使用 `BaseDialog`，且支持多层叠加；重构后需要再弹窗时，先关闭当前的再打开新的，或在同一个 Sheet 里做“返回”式二级页面。只有删除确认可以以 Alert 形式叠在上面。
  - iOS 键盘弹出时监听 `visualViewport` 的 `resize`，把底部按钮顶到键盘上方。

### 5.6 表单、分段控件、开关

- **分段控件**：时间段切换（24h / 7d / 30d / 90d）、页面内视图切换。轨道 `--bg-fill`，选中块白色 + 轻阴影，切换动画 240ms。
- **开关**：iOS 样式，移动端 `51×31px`，桌面 `42×26px`；关闭 `#E9E9EB`，打开 `#34C759`。
- **设置类页面**（系统设置、个人资料、分组监测的微信推送）：iOS 设置分组表，分组标题在面板外上方，说明文字在面板外下方，每行前可以带栏目色图标方块。
- **充值金额选择**：白色方块网格，选中项用 `#0A6CFF` 边框 + `--accent-tint` 外发光，不用整块填色。

### 5.7 图表（Chart.js）

- 只保留 3–4 条极淡的水平网格线，隐藏 Y 轴边框和竖向网格线。
- 线图用平滑曲线 + 同色纵向渐变填充（顶部 16% → 底部 0%）。
- **默认使用所在栏目的颜色**（例如用量统计页用 Cyan）；多系列时依次取：Blue `#0A84FF` → Purple `#BF5AF2` → Cyan `#32ADE6` → Pink `#FF375F` → Mint `#00C7BE` → Indigo `#5E5CE6`。
- 绿、橙、红**只表示状态**，不当普通系列颜色。
- 图例必须有文字；系列较多时用实线、虚线或不同形状的数据点辅助区分。
- Tooltip 用浮层玻璃 + 等宽数字。

### 5.8 键盘与焦点（桌面）

- 所有可交互元素有 `:focus-visible` 焦点环：`outline: 3px solid rgba(10,108,255,0.45); outline-offset: 2px;`。鼠标点击不显示，键盘 Tab 时显示。
- 弹窗打开时焦点进入弹窗，Tab 键在弹窗内循环，`Esc` 关闭，关闭后焦点回到触发按钮（`BaseDialog` 已有基础实现）。
- 表格支持方向键移动、`Enter` 打开；分段控件支持左右方向键。
- 纯图标按钮必须有 `aria-label`。

---

## 6. 动效

| 场景 | 曲线 | 时长 | 规则 |
| :--- | :--- | :---: | :--- |
| 按下反馈 | `ease-out`，`scale(0.97)` | 100ms | 按下瞬间触发，不等松手 |
| 小交互（分段滑块、开关、hover） | `cubic-bezier(0.25, 1, 0.5, 1)` | 180–220ms | 只动 `transform`、`opacity`、`background-color` |
| 弹窗、Sheet、抽屉 | `cubic-bezier(0.32, 0.72, 0, 1)`，不回弹 | 320–380ms | 从哪来回哪去；菜单从触发按钮的位置展开 |
| 圆环、进度条首次出现 | `cubic-bezier(0.32, 0.72, 0, 1)` | 600ms | 从 0 画到目标值，只在首次加载时播放 |
| 栏目切换时氛围光换色 | `ease` | 300ms | 颜色渐变过渡，不闪 |
| 静态内容、列表首屏 | 无动画 | 0ms | 不做淡入，保证首屏速度 |
| 减少动态效果 | `prefers-reduced-motion: reduce` | 180ms | 只去掉位移和弹簧，保留淡入淡出 |

---

## 7. 页面配色速查

| 页面 | 类型 | 氛围光 | 主要彩色元素 |
| :--- | :--- | :--- | :--- |
| 首页 `HomeView` | 展示页 | Spark 渐变柔光（标题背后） | 悬浮玻璃导航、一处渐变文字、厂商标识、40px 特性图标方块 |
| 登录 / 注册 | 展示页 | Spark 渐变柔光（低不透明度） | Logo；表单为白色面板 |
| 用户总览 | 控制台 | Blue + Indigo | 健身圆环黑卡、余额、40px 快捷入口方块 |
| API 密钥 | 控制台 | Orange + Pink | 橙色密钥方块、用量进度条、状态徽章 |
| 用量统计 | 控制台 | Cyan + Blue | Cyan 图表、指标带 |
| 充值 | 控制台 | Green + Mint | 余额、金额方块、支付方式（支付宝、微信用官方色方块） |
| 订阅 | 控制台 | Pink + Purple | 套餐卡、额度进度条 |
| 模型广场 | 控制台 / 展示页 | Purple + Pink | 厂商色方块、筛选胶囊 |
| 管理 · 概览 | 控制台 | Indigo + Blue | 指标带、趋势图 |
| 管理 · 分组监测 | 控制台 | Pink + Purple | 整体降智率指标带、状态徽章 |
| 管理 · 系统设置 | 控制台 | Gray（减半） | iOS 设置分组表 + 彩色图标方块 |

---

## 8. 分期重构

每个阶段结束时都要能正常编译、运行，不破坏业务逻辑和测试。

### Phase 0：底座与移动端基线（不改业务逻辑）
- `index.html`：视口、`theme-color`、`color-scheme: light`。
- `tailwind.config.js`：开启 `hoverOnlyWhenSupported`；`primary` 换成电光蓝色阶；新增栏目色、状态色、Spark 渐变；去掉 `mesh-gradient`、`glow` 和深色模式配置。
- `style.css`：写入全部浅色 Token、中英文排版、玻璃材质、按钮、输入框、分段控件、开关、指标带、分组列表、图标方块、氛围光等基础样式和无障碍媒体查询。
- `main.ts` 等：移除深色模式逻辑和主题切换按钮，清除旧的主题存储。
- 全局替换 `text-primary-600` / `text-primary-500` → `text-primary-700`。
- **验收**：`pnpm run typecheck && pnpm run build` 通过；全站不再出现青绿色和深色模式。

### Phase 1：全局外壳与导航
- 重构 `AppLayout`、`AppSidebar`（彩色图标方块）、`AppHeader`、`AuthLayout`；新增 `MobileTabBar.vue`、`PageWash.vue`（顶部氛围光，按路由取栏目色），以及“我的 / 系统”栏目页。
- **验收**：桌面 1440px 和手机 390px 下导航切换顺畅，无横向溢出，底部不被遮挡，栏目切换时 Tab 选中色和氛围光一起变。

### Phase 2：通用组件
- `BaseDialog`（桌面弹窗 ↔ 移动端 Sheet）、`ConfirmDialog`、`DataTable`（桌面表格 ↔ 移动端分组列表）、`Pagination`、`DateRangePicker`、`EmptyState`、Toast、Chart.js 主题、健身圆环组件 `ActivityRings.vue`。
- **验收**：手机上所有弹窗、表格、表单满足 44px 触控区和 16px 输入框要求。

### Phase 3：首页与用户端
- 顺序：`HomeView` → `LoginView` / `RegisterView` → `ModelPlazaView` → 用户端 `DashboardView`、`KeysView`、`UsageView`、`PaymentView`、`SubscriptionsView`、`ProfileView`。
- **验收**：每页只有一个视觉焦点；去掉卡片底色和阴影后层级依然清楚。

### Phase 4：管理后台
- 顺序：`GroupMonitorView` → `admin/DashboardView` → `AccountsView` / `GroupsView` / `ChannelsView` / `UsersView` → `SettingsView`（改为 iOS 设置分组表）。
- **验收**：对比度抽检全部 ≥ 4.5:1；用极端长文本和空数据压测不破版；在真机浏览器上检查手势、键盘和状态栏。

---

## 9. 每次提交前的检查清单

- [ ] **没有旧风格残留**：没有青绿色、按钮渐变、彩色发光阴影、背景光球、卡片套卡片、每个数字一张卡片。
- [ ] **颜色各司其职**：可点击的只用电光蓝；Spark 渐变只在 2.3 节允许的位置；栏目色只在图标方块、氛围光、圆环、进度条、Tab 选中色上；状态只用“圆点 + 文字”徽章表示。
- [ ] **文字对比度**：正文和按钮文字 ≥ 4.5:1；栏目色当文字时用对应的文字色；数字为等宽；字重只有 400/500/600/700。
- [ ] **毛玻璃克制**：只出现在吸顶顶栏、Tab Bar、首页悬浮导航、浮层菜单和盖在内容上的抽屉上。
- [ ] **只有浅色**：没有主题切换按钮；系统开深色模式时页面和表单控件依然是浅色。
- [ ] **移动端**：hover 不粘、点击不闪灰、输入框 ≥ 16px、触控区 ≥ 44px、适配安全区和 `100dvh`、弹窗是 Sheet。
- [ ] **HIG 导航**：没有“更多”Tab；同一时间最多一个 Sheet；每个 Sheet 有取消或关闭按钮。
- [ ] **键盘与字号**：键盘能走通主要流程且焦点环可见；浏览器字号 200% 时不重叠、不截断。
- [ ] **构建**：`pnpm run check:i18n`、`pnpm run typecheck`、`pnpm run test:run`、`pnpm run build` 全部通过。
