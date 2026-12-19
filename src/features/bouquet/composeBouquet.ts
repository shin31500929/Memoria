/** 花束画像の大きさ（ダウンロードする画像の解像度）。 */
export const BOUQUET_WIDTH = 1200;
export const BOUQUET_HEIGHT = 1500;

const FLOWER_COLORS = ["#efb8bd", "#f4d79e", "#d9c3ea", "#f3c0a4", "#f7d3e0"];
const LEAF_COLORS = ["#8fa77a", "#7d9668", "#a3b88c"];
const PAPER = "#eadcc4";
const PAPER_SHADE = "#dccaa9";
const RIBBON = "#b0855c";

export type Flower = { x: number; y: number; r: number; index: number };

export type BouquetOptions = {
  title: string;
  photoCount: number;
};

/** 写真を読み込む。同一オリジンの署名付きURLのため、canvasが汚染されずに書き出せる。 */
export function loadImage(url: string): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    const img = new Image();
    img.decoding = "async";
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null);
    img.src = url;
  });
}

/** 写真を並べる楕円。包み紙の口（左右 ±520）に合わせ、下側は手前の紙の上端（y≒880〜920）まで詰める。 */
const CLUSTER = { cy: 615, rx: 470, ry: 335 };

/** マス目の間隔に対する写真の直径の割合。1より大きいので隣どうしが少し重なり、すき間ができない。 */
const PHOTO_FILL = 1.16;

type Cell = { x: number; y: number };

/** 楕円の中に、間隔 s の六角形のマス目を敷く（マスの円が楕円から大きくはみ出さないものだけ）。 */
function hexCells(s: number): Cell[] {
  const { cy, rx, ry } = CLUSTER;
  const cx = BOUQUET_WIDTH / 2;
  const r = s / 2;
  const cells: Cell[] = [];
  const rowH = (s * Math.sqrt(3)) / 2;
  const rows = Math.floor(ry / rowH) + 1;
  for (let j = -rows; j <= rows; j++) {
    const y = j * rowH;
    const offset = Math.abs(j) % 2 === 1 ? s / 2 : 0;
    const cols = Math.floor(rx / s) + 2;
    for (let i = -cols; i <= cols; i++) {
      const x = i * s + offset;
      if ((x / (rx - r * 0.45)) ** 2 + (y / (ry - r * 0.45)) ** 2 <= 1) {
        cells.push({ x: cx + x, y: cy + y });
      }
    }
  }
  return cells;
}

/** 花束に一度に表示する写真の数（マスの数）。写真がこれより少ないうちは、空いたマスに花が咲いている。 */
export const BOUQUET_SLOTS = 60;
/** 1プロジェクトに追加できる写真の上限（バックエンドと同じ値）。60枚を超えた写真は順番待ちになる。 */
export const MAX_BOUQUET_UPLOADS = 300;

let slotCache: Flower[] | null = null;

/**
 * 花束の60個のマス。六角形のマス目のうち中心に近い順に並べ、index をマスの番号とする。
 * 写真はマス番号の小さい順（中心から）に入っていく。
 */
export function bouquetSlots(): Flower[] {
  if (slotCache) return slotCache;
  let s = 300;
  let cells = hexCells(s);
  while (cells.length < BOUQUET_SLOTS && s > 20) {
    s *= 0.97;
    cells = hexCells(s);
  }
  const { cy, rx, ry } = CLUSTER;
  const cx = BOUQUET_WIDTH / 2;
  const dist = (c: Cell) => ((c.x - cx) / rx) ** 2 + ((c.y - cy) / ry) ** 2;
  cells.sort((a, b) => dist(a) - dist(b));
  const r = (s / 2) * PHOTO_FILL;
  slotCache = cells.slice(0, BOUQUET_SLOTS).map((c, index) => ({ x: c.x, y: c.y, r, index }));
  return slotCache;
}

/** count 枚の写真を中心のマスから置いたときの、写真のマス（flowers）と花のマス（fillers）。 */
export function layoutBouquet(count: number): { flowers: Flower[]; fillers: Flower[] } {
  const slots = bouquetSlots();
  const n = Math.min(Math.max(count, 0), BOUQUET_SLOTS);
  // 奥（上）から手前（下）へ描画する。
  const flowers = slots.slice(0, n).sort((a, b) => a.y - b.y);
  return { flowers, fillers: slots.slice(n) };
}

/** 写真の配置だけを返す。 */
export function layoutFlowers(count: number): Flower[] {
  return layoutBouquet(count).flowers;
}

const BIND = { x: BOUQUET_WIDTH / 2, y: 1060 };

function drawBackground(ctx: CanvasRenderingContext2D) {
  const g = ctx.createLinearGradient(0, 0, 0, BOUQUET_HEIGHT);
  g.addColorStop(0, "#fbf8f2");
  g.addColorStop(1, "#f3ece0");
  ctx.fillStyle = g;
  ctx.fillRect(0, 0, BOUQUET_WIDTH, BOUQUET_HEIGHT);
}

function drawBackPaper(ctx: CanvasRenderingContext2D) {
  ctx.save();
  ctx.fillStyle = PAPER_SHADE;
  ctx.beginPath();
  ctx.moveTo(BIND.x - 70, 1390);
  ctx.lineTo(BIND.x - 520, 640);
  ctx.quadraticCurveTo(BIND.x, 470, BIND.x + 520, 640);
  ctx.lineTo(BIND.x + 70, 1390);
  ctx.closePath();
  ctx.fill();
  ctx.restore();
}

function drawStems(ctx: CanvasRenderingContext2D, flowers: Flower[]) {
  ctx.save();
  ctx.lineCap = "round";
  for (const f of flowers) {
    ctx.strokeStyle = LEAF_COLORS[f.index % LEAF_COLORS.length];
    ctx.lineWidth = Math.max(5, f.r * 0.09);
    ctx.beginPath();
    ctx.moveTo(f.x, f.y);
    ctx.quadraticCurveTo((f.x + BIND.x) / 2, (f.y + BIND.y) / 2 + 40, BIND.x + (f.x - BIND.x) * 0.06, BIND.y);
    ctx.lineTo(BIND.x + (f.x - BIND.x) * 0.16, 1420);
    ctx.stroke();
  }
  ctx.restore();
}


/**
 * 花束の最後列：写真のまとまりの外周に沿って、花と葉を2重に並べる。
 * 写真より先に描くので、写真のすき間や外側から花がのぞく形になる。
 */
function drawRimFlowers(ctx: CanvasRenderingContext2D, flowers: Flower[]) {
  if (flowers.length === 0) return;
  const cx = BOUQUET_WIDTH / 2;
  const cy = CLUSTER.cy;
  // 最後列の内側：写真の外周のすき間を埋める、大きめの花を一周。
  for (let i = 0; i < 44; i++) {
    const a = (i / 44) * Math.PI * 2;
    const x = cx + Math.cos(a) * (CLUSTER.rx - 42);
    const y = cy + Math.sin(a) * (CLUSTER.ry - 42);
    drawSmallFlower(ctx, x, y, 30 + ((i * 5) % 3) * 5, i + 3);
  }
  // 最後列の外側：楕円の縁に沿って、外向きの葉と小花を並べる。
  const rx = CLUSTER.rx - 6;
  const ry = CLUSTER.ry - 6;
  const count = 34;
  // 下側は包み紙に隠れるので、左右の口の高さより上の範囲だけに置く。
  const start = Math.PI * 0.92;
  const end = Math.PI * 2.08;
  for (let i = 0; i <= count; i++) {
    const a = start + ((end - start) * i) / count;
    const x = cx + Math.cos(a) * rx;
    const y = cy + Math.sin(a) * ry;
    const size = 20 + ((i * 7) % 4) * 4;

    // 外向きの葉。
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(a + Math.PI / 2 + (i % 2 ? 0.35 : -0.35));
    ctx.fillStyle = LEAF_COLORS[i % LEAF_COLORS.length];
    ctx.beginPath();
    ctx.ellipse(0, -size * 1.1, size * 0.32, size * 0.8, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();

    drawSmallFlower(ctx, x, y, size, i);
  }
}

/** 5枚の花びらの小花。 */
function drawSmallFlower(ctx: CanvasRenderingContext2D, x: number, y: number, size: number, i: number) {
  ctx.save();
  ctx.translate(x, y);
  ctx.rotate(i * 0.9);
  ctx.fillStyle = FLOWER_COLORS[i % FLOWER_COLORS.length];
  for (let j = 0; j < 5; j++) {
    ctx.rotate((Math.PI * 2) / 5);
    ctx.beginPath();
    ctx.ellipse(0, -size * 0.62, size * 0.42, size * 0.55, 0, 0, Math.PI * 2);
    ctx.fill();
  }
  ctx.fillStyle = "#e9c46f";
  ctx.beginPath();
  ctx.arc(0, 0, size * 0.28, 0, Math.PI * 2);
  ctx.fill();
  ctx.restore();
}

/** 写真がまだ置かれていないマスに、マスいっぱいの花を咲かせる。 */
function drawFlowerBed(ctx: CanvasRenderingContext2D, fillers: Flower[]) {
  for (const f of fillers) {
    // 花のうしろの葉。
    ctx.save();
    ctx.translate(f.x, f.y);
    ctx.rotate(f.index * 2.1);
    ctx.fillStyle = LEAF_COLORS[f.index % LEAF_COLORS.length];
    for (const dir of [-1, 1]) {
      ctx.beginPath();
      ctx.ellipse(dir * f.r * 0.55, f.r * 0.45, f.r * 0.22, f.r * 0.5, dir * 0.8, 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.restore();
    drawSmallFlower(ctx, f.x, f.y, f.r * 0.95, f.index);
  }
}

function drawPhoto(ctx: CanvasRenderingContext2D, f: Flower, img: HTMLImageElement | null) {
  const inner = f.r * 0.92;
  ctx.save();
  ctx.beginPath();
  ctx.arc(f.x, f.y, inner, 0, Math.PI * 2);
  ctx.closePath();
  ctx.fillStyle = "#fffaf2";
  ctx.fill();
  ctx.clip();
  if (img) {
    // 写真を円の中に「カバー」で切り抜く。
    const scale = Math.max((inner * 2) / img.naturalWidth, (inner * 2) / img.naturalHeight);
    const w = img.naturalWidth * scale;
    const h = img.naturalHeight * scale;
    ctx.drawImage(img, f.x - w / 2, f.y - h / 2, w, h);
  } else {
    ctx.fillStyle = "#e8d9bf";
    ctx.beginPath();
    ctx.arc(f.x, f.y, inner * 0.35, 0, Math.PI * 2);
    ctx.fill();
  }
  ctx.restore();

  ctx.save();
  ctx.strokeStyle = "#fffdf8";
  ctx.lineWidth = Math.max(3, f.r * 0.06);
  ctx.beginPath();
  ctx.arc(f.x, f.y, inner, 0, Math.PI * 2);
  ctx.stroke();
  ctx.restore();
}

function drawFrontPaper(ctx: CanvasRenderingContext2D) {
  ctx.save();
  ctx.shadowColor = "rgba(90, 70, 50, 0.25)";
  ctx.shadowBlur = 24;
  ctx.fillStyle = PAPER;
  ctx.beginPath();
  ctx.moveTo(BIND.x - 360, 880);
  ctx.quadraticCurveTo(BIND.x, 960, BIND.x + 360, 880);
  ctx.lineTo(BIND.x + 80, 1400);
  ctx.quadraticCurveTo(BIND.x, 1420, BIND.x - 80, 1400);
  ctx.closePath();
  ctx.fill();
  ctx.restore();

  // 紙の折り目。
  ctx.save();
  ctx.strokeStyle = PAPER_SHADE;
  ctx.lineWidth = 3;
  for (const dx of [-170, 0, 170]) {
    ctx.beginPath();
    ctx.moveTo(BIND.x + dx, 925 + Math.abs(dx) * -0.12);
    ctx.lineTo(BIND.x + dx * 0.2, 1390);
    ctx.stroke();
  }
  ctx.restore();
}

function drawRibbon(ctx: CanvasRenderingContext2D) {
  const y = 1110;
  ctx.save();
  ctx.fillStyle = RIBBON;
  ctx.strokeStyle = RIBBON;
  ctx.lineWidth = 16;
  ctx.lineCap = "round";
  // 結び目の左右の輪。
  for (const dir of [-1, 1]) {
    ctx.beginPath();
    ctx.moveTo(BIND.x, y);
    ctx.bezierCurveTo(BIND.x + dir * 150, y - 120, BIND.x + dir * 190, y + 40, BIND.x, y);
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(BIND.x, y);
    ctx.quadraticCurveTo(BIND.x + dir * 50, y + 90, BIND.x + dir * 90, y + 190);
    ctx.stroke();
  }
  ctx.beginPath();
  ctx.ellipse(BIND.x, y, 26, 22, 0, 0, Math.PI * 2);
  ctx.fill();
  ctx.restore();
}

function drawCaption(ctx: CanvasRenderingContext2D, options: BouquetOptions) {
  ctx.save();
  ctx.textAlign = "center";
  ctx.fillStyle = "#a18462";
  ctx.font = "600 26px Arial, sans-serif";
  ctx.letterSpacing = "6px";
  ctx.fillText("A BOUQUET OF MEMORIES", BOUQUET_WIDTH / 2, 90);
  ctx.letterSpacing = "0px";
  ctx.fillStyle = "#44382d";
  ctx.font = "italic 52px Georgia, 'Times New Roman', serif";
  ctx.fillText(truncate(options.title, 26), BOUQUET_WIDTH / 2, 152);
  ctx.fillStyle = "#968674";
  ctx.font = "24px 'Noto Sans JP', 'Hiragino Kaku Gothic ProN', sans-serif";
  const footer =
    options.photoCount > 0 ? `${Math.min(options.photoCount, BOUQUET_SLOTS)}枚の写真で束ねた花束` : "写真を追加して花束をつくりましょう";
  ctx.fillText(footer, BOUQUET_WIDTH / 2, 1460);
  ctx.restore();
}

function truncate(text: string, max: number) {
  const chars = Array.from(text);
  return chars.length > max ? chars.slice(0, max - 1).join("") + "…" : text;
}

function prepare(canvas: HTMLCanvasElement) {
  canvas.width = BOUQUET_WIDTH;
  canvas.height = BOUQUET_HEIGHT;
  return canvas.getContext("2d");
}

/** 写真のあるマス（occupied[マス番号] が true）と、ないマスに分ける。 */
function splitSlots(occupied: boolean[]) {
  const slots = bouquetSlots();
  const flowers = slots.filter((f) => occupied[f.index]).sort((a, b) => a.y - b.y);
  const fillers = slots.filter((f) => !occupied[f.index]);
  return { flowers, fillers };
}

/** 花束の土台（背景・包み紙の奥・茎・最後列の花・写真のないマスの花）を描く。写真は描かない。 */
export function drawBouquetBase(canvas: HTMLCanvasElement, occupied: boolean[]) {
  const ctx = prepare(canvas);
  if (!ctx) return;
  const { flowers, fillers } = splitSlots(occupied);
  drawBackground(ctx);
  drawBackPaper(ctx);
  drawStems(ctx, flowers);
  drawRimFlowers(ctx, bouquetSlots());
  drawFlowerBed(ctx, fillers);
}

/** 花束の手前（包み紙・リボン・文字）を透明な背景に描く。写真の上に重ねる。 */
export function drawBouquetFront(canvas: HTMLCanvasElement, options: BouquetOptions) {
  const ctx = prepare(canvas);
  if (!ctx) return;
  drawFrontPaper(ctx);
  drawRibbon(ctx);
  drawCaption(ctx, options);
}

/**
 * 写真の花束を1枚の画像として描く（保存・PDF用）。
 * images[マス番号] がそのマスの写真。null や範囲外のマスには花を描く。
 */
export function drawBouquet(
  canvas: HTMLCanvasElement,
  images: (HTMLImageElement | null)[],
  options: BouquetOptions,
) {
  const occupied = bouquetSlots().map((f) => Boolean(images[f.index]));
  drawBouquetBase(canvas, occupied);
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  for (const f of splitSlots(occupied).flowers) {
    drawPhoto(ctx, f, images[f.index] ?? null);
  }
  drawFrontPaper(ctx);
  drawRibbon(ctx);
  drawCaption(ctx, options);
}
