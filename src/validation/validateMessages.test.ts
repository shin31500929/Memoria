import { describe, expect, it } from "vitest";
import type { Message } from "../types/message";
import { validateMessages } from "./validateMessages";

const createMessage = (overrides: Partial<Message> = {}): Message => ({
  id: "message-001",
  albumId: "album-001",
  sortOrder: 1,
  from: "A Friend",
  to: "Dear You",
  content: "一緒に過ごした時間は大切な宝物です。",
  signature: "With gratitude.",
  ...overrides,
});

describe("validateMessages", () => {
  it("正常なメッセージの場合、エラーを返さない", () => {
    const messages = [createMessage()];

    expect(validateMessages(messages)).toEqual([]);
  });

  it("IDが重複している場合、エラーを返す", () => {
    const messages = [
      createMessage({ id: "message-001" }),
      createMessage({ id: "message-001", sortOrder: 2 }),
    ];

    expect(validateMessages(messages)).toContain(
      "2件目: IDが重複しています (message-001)",
    );
  });

  it("表示順序が重複している場合、エラーを返す", () => {
    const messages = [
      createMessage({ sortOrder: 1 }),
      createMessage({ id: "message-002", sortOrder: 1 }),
    ];

    expect(validateMessages(messages)).toContain(
      "2件目: 表示順序が重複しています (1)",
    );
  });

  it("異なるアルバムで同じ表示順序を使用できる", () => {
    const messages = [
      createMessage({
        id: "message-001",
        albumId: "album-001",
        sortOrder: 1,
      }),
      createMessage({
        id: "message-002",
        albumId: "album-002",
        sortOrder: 1,
      }),
    ];

    expect(validateMessages(messages)).toEqual([]);
  });

  it("本文が空の場合、エラーを返す", () => {
    const messages = [createMessage({ content: "   " })];

    expect(validateMessages(messages)).toContain("1件目: 本文が空です");
  });

  it("差出人・宛先・署名が空の場合、エラーを返す", () => {
    const messages = [
      createMessage({
        from: "",
        to: "   ",
        signature: "",
      }),
    ];

    const errors = validateMessages(messages);

    expect(errors).toContain("1件目: 差出人が空です");
    expect(errors).toContain("1件目: 宛先が空です");
    expect(errors).toContain("1件目: 署名が空です");
  });

  it("アルバムIDが空の場合、エラーを返す", () => {
    const messages = [createMessage({ albumId: "   " })];

    expect(validateMessages(messages)).toContain("1件目: アルバムIDが空です");
  });

  it("0以下の表示順序を検出する", () => {
    const messages = [createMessage({ sortOrder: 0 })];

    expect(validateMessages(messages)).toContain("1件目: 表示順序が不正です");
  });

  it("整数ではない表示順序を検出する", () => {
    const messages = [createMessage({ sortOrder: 1.5 })];

    expect(validateMessages(messages)).toContain("1件目: 表示順序が不正です");
  });

  it("30件以上のメッセージを正常に処理する", () => {
    const messages = Array.from({ length: 100 }, (_, index) =>
      createMessage({
        id: `message-${index + 1}`,
        sortOrder: index + 1,
      }),
    );

    expect(validateMessages(messages)).toEqual([]);
  });

  it("空の配列の場合、エラーを返さない", () => {
    expect(validateMessages([])).toEqual([]);
  });
});
