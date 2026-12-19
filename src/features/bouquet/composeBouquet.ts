/** 花束画像の大きさ（ダウンロードする画像の解像度）。 */
export const BOUQUET_WIDTH = 1200;
export const BOUQUET_HEIGHT = 1500;

const PETAL_COLORS = ["#f3c6c8", "#f7e0b5", "#e6d3ef", "#f6cdb6", "#fbe3ec", "#dfe8cf"];
const LEAF_COLORS = ["#8fa77a", "#7d9668", "#a3b88c"];
const PAPER = "#eadcc4";
const PAPER_SHADE = "#dccaa9";
const RIBBON = "#b0855c";

type Flower = { x: number; y: number; r: number; index: number };

export type BouquetOptions = {
  title: string;
  photoCount: number;
  /** false にすると背景（額）を描かず、透明な背景に花束だけを描く。既定は true。 */
  framed?: boolean;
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

/** 疑似乱数（同じ写真の並びなら毎回同じ形になるよう、シードから生成する）。 */
function random(seed: number) {
  let s = seed % 2147483647;
  if (s <= 0) s += 2147483646;
  return () => {
    s = (s * 16807) % 2147483647;
    return (s - 1) / 2147483646;
  };
}

/**
 * 写真を花に見立て、ひまわりの種の並び（黄金角）でドーム状に配置する。
 * 写真の枚数が増えるほど1輪を小さくして、全体が花束の形に収まるようにする。
 */
export function layoutFlowers(count: number): Flower[] {
  const n = Math.max(count, 1);
  const cx = BOUQUET_WIDTH / 2;
  const cy = 620;
  const clusterRadius = 400;
  const r = Math.max(46, Math.min(150, (clusterRadius * 0.92) / Math.sqrt(n)));
  const spacing = (clusterRadius - r * 0.6) / Math.sqrt(n);
  const golden = Math.PI * (3 - Math.sqrt(5));

  const flowers: Flower[] = [];
  for (let i = 0; i < count; i++) {
    const dist = spacing * Math.sqrt(i + 0.5);
    const angle = i * golden;
    flowers.push({
      x: cx + Math.cos(angle) * dist,
      // 縦方向を少しつぶし、上が丸く膨らんだ花束らしい形にする。
      y: cy + Math.sin(angle) * dist * 0.78,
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

function drawLeaves(ctx: CanvasRenderingContext2D, rand: () => number) {
  ctx.save();
  const leaves = 14;
  for (let i = 0; i < leaves; i++) {
    const t = i / (leaves - 1);
    const angle = Math.PI * (1.05 + t * 0.9);
    const x = BIND.x + Math.cos(angle) * (430 + rand() * 50);
    const y = 600 + Math.sin(angle) * (360 + rand() * 40) * 0.9 + 140;
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(angle + Math.PI / 2 + (rand() - 0.5) * 0.4);
    ctx.fillStyle = LEAF_COLORS[i % LEAF_COLORS.length];
    ctx.beginPath();
    ctx.ellipse(0, 0, 26, 78, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = "rgba(255,255,255,0.35)";
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(0, -70);
    ctx.lineTo(0, 70);
    ctx.stroke();
    ctx.restore();
  }
  ctx.restore();
}

function drawPetals(ctx: CanvasRenderingContext2D, f: Flower) {
  const petals = 10;
  const color = PETAL_COLORS[f.index % PETAL_COLORS.length];
  ctx.save();
  ctx.translate(f.x, f.y);
  ctx.rotate(f.index * 0.7);
  ctx.fillStyle = color;
  ctx.shadowColor = "rgba(90, 70, 50, 0.18)";
  ctx.shadowBlur = f.r * 0.15;
  for (let i = 0; i < petals; i++) {
    ctx.rotate((Math.PI * 2) / petals);
    ctx.beginPath();
    ctx.ellipse(0, -f.r * 0.98, f.r * 0.36, f.r * 0.42, 0, 0, Math.PI * 2);
    ctx.fill();
  }
  ctx.restore();
}

function drawPhoto(ctx: CanvasRenderingContext2D, f: Flower, img: HTMLImageElement | null) {
  const inner = f.r * 0.86;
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
  const rand = random(images.length * 7919 + 17);

  ctx.clearRect(0, 0, BOUQUET_WIDTH, BOUQUET_HEIGHT);
  if (options.framed !== false) drawBackground(ctx);
  drawBackPaper(ctx);
  drawLeaves(ctx, rand);
  drawStems(ctx, flowers);
  for (const f of flowers) {
    drawPetals(ctx, f);
    drawPhoto(ctx, f, images[f.index] ?? null);
  }
  drawFrontPaper(ctx);
  drawRibbon(ctx);
  drawCaption(ctx, options);
}
