export type LoginLayoutMode = "card" | "split";

export interface LoginLayoutSpec {
  id: "login-layout";
  mode: LoginLayoutMode;
  direction: "rtl";
  locale: "ar";
  surfaceToken: "auth-card";
  spacingToken: "space.lg";
  radiusToken: "radius.lg";
  fields: Array<"username" | "password">;
  actions: Array<"submit" | "forgot-password">;
}

export function createLoginLayout(
  overrides: Partial<LoginLayoutSpec> = {},
): LoginLayoutSpec {
  return {
    id: "login-layout",
    mode: overrides.mode ?? "card",
    direction: overrides.direction ?? "rtl",
    locale: overrides.locale ?? "ar",
    surfaceToken: overrides.surfaceToken ?? "auth-card",
    spacingToken: overrides.spacingToken ?? "space.lg",
    radiusToken: overrides.radiusToken ?? "radius.lg",
    fields: overrides.fields ?? ["username", "password"],
    actions: overrides.actions ?? ["submit", "forgot-password"],
  };
}
