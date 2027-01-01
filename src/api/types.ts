/** host: 作成者 / viewer: メンバー用コードで参加（全メッセージを閲覧）/ guest: ゲスト用コードで参加（自分宛てと宛先なしのみ） */
export type Role = "host" | "viewer" | "guest";

export type Viewer = {
  id: string;
  username: string;
};

export type Album = {
  id: string;
  title: string;
  description: string;
  role: Role;
  hostName: string;
  memberCount: number;
  createdAt: string;
  /** このプロジェクトでの自分の表示名（未設定ならアカウントのユーザー名）。 */
  displayName: string;
  /** 本人が表示名を設定したか。false の場合は、はじめて閲覧するときに設定する。 */
  nameConfirmed: boolean;
};

/** コラージュの並べ方。grid: きれいに並べる / feature: 1枚を大きく / scatter: 散りばめる */
export type CollageLayout = "grid" | "feature" | "scatter";

export type Memory = {
  id: string;
  sortOrder: number;
  title: string;
  date: string;
  description: string;
  photoUrl: string;
  photoCaption: string;
  /** photo: 写真1枚のページ / collage: 複数の写真を並べたページ */
  kind: "photo" | "collage";
  /** コラージュの並べ方（写真1枚のページでは空）。 */
  layout: CollageLayout | "";
  /** コラージュの写真（写真1枚のページでは空）。 */
  photos: { id: string; photoUrl: string }[];
};

export type Message = {
  id: string;
  sortOrder: number;
  senderName: string;
  recipientName: string;
  /** 宛先のゲスト。null は宛先なし（全員に表示）。 */
  guestId: string | null;
  content: string;
  signature: string;
};

/** ホストが登録したゲスト（メッセージを贈る相手）。 */
export type Guest = {
  id: string;
  name: string;
  /** ゲスト用の招待コードで参加したユーザーの名前（未参加は空）。 */
  joinedUsername: string;
  /** 有効なゲスト用招待コードの期限。 */
  codeExpiresAt: string | null;
  createdAt: string;
};

export type GuestCode = { code: string; expiresAt: string };

export type BouquetPhoto = {
  id: string;
  photoUrl: string;
  uploadedBy: Viewer;
  canDelete: boolean;
  createdAt: string;
};

export type AlbumDetail = {
  album: Album;
  memories: Memory[];
  messages: Message[];
  bouquet: BouquetPhoto[];
};

/** username はプロジェクトでの表示名、accountName はアカウントのユーザー名。 */
export type Member = Viewer & {
  accountName: string;
  role: Role;
  joinedAt: string;
};

export type Invitation = {
  id: string;
  /** 参加したときのロール。ホスト用は1回だけ使える。 */
  role: "viewer" | "host";
  /** ホスト用のコードで招待する人の名前。 */
  name: string;
  usedAt: string | null;
  expiresAt: string;
  revokedAt: string | null;
  createdAt: string;
};

export type IssuedInvitation = Invitation & { code: string };

export type MemoryInput = {
  title: string;
  date: string;
  description: string;
  photoCaption: string;
};

export type CollageInput = {
  title: string;
  date: string;
  description: string;
  layout: CollageLayout;
  /** 並べる順の写真。新しい写真は Blob、保存済みの写真は ID で指定する。 */
  photos: (Blob | string)[];
};

export type MessageInput = {
  senderName: string;
  recipientName: string;
  /** 指定すると宛名はゲストの名前になる。 */
  guestId: string | null;
  content: string;
  signature: string;
};

export const roleLabels: Record<Role, string> = { host: "ホスト", viewer: "ビュワー", guest: "ゲスト" };
