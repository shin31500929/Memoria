/** "2026-04-01" を "2026.04.01" の形式で表示する。 */
export function formatDate(date: string) {
  return date.replaceAll("-", ".");
}
