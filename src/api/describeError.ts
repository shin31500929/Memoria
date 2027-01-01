import { ApiError, errorMessage } from "./client";

const fieldLabels: Record<string, string> = {
  title: "タイトル",
  description: "説明",
  date: "日付",
  photoCaption: "写真のキャプション",
  photos: "写真",
  layout: "並べ方",
  senderName: "差出人",
  recipientName: "宛先",
  guestId: "宛先",
  name: "名前",
  displayName: "表示名",
  username: "ユーザー名",
  content: "本文",
  signature: "署名",
};

/** 編集画面に表示するエラーメッセージ。入力エラーには項目名をつける。 */
export function describeError(err: unknown): string {
  if (err instanceof ApiError && err.code === "VALIDATION_ERROR" && err.field) {
    return `${fieldLabels[err.field] ?? err.field}：${err.message}`;
  }
  if (err instanceof ApiError || !(err instanceof Error)) {
    return errorMessage(err);
  }
  return err.message;
}
