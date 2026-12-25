export type CertificateKind = "amount" | "course" | "masterclass" | "any_masterclass";
export type CertificateStatus = "unpaid" | "paid" | "completed";
export type BlockKey = "recipient" | "kind" | "value" | "date" | "number";

export interface BlockSettings {
  scale: number;
  x: number;
  y: number;
}

export type CertificateLayout = { version: number } & Record<BlockKey, BlockSettings>;

export interface CertificateDraft {
  kind: CertificateKind;
  value: string;
  recipient: string;
  issuedAt: string;
  status: CertificateStatus;
  fontScale: number;
  layout: CertificateLayout;
}

export interface Certificate extends CertificateDraft {
  id: number;
  number: string;
}

export interface EditorLine {
  text: string;
  font: string;
  x: number;
  y: number;
  size: number;
  width: number;
}

export interface EditorRegion {
  x: number;
  y: number;
  w: number;
  h: number;
  maxSize: number;
  font: string;
  singleLine: boolean;
}

export interface EditorBlock {
  key: BlockKey;
  region: EditorRegion;
  x: number;
  y: number;
  w: number;
  h: number;
  size: number;
  lines: EditorLine[];
  overflow: boolean;
}

export interface EditorLayout {
  blocks: EditorBlock[];
  overflow: boolean;
}

export interface EditorFont {
  ascent: number;
  descent: number;
  widths: Record<string, number>;
}

export interface EditorSpec {
  width: number;
  height: number;
  fixed: EditorLine[];
  regions: Record<BlockKey, EditorRegion>;
  fonts: Record<string, EditorFont>;
  qr: { x: number; y: number; size: number; src: string }[];
  default: CertificateLayout;
}

export const blockLabels: Record<BlockKey, string> = {
  recipient: "Получатель",
  kind: "Тип сертификата",
  value: "Название или сумма",
  date: "Дата выдачи",
  number: "Номер",
};

export const purposeLabels: Record<CertificateKind, string> = {
  amount: "на сумму",
  course: "на курс",
  masterclass: "на мастер-класс",
  any_masterclass: "на любой мастер-класс",
};

export function defaultLayout(): CertificateLayout {
  return {
    version: 1,
    recipient: { scale: 100, x: 0, y: 500 },
    kind: { scale: 100, x: 0, y: 500 },
    value: { scale: 100, x: 0, y: 500 },
    date: { scale: 100, x: 1000, y: 500 },
    number: { scale: 100, x: 0, y: 500 },
  };
}

export function dateOffset(days = 0): string {
  const d = new Date();
  d.setDate(d.getDate() + days);
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, "0"),
    String(d.getDate()).padStart(2, "0"),
  ].join("-");
}

export function newDraft(): CertificateDraft {
  return {
    kind: "amount",
    value: "",
    recipient: "",
    issuedAt: dateOffset(),
    status: "unpaid",
    fontScale: 100,
    layout: defaultLayout(),
  };
}

export function cloneDraft(draft: CertificateDraft): CertificateDraft {
  return JSON.parse(JSON.stringify(draft)) as CertificateDraft;
}

export function draftFromCertificate(cert: Certificate): CertificateDraft {
  const layout = cert.layout?.version === 1 ? cert.layout : defaultLayout();
  return cloneDraft({
    kind: cert.kind,
    value: cert.value,
    recipient: cert.recipient,
    issuedAt: cert.issuedAt.slice(0, 10),
    status: cert.status,
    fontScale: cert.fontScale || 100,
    layout,
  });
}

export function formatDate(date: string): string {
  const [year, month, day] = (date || dateOffset()).slice(0, 10).split("-").map(Number);
  const months = [
    "января",
    "февраля",
    "марта",
    "апреля",
    "мая",
    "июня",
    "июля",
    "августа",
    "сентября",
    "октября",
    "ноября",
    "декабря",
  ];
  return `${day} ${months[(month ?? 1) - 1] ?? ""} ${year}`;
}

export function wrapText(
  text: string,
  width: number,
  measure: (text: string) => number,
  singleLine: boolean,
): string[] {
  if (singleLine) return text.trim().split(/\s+/u).filter(Boolean).join(" ").split("\n");
  const lines: string[] = [];
  for (const paragraph of text.replaceAll("\r", "").split("\n")) {
    let line = "";
    for (const word of paragraph.trim().split(/\s+/u).filter(Boolean)) {
      const candidate = line ? `${line} ${word}` : word;
      if (measure(candidate) <= width) {
        line = candidate;
        continue;
      }
      if (line) {
        lines.push(line);
        line = "";
      }
      for (const char of word) {
        if (line && measure(line + char) > width) {
          lines.push(line);
          line = "";
        }
        line += char;
      }
    }
    lines.push(line);
  }
  return lines;
}

export function fitBlock(
  key: BlockKey,
  text: string,
  region: EditorRegion,
  settings: BlockSettings,
  font: EditorFont,
): EditorBlock {
  let size = Math.max(24, Math.floor((region.maxSize * settings.scale) / 100));
  const measure = (str: string) =>
    Array.from(str).reduce((sum, char) => sum + (font.widths[char] ?? 0.6), 0) * size;
  let lines: string[];
  let w: number;
  let h: number;
  let lineHeight: number;
  do {
    lines = wrapText(text, region.w, measure, region.singleLine);
    w = Math.max(0, ...lines.map(measure));
    lineHeight = (font.ascent + font.descent) * size;
    h = lines.length * lineHeight;
    if ((w <= region.w + 0.001 && h <= region.h + 0.001) || size <= 24) break;
    size--;
  } while (true);
  const x = region.x + (Math.max(0, region.w - w) * settings.x) / 1000;
  const y = region.y + (Math.max(0, region.h - h) * settings.y) / 1000;
  return {
    key,
    region,
    x,
    y,
    w,
    h,
    size,
    overflow: w > region.w + 0.001 || h > region.h + 0.001,
    lines: lines.map((line, i) => ({
      text: line,
      font: region.font,
      x,
      y: y + font.ascent * size + i * lineHeight,
      size,
      width: measure(line),
    })),
  };
}

// A synchronous mirror of the server layout gives feedback on every keystroke.
// The server supplies the geometry and widths from the actual PDF fonts.
export function previewLayout(
  spec: EditorSpec,
  draft: CertificateDraft,
  number: string,
): EditorLayout {
  const texts: Record<BlockKey, string> = {
    recipient: draft.recipient.trim() || "Имя получателя",
    kind: purposeLabels[draft.kind],
    value:
      draft.kind === "course" || draft.kind === "masterclass"
        ? `“${draft.value.trim() || "Название"}”`
        : draft.value.trim() || "Сумма",
    date: formatDate(draft.issuedAt),
    number: number || "#00000000",
  };
  const keys: BlockKey[] = ["number", "date", "kind", "value", "recipient"];
  const blocks = keys
    .filter((key) => key !== "value" || draft.kind !== "any_masterclass")
    .map((key) => {
      const region = { ...spec.regions[key] };
      if (key === "kind" && draft.kind === "any_masterclass") {
        region.h = spec.regions.value.y + spec.regions.value.h - region.y;
      }
      return fitBlock(key, texts[key], region, draft.layout[key], spec.fonts[region.font]!);
    });
  return { blocks, overflow: blocks.some((block) => block.overflow) };
}

export function moveBlock(
  block: EditorBlock,
  start: BlockSettings,
  dx: number,
  dy: number,
): BlockSettings {
  const clamp = (n: number) => Math.round(Math.max(0, Math.min(1000, n)));
  const freeX = block.region.w - block.w;
  const freeY = block.region.h - block.h;
  return {
    scale: start.scale,
    x: freeX > 0 ? clamp(start.x + (dx / freeX) * 1000) : start.x,
    y: freeY > 0 ? clamp(start.y + (dy / freeY) * 1000) : start.y,
  };
}
