const PATHS = {
  logo: '<rect x="5.5" y="4.5" width="13" height="15" rx="2"/><path d="M9 4.5v15M11.5 9h4.5M11.5 12h4.5M11.5 15h3"/>',
  home: '<path d="M4.5 10.25 12 4l7.5 6.25V19a1.5 1.5 0 0 1-1.5 1.5h-3.75v-5.75h-4.5v5.75H6A1.5 1.5 0 0 1 4.5 19Z"/>',
  lock: '<rect x="5" y="10.5" width="14" height="10" rx="2"/><path d="M8.5 10.5V7.5a3.5 3.5 0 0 1 7 0v3"/>',
  user: '<circle cx="12" cy="8.5" r="3.75"/><path d="M5 20c.8-3.6 3.6-5.5 7-5.5s6.2 1.9 7 5.5"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2.2M12 19.3v2.2M2.5 12h2.2M19.3 12h2.2M5.3 5.3l1.6 1.6M17.1 17.1l1.6 1.6M5.3 18.7l1.6-1.6M17.1 6.9l1.6-1.6"/>',
  moon: '<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z"/>',
  monitor: '<rect x="3.5" y="5" width="17" height="11.5" rx="1.8"/><path d="M9 20h6M12 16.5V20"/>',
  chevron: '<path d="M7.41 8.59L12 13.17l4.59-4.58L18 10l-6 6-6-6 1.41-1.41z" fill="currentColor" stroke="none"/>',
  more: '<circle cx="5.5" cy="12" r="1.7" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.7" fill="currentColor" stroke="none"/><circle cx="18.5" cy="12" r="1.7" fill="currentColor" stroke="none"/>',
  logout: '<path d="M14 4.5H7a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h7"/><path d="M10 12h10.5M17 8.5l3.5 3.5-3.5 3.5"/>',
  eye: '<path d="M12 4.5C7 4.5 2.73 7.61 1 12c1.73 4.39 6 7.5 11 7.5s9.27-3.11 11-7.5c-1.73-4.39-6-7.5-11-7.5zM12 17c-2.76 0-5-2.24-5-5s2.24-5 5-5 5 2.24 5 5-2.24 5-5 5zm0-8c-1.66 0-3 1.34-3 3s1.34 3 3 3 3-1.34 3-3-1.34-3-3-3z" fill="currentColor" stroke="none"/>',
  eyeOff: '<path d="M12 7c2.76 0 5 2.24 5 5 0 .65-.13 1.26-.36 1.83l2.92 2.92c1.51-1.26 2.7-2.89 3.43-4.75-1.73-4.39-6-7.5-11-7.5-1.4 0-2.74.25-3.98.7l2.16 2.16C10.74 7.13 11.35 7 12 7zM2 4.27l2.28 2.28.46.46C3.08 8.3 1.78 10.02 1 12c1.73 4.39 6 7.5 11 7.5 1.55 0 3.030-.3 4.38-.84l.42.42L19.73 22 21 20.73 3.27 3 2 4.27zM7.53 9.8l1.55 1.55c-.05.21-.08.43-.08.65 0 1.66 1.34 3 3 3 .22 0 .44-.03.65-.08l1.55 1.55c-.67.33-1.41.53-2.2.53-2.76 0-5-2.240-5-5 0-.79.2-1.53.53-2.2zm4.31-.78l3.15 3.15.02-.16c0-1.66-1.34-3-3-3l-.17.01z" fill="currentColor" stroke="none"/>',
  back: '<path d="M19 12H5M10.5 6.5 5 12l5.5 5.5"/>',
  forward: '<path d="M5 12h14M13.5 6.5 19 12l-5.5 5.5"/>',
  quote: '<path d="M6 4.5h12a2 2 0 0 1 2 2v7.5a2 2 0 0 1-2 2h-6l-4.5 4v-4H6a2 2 0 0 1-2-2V6.5a2 2 0 0 1 2-2Z"/><path d="M8 8.75h8M8 12h5"/>',
  clipboardCheck: '<rect x="5" y="4.5" width="14" height="16" rx="2"/><path d="M9.5 4.5v-1h5v1M8.75 13l2.25 2.25 4.25-4.5"/>',
  document: '<path d="M7 3.5h7l4.5 4.5v11.5a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1v-15a1 1 0 0 1 1-1Z"/><path d="M14 3.5V8h4.5M9 12.5h6M9 16h4"/>',
  trayIn: '<path d="M12 4v10M8 10.5l4 4 4-4M5 15v3.5h14V15"/>',
  clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.25V12l3 2"/>',
  clipboardList: '<rect x="5" y="4.5" width="14" height="16" rx="2"/><path d="M9.5 4.5v-1h5v1M8.75 11h6.5M8.75 14.5h6.5M8.75 18h3.5"/>',
  receipt: '<path d="M6.5 3.5h11v17l-2.75-1.75L12 20.5l-2.75-1.75L6.5 20.5Z"/><path d="M9.5 8h5M9.5 11.5h5M9.5 15h3"/>',
  trayOut: '<path d="M12 14V4M8 7.5l4-4 4 4M5 15v3.5h14V15"/>',
  box: '<path d="M4.5 8 12 4l7.5 4v8.5L12 20.5l-7.5-4Z"/><path d="M4.5 8 12 12l7.5-4M12 12v8.5"/>',
  truck: '<path d="M3.5 6.5h10v9h-10ZM13.5 9.5h4l3 3.25v2.75h-7"/><circle cx="7.5" cy="17.5" r="1.75"/><circle cx="16.5" cy="17.5" r="1.75"/>',
  layers: '<path d="M12 4 3.5 8.5 12 13l8.5-4.5Z"/><path d="M3.5 12.5 12 17l8.5-4.5M3.5 16.5 12 21l8.5-4.5"/>',
  scales: '<path d="M12 4v16M7 20.5h10M5 7.5h14M5 7.5l-2.5 6a2.5 2.5 0 0 0 5 0ZM19 7.5l-2.5 6a2.5 2.5 0 0 0 5 0Z"/>',
  table: '<rect x="4" y="4" width="16" height="16" rx="2"/><path d="M4 9.5h16M4 14.5h16M10 9.5v10.5"/>',
  trend: '<path d="M4 4.5V20h16"/><path d="m7.5 15 3.5-4.25 3 2.5 4.5-6M15.5 7.5h3v3"/>',
  bars: '<path d="M5 20V9.5h5V20M14 20V4.5h5V20M3.5 20.5h17"/>',
  building: '<path d="M5.5 20.5V4.5h9v16M14.5 9.5h4v11M8.5 8h3M8.5 11.75h3M8.5 15.5h3M3.5 20.5h17"/>',
  tag: '<path d="M4.5 4.5H12l8 8-7.5 7.5-8-8Z"/><circle cx="8.5" cy="8.5" r="1.25"/>',
  percent: '<path d="M18.5 5.5 5.5 18.5"/><circle cx="7.5" cy="7.5" r="2.25"/><circle cx="16.5" cy="16.5" r="2.25"/>',
  warehouse: '<path d="M3.5 9.5 12 4.5l8.5 5v11h-17Z"/><path d="M8 20.5v-6h8v6M8 17.5h8"/>',
  tree: '<path d="M9.5 3.5h5v4h-5ZM12 7.5v4M6 14.5v-3h12v3M3.5 14.5h5v4h-5ZM15.5 14.5h5v4h-5Z"/>',
  calendar: '<rect x="4.5" y="5.5" width="15" height="14.5" rx="2"/><path d="M4.5 10h15M8.5 3.5v4M15.5 3.5v4"/>',
  close: '<path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z" fill="currentColor" stroke="none"/>',
  info: '<path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-6h2v6zm0-8h-2V7h2v2z" fill="currentColor" stroke="none"/>',
  success: '<path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z" fill="currentColor" stroke="none"/>',
  warning: '<path d="M1 21h22L12 2 1 21zm12-3h-2v-2h2v2zm0-4h-2v-4h2v4z" fill="currentColor" stroke="none"/>',
  danger: '<path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-2h2v2zm0-4h-2V7h2v6z" fill="currentColor" stroke="none"/>',
  search: '<circle cx="10.5" cy="10.5" r="6"/><path d="m15 15 5 5"/>',
  dashboard: '<rect x="4" y="4" width="7" height="9" rx="1.5"/><rect x="13" y="4" width="7" height="5" rx="1.5"/><rect x="4" y="15" width="7" height="5" rx="1.5"/><rect x="13" y="11" width="7" height="9" rx="1.5"/>',
  report: '<path d="M7 3.5h10a1.5 1.5 0 0 1 1.5 1.5v14a1.5 1.5 0 0 1-1.5 1.5H7A1.5 1.5 0 0 1 5.5 19V5A1.5 1.5 0 0 1 7 3.5Z"/><path d="M9 16.5v-3M12 16.5v-6M15 16.5v-4.5"/>',
  settings: '<path fill="currentColor" stroke="none" d="M19.14 12.94c.04-.31.06-.63.06-.94 0-.31-.02-.63-.06-.94l2.03-1.58c.18-.14.23-.41.12-.61l-1.92-3.32c-.12-.22-.37-.29-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54c-.04-.24-.24-.41-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.04.31-.06.63-.06.94s.02.63.06.94l-2.03 1.58c-.18.14-.23.41-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z"/>',
  template: '<rect x="4" y="4" width="16" height="16" rx="2"/><path d="M4 9h16M9 9v11"/>',
} as const;

export type IconName = keyof typeof PATHS;

export const ICON_NAMES = Object.keys(PATHS) as IconName[];

export function isIconName(name: string): name is IconName {
  return Object.hasOwn(PATHS, name);
}

export function iconSvg(name: IconName, extraClass = ""): string {
  const cls = extraClass ? `icon ${extraClass}` : "icon";
  return (
    `<svg class="${cls}" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" ` +
    `stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">` +
    `${PATHS[name]}</svg>`
  );
}

const cache = new Map<string, SVGSVGElement>();

export function iconNode(name: IconName, extraClass = ""): SVGSVGElement {
  const key = `${name}|${extraClass}`;
  let proto = cache.get(key);
  if (!proto) {
    const tpl = document.createElement("template");
    tpl.innerHTML = iconSvg(name, extraClass);
    proto = tpl.content.firstElementChild as SVGSVGElement;
    cache.set(key, proto);
  }
  return proto.cloneNode(true) as SVGSVGElement;
}
