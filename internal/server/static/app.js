const messages = document.querySelector("#messages");
const emptyState = document.querySelector("#empty-state");
const form = document.querySelector("#composer");
const input = document.querySelector("#message-input");
const sendButton = document.querySelector("#send-button");
const newChatButton = document.querySelector("#new-chat");
const languageToggle = document.querySelector("#language-toggle");
const connection = document.querySelector("#connection");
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
const chatTab = document.querySelector("#chat-tab");
const capabilitiesTab = document.querySelector("#capabilities-tab");
const chatView = document.querySelector("#chat-view");
const capabilitiesView = document.querySelector("#capabilities-view");
const toolsGrid = document.querySelector("#tools-grid");
const skillsGrid = document.querySelector("#skills-grid");
const toolCount = document.querySelector("#tool-count");
const skillCount = document.querySelector("#skill-count");
const capabilitiesModel = document.querySelector("#capabilities-model");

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
    emptyDescription: "试试天气、搜索、时间或精确计算。",
    inputLabel: "输入消息",
    placeholder: "问点什么，例如：杭州今天天气怎么样？",
    send: "发送",
    you: "你",
    processing: "正在处理…",
    requestFailed: "请求失败",
    switchLanguage: "Switch to English",
    settings: "模型",
    openSettings: "模型设置",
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
    emptyDescription: "Try weather, search, time, or an exact calculation.",
    inputLabel: "Message",
    placeholder: "Ask something, for example: What's the weather in Hangzhou?",
    send: "Send",
    you: "You",
    processing: "Working…",
    requestFailed: "Request failed",
    switchLanguage: "切换到中文",
    settings: "Model",
    openSettings: "Model settings",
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
let capabilitiesState = { status: "loading", tools: [], skills: [], model: "" };
let settingsData = { current: null, presets: fallbackPresets };
let settingsBusy = false;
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

function setActiveView(view, focusTab = false) {
  activeView = view === "capabilities" ? "capabilities" : "chat";
  const showCapabilities = activeView === "capabilities";
  workspace.classList.toggle("capabilities-active", showCapabilities);
  chatView.classList.toggle("hidden", showCapabilities);
  capabilitiesView.classList.toggle("hidden", !showCapabilities);
  chatTab.classList.toggle("active", !showCapabilities);
  capabilitiesTab.classList.toggle("active", showCapabilities);
  chatTab.setAttribute("aria-selected", String(!showCapabilities));
  capabilitiesTab.setAttribute("aria-selected", String(showCapabilities));
  chatTab.tabIndex = showCapabilities ? -1 : 0;
  capabilitiesTab.tabIndex = showCapabilities ? 0 : -1;
  if (focusTab) (showCapabilities ? capabilitiesTab : chatTab).focus();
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
  return group[name]?.[locale] || text(fallbackKey);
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
    container.append(card);
  });
}

function renderCapabilities() {
  const { status, tools, skills, model } = capabilitiesState;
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
  renderCapabilities();
  updateProviderFields(false);
  toggleAPIKeyButton.textContent = apiKeyInput.type === "password" ? text("showSecret") : text("hideSecret");
}

function setBusy(value) {
  busy = value;
  input.disabled = value;
  sendButton.disabled = value;
  newChatButton.disabled = value;
  settingsButton.disabled = value || settingsBusy;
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
  else capabilitiesTab.focus();
});

async function startNewConversation(resetRemote = true) {
  if (busy) return;
  const oldSession = sessionID;
  sessionID = createSessionID();
  saveSessionID();
  messages.querySelectorAll(".message").forEach((item) => item.remove());
  emptyState.classList.remove("hidden");
  resetTrace();
  input.focus();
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

chatTab.addEventListener("click", () => setActiveView("chat"));
capabilitiesTab.addEventListener("click", () => setActiveView("capabilities"));
[chatTab, capabilitiesTab].forEach((tab) => {
  tab.addEventListener("keydown", (event) => {
    if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    const targetView = event.key === "ArrowLeft" || event.key === "Home" ? "chat" : "capabilities";
    setActiveView(targetView, true);
  });
});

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

async function refreshHealth() {
  try {
    const health = await requestJSON("/api/health");
    online = true;
    runtimeModel = health.model || "";
    capabilitiesState = {
      status: "ready",
      tools: normalizeCapabilityNames(health.tools),
      skills: normalizeCapabilityNames(health.skills),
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
    if (capabilitiesState.status !== "ready") capabilitiesState = { status: "error", tools: [], skills: [], model: "" };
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
