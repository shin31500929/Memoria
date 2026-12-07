import type { Message } from "../../types/message";

export function validateMessages(messages: Message[]): string[] {
  //エラー格納用の配列
  const errors: string[] = [];

  //重複確認用のSet
  const ids = new Set<string>();
  const sortOrders = new Set<number>();

  //メッセージを1件ずつ検証
  messages.forEach((message, index) => {
    const position = index + 1;

    // IDの検証
    if (!message.id.trim()) {
      errors.push(`${position}件目: IDが空です`);
    } else if (ids.has(message.id)) {
      //has()はSetの中に指定した値が存在するか確認するメソッド
      errors.push(`${position}件目: IDが重複しています (${message.id})`);
    } else {
      ids.add(message.id);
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
