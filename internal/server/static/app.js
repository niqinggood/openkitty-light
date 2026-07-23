const messages = document.querySelector("#messages");
const emptyState = document.querySelector("#empty-state");
const form = document.querySelector("#composer");
const input = document.querySelector("#message-input");
const sendButton = document.querySelector("#send-button");
const investmentStarter = document.querySelector("#investment-starter");
const newChatButton = document.querySelector("#new-chat");
const languageToggle = document.querySelector("#language-toggle");
const connection = document.querySelector("#connection");
const capabilitiesButton = document.querySelector("#capabilities-button");
const settingsButton = document.querySelector("#settings-button");
const settingsDialog = document.querySelector("#model-settings-dialog");
const settingsForm = document.querySelector("#model-settings-form");
const settingsCloseButton = document.querySelector("#settings-close");
const settingsCancelButton = document.querySelector("#settings-cancel");
const providerSelect = document.querySelector("#provider-select");
const providerFields = document.querySelector("#provider-fields");
const baseURLInput = document.querySelector("#base-url-input");
const modelNameInput = document.querySelector("#model-name-input");
const apiKeyInput = document.querySelector("#api-key-input");
const apiKeyHint = document.querySelector("#api-key-hint");
const toggleAPIKeyButton = document.querySelector("#toggle-api-key");
const clearAPIKeyRow = document.querySelector("#clear-api-key-row");
const clearAPIKeyInput = document.querySelector("#clear-api-key");
const temperatureInput = document.querySelector("#temperature-input");
const timeoutInput = document.querySelector("#timeout-input");
const retriesInput = document.querySelector("#retries-input");
const testSettingsButton = document.querySelector("#test-settings");
const saveSettingsButton = document.querySelector("#save-settings");
const settingsStatus = document.querySelector("#settings-status");
const settingsFileName = document.querySelector("#settings-file-name");
const currentModelLabel = document.querySelector("#current-model-label");
const workspace = document.querySelector(".workspace");
const chatView = document.querySelector("#chat-view");
const capabilitiesView = document.querySelector("#capabilities-view");
const backToChatButton = document.querySelector("#back-to-chat");
const toolsGrid = document.querySelector("#tools-grid");
const skillsGrid = document.querySelector("#skills-grid");
const toolCount = document.querySelector("#tool-count");
const skillCount = document.querySelector("#skill-count");
const capabilitiesModel = document.querySelector("#capabilities-model");
const installSkillButton = document.querySelector("#install-skill");
const skillInstallerDialog = document.querySelector("#skill-installer-dialog");
const skillSearchForm = document.querySelector("#skill-search-form");
const skillInstallerCloseButton = document.querySelector("#skill-installer-close");
const skillInstallerDoneButton = document.querySelector("#skill-installer-done");
const skillSourceSelect = document.querySelector("#skill-source-select");
const skillQueryInput = document.querySelector("#skill-query-input");
const searchSkillsButton = document.querySelector("#search-skills");
const skillInstallerStatus = document.querySelector("#skill-installer-status");
const skillSearchResults = document.querySelector("#skill-search-results");

const copy = {
  zh: {
    description: "OpenKitty Light — 一个用于学习 Go Agent 运行方式的最小演示。",
    homeLabel: "OpenKitty Light 首页",
    connectionStatus: "连接状态",
    connecting: "正在连接",
    offline: "服务未连接",
    newChat: "新对话",
    mainTabsLabel: "主页面",
    chatTab: "对话",
    capabilitiesTab: "Kitty 能力",
    traceTitle: "运行过程",
    stageInput: "输入",
    stageModel: "模型判断",
    stageTool: "工具调用",
    stageReply: "回复",
    defaultInput: "等待消息",
    defaultModel: "等待模型",
    defaultTool: "按需调用",
    defaultReply: "等待回复",
    emptyTitle: "从一个问题开始",
    emptyDescription: "试试天气、搜索、时间、精确计算或教学型投资规划。",
    investmentStarterTitle: "投资顾问（教学版）",
    investmentStarterDescription: "生成一份稳健型示例资产配置",
    investmentStarterAria: "体验教学型投资顾问",
    investmentStarterPrompt: "我有 10 万元，计划投资 3 年，风险偏好稳健，请给我一份教学型资产配置示例。",
    inputLabel: "输入消息",
    placeholder: "问点什么，例如：杭州今天天气怎么样？",
    send: "发送",
    you: "你",
    processing: "正在处理…",
    requestFailed: "请求失败",
    switchLanguage: "Switch to English",
    settings: "模型",
    openSettings: "模型设置",
    capabilitiesButton: "Kitty 能力",
    openCapabilities: "打开 Kitty 能力",
    backToChat: "返回对话",
    closeSettings: "关闭设置",
    settingsEyebrow: "MODEL PROVIDER",
    settingsTitle: "模型设置",
    settingsSubtitle: "选择供应商并立即应用，无需手改 YAML 或重启服务。",
    currentModel: "当前模型",
    providerLabel: "模型供应商",
    providerHint: "选择“自定义模型”后，可填写任意兼容接口和模型名称。",
    baseURLHint: "填写 API 根地址，不要包含 /chat/completions。",
    modelNameLabel: "模型名称",
    showSecret: "显示",
    hideSecret: "隐藏",
    apiKeyHint: "密钥只发送到本机服务，并保存在 Git 忽略的本地文件中。",
    apiKeySaved: "已保存密钥；留空会继续使用，输入新值可替换。",
    clearAPIKey: "清除已保存的 API Key",
    advancedSettings: "高级参数",
    timeoutLabel: "超时（秒）",
    retriesLabel: "重试次数",
    savedTo: "保存位置：",
    cancel: "取消",
    testConnection: "测试连接",
    applySettings: "测试并应用",
    loadingSettings: "正在读取本地设置…",
    testingConnection: "正在测试模型连接…",
    connectionPassed: "连接成功，可以使用该模型。",
    applyingSettings: "正在测试、保存并切换模型…",
    settingsApplied: "模型已切换，新的对话将使用当前设置。",
    settingsLoadFailed: "设置读取失败",
    providerDemo: "Demo（免密钥）",
    providerQwen: "阿里云百炼 / Qwen",
    providerOllama: "Ollama（本地）",
    providerCustom: "自定义模型 / OpenAI 兼容接口",
    capabilitiesEyebrow: "RUNTIME CAPABILITIES",
    capabilitiesTitle: "认识 Kitty 的能力",
    capabilitiesDescription: "这里展示当前实例真正启用的工具与 Skill，帮助你理解 Agent 如何把模型、工具和工作流组合起来。",
    toolsCountLabel: "Tools",
    skillsCountLabel: "Skills",
    runtimeModelLabel: "当前模型",
    toolsConceptTitle: "Tool：可执行动作",
    toolsConceptDescription: "模型按需传入结构化参数，由程序执行查询或计算，再把结果交还模型。",
    skillsConceptTitle: "Skill：可复用方法",
    skillsConceptDescription: "Skill 为 Agent 提供领域知识、步骤和约束，指导模型如何完成一类任务。",
    toolsHeading: "已启用 Tools",
    toolsHeadingDescription: "来自本机运行时，可由模型在对话中调用。",
    skillsHeading: "已启用 Skills",
    skillsHeadingDescription: "加载到系统提示中的教学工作流与知识。",
    capabilitiesLoading: "正在读取运行时能力…",
    capabilitiesUnavailable: "暂时无法读取运行时能力，请确认本机服务已连接。",
    noTools: "当前没有启用 Tool。",
    noSkills: "当前没有启用 Skill。",
    unknownToolDescription: "当前运行时启用的自定义工具，可由模型按需调用。",
    unknownSkillDescription: "当前运行时加载的自定义 Skill，为 Agent 提供任务方法与约束。",
    installSkill: "安装 Skill",
    skillStoreEyebrow: "TEXT-ONLY SKILL STORE",
    skillInstallerTitle: "安装 Skill",
    skillInstallerSubtitle: "从腾讯 SkillHub 或 ClawHub（龙虾 Hub）搜索，并把选中的 SKILL.md 热加载到当前 Agent。",
    closeSkillInstaller: "关闭 Skill 安装器",
    textOnlyTitle: "安全的文本模式",
    textOnlyDescription: "只保存 SKILL.md，不下载或执行第三方脚本、二进制与依赖。依赖 Kitty 当前 Tools 的步骤才能实际运行。",
    skillSourceLabel: "来源",
    skillQueryLabel: "搜索 Skill",
    skillQueryPlaceholder: "例如：写作、GitHub、weather",
    searchSkills: "搜索",
    skillSearchPrompt: "输入关键词，查找可审阅并安装的文本 Skill。",
    skillSearchLoading: "正在搜索 Skill…",
    skillNoResults: "没有找到匹配的 Skill，可以换个关键词或来源。",
    skillSearchFailed: "Skill 搜索失败",
    sourceTencent: "腾讯 SkillHub（国内优先）",
    sourceClawHub: "ClawHub（龙虾 Hub）",
    viewSource: "查看来源",
    installAction: "安装",
    installedAction: "已安装",
    installingSkill: "正在下载、校验并安装 SKILL.md…",
    installConfirm: "只导入这个 Skill 的 SKILL.md，不执行其中的脚本或依赖。确认安装",
    installSucceeded: "已安装 Skill；能力已热加载，并已开始新对话。",
    skillDownloads: "下载",
    skillInstallEffect: "安装后立即生效，并会开始一段新对话。",
    done: "完成",
  },
  en: {
    description: "OpenKitty Light — a minimal project for learning how Go agents work.",
    homeLabel: "OpenKitty Light home",
    connectionStatus: "Connection status",
    connecting: "Connecting",
    offline: "Service disconnected",
    newChat: "New chat",
    mainTabsLabel: "Main views",
    chatTab: "Chat",
    capabilitiesTab: "Kitty capabilities",
    traceTitle: "Run trace",
    stageInput: "Input",
    stageModel: "Model decision",
    stageTool: "Tool call",
    stageReply: "Reply",
    defaultInput: "Waiting for a message",
    defaultModel: "Waiting for the model",
    defaultTool: "Called when needed",
    defaultReply: "Waiting for a reply",
    emptyTitle: "Start with a question",
    emptyDescription: "Try weather, search, time, exact calculation, or an educational investment plan.",
    investmentStarterTitle: "Investment advisor (educational)",
    investmentStarterDescription: "Generate a balanced example allocation",
    investmentStarterAria: "Try the educational investment advisor",
    investmentStarterPrompt: "I have $20,000, a 5-year horizon, and moderate risk tolerance. Give me an educational asset-allocation example.",
    inputLabel: "Message",
    placeholder: "Ask something, for example: What's the weather in Hangzhou?",
    send: "Send",
    you: "You",
    processing: "Working…",
    requestFailed: "Request failed",
    switchLanguage: "切换到中文",
    settings: "Model",
    openSettings: "Model settings",
    capabilitiesButton: "Kitty capabilities",
    openCapabilities: "Open Kitty capabilities",
    backToChat: "Back to chat",
    closeSettings: "Close settings",
    settingsEyebrow: "MODEL PROVIDER",
    settingsTitle: "Model settings",
    settingsSubtitle: "Choose a provider and apply it immediately—no YAML editing or restart required.",
    currentModel: "Current model",
    providerLabel: "Model provider",
    providerHint: "Choose Custom model to enter any compatible endpoint and model name.",
    baseURLHint: "Enter the API base URL without /chat/completions.",
    modelNameLabel: "Model name",
    showSecret: "Show",
    hideSecret: "Hide",
    apiKeyHint: "The key is sent only to the local service and saved in a Git-ignored local file.",
    apiKeySaved: "A key is saved. Leave this blank to keep it, or enter a replacement.",
    clearAPIKey: "Clear the saved API key",
    advancedSettings: "Advanced settings",
    timeoutLabel: "Timeout (seconds)",
    retriesLabel: "Retries",
    savedTo: "Saved to: ",
    cancel: "Cancel",
    testConnection: "Test connection",
    applySettings: "Test and apply",
    loadingSettings: "Loading local settings…",
    testingConnection: "Testing the model connection…",
    connectionPassed: "Connection succeeded. This model is ready to use.",
    applyingSettings: "Testing, saving, and switching the model…",
    settingsApplied: "Model switched. New conversations will use these settings.",
    settingsLoadFailed: "Could not load settings",
    providerDemo: "Demo (no key)",
    providerQwen: "Alibaba Cloud / Qwen",
    providerOllama: "Ollama (local)",
    providerCustom: "Custom model / OpenAI-compatible",
    capabilitiesEyebrow: "RUNTIME CAPABILITIES",
    capabilitiesTitle: "Meet Kitty's capabilities",
    capabilitiesDescription: "This page shows what this instance actually enables, illustrating how an agent combines a model, tools, and reusable workflows.",
    toolsCountLabel: "Tools",
    skillsCountLabel: "Skills",
    runtimeModelLabel: "Current model",
    toolsConceptTitle: "Tool: an executable action",
    toolsConceptDescription: "The model supplies structured arguments, the program performs a query or calculation, and the result returns to the model.",
    skillsConceptTitle: "Skill: a reusable method",
    skillsConceptDescription: "A Skill gives the agent domain knowledge, steps, and constraints for completing a class of tasks.",
    toolsHeading: "Enabled Tools",
    toolsHeadingDescription: "Reported by the local runtime and callable by the model during a chat.",
    skillsHeading: "Enabled Skills",
    skillsHeadingDescription: "Teaching workflows and knowledge loaded into the system prompt.",
    capabilitiesLoading: "Loading runtime capabilities…",
    capabilitiesUnavailable: "Runtime capabilities are unavailable. Check that the local service is connected.",
    noTools: "No Tools are enabled.",
    noSkills: "No Skills are enabled.",
    unknownToolDescription: "A custom tool enabled by the current runtime and callable by the model when needed.",
    unknownSkillDescription: "A custom Skill loaded by the current runtime to guide the agent's workflow and constraints.",
    installSkill: "Install Skill",
    skillStoreEyebrow: "TEXT-ONLY SKILL STORE",
    skillInstallerTitle: "Install a Skill",
    skillInstallerSubtitle: "Search Tencent SkillHub or ClawHub and hot-load the selected SKILL.md into this agent.",
    closeSkillInstaller: "Close Skill installer",
    textOnlyTitle: "Safe text-only mode",
    textOnlyDescription: "Only SKILL.md is saved. Third-party scripts, binaries, and dependencies are never downloaded or executed. Steps work only when Kitty already has the required Tools.",
    skillSourceLabel: "Source",
    skillQueryLabel: "Search Skills",
    skillQueryPlaceholder: "For example: writing, GitHub, weather",
    searchSkills: "Search",
    skillSearchPrompt: "Enter a keyword to find inspectable, text-only Skills.",
    skillSearchLoading: "Searching Skills…",
    skillNoResults: "No matching Skills. Try another keyword or source.",
    skillSearchFailed: "Skill search failed",
    sourceTencent: "Tencent SkillHub (recommended in China)",
    sourceClawHub: "ClawHub",
    viewSource: "View source",
    installAction: "Install",
    installedAction: "Installed",
    installingSkill: "Downloading, validating, and installing SKILL.md…",
    installConfirm: "Only this Skill's SKILL.md will be imported; scripts and dependencies will not run. Install",
    installSucceeded: "Skill installed and hot-loaded. A new conversation has started.",
    skillDownloads: "downloads",
    skillInstallEffect: "Installation takes effect immediately and starts a new conversation.",
    done: "Done",
  },
};

// Keep the settings form usable even while the API is loading or when an old
// backend returns an incomplete preset list. Server presets override these
// values after a successful request.
const fallbackPresets = [
  { id: "demo", name: "Demo", model_name: "demo", requires_api_key: false },
  { id: "custom", name: "Custom model / OpenAI-compatible", requires_api_key: true },
  { id: "deepseek", name: "DeepSeek", base_url: "https://api.deepseek.com", model_name: "deepseek-v4-flash", requires_api_key: true },
  { id: "minimax", name: "MiniMax", base_url: "https://api.minimaxi.com/v1", model_name: "MiniMax-M2.7", requires_api_key: true },
  { id: "openai", name: "OpenAI", base_url: "https://api.openai.com/v1", model_name: "gpt-5-mini", requires_api_key: true },
  { id: "qwen", name: "Alibaba Cloud / Qwen", base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1", model_name: "qwen-plus", requires_api_key: true },
  { id: "kimi", name: "Kimi", base_url: "https://api.moonshot.cn/v1", model_name: "kimi-k3", requires_api_key: true },
  { id: "ollama", name: "Ollama", base_url: "http://127.0.0.1:11434/v1", model_name: "qwen3:8b", requires_api_key: false },
];

const capabilityCatalog = {
  tools: {
    weather: {
      zh: "查询城市的当前天气与短期预报，把外部天气结果交给模型组织回答。",
      en: "Looks up current conditions and a short forecast, then returns the external weather result to the model.",
    },
    search: {
      zh: "执行联网关键词搜索，返回标题、摘要和来源链接，供模型回答当前信息。",
      en: "Runs a web keyword search and returns titles, snippets, and source links for current-information answers.",
    },
    datetime: {
      zh: "获取当前日期、时间和指定时区信息，避免模型凭记忆猜测时间。",
      en: "Gets the current date, time, and timezone information instead of asking the model to guess.",
    },
    calculator: {
      zh: "安全执行精确算术计算，让数字结果由程序而不是语言模型完成。",
      en: "Performs exact arithmetic safely, leaving numeric results to code instead of the language model.",
    },
  },
  skills: {
    "daily-assistant": {
      zh: "日常助理工作流：用于总结、翻译、润色、规划，并产出清晰的后续行动。",
      en: "A daily-assistant workflow for summarization, translation, polishing, planning, and clear next actions.",
    },
    "investment-advisor": {
      zh: "教学型投资规划：先了解期限、流动性和风险承受能力，再给出分散配置示例与风险说明；不执行交易或承诺收益。",
      en: "Educational investment planning that profiles horizon, liquidity, and risk capacity before explaining a diversified example; it never trades or promises returns.",
    },
  },
};

const sessionStorageKey = "openkitty-light-session-id";

function createSessionID() {
  return window.crypto?.randomUUID?.() || `session-${Date.now()}`;
}

function loadSessionID() {
  try {
    const stored = localStorage.getItem(sessionStorageKey)?.trim();
    if (stored && Array.from(stored).length <= 256) return stored;
  } catch (_) {
    // Storage can be unavailable in hardened/private browser contexts.
  }
  return createSessionID();
}

function saveSessionID() {
  try {
    localStorage.setItem(sessionStorageKey, sessionID);
  } catch (_) {
    // The in-memory session still works when storage is unavailable.
  }
}

let sessionID = loadSessionID();
saveSessionID();
let busy = false;
let locale = localStorage.getItem("openkitty-light-locale") || (navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en");
let online = false;
let connectionLabel = "";
let runtimeModel = "";
let activeView = "chat";
let capabilitiesState = { status: "loading", tools: [], skills: [], skillDetails: {}, model: "" };
let settingsData = { current: null, presets: fallbackPresets };
let settingsBusy = false;
let skillBusy = false;
let skillSources = [
  { id: "tencent", name: "Tencent SkillHub", homepage: "https://skillhub.cn", recommended: true },
  { id: "clawhub", name: "ClawHub", homepage: "https://clawhub.ai" },
];
let skillSearchState = { status: "idle", results: [], error: "" };
const traceState = {};

const userIcon = `<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="7" r="4"/><path d="M4.5 21v-2a7.5 7.5 0 0 1 15 0v2"/></svg>`;

function text(key) {
  return copy[locale][key];
}

function providerLabel(preset) {
  const translated = {
    demo: text("providerDemo"),
    qwen: text("providerQwen"),
    ollama: text("providerOllama"),
    custom: text("providerCustom"),
  };
  return translated[preset.id] || preset.name;
}

function renderProviderOptions(selectedProvider) {
  if (!settingsData?.presets?.length) return;
  const selected = selectedProvider || providerSelect.value;
  providerSelect.replaceChildren();
  settingsData.presets.forEach((preset) => {
    const option = document.createElement("option");
    option.value = preset.id;
    option.textContent = providerLabel(preset);
    providerSelect.append(option);
  });
  const selectedExists = settingsData.presets.some((preset) => preset.id === selected);
  providerSelect.value = selectedExists ? selected : "custom";
}

function mergePresets(serverPresets) {
  const merged = new Map(fallbackPresets.map((preset) => [preset.id, { ...preset }]));
  if (Array.isArray(serverPresets)) {
    serverPresets.forEach((preset) => {
      if (preset?.id) merged.set(preset.id, { ...merged.get(preset.id), ...preset });
    });
  }
  return [...merged.values()];
}

function setActiveView(view, focusControl = false) {
  activeView = view === "capabilities" ? "capabilities" : "chat";
  const showCapabilities = activeView === "capabilities";
  workspace.classList.toggle("capabilities-active", showCapabilities);
  chatView.classList.toggle("hidden", showCapabilities);
  capabilitiesView.classList.toggle("hidden", !showCapabilities);
  capabilitiesButton.classList.toggle("active", showCapabilities);
  capabilitiesButton.setAttribute("aria-pressed", String(showCapabilities));
  if (focusControl) {
    if (showCapabilities) capabilitiesButton.focus();
    else input.focus();
  }
}

function renderCapabilityState(container, message, isError = false) {
  container.replaceChildren();
  const state = document.createElement("div");
  state.className = `capability-state${isError ? " error" : ""}`;
  state.textContent = message;
  container.append(state);
}

function capabilityDescription(kind, name) {
  const group = kind === "tool" ? capabilityCatalog.tools : capabilityCatalog.skills;
  const fallbackKey = kind === "tool" ? "unknownToolDescription" : "unknownSkillDescription";
  if (group[name]?.[locale]) return group[name][locale];
  if (kind === "skill" && capabilitiesState.skillDetails[name]?.description) {
    return capabilitiesState.skillDetails[name].description;
  }
  return text(fallbackKey);
}

function renderCapabilityGrid(container, kind, items) {
  container.replaceChildren();
  items.forEach((name) => {
    const card = document.createElement("article");
    card.className = "capability-card";
    const badge = document.createElement("span");
    badge.className = `capability-kind${kind === "skill" ? " skill" : ""}`;
    badge.textContent = kind.toUpperCase();
    const title = document.createElement("h3");
    title.textContent = name;
    const description = document.createElement("p");
    description.textContent = capabilityDescription(kind, name);
    card.append(badge, title, description);
    if (kind === "skill") {
      const detail = capabilitiesState.skillDetails[name];
      if (detail?.source && detail.source !== "builtin") {
        const source = document.createElement("small");
        source.className = "capability-source";
        source.textContent = detail.source === "tencent" ? "Tencent SkillHub" : detail.source === "clawhub" ? "ClawHub" : detail.source;
        card.append(source);
      }
    }
    container.append(card);
  });
}

function renderCapabilities() {
  const { status, tools, skills, model } = capabilitiesState;
  investmentStarter.classList.toggle("hidden", status !== "ready" || !skills.includes("investment-advisor"));
  capabilitiesModel.textContent = model || runtimeModel || "—";
  if (status === "loading") {
    toolCount.textContent = "—";
    skillCount.textContent = "—";
    renderCapabilityState(toolsGrid, text("capabilitiesLoading"));
    renderCapabilityState(skillsGrid, text("capabilitiesLoading"));
    return;
  }
  if (status === "error") {
    toolCount.textContent = "—";
    skillCount.textContent = "—";
    renderCapabilityState(toolsGrid, text("capabilitiesUnavailable"), true);
    renderCapabilityState(skillsGrid, text("capabilitiesUnavailable"), true);
    return;
  }
  toolCount.textContent = String(tools.length);
  skillCount.textContent = String(skills.length);
  if (tools.length) renderCapabilityGrid(toolsGrid, "tool", tools);
  else renderCapabilityState(toolsGrid, text("noTools"));
  if (skills.length) renderCapabilityGrid(skillsGrid, "skill", skills);
  else renderCapabilityState(skillsGrid, text("noSkills"));
}

function normalizeCapabilityNames(values) {
  if (!Array.isArray(values)) return [];
  return [...new Set(values.map((value) => String(value).trim()).filter(Boolean))]
    .sort((left, right) => left.localeCompare(right));
}

function renderSkillSourceOptions() {
  const selected = skillSourceSelect.value || "tencent";
  skillSourceSelect.replaceChildren();
  skillSources.forEach((source) => {
    const option = document.createElement("option");
    option.value = source.id;
    option.textContent = source.id === "tencent" ? text("sourceTencent") : source.id === "clawhub" ? text("sourceClawHub") : source.name;
    skillSourceSelect.append(option);
  });
  skillSourceSelect.value = skillSources.some((source) => source.id === selected) ? selected : "tencent";
}

function setSkillInstallerStatus(message, isError = false) {
  skillInstallerStatus.textContent = message || "";
  skillInstallerStatus.classList.toggle("error", isError);
}

function renderSkillSearchResults() {
  skillSearchResults.replaceChildren();
  if (skillSearchState.status !== "ready" || skillSearchState.results.length === 0) {
    const state = document.createElement("div");
    state.className = "skill-search-empty";
    if (skillSearchState.status === "loading") state.textContent = text("skillSearchLoading");
    else if (skillSearchState.status === "error") state.textContent = skillSearchState.error || text("skillSearchFailed");
    else if (skillSearchState.status === "ready") state.textContent = text("skillNoResults");
    else state.textContent = text("skillSearchPrompt");
    skillSearchResults.append(state);
    return;
  }

  const numberFormat = new Intl.NumberFormat(locale === "zh" ? "zh-CN" : "en-US", { notation: "compact", maximumFractionDigits: 1 });
  skillSearchState.results.forEach((result) => {
    const card = document.createElement("article");
    card.className = "skill-result-card";
    const body = document.createElement("div");

    const badges = document.createElement("div");
    badges.className = "skill-result-badges";
    const sourceBadge = document.createElement("span");
    sourceBadge.className = "skill-source-badge";
    sourceBadge.textContent = result.source === "tencent" ? "Tencent SkillHub" : "ClawHub";
    badges.append(sourceBadge);
    if (result.version) {
      const versionBadge = document.createElement("span");
      versionBadge.className = "skill-version-badge";
      versionBadge.textContent = `v${result.version}`;
      badges.append(versionBadge);
    }
    if (result.owner) {
      const owner = document.createElement("span");
      owner.className = "skill-result-owner";
      owner.textContent = `@${result.owner}`;
      badges.append(owner);
    }

    const title = document.createElement("h3");
    title.textContent = result.name || result.slug;
    const summary = document.createElement("p");
    summary.className = "skill-result-summary";
    summary.textContent = (locale === "zh" ? result.summary_zh : "") || result.summary || text("unknownSkillDescription");
    const meta = document.createElement("p");
    meta.className = "skill-result-meta";
    meta.textContent = result.downloads ? `${numberFormat.format(result.downloads)} ${text("skillDownloads")}` : result.slug;
    body.append(badges, title, summary, meta);

    const actions = document.createElement("div");
    actions.className = "skill-result-actions";
    const sourceLink = document.createElement("a");
    sourceLink.textContent = text("viewSource");
    sourceLink.href = result.url;
    sourceLink.target = "_blank";
    sourceLink.rel = "noreferrer noopener";
    const installButton = document.createElement("button");
    installButton.className = result.installed ? "button-secondary compact-button" : "button-primary compact-button";
    installButton.type = "button";
    installButton.textContent = result.installed ? text("installedAction") : text("installAction");
    installButton.disabled = result.installed || skillBusy;
    installButton.addEventListener("click", () => installRemoteSkill(result));
    actions.append(sourceLink, installButton);
    card.append(body, actions);
    skillSearchResults.append(card);
  });
}

function setSkillBusy(value) {
  skillBusy = value;
  installSkillButton.disabled = value || busy;
  skillInstallerCloseButton.disabled = value;
  skillInstallerDoneButton.disabled = value;
  skillSourceSelect.disabled = value;
  skillQueryInput.disabled = value;
  searchSkillsButton.disabled = value;
  renderSkillSearchResults();
}

function openSkillInstaller() {
  if (busy || skillBusy) return;
  renderSkillSourceOptions();
  renderSkillSearchResults();
  if (typeof skillInstallerDialog.showModal === "function") skillInstallerDialog.showModal();
  else skillInstallerDialog.setAttribute("open", "");
  skillQueryInput.focus();
}

function closeSkillInstaller() {
  if (skillBusy) return;
  if (typeof skillInstallerDialog.close === "function") skillInstallerDialog.close();
  else skillInstallerDialog.removeAttribute("open");
  installSkillButton.focus();
}

async function searchRemoteSkills() {
  if (skillBusy || !skillSearchForm.reportValidity()) return;
  skillSearchState = { status: "loading", results: [], error: "" };
  setSkillInstallerStatus(text("skillSearchLoading"));
  setSkillBusy(true);
  try {
    const query = encodeURIComponent(skillQueryInput.value.trim());
    const source = encodeURIComponent(skillSourceSelect.value);
    const payload = await requestJSON(`/api/skills/search?source=${source}&q=${query}`);
    skillSearchState = { status: "ready", results: Array.isArray(payload.results) ? payload.results : [], error: "" };
    setSkillInstallerStatus("");
  } catch (error) {
    const message = error instanceof Error ? error.message : text("requestFailed");
    skillSearchState = { status: "error", results: [], error: message };
    setSkillInstallerStatus(`${text("skillSearchFailed")}: ${message}`, true);
  } finally {
    setSkillBusy(false);
  }
}

async function installRemoteSkill(result) {
  if (skillBusy || result.installed) return;
  if (!window.confirm(`${text("installConfirm")} “${result.name || result.slug}”?`)) return;
  setSkillInstallerStatus(text("installingSkill"));
  setSkillBusy(true);
  try {
    await requestJSON("/api/skills/install", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        source: result.source,
        slug: result.slug,
        owner: result.owner || "",
        version: result.version || "",
      }),
    });
    skillSearchState.results = skillSearchState.results.map((item) =>
      item.source === result.source && item.slug === result.slug && item.owner === result.owner ? { ...item, installed: true } : item
    );
    await startNewConversation(false);
    await refreshHealth();
    setSkillInstallerStatus(text("installSucceeded"));
  } catch (error) {
    setSkillInstallerStatus(error instanceof Error ? error.message : text("requestFailed"), true);
  } finally {
    setSkillBusy(false);
  }
}

function updateAPIKeyHint() {
  const current = settingsData?.current;
  const canKeepCurrent = current?.has_api_key && providerSelect.value === current.provider;
  apiKeyInput.placeholder = canKeepCurrent ? "••••••••••••" : "sk-...";
  apiKeyHint.textContent = canKeepCurrent ? text("apiKeySaved") : text("apiKeyHint");
  clearAPIKeyRow.classList.toggle("hidden", !canKeepCurrent || providerSelect.value === "demo");
  if (!canKeepCurrent) clearAPIKeyInput.checked = false;
}

function assistantIcon() {
  const image = document.createElement("img");
  image.src = "/brand.png";
  image.alt = "";
  return image;
}

function assistantLabel() {
  return runtimeModel ? `OpenKitty Light · ${runtimeModel}` : "OpenKitty Light";
}

function appendInlineMarkdown(target, value) {
  const tokenPattern = /(\*\*[^*\n]+\*\*|`[^`\n]+`|\[[^\]\n]+\]\(https?:\/\/[^\s)]+\))/g;
  let cursor = 0;
  for (const match of value.matchAll(tokenPattern)) {
    if (match.index > cursor) target.append(document.createTextNode(value.slice(cursor, match.index)));
    const token = match[0];
    if (token.startsWith("**")) {
      const strong = document.createElement("strong");
      strong.textContent = token.slice(2, -2);
      target.append(strong);
    } else if (token.startsWith("`")) {
      const code = document.createElement("code");
      code.textContent = token.slice(1, -1);
      target.append(code);
    } else {
      const linkMatch = token.match(/^\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)$/);
      if (linkMatch) {
        const link = document.createElement("a");
        link.textContent = linkMatch[1];
        link.href = linkMatch[2];
        link.target = "_blank";
        link.rel = "noreferrer noopener";
        target.append(link);
      } else {
        target.append(document.createTextNode(token));
      }
    }
    cursor = match.index + token.length;
  }
  if (cursor < value.length) target.append(document.createTextNode(value.slice(cursor)));
}

function renderAssistantContent(target, content) {
  const value = String(content || "");
  const fencePattern = /```([^\n`]*)\n([\s\S]*?)```/g;
  target.replaceChildren();
  let cursor = 0;
  for (const match of value.matchAll(fencePattern)) {
    if (match.index > cursor) appendInlineMarkdown(target, value.slice(cursor, match.index));
    const pre = document.createElement("pre");
    const code = document.createElement("code");
    const language = match[1].trim();
    if (language) code.dataset.language = language;
    code.textContent = match[2].replace(/\n$/, "");
    pre.append(code);
    target.append(pre);
    cursor = match.index + match[0].length;
  }
  if (cursor < value.length) appendInlineMarkdown(target, value.slice(cursor));
}

function addMessage(role, content, pending = false) {
  emptyState.classList.add("hidden");
  const item = document.createElement("article");
  item.className = `message ${role}${pending ? " pending" : ""}`;

  const avatar = document.createElement("div");
  avatar.className = "avatar";
  avatar.setAttribute("aria-hidden", "true");
  if (role === "user") avatar.innerHTML = userIcon;
  else avatar.append(assistantIcon());

  const bubble = document.createElement("div");
  bubble.className = "bubble";
  const author = document.createElement("span");
  author.className = "author";
  author.dataset.role = role;
  author.textContent = role === "user" ? text("you") : assistantLabel();
  const body = document.createElement("div");
  body.className = "message-content";
  if (role === "assistant" && !pending) renderAssistantContent(body, content);
  else body.textContent = content;
  bubble.append(author, body);
  item.append(avatar, bubble);
  messages.append(item);
  messages.scrollTop = messages.scrollHeight;
  return { item, body };
}

function defaultTrace(stage) {
  return text(`default${stage[0].toUpperCase()}${stage.slice(1)}`);
}

function translateTraceDetail(detail) {
  if (locale === "zh") return detail;
  const known = {
    "模型正在判断": "Model is deciding",
    "已生成回复": "Reply generated",
    "调用中": "Running",
    "查询完成": "Completed",
    "查询完成，结果已截断": "Completed; result truncated",
    "达到步骤上限，正在生成最终回复": "Step limit reached; generating final reply",
    "已生成收尾回复": "Final reply generated",
  };
  if (known[detail]) return known[detail];
  const toolRequest = detail.match(/^请求调用 (\d+) 个工具$/);
  if (toolRequest) return `Requested ${toolRequest[1]} tool(s)`;
  return detail;
}

function renderTrace(stage) {
  const step = document.querySelector(`[data-stage="${stage}"]`);
  if (!step) return;
  const event = traceState[stage];
  if (!event) {
    step.querySelector(".step-detail").textContent = defaultTrace(stage);
    return;
  }
  let detail = translateTraceDetail(event.detail || event.status);
  if (stage === "input") detail = `${text("you")}\n${event.detail || event.status}`;
  if (stage === "model") detail = `OpenKitty Light\n${detail}`;
  if (event.tool) detail = `${event.tool}\n${detail}`;
  step.querySelector(".step-detail").textContent = detail;
}

function resetTrace() {
  Object.keys(traceState).forEach((key) => delete traceState[key]);
  document.querySelectorAll(".trace-step").forEach((step) => {
    step.classList.remove("running", "done", "error", "current");
    renderTrace(step.dataset.stage);
  });
}

function updateTrace(event) {
  const step = document.querySelector(`[data-stage="${event.stage}"]`);
  if (!step) return;
  traceState[event.stage] = event;
  document.querySelectorAll(".trace-step").forEach((item) => item.classList.remove("current"));
  step.classList.remove("running", "done", "error");
  step.classList.add(event.status, "current");
  renderTrace(event.stage);
}

function applyLocale() {
  document.documentElement.lang = locale === "zh" ? "zh-CN" : "en";
  document.querySelectorAll("[data-i18n]").forEach((item) => {
    item.textContent = text(item.dataset.i18n);
  });
  document.querySelectorAll("[data-i18n-aria]").forEach((item) => {
    item.setAttribute("aria-label", text(item.dataset.i18nAria));
  });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((item) => {
    item.setAttribute("placeholder", text(item.dataset.i18nPlaceholder));
  });
  document.querySelectorAll("[data-i18n-content]").forEach((item) => {
    item.setAttribute("content", text(item.dataset.i18nContent));
  });
  document.querySelectorAll('.author[data-role="user"]').forEach((item) => {
    item.textContent = text("you");
  });
  languageToggle.textContent = locale === "zh" ? "EN" : "中文";
  languageToggle.setAttribute("aria-label", text("switchLanguage"));
  languageToggle.title = text("switchLanguage");
  connection.title = online ? connectionLabel : text("offline");
  document.querySelectorAll(".trace-step").forEach((step) => renderTrace(step.dataset.stage));
  renderProviderOptions();
  renderSkillSourceOptions();
  renderCapabilities();
  renderSkillSearchResults();
  updateProviderFields(false);
  toggleAPIKeyButton.textContent = apiKeyInput.type === "password" ? text("showSecret") : text("hideSecret");
}

function setBusy(value) {
  busy = value;
  input.disabled = value;
  sendButton.disabled = value;
  investmentStarter.disabled = value;
  newChatButton.disabled = value;
  settingsButton.disabled = value || settingsBusy;
  installSkillButton.disabled = value || skillBusy;
}

function setSettingsBusy(value) {
  settingsBusy = value;
  settingsButton.disabled = value || busy;
  settingsCloseButton.disabled = value;
  settingsCancelButton.disabled = value;
  testSettingsButton.disabled = value;
  saveSettingsButton.disabled = value;
  providerSelect.disabled = value;
  updateProviderFields(false);
}

function setSettingsStatus(message, isError = false) {
  settingsStatus.textContent = message || "";
  settingsStatus.classList.toggle("error", isError);
}

function updateProviderFields(applyPreset) {
  const preset = settingsData?.presets?.find((item) => item.id === providerSelect.value);
  if (applyPreset && preset && preset.id !== "demo" && preset.id !== "custom") {
    baseURLInput.value = preset.base_url || "";
    modelNameInput.value = preset.model_name || "";
    apiKeyInput.value = "";
    clearAPIKeyInput.checked = false;
  }
  providerFields.disabled = settingsBusy || providerSelect.value === "demo";
  updateAPIKeyHint();
}

function populateModelSettings(payload) {
  settingsData = {
    ...payload,
    current: payload.current,
    presets: mergePresets(payload.presets),
  };
  const current = settingsData.current;
  const selectedProvider = current.demo
    ? "demo"
    : (settingsData.presets.some((preset) => preset.id === current.provider) ? current.provider : "custom");
  renderProviderOptions(selectedProvider);
  baseURLInput.value = current.base_url || "";
  modelNameInput.value = current.model_name || "";
  apiKeyInput.value = "";
  apiKeyInput.type = "password";
  clearAPIKeyInput.checked = false;
  temperatureInput.value = String(current.temperature ?? 0.2);
  timeoutInput.value = String(current.timeout_seconds ?? 90);
  retriesInput.value = String(current.max_retries ?? 1);
  settingsFileName.textContent = current.settings_file || "openkitty-light-settings.local.yaml";
  const preset = settingsData.presets.find((item) => item.id === selectedProvider);
  currentModelLabel.textContent = current.demo
    ? providerLabel(settingsData.presets.find((item) => item.id === "demo") || { id: "demo", name: "Demo" })
    : `${preset ? providerLabel(preset) : current.provider} · ${current.model_name}`;
  updateProviderFields(false);
  applyLocale();
}

function collectModelSettings() {
  return {
    provider: providerSelect.value,
    demo: providerSelect.value === "demo",
    base_url: baseURLInput.value.trim(),
    model_name: modelNameInput.value.trim(),
    api_key: apiKeyInput.value.trim(),
    clear_api_key: clearAPIKeyInput.checked,
    temperature: Number(temperatureInput.value),
    timeout_seconds: Number(timeoutInput.value),
    max_retries: Number(retriesInput.value),
  };
}

async function requestJSON(url, options = {}) {
  const response = await fetch(url, options);
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(payload.error || `${text("requestFailed")}: ${response.status}`);
  }
  return payload;
}

async function loadModelSettings() {
  setSettingsStatus(text("loadingSettings"));
  try {
    const payload = await requestJSON("/api/model-settings");
    populateModelSettings(payload);
    setSettingsStatus("");
  } catch (error) {
    setSettingsStatus(`${text("settingsLoadFailed")}: ${error instanceof Error ? error.message : text("requestFailed")}`, true);
  }
}

function openModelSettings() {
  if (busy || settingsBusy) return;
  if (typeof settingsDialog.showModal === "function") settingsDialog.showModal();
  else settingsDialog.setAttribute("open", "");
  loadModelSettings().then(() => providerSelect.focus());
}

function closeModelSettings() {
  if (settingsBusy) return;
  apiKeyInput.value = "";
  apiKeyInput.type = "password";
  if (typeof settingsDialog.close === "function") settingsDialog.close();
  else settingsDialog.removeAttribute("open");
  settingsButton.focus();
}

async function testModelSettings() {
  if (settingsBusy) return;
  if (!settingsForm.reportValidity()) return;
  setSettingsBusy(true);
  setSettingsStatus(text("testingConnection"));
  try {
    await requestJSON("/api/model-settings/test", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(collectModelSettings()),
    });
    setSettingsStatus(text("connectionPassed"));
  } catch (error) {
    setSettingsStatus(error instanceof Error ? error.message : text("requestFailed"), true);
  } finally {
    setSettingsBusy(false);
  }
}

async function applyModelSettings() {
  if (settingsBusy) return;
  setSettingsBusy(true);
  setSettingsStatus(text("applyingSettings"));
  try {
    const payload = await requestJSON("/api/model-settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(collectModelSettings()),
    });
    settingsData.current = payload.current;
    populateModelSettings(settingsData);
    await startNewConversation(false);
    await refreshHealth();
    setSettingsStatus(text("settingsApplied"));
  } catch (error) {
    setSettingsStatus(error instanceof Error ? error.message : text("requestFailed"), true);
  } finally {
    apiKeyInput.value = "";
    setSettingsBusy(false);
  }
}

async function streamChat(message, target) {
  const response = await fetch("/api/chat", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ session_id: sessionID, message }),
  });
  if (!response.ok || !response.body) {
    const payload = await response.json().catch(() => ({}));
    throw new Error(payload.error || `${text("requestFailed")}: ${response.status}`);
  }

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  while (true) {
    const { value, done } = await reader.read();
    buffer += decoder.decode(value || new Uint8Array(), { stream: !done });
    const lines = buffer.split("\n");
    buffer = lines.pop() || "";
    for (const line of lines) {
      if (!line.trim()) continue;
      const event = JSON.parse(line);
      if (event.type === "session") {
        sessionID = event.session_id;
        saveSessionID();
      }
      if (event.type === "trace") updateTrace(event.trace);
      if (event.type === "reply") renderAssistantContent(target.body, event.reply);
      if (event.type === "error") throw new Error(event.error);
    }
    if (done) break;
  }
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const value = input.value.trim();
  if (!value || busy) return;

  resetTrace();
  updateTrace({ stage: "input", status: "done", detail: value });
  addMessage("user", value);
  const target = addMessage("assistant", text("processing"), true);
  input.value = "";
  input.style.height = "auto";
  setBusy(true);

  try {
    await streamChat(value, target);
    target.item.classList.remove("pending");
  } catch (error) {
    target.item.classList.remove("pending");
    target.item.classList.add("error");
    target.body.textContent = error instanceof Error ? error.message : text("requestFailed");
  } finally {
    setBusy(false);
    input.focus();
    messages.scrollTop = messages.scrollHeight;
  }
});

investmentStarter.addEventListener("click", () => {
  if (busy) return;
  input.value = text("investmentStarterPrompt");
  form.requestSubmit();
});

input.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !event.shiftKey) {
    event.preventDefault();
    form.requestSubmit();
  }
});

input.addEventListener("input", () => {
  input.style.height = "auto";
  input.style.height = `${Math.min(input.scrollHeight, 150)}px`;
});

languageToggle.addEventListener("click", () => {
  locale = locale === "zh" ? "en" : "zh";
  localStorage.setItem("openkitty-light-locale", locale);
  applyLocale();
  if (activeView === "chat") input.focus();
  else capabilitiesButton.focus();
});

async function startNewConversation(resetRemote = true) {
  if (busy) return;
  const oldSession = sessionID;
  sessionID = createSessionID();
  saveSessionID();
  messages.querySelectorAll(".message").forEach((item) => item.remove());
  emptyState.classList.remove("hidden");
  resetTrace();
  if (activeView === "chat") input.focus();
  if (resetRemote) {
    await fetch("/api/reset", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ session_id: oldSession }),
    }).catch(() => {});
  }
}

async function restoreSession() {
  const restoringSession = sessionID;
  setBusy(true);
  try {
    const payload = await requestJSON(`/api/session?session_id=${encodeURIComponent(restoringSession)}`);
    if (sessionID !== restoringSession || payload.session_id !== restoringSession) return;
    (payload.messages || []).forEach((message) => {
      if ((message.role === "user" || message.role === "assistant") && message.content) {
        addMessage(message.role, message.content);
      }
    });
  } catch (_) {
    // A missing or unreadable history must not prevent starting a new chat.
  } finally {
    setBusy(false);
  }
}

newChatButton.addEventListener("click", () => {
  setActiveView("chat");
  startNewConversation(true);
});

capabilitiesButton.addEventListener("click", () => setActiveView(activeView === "capabilities" ? "chat" : "capabilities", true));
backToChatButton.addEventListener("click", () => setActiveView("chat", true));
installSkillButton.addEventListener("click", openSkillInstaller);
skillSearchForm.addEventListener("submit", (event) => {
  event.preventDefault();
  searchRemoteSkills();
});
skillInstallerCloseButton.addEventListener("click", closeSkillInstaller);
skillInstallerDoneButton.addEventListener("click", closeSkillInstaller);

settingsButton.addEventListener("click", openModelSettings);
settingsCloseButton.addEventListener("click", closeModelSettings);
settingsCancelButton.addEventListener("click", closeModelSettings);
providerSelect.addEventListener("change", () => updateProviderFields(true));
testSettingsButton.addEventListener("click", testModelSettings);
settingsForm.addEventListener("submit", (event) => {
  event.preventDefault();
  applyModelSettings();
});

toggleAPIKeyButton.addEventListener("click", () => {
  apiKeyInput.type = apiKeyInput.type === "password" ? "text" : "password";
  toggleAPIKeyButton.textContent = apiKeyInput.type === "password" ? text("showSecret") : text("hideSecret");
  apiKeyInput.focus();
});

settingsDialog.addEventListener("cancel", (event) => {
  if (settingsBusy) {
    event.preventDefault();
    return;
  }
  apiKeyInput.value = "";
  apiKeyInput.type = "password";
});

settingsDialog.addEventListener("click", (event) => {
  if (event.target !== settingsDialog || settingsBusy) return;
  const rect = settingsDialog.getBoundingClientRect();
  const inside = event.clientX >= rect.left && event.clientX <= rect.right &&
    event.clientY >= rect.top && event.clientY <= rect.bottom;
  if (!inside) closeModelSettings();
});

skillInstallerDialog.addEventListener("cancel", (event) => {
  if (skillBusy) event.preventDefault();
});

skillInstallerDialog.addEventListener("click", (event) => {
  if (event.target !== skillInstallerDialog || skillBusy) return;
  const rect = skillInstallerDialog.getBoundingClientRect();
  const inside = event.clientX >= rect.left && event.clientX <= rect.right &&
    event.clientY >= rect.top && event.clientY <= rect.bottom;
  if (!inside) closeSkillInstaller();
});

async function refreshHealth() {
  try {
    const health = await requestJSON("/api/health");
    const skillPayload = await requestJSON("/api/skills").catch(() => null);
    online = true;
    runtimeModel = health.model || "";
    const skillDetails = {};
    if (Array.isArray(skillPayload?.skills)) {
      skillPayload.skills.forEach((skill) => {
        if (skill?.name) skillDetails[String(skill.name)] = skill;
      });
    }
    if (Array.isArray(skillPayload?.sources) && skillPayload.sources.length) {
      skillSources = skillPayload.sources;
      renderSkillSourceOptions();
    }
    capabilitiesState = {
      status: "ready",
      tools: normalizeCapabilityNames(health.tools),
      skills: normalizeCapabilityNames(health.skills),
      skillDetails,
      model: runtimeModel,
    };
    connectionLabel = `${health.mode} · ${health.model}`;
    connection.classList.remove("offline");
    connection.title = connectionLabel;
    document.querySelectorAll('.author[data-role="assistant"]').forEach((item) => {
      item.textContent = assistantLabel();
    });
    renderCapabilities();
  } catch (_) {
    online = false;
    if (capabilitiesState.status !== "ready") capabilitiesState = { status: "error", tools: [], skills: [], skillDetails: {}, model: "" };
    connection.classList.add("offline");
    connection.title = text("offline");
    renderCapabilities();
  }
}

applyLocale();
setActiveView("chat");
refreshHealth();
restoreSession().finally(() => {
  if (activeView === "chat") input.focus();
});
