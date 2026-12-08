import type { AuthIdentity } from "../types/authIdentity";
import type { Viewer } from "../types/viewer";

export function validateAuthIdentities(
  authIdentities: AuthIdentity[],
  viewers: Viewer[],
): string[] {
  const errors: string[] = [];

  const viewerIds = new Set(viewers.map((viewer) => viewer.id));

  const authIdentityIds = new Set<string>();
  const providerUserPairs = new Set<string>();
  const viewerProviderPairs = new Set<string>();

  for (const authIdentity of authIdentities) {
    // 必須項目の検証
    if (!authIdentity.id.trim()) {
      errors.push("AuthIdentityのIDが空です。");
    }

    if (!authIdentity.viewerId.trim()) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: viewerIdが空です。`,
      );
    }

    if (!authIdentity.provider.trim()) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: providerが空です。`,
      );
    } else if (
      !["google", "apple"].includes(authIdentity.provider)
    ) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: 無効なproviderです: ${authIdentity.provider}`,
      );
    }

    if (!authIdentity.providerUserId.trim()) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: providerUserIdが空です。`,
      );
    }

    if (!authIdentity.createdAt.trim()) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: createdAtが空です。`,
      );
    }

    if (!authIdentity.updatedAt.trim()) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: updatedAtが空です。`,
      );
    }

    // IDの一意性を検証
    if (authIdentityIds.has(authIdentity.id)) {
      errors.push(
        `AuthIdentityのIDが重複しています: ${authIdentity.id}`,
      );
    }

    authIdentityIds.add(authIdentity.id);

    // Viewerの存在を検証
    if (!viewerIds.has(authIdentity.viewerId)) {
      errors.push(
        `AuthIdentity ${authIdentity.id}: 存在しないViewerです: ${authIdentity.viewerId}`,
      );
    }

    // 同じProviderとProvider側ユーザーIDの組み合わせを検証
    const providerUserKey = JSON.stringify([
      authIdentity.provider,
      authIdentity.providerUserId,
    ]);

    if (providerUserPairs.has(providerUserKey)) {
      errors.push(
        `同じ認証アカウントが重複登録されています: ${providerUserKey}`,
      );
    }

    providerUserPairs.add(providerUserKey);

    // 同じViewerへの同一Providerの重複登録を検証
    const viewerProviderKey = JSON.stringify([
      authIdentity.viewerId,
      authIdentity.provider,
    ]);

    if (viewerProviderPairs.has(viewerProviderKey)) {
      errors.push(
        `Viewerに同じProviderが重複登録されています: ${viewerProviderKey}`,
      );
    }

    viewerProviderPairs.add(viewerProviderKey);
  }

  return errors;
}
