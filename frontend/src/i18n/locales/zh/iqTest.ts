export default {
  iqTest: {
    title: '智商检测实验室',
    subtitle: '直连网关实测 · 按 Key 实时发现模型 · 随机变体防背题与实时沙盒预览',
    badges: {
      directGateway: '直连网关实测',
      liveDiscovery: '按 Key 实时发现模型',
      zeroPreset: '0 预设答案'
    },
    nav: {
      backToHome: '返回首页',
      backToDashboard: '进入控制台',
      modelPlaza: '模型广场',
      login: '登录账号'
    },
    tabs: {
      lab: '实时智测实验室',
      scheduled: '定时智测公榜'
    },
    lab: {
      setupTitle: '测试配置',
      observationTitle: '实时观测',
      guestPromptTitle: '使用您自己的 API Key 进行真实直连实测',
      guestPromptDesc: '登录后可选择名下 API Key 自动发现可用模型并运行实测，彻底验证线路满血不降智。未登录访客可先浏览题目或查看「定时智测公榜」。',
      signInToTest: '去登录并实测',
      noKeysTitle: '尚未创建可用 API Key',
      noKeysDesc: '请先在 API 密钥页面创建一个活跃密钥，再回到这里一键实测。',
      goCreateKey: '去创建 API Key',
      apiKeyLabel: '选择 API Key',
      modelLabel: '选择或输入模型',
      modelPlaceholder: '选择已发现模型或直接输入模型 ID',
      discoverModels: '刷新模型',
      discoveringModels: '拉取中...',
      modelsFound: '已发现 {count} 个可用模型',
      apiModeLabel: '调用接口',
      effortLabel: '思考强度',
      effortAuto: '默认',
      questionLabel: '选择题型',
      viewOriginalPrompt: '查看原始 Prompt',
      randomizedLabel: '随机数字变体（每次运行动态生成新题并实时算标答，防止背题与缓存）',
      startTest: '开始实时实测',
      runningTest: '正在推理中... {seconds}s',
      emptyTitle: '准备就绪',
      emptyDesc: '在左侧选择 API Key、模型与测试题型，点击「开始实时实测」即可实时观测模型推理、自动判分或交互沙盒。',
      runningTitle: '正在直连网关等待模型推理',
      runningDesc: '深度推理模型（如高思考强度或单文件代码生成）可能需要 15~90 秒，请保持页面开启。',
      verdict: {
        correct: '通过 · 满血正常',
        wrong: '答错 · 疑似降智',
        incomplete: '未完成 · 异常或格式不符'
      },
      standardAnswer: '标准答案',
      modelAnswer: '模型作答',
      duration: '耗时',
      tokens: 'Token 用量',
      randomizedTag: '随机变体',
      sandboxPreviewTab: '交互沙盒预览',
      sandboxCodeTab: '查看完整源码',
      reloadSandbox: '重置沙盒',
      sandboxHint: '沙盒运行在隔离环境中（sandbox="allow-scripts"），可直接点击或触摸画布交互体验。',
      reasoningTitle: '模型思考过程',
      replyTitle: '模型完整回复',
      actualPromptTitle: '本次实际发送的 Prompt',
      copyReply: '复制回复',
      copied: '已复制',
      sessionHistoryTitle: '本次会话实测对比',
      categories: {
        reasoning: '逻辑推理',
        planning: '多步规划',
        combinatorics: '组合计数',
        instruction: '指令探针',
        coding: '代码沙盒'
      }
    },
    scheduled: {
      title: '定时智测公榜',
      subtitle: '平台定时自动对公开分组执行推理实测，24 小时持续公开透明展示各线路满血稳定性。',
      refresh: '刷新公榜',
      refreshing: '刷新中...',
      viewQuestion: '查看定时评测原题',
      periods: {
        day1: '近 24 小时',
        day7: '近 7 天',
        day30: '近 30 天'
      },
      kpi: {
        activeGroups: '监控公开分组',
        overallPassRate: '综合满血通过率',
        totalChecks: '累计检测次数',
        avgLatency: '平均响应耗时'
      },
      status: {
        ok: '满血正常',
        degraded: '疑似降智',
        error: '未完成 / 异常',
        idle: '暂无记录'
      },
      groupMeta: {
        passRate: '通过率',
        medianMs: '中位耗时',
        avgMs: '平均耗时',
        interval: '每 {minutes} 分钟',
        checksCount: '{ok} 通过 · {wrong} 降智 · {err} 异常'
      },
      heatmapHint: '点击任意色块查看该次检测详情（从左到右按时间排序）',
      selectedCheck: '选中批次详情',
      toggleRecords: '展开明细记录（{count}）',
      collapseRecords: '收起明细记录',
      table: {
        time: '检测时间',
        model: '模型',
        expected: '标准答案',
        answer: '模型作答',
        result: '结果',
        latency: '耗时'
      },
      emptyTitle: '暂无定时智测记录',
      emptyDesc: '管理员在「分组监测」中开启公开分组定时任务后，检测成绩会自动汇总展示在这里。'
    }
  }
}
