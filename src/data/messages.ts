import type { Message } from "../types/message";
import { validateMessages } from "../features/messages/validateMessages";

export const messages: Message[] = [
  {
    id: "message-001",
    albumId: "album-001",
    sortOrder: 1,
    from: "A Friend",
    to: "Dear You",
    content:
      "一緒に過ごした時間は、私にとって大切な宝物です。たくさんの思い出をありがとう。これからも自分らしく、素敵な毎日を過ごしてください。",
    signature: "With gratitude.",
  },
  {
    id: "message-002",
    albumId: "album-002",
    sortOrder: 2,
    from: "A Staff Member",
    to: "Dear Graduates",
    content:
      "皆さんと一緒に活動できたことを嬉しく思います。これから始まる新しい日々が、素晴らしいものになりますように。",
    signature: "With best wishes.",
  },
  {
    id: "message-003",
    albumId: "album-003",
    sortOrder: 3,
    from: "Everyone",
    to: "To Our Graduates",
    content:
      "出会ってくれてありがとう。一緒に歩んでくれてありがとう。これからも皆さんらしく、それぞれの場所で輝いてください。",
    signature: "With love, always.",
  },
];

const validationErrors = validateMessages(messages);

if (validationErrors.length > 0) {
  throw new Error(
    `Message data validation failed:\n${validationErrors.join("\n")}`,
  );
}
