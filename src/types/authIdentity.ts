export type AuthProvider = "google" | "apple";

export type AuthIdentity = {
  id: string;
  viewerId: string;
  provider: AuthProvider;
  providerUserId: string;
  createdAt: string;
  updatedAt: string;
};
