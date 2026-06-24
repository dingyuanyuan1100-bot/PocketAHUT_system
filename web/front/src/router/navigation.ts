import { ROUTES } from "@/constants";

export type MainTabKey = "home" | "jwxt" | "user";

export interface MainTabItem {
  key: MainTabKey;
  label: string;
  icon: string;
  rootPath: string;
}

export interface RouteMeta {
  path: string;
  tab?: MainTabKey;
  isTabRoot?: boolean;
}

export const MAIN_TABS: MainTabItem[] = [
  { key: "home", label: "首页", icon: "home", rootPath: ROUTES.HOME },
  { key: "jwxt", label: "教务", icon: "book-open", rootPath: ROUTES.JWXT_COURSE },
  { key: "user", label: "我的", icon: "user", rootPath: ROUTES.USER_HOME },
];

export const ROUTE_META: RouteMeta[] = [
  { path: ROUTES.HOME, tab: "home", isTabRoot: true },
  { path: ROUTES.JWXT_COURSE, tab: "jwxt", isTabRoot: true },
  { path: ROUTES.JWXT_GRADES, tab: "jwxt" },
  { path: ROUTES.JWXT_EXAM, tab: "jwxt" },
  { path: ROUTES.USER_HOME, tab: "user", isTabRoot: true },
  { path: ROUTES.USER_BIND, tab: "user" },
  { path: ROUTES.USER_ABOUT, tab: "user" },
  { path: ROUTES.USER_THEME, tab: "user" },
];

export function normalizeRoute(route: string): string {
  const [pathWithoutQuery] = route.split("?");
  const [pathWithoutHash] = pathWithoutQuery.split("#");
  return `/${pathWithoutHash.replace(/^\/+/, "")}`;
}

export function isSameRoute(a: string, b: string): boolean {
  return normalizeRoute(a) === normalizeRoute(b);
}

export function getRouteMeta(route: string): RouteMeta | undefined {
  const normalizedRoute = normalizeRoute(route);
  return ROUTE_META.find((item) => isSameRoute(item.path, normalizedRoute));
}

export function getActiveTabByRoute(route: string): MainTabKey {
  return getRouteMeta(route)?.tab ?? "home";
}

export function getTabRootRoute(tabKey: MainTabKey): string | undefined {
  return MAIN_TABS.find((item) => item.key === tabKey)?.rootPath;
}
