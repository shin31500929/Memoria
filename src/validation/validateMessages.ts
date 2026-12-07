import type { Message } from "../types/message";

export function validateMessages(messages: Message[]): string[] {
  const errors: string[] = [];

  // IDは全アルバムを通して一意にする
  const ids = new Set<string>();

  // 表示順序はアルバムごとに管理する
  const sortOrdersByAlbum = new Map<string, Set<number>>();

  messages.forEach((message, index) => {
    const position = index + 1;

    if (!message.albumId.trim()) {
      errors.push(`${position}件目: アルバムIDが空です`);
    }

    // IDの検証
    if (!message.id.trim()) {
      errors.push(`${position}件目: IDが空です`);
    } else if (ids.has(message.id)) {
      errors.push(`${position}件目: IDが重複しています (${message.id})`);
    } else {
      ids.add(message.id);
    }

    // アルバムごとの表示順序を取得
    let sortOrders = sortOrdersByAlbum.get(message.albumId);

    if (!sortOrders) {
      sortOrders = new Set<number>();
      sortOrdersByAlbum.set(message.albumId, sortOrders);
    }

    // 表示順序の検証
    if (!Number.isInteger(message.sortOrder) || message.sortOrder < 1) {
      errors.push(`${position}件目: 表示順序が不正です`);
    } else if (sortOrders.has(message.sortOrder)) {
      errors.push(
        `${position}件目: 表示順序が重複しています (${message.sortOrder})`,
      );
    } else {
      sortOrders.add(message.sortOrder);
    }

    // 必須項目の検証
    if (!message.from.trim()) {
      errors.push(`${position}件目: 差出人が空です`);
    }

    if (!message.to.trim()) {
      errors.push(`${position}件目: 宛先が空です`);
    }

    if (!message.content.trim()) {
      errors.push(`${position}件目: 本文が空です`);
    }

    if (!message.signature.trim()) {
      errors.push(`${position}件目: 署名が空です`);
    }
  });

  return errors;
}
