const messages = document.querySelector("#messages");
const emptyState = document.querySelector("#empty-state");
const form = document.querySelector("#composer");
const input = document.querySelector("#message-input");
const sendButton = document.querySelector("#send-button");
const newChatButton = document.querySelector("#new-chat");
const languageToggle = document.querySelector("#language-toggle");
const connection = document.querySelector("#connection");

const copy = {
  zh: {
    description: "OpenKitty Light — 一个用于学习 Go Agent 运行方式的最小演示。",
    homeLabel: "OpenKitty Light 首页",
    connectionStatus: "连接状态",
    connecting: "正在连接",
    offline: "服务未连接",
    newChat: "新对话",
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
  },
  en: {
    description: "OpenKitty Light — a minimal project for learning how Go agents work.",
    homeLabel: "OpenKitty Light home",
    connectionStatus: "Connection status",
    connecting: "Connecting",
    offline: "Service disconnected",
    newChat: "New chat",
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
  },
};

let sessionID = window.crypto?.randomUUID?.() || `session-${Date.now()}`;
let busy = false;
let locale = localStorage.getItem("openkitty-light-locale") || (navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en");
let online = false;
let connectionLabel = "";
const traceState = {};

const userIcon = `<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="7" r="4"/><path d="M4.5 21v-2a7.5 7.5 0 0 1 15 0v2"/></svg>`;

function text(key) {
  return copy[locale][key];
}

function assistantIcon() {
  const image = document.createElement("img");
  image.src = "/brand.png";
  image.alt = "";
  return image;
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
  author.textContent = role === "user" ? text("you") : "OpenKitty Light";
  const body = document.createElement("div");
  body.className = "message-content";
  body.textContent = content;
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
}

function setBusy(value) {
  busy = value;
  input.disabled = value;
  sendButton.disabled = value;
  newChatButton.disabled = value;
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
      if (event.type === "session") sessionID = event.session_id;
      if (event.type === "trace") updateTrace(event.trace);
      if (event.type === "reply") target.body.textContent = event.reply;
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
  input.focus();
});

newChatButton.addEventListener("click", async () => {
  if (busy) return;
  const oldSession = sessionID;
  sessionID = window.crypto?.randomUUID?.() || `session-${Date.now()}`;
  messages.querySelectorAll(".message").forEach((item) => item.remove());
  emptyState.classList.remove("hidden");
  resetTrace();
  input.focus();
  await fetch("/api/reset", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ session_id: oldSession }),
  }).catch(() => {});
});

applyLocale();
fetch("/api/health")
  .then((response) => {
    if (!response.ok) throw new Error("offline");
    return response.json();
  })
  .then((health) => {
    online = true;
    connectionLabel = `${health.mode} · ${health.model}`;
    connection.classList.remove("offline");
    connection.title = connectionLabel;
  })
  .catch(() => {
    online = false;
    connection.classList.add("offline");
    connection.title = text("offline");
  });

input.focus();
