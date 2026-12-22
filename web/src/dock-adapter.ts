import type { DockAdapter, DockAgentStatus, DockChannel, DockErrorKind, DockProgram, DockState, DockTerminal, PtyKind } from './dock/adapter';
import { Dock } from './dock/dock';
import { consentFeed } from './ui/agent-bridge';
import { onAndroid } from './android';
import type { Commands } from './engine/commands';
import { assistantTab, ollamaTab, openOwnTab, termuxTab } from './ui/dock-tabs';
import { DOCK_STORE_KEY, setDockTourSeen } from './dock-tour';
import './styles/dock-tokens.css';
import './dock/dock.css';
import './styles/terminal.css';

export const DOCK_SIZES = { minHeight: 140, maxHeightShare: 0.7, defaultHeight: 280, minWidth: 360, maxWidthShare: 0.6, defaultWidth: 440, keepWidth: 480 };
const RIGHT_FROM = 900;
type Extra = 'opencode' | 'grok' | 'antigravity' | 'ollama';
const PROGRAMS: ReadonlyArray<DockProgram | Extra> = ['claude', 'codex', 'opencode', 'grok', 'cursor', 'antigravity', 'ollama'];
const KINDS: ReadonlyArray<PtyKind | Extra> = ['shell', 'claude', 'codex', 'opencode', 'grok', 'cursor', 'antigravity', 'ollama', 'agent'];
const BUILTIN: ReadonlyArray<Exclude<PtyKind, 'agent'> | Extra> = ['shell', 'claude', 'codex', 'opencode', 'grok', 'cursor', 'antigravity', 'ollama'];
const WORDS = { app: 'FormLedger', noun: 'books', start: './formledger' };
const isMac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);

export interface DockControl { toggle(): void; open(): void; close(): void; install(kind: string): void; guide(): void }

export class DockError extends Error {
  constructor(message: string, readonly status: number, readonly code: string) { super(message); }
}

async function call<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const init: RequestInit = body === undefined ? { method, credentials: 'same-origin' } : { method, credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const r = await fetch(path, init);
  if (!r.ok) {
    const said = (await r.json().catch(() => ({}))) as { error?: { code?: unknown; message?: unknown } };
    const code = typeof said.error?.code === 'string' ? said.error.code : '';
    throw new DockError(typeof said.error?.message === 'string' ? said.error.message : r.statusText, r.status, code);
  }
  return r.json() as Promise<T>;
}

export function reserveDock(): void {
  const html = document.documentElement;
  let s: Partial<DockState> = {};
  try {
    const raw = localStorage.getItem(DOCK_STORE_KEY);
    const own: unknown = raw ? JSON.parse(raw) : null;
    s = own && typeof own === 'object' ? own as Partial<DockState> : {};
  } catch { s = {}; }
  const z = DOCK_SIZES;
  const maxW = Math.min(window.innerWidth * z.maxWidthShare, window.innerWidth - z.keepWidth);
  const h = Math.round(Math.max(z.minHeight, Math.min(window.innerHeight * z.maxHeightShare, typeof s.h === 'number' ? s.h : z.defaultHeight)));
  const w = Math.round(Math.max(z.minWidth, Math.min(maxW, typeof s.w === 'number' ? s.w : z.defaultWidth)));
  const right = s.side === 'right' && window.innerWidth >= RIGHT_FROM && maxW >= z.minWidth;
  const want: Array<[string, string]> = [['data-ft-dock', s.open === true ? 'open' : 'closed'], ['data-ft-dock-side', right ? 'right' : 'bottom'], ['data-ft-dock-h', String(h)], ['data-ft-dock-w', String(w)]];
  for (const [name, value] of want) if (html.getAttribute(name) !== value) html.setAttribute(name, value);
  const sizes: Array<[string, string]> = [['--ft-dock-size', `${h}px`], ['--ft-dock-wsize', `${w}px`]];
  for (const [name, value] of sizes) if (html.style.getPropertyValue(name) !== value) html.style.setProperty(name, value);
}

function socketChannel(socket: WebSocket): DockChannel {
  let data = (_chunk: string | Uint8Array): void => undefined;
  let exit = (): void => undefined;
  let closed = (): void => undefined;
  socket.binaryType = 'arraybuffer';
  socket.addEventListener('message', (msg) => {
    if (typeof msg.data === 'string') { data(msg.data); return; }
    try { if ((JSON.parse(new TextDecoder().decode(msg.data as ArrayBuffer)) as { type?: string }).type === 'exit') exit(); } catch { return; }
  });
  socket.addEventListener('close', () => closed());
  const send = (frame: string): void => {
    if (socket.readyState === WebSocket.OPEN) socket.send(frame);
    else if (socket.readyState === WebSocket.CONNECTING) socket.addEventListener('open', () => socket.send(frame), { once: true });
  };
  return {
    send: (chunk) => send(JSON.stringify({ type: 'input', data: chunk })),
    resize: (cols, rows) => send(JSON.stringify({ type: 'resize', cols, rows })),
    onData: (handler) => { data = handler; },
    onExit: (handler) => { exit = handler; },
    onClose: (handler) => { closed = handler; },
    close: () => socket.close(),
  };
}

interface EngineTerminal { id: string; title: string; kind?: string; alive?: boolean; cwd?: string }
interface EngineProgram { installed?: unknown; version?: unknown; install?: unknown; signedIn?: unknown; said?: unknown }
const text = (v: unknown): string => (typeof v === 'string' ? v : '');
const record = (x: EngineTerminal): DockTerminal<Extra> => ({ id: x.id, title: x.title, alive: x.alive !== false, kind: KINDS.find((k) => k === x.kind) ?? 'shell', ...(x.cwd ? { tip: x.cwd } : {}) });
const tid = (id: string): string => `/api/terminal/${encodeURIComponent(id)}`;

function errorKind(err: unknown): DockErrorKind | null {
  if (err instanceof TypeError) return 'unreachable';
  if (!(err instanceof DockError)) return null;
  if (err.status === 401 || err.status === 403) return 'refused';
  if (err.status === 409 && err.code === 'program_missing') return 'notInstalled';
  if ((err.status === 404 && err.code === 'not_found' && err.message === 'no such endpoint') || err.status === 405) return 'oldEngine';
  if (err.status === 429) return 'busy';
  return err.status === 502 || err.status === 503 || err.status === 504 ? 'unreachable' : null;
}

export function formledgerDock(commands: Commands, openSettings: () => void): DockAdapter<Extra> {
  const android = onAndroid();
  const own = [assistantTab({ commands, openSettings }), ...(android ? [ollamaTab(openSettings), termuxTab()] : [])];
  return {
    words: { ...WORDS, example: 'list the unpaid sales invoices from last month', lead: 'Open a shell or an agent program beside your books.' },
    strings: {
      empty: 'No terminal is open. Start a shell with the plus button or Claude Code with the agent button.',
      tourClose: 'Skip',
      tourPanelBody:'This panel holds terminals and AI agent programs that can work beside your {noun}. It stays out of the way until you open it.',
      tourChatBody: 'Type what you want in this line, for example "{example}", and press Enter. Claude Code opens in a tab and starts on it.',
      tourInstalledBody: 'Claude Code is installed. The robot button here opens it; the first time, it may ask you to sign in. Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama each get a button of their own here when they are on this computer.',
      tourReadyBody: 'Claude Code is installed and signed in. The robot button here opens it when you want it to take on a bigger job. Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama each get a button of their own here when they are on this computer.',
    },
    placement: {
      mode: 'own',
      storage: { key: DOCK_STORE_KEY },
      sizes: DOCK_SIZES,
      canDockRight: () => window.innerWidth >= RIGHT_FROM,
    },
    firstRun: () => {
      if (document.querySelector('dialog[open], [aria-modal="true"]:not([hidden])')) return false;
      setDockTourSeen(true);
      return true;
    },
    chordLabel: () => `${isMac ? 'Cmd' : 'Ctrl'}+J`,
    passKey: (e) => (isMac ? e.metaKey && !e.ctrlKey && (e.code === 'KeyP' || e.key === ',' || e.key === '\\') : e.ctrlKey && !e.metaKey && ((e.shiftKey && e.code === 'KeyP') || e.key === ',')),
    tabs: () => ({ builtin: android ? [] : [...BUILTIN], own }),
    classes: { iconButton: 'icon-btn', button: 'btn', primaryButton: 'btn--primary', input: 'input', select: 'input', note: 'field__hint' },
    t: (_key, english) => english,
    onTheme: (handler) => { document.addEventListener('formledger:theme', handler); },
    errors: { message: (err) => (err instanceof DockError ? err.message : null), kind: errorKind },
    consent: consentFeed,
    terminal: {
      list: async () => (await call<{ terminals: EngineTerminal[] }>('/api/terminal')).terminals.map(record),
      open: async (kind, o) => {
        const size = { cols: o.cols, rows: o.rows };
        if (kind === 'shell') return record(await call<EngineTerminal>('/api/terminal', 'POST', size));
        if (kind === 'claude') return record(await call<EngineTerminal>('/api/terminal/claude', 'POST', { ...size, ...(o.prompt ? { prompt: o.prompt } : {}), ...(o.resume ? { resume: o.resume } : {}) }));
        return record(await call<EngineTerminal>('/api/terminal/agent', 'POST', { kind, ...size }));
      },
      restart: async (id) => { await call<EngineTerminal>(`${tid(id)}/restart`, 'POST', {}); },
      close: async (id) => { await call<{ ok: boolean }>(tid(id), 'DELETE'); },
      channel: (id) => {
        const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
        return socketChannel(new WebSocket(`${proto}//${location.host}${tid(id)}/stream`));
      },
    },
    agentStatus: async () => {
      let said: Partial<Record<DockProgram | Extra, EngineProgram>>;
      try { said = await call('/api/agent/status'); } catch { return null; }
      const out: DockAgentStatus<Extra> = {};
      for (const kind of PROGRAMS) {
        const s = said[kind];
        if (s) out[kind] = { installed: s.installed === true, version: text(s.version) || null, install: text(s.install), signedIn: typeof s.signedIn === 'boolean' ? s.signedIn : null, ...(s.installed !== true && text(s.said) ? { note: text(s.said) } : {}) };
      }
      return out;
    },
    install: async (kind, o) => record(await call<EngineTerminal>('/api/terminal/install', 'POST', { kind, cols: o.cols, rows: o.rows })),
  };
}

let sheetsAdopted = false;

function adoptScriptStyles(): void {
  if (sheetsAdopted) return;
  sheetsAdopted = true;
  const doc = document;
  const make = doc.createElement.bind(doc) as (tag: string, options?: ElementCreationOptions) => HTMLElement;
  const shim = (tag: string, options?: ElementCreationOptions): HTMLElement => {
    if (tag.toLowerCase() !== 'style') return make(tag, options);
    const holder = make('template');
    const sheet = new CSSStyleSheet();
    let css = '';
    const drop = holder.remove.bind(holder);
    Object.defineProperty(holder, 'textContent', {
      configurable: true,
      get: () => css,
      set: (value: unknown) => {
        css = value == null ? '' : String(value);
        sheet.replaceSync(css);
        if (!doc.adoptedStyleSheets.includes(sheet)) doc.adoptedStyleSheets = [...doc.adoptedStyleSheets, sheet];
      },
    });
    holder.remove = () => {
      doc.adoptedStyleSheets = doc.adoptedStyleSheets.filter((s) => s !== sheet);
      drop();
    };
    return holder;
  };
  doc.createElement = shim as typeof doc.createElement;
}

export function openAssistant(): void {
  document.dispatchEvent(new CustomEvent('formledger:assistant'));
}

export function mountDock(host: HTMLElement, commands: Commands, openSettings: () => void): DockControl {
  adoptScriptStyles();
  reserveDock();
  const dock = new Dock(formledgerDock(commands, openSettings));
  document.addEventListener('formledger:assistant', () => {
    if (!dock.isOpen()) dock.toggle(true);
    openOwnTab('assistant');
  });
  const tell = (): void => { document.dispatchEvent(new CustomEvent('formledger:dock', { detail: { open: dock.isOpen() } })); };
  dock.onChange = tell;
  dock.mount(host);
  queueMicrotask(tell);
  return {
    toggle: () => dock.toggle(),
    open: () => { if (!dock.isOpen()) dock.toggle(true); },
    close: () => { if (dock.isOpen()) dock.toggle(false); },
    install: (kind) => { void dock.install(kind); },
    guide: () => { void dock.guide(); },
  };
}
