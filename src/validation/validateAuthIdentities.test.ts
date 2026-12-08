
import { describe, expect, it } from "vitest";
import type { AuthIdentity } from "../types/authIdentity";
import type { Viewer } from "../types/viewer";
import { validateAuthIdentities } from "./validateAuthIdentities";

function createViewer(overrides: Partial<Viewer> = {}): Viewer {
  return {
    id: "viewer-001",
    createdAt: "2026-12-08T00:00:00.000Z",
    updatedAt: "2026-12-08T00:00:00.000Z",
    ...overrides,
  };
}

function createAuthIdentity(
  overrides: Partial<AuthIdentity> = {},
): AuthIdentity {
  return {
    id: "auth-identity-001",
    viewerId: "viewer-001",
    provider: "google",
    providerUserId: "google-user-001",
    createdAt: "2026-12-08T00:00:00.000Z",
    updatedAt: "2026-12-08T00:00:00.000Z",
    ...overrides,
  };
}

describe("validateAuthIdentities", () => {
  const viewers = [createViewer()];

  it("正常なデータの場合、エラーを返さない", () => {
    const authIdentities = [createAuthIdentity()];

    expect(
      validateAuthIdentities(authIdentities, viewers),
    ).toEqual([]);
  });

  it("AuthIdentityのIDが重複している場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity(),
      createAuthIdentity({
        viewerId: "viewer-002",
        provider: "apple",
      }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      [...viewers, createViewer({ id: "viewer-002" })],
    );

    expect(errors).toContain(
      "AuthIdentityのIDが重複しています: auth-identity-001",
    );
  });

  it("IDが空の場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({ id: " " }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain("AuthIdentityのIDが空です。");
  });

  it("viewerIdが空の場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({ viewerId: " " }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: viewerIdが空です。",
    );
  });

  it("providerが空の場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({
        provider: "" as AuthIdentity["provider"],
      }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: providerが空です。",
    );
  });

  it("無効なproviderの場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({
        provider: "facebook" as AuthIdentity["provider"],
      }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: 無効なproviderです: facebook",
    );
  });

  it("providerUserIdが空の場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({ providerUserId: " " }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: providerUserIdが空です。",
    );
  });

  it("createdAtが空の場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({ createdAt: " " }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: createdAtが空です。",
    );
  });

  it("updatedAtが空の場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({ updatedAt: " " }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: updatedAtが空です。",
    );
  });

  it("存在しないViewerが指定された場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity({ viewerId: "viewer-999" }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      "AuthIdentity auth-identity-001: 存在しないViewerです: viewer-999",
    );
  });

  it("同じProviderとproviderUserIdが重複している場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity(),
      createAuthIdentity({
        id: "auth-identity-002",
        viewerId: "viewer-002",
      }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      [...viewers, createViewer({ id: "viewer-002" })],
    );

    expect(errors).toContain(
      '同じ認証アカウントが重複登録されています: ["google","google-user-001"]',
    );
  });

  it("同じViewerに同じProviderが重複登録されている場合、エラーを返す", () => {
    const authIdentities = [
      createAuthIdentity(),
      createAuthIdentity({
        id: "auth-identity-002",
        providerUserId: "google-user-002",
      }),
    ];

    const errors = validateAuthIdentities(
      authIdentities,
      viewers,
    );

    expect(errors).toContain(
      'Viewerに同じProviderが重複登録されています: ["viewer-001","google"]',
    );
  });

  it("同じViewerに異なるProviderを登録する場合、エラーを返さない", () => {
    const authIdentities = [
      createAuthIdentity(),
      createAuthIdentity({
        id: "auth-identity-002",
        provider: "apple",
        providerUserId: "apple-user-001",
      }),
    ];

    expect(
      validateAuthIdentities(authIdentities, viewers),
    ).toEqual([]);
  });

  it("異なるViewerに同じProviderを登録する場合、エラーを返さない", () => {
    const authIdentities = [
      createAuthIdentity(),
      createAuthIdentity({
        id: "auth-identity-002",
        viewerId: "viewer-002",
        providerUserId: "google-user-002",
      }),
    ];

    expect(
      validateAuthIdentities(
        authIdentities,
        [...viewers, createViewer({ id: "viewer-002" })],
      ),
    ).toEqual([]);
  });
});
