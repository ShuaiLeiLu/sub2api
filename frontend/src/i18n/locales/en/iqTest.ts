export default {
  iqTest: {
    title: 'IQ Test Lab',
    subtitle: 'Direct gateway testing · Key-based model discovery · Randomized anti-cheat variants & live Canvas sandbox',
    badges: {
      directGateway: 'Direct gateway access',
      liveDiscovery: 'Live model discovery by key',
      zeroPreset: '0 preset answers'
    },
    nav: {
      backToHome: 'Back to Home',
      backToDashboard: 'Dashboard',
      modelPlaza: 'Model Plaza',
      login: 'Sign in'
    },
    tabs: {
      lab: 'Live IQ Test Lab',
      scheduled: 'Scheduled IQ Tests'
    },
    lab: {
      setupTitle: 'Test Setup',
      observationTitle: 'Live Observation',
      guestPromptTitle: 'Run live gateway tests with your own API key',
      guestPromptDesc: 'Sign in to discover available models via your API key and verify full reasoning quality directly. Guests can browse questions or inspect the public Scheduled IQ Tests board.',
      signInToTest: 'Sign in to test',
      noKeysTitle: 'No active API keys found',
      noKeysDesc: 'Create an active API key in API Keys first, then return here to run live tests.',
      goCreateKey: 'Create API Key',
      apiKeyLabel: 'API Key',
      modelLabel: 'Model',
      modelPlaceholder: 'Select discovered model or type model ID',
      discoverModels: 'Refresh models',
      discoveringModels: 'Discovering...',
      modelsFound: '{count} models discovered',
      apiModeLabel: 'Endpoint',
      effortLabel: 'Reasoning Effort',
      effortAuto: 'Default',
      questionLabel: 'Select Question',
      viewOriginalPrompt: 'View original prompt',
      randomizedLabel: 'Randomized variant (fresh numbers & computed answer every run)',
      startTest: 'Start live test',
      runningTest: 'Running... {seconds}s',
      emptyTitle: 'Ready to observe',
      emptyDesc: 'Choose an API key, model, and question on the left, then start a live test to observe reasoning, automatic grading, or an interactive sandbox.',
      runningTitle: 'Waiting for live gateway response',
      runningDesc: 'Deep reasoning models or single-file Canvas generation can take 15–90 seconds. Keep this page open.',
      verdict: {
        correct: 'Passed · Full Strength',
        wrong: 'Wrong · Suspected Degradation',
        incomplete: 'Incomplete · Error or Format Mismatch'
      },
      standardAnswer: 'Expected',
      modelAnswer: 'Model Output',
      duration: 'Latency',
      tokens: 'Tokens',
      randomizedTag: 'Randomized',
      sandboxPreviewTab: 'Interactive Sandbox',
      sandboxCodeTab: 'View Source HTML',
      reloadSandbox: 'Reset Sandbox',
      sandboxHint: 'Runs inside an isolated sandbox (sandbox="allow-scripts"). Click or touch the canvas to interact.',
      reasoningTitle: 'Reasoning Process',
      replyTitle: 'Full Model Reply',
      actualPromptTitle: 'Actual Prompt Sent',
      copyReply: 'Copy reply',
      copied: 'Copied',
      sessionHistoryTitle: 'Session Comparison',
      categories: {
        reasoning: 'Reasoning',
        planning: 'Planning',
        combinatorics: 'Combinatorics',
        instruction: 'Instruction',
        coding: 'Canvas Sandbox'
      }
    },
    scheduled: {
      title: 'Scheduled IQ Tests',
      subtitle: 'Automated scheduled reasoning checks across public groups, showing transparent full-strength stability over time.',
      refresh: 'Refresh',
      refreshing: 'Refreshing...',
      viewQuestion: 'View scheduled puzzle prompt',
      periods: {
        day1: 'Last 24h',
        day7: 'Last 7d',
        day30: 'Last 30d'
      },
      kpi: {
        activeGroups: 'Monitored Groups',
        overallPassRate: 'Overall Pass Rate',
        totalChecks: 'Total Checks',
        avgLatency: 'Avg Latency'
      },
      status: {
        ok: 'Healthy',
        degraded: 'Degraded',
        error: 'Incomplete / Error',
        idle: 'No data'
      },
      groupMeta: {
        passRate: 'Pass Rate',
        medianMs: 'Median',
        avgMs: 'Avg',
        interval: 'Every {minutes}m',
        checksCount: '{ok} passed · {wrong} degraded · {err} errors'
      },
      heatmapHint: 'Click any bar to inspect that check (chronological left to right)',
      selectedCheck: 'Selected Check Detail',
      toggleRecords: 'Show detailed records ({count})',
      collapseRecords: 'Hide detailed records',
      table: {
        time: 'Checked At',
        model: 'Model',
        expected: 'Expected',
        answer: 'Model Answer',
        result: 'Result',
        latency: 'Latency'
      },
      emptyTitle: 'No scheduled IQ records yet',
      emptyDesc: 'Enable scheduled group checks in Admin Group Monitor to populate this public reliability board.'
    }
  }
}
