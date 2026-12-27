export type ShellPageRoute =
  | "login"
  | "landing";

export interface ShellRoutesContract {
  login: "login";
  landing: "landing";
}

export const shellRoutes: ShellRoutesContract = {
  login: "login",
  landing: "landing",
};
