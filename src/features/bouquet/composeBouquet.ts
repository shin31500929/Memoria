/** 花束画像の大きさ（ダウンロードする画像の解像度）。 */
export const BOUQUET_WIDTH = 1200;
export const BOUQUET_HEIGHT = 1500;

const FLOWER_COLORS = ["#efb8bd", "#f4d79e", "#d9c3ea", "#f3c0a4", "#f7d3e0"];
const LEAF_COLORS = ["#8fa77a", "#7d9668", "#a3b88c"];
const PAPER = "#eadcc4";
const PAPER_SHADE = "#dccaa9";
const RIBBON = "#b0855c";

type Flower = { x: number; y: number; r: number; index: number };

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

/** 写真を並べる楕円。包み紙の口（左右 ±520、手前の紙の上端 y≒880）に合わせ、縁取りの花が収まる大きさにする。 */
const CLUSTER = { cy: 580, rx: 470, ry: 300 };

/**
 * 写真を花に見立て、ひまわりの種の並び（黄金角）で、包み紙の口いっぱいの楕円に配置する。
 * 楕円の面積を写真の枚数で割って1輪の大きさを決めるので、枚数が増えるほど1輪が小さくなる。
 */

export function layoutFlowers(count: number): Flower[] {
  const n = Math.max(count, 1);
  const cx = BOUQUET_WIDTH / 2;
  const { cy, rx, ry } = CLUSTER;
  const r = Math.max(40, Math.min(160, Math.sqrt((rx * ry) / n) * 1.2));
  const golden = Math.PI * (3 - Math.sqrt(5));

  const flowers: Flower[] = [];
  for (let i = 0; i < count; i++) {
    const d = Math.sqrt((i + 0.5) / n);
    const angle = i * golden;
    flowers.push({
      x: cx + Math.cos(angle) * d * (rx - r * 0.5),
      y: cy + Math.sin(angle) * d * (ry - r * 0.5),
      r,
      index: i,
    });
  }
  // 奥（上）から手前（下）へ描画する。
  return flowers.sort((a, b) => a.y - b.y);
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
 * 花束の縁取り：写真のまとまりの外周に沿って、小さな花と葉を並べる。
 * 写真より先に描くので、写真のすき間や外側から花がのぞく形になる。
 */
function drawRimFlowers(ctx: CanvasRenderingContext2D, flowers: Flower[]) {
  if (flowers.length === 0) return;
  const cx = BOUQUET_WIDTH / 2;
  const cy = CLUSTER.cy;
  // 一番外側の写真の端に合わせた楕円の周りに置く。
  const rx = Math.max(...flowers.map((f) => Math.abs(f.x - cx) + f.r * 0.85));
  const ry = Math.max(...flowers.map((f) => Math.abs(f.y - cy) + f.r * 0.85));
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

    // 5枚の花びらの小花。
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
    options.photoCount > 0 ? `${options.photoCount}枚の写真で束ねた花束` : "写真を追加して花束をつくりましょう";
  ctx.fillText(footer, BOUQUET_WIDTH / 2, 1460);
  ctx.restore();
}

function truncate(text: string, max: number) {
  const chars = Array.from(text);
  return chars.length > max ? chars.slice(0, max - 1).join("") + "…" : text;
}

/**
 * 写真の花束をcanvasに描画する。
 * imagesは表示順の写真（読み込みに失敗した写真はnull）。写真がない場合は空の花束を描く。
 */
export function drawBouquet(
  canvas: HTMLCanvasElement,
  images: (HTMLImageElement | null)[],
  options: BouquetOptions,
) {
  canvas.width = BOUQUET_WIDTH;
  canvas.height = BOUQUET_HEIGHT;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    return;
  }
  const placeholders = images.length === 0 ? 7 : 0;
  const flowers = layoutFlowers(images.length || placeholders);

  drawBackground(ctx);
  drawBackPaper(ctx);
  drawStems(ctx, flowers);
  drawRimFlowers(ctx, flowers);
  for (const f of flowers) {
    drawPhoto(ctx, f, images[f.index] ?? null);
  }
  drawFrontPaper(ctx);
  drawRibbon(ctx);
  drawCaption(ctx, options);
}
