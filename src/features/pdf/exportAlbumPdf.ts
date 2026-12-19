/** 画面の外に描画した各ページ（.pdf-page）を画像にして、1つの PDF にまとめて保存する。 */
export async function exportAlbumPdf(root: HTMLElement, fileName: string): Promise<void> {
  // PDF 生成のライブラリは大きいため、使うときだけ読み込む。
  const [{ jsPDF }, { toCanvas }] = await Promise.all([import("jspdf"), import("html-to-image")]);

  const pages = Array.from(root.querySelectorAll<HTMLElement>(".pdf-page"));
  if (pages.length === 0) return;
  await Promise.all(
    Array.from(root.querySelectorAll("img")).map((img) => img.decode().catch(() => undefined)),
  );

  const width = pages[0].offsetWidth;
  const height = pages[0].offsetHeight;
  const pdf = new jsPDF({ orientation: "portrait", unit: "px", format: [width, height], hotfixes: ["px_scaling"] });

  for (const [index, page] of pages.entries()) {
    const canvas = await toCanvas(page, { pixelRatio: 2, backgroundColor: "#f8f3e9" });
    if (index > 0) pdf.addPage([width, height], "portrait");
    pdf.addImage(canvas.toDataURL("image/jpeg", 0.92), "JPEG", 0, 0, width, height);
  }

  const url = URL.createObjectURL(pdf.output("blob"));
  const a = document.createElement("a");
  a.href = url;
  a.download = fileName.replace(/[\\/:*?"<>|]/g, "_");
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}
