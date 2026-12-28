const GROUP = /\B(?=(\d{3})+(?!\d))/g;
const PLACES = new Map<string, number>([
  ...["BIF", "CLP", "DJF", "GNF", "ISK", "JPY", "KMF", "KRW", "PYG", "RWF", "UGX", "UYI", "VND", "VUV", "XAF", "XOF", "XPF"].map((c): [string, number] => [c, 0]),
  ...["BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND"].map((c): [string, number] => [c, 3]),
  ["CLF", 4],
  ["UYW", 4],
]);

export function minorUnits(code: string): number {
  return PLACES.get(code.toUpperCase()) ?? 2;
}

export function rescale(minor: number, from: number, to: number): number | null {
  const out = to >= from ? minor * 10 ** (to - from) : minor / 10 ** (from - to);
  return Number.isSafeInteger(out) ? out : null;
}

export function money(minor: number, places = 2): string {
  const neg = minor < 0;
  const abs = Math.abs(Math.trunc(minor));
  const scale = 10 ** places;
  const whole = Math.trunc(abs / scale).toString().replace(GROUP, ",");
  const frac = places ? `.${(abs % scale).toString().padStart(places, "0")}` : "";
  return `${neg ? "-" : ""}${whole}${frac}`;
}

export function perCurrency(list: { currency: string; value: number }[]): string {
  return list.map((a) => `${money(a.value, minorUnits(a.currency))} ${a.currency}`).join(" · ");
}

const GROUPED = /^-?[1-9]\d{0,2}(?:(?:,\d{3})+|(?:\s\d{3})+)(?:\.\d*)?$/;
const ONE_COMMA = /^-?\d+,\d{3}$/;

export function parseMoney(text: string, places = 2): number | null {
  const t = text.trim();
  if (/[,\s]/.test(t) && (!GROUPED.test(t) || (places > 2 && ONE_COMMA.test(t)))) return null;
  const m = /^(-?)(\d*)(?:\.(\d*))?$/.exec(t.replace(/[,\s]/g, ""));
  if (!m || (!m[2] && !m[3])) return null;
  const frac = (m[3] ?? "").padEnd(places, "0");
  if (frac.length > places) return null;
  const value = Number(m[2] || "0") * 10 ** places + Number(frac || "0");
  return Number.isSafeInteger(value) ? (m[1] ? -value : value) : null;
}

export function qty(milli: number): string {
  const neg = milli < 0;
  const abs = Math.abs(Math.trunc(milli));
  const frac = (abs % 1000).toString().padStart(3, "0").replace(/0+$/, "");
  const whole = Math.trunc(abs / 1000).toString().replace(GROUP, ",");
  return `${neg ? "-" : ""}${whole}${frac ? `.${frac}` : ""}`;
}

export function parseQty(text: string): number | null {
  return parseMoney(text, 3);
}

export function qtyInput(milli: number): string {
  return qty(milli).replace(/,/g, "");
}

export function moneySample(places = 2): string {
  return places ? `1234.${"56".padEnd(places, "0")}` : "1234";
}

export function percent(basisPoints: number): string {
  return `${money(basisPoints, 2)}%`;
}

export function today(now: Date = new Date()): string {
  const p = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}`;
}

export function cancelDay(dated: string): string {
  const now = today();
  return dated > now ? dated : now;
}
