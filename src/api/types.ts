export type Role = "host" | "viewer";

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
};

export type Memory = {
  id: string;
  sortOrder: number;
  title: string;
  date: string;
  description: string;
  photoUrl: string;
  photoCaption: string;
};

export type Message = {
  id: string;
  sortOrder: number;
  senderName: string;
  recipientName: string;
  content: string;
  signature: string;
};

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

export type Member = Viewer & {
  role: Role;
  joinedAt: string;
};

export type Invitation = {
  id: string;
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

export type MessageInput = {
  senderName: string;
  recipientName: string;
  content: string;
  signature: string;
};
