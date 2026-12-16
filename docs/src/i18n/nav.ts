import type {
  Breadcrumb,
  PrevNext,
  SidebarGroupItem,
  SidebarItem,
  SidebarLinkItem,
} from "@cloudflare/nimbus-docs/types";
import { getUiStrings } from "./ui";
import { localizePath } from "./locales";

export interface LocalizedDocEntry {
  /** Locale-stripped slug, e.g. "introduction" or "getting-started/installation". */
  slug: string;
  title: string;
  sidebarLabel?: string;
  sidebarOrder?: number;
  sidebarHidden?: boolean;
}

const SECTION_ORDER = [
  { dir: "getting-started", key: "gettingStarted" as const, order: 1 },
  { dir: "guides", key: "guides" as const, order: 2 },
  { dir: "reference", key: "reference" as const, order: 3 },
];

function entryHref(locale: string, slug: string): string {
  return localizePath(`/${slug}/`, locale);
}

function normalizePath(p: string): string {
  const trimmed = p.replace(/\/+$/, "");
  return trimmed || "/";
}

function entryLabel(entry: LocalizedDocEntry): string {
  return entry.sidebarLabel || entry.title;
}

function sortEntries(entries: LocalizedDocEntry[]): LocalizedDocEntry[] {
  return [...entries].sort((a, b) => {
    const orderA = a.sidebarOrder ?? Number.MAX_SAFE_INTEGER;
    const orderB = b.sidebarOrder ?? Number.MAX_SAFE_INTEGER;
    if (orderA !== orderB) return orderA - orderB;
    return entryLabel(a).localeCompare(entryLabel(b));
  });
}

export function buildLocalizedSidebar(
  locale: string,
  entries: LocalizedDocEntry[],
  currentPath: string,
): SidebarItem[] {
  const ui = getUiStrings(locale);
  const currentNorm = normalizePath(currentPath);
  const visible = entries.filter((e) => !e.sidebarHidden);
  const items: SidebarItem[] = [];

  const intro = visible.find((e) => e.slug === "introduction");
  if (intro) {
    const href = entryHref(locale, intro.slug);
    const link: SidebarLinkItem = {
      type: "link",
      label: entryLabel(intro),
      href,
      isCurrent: normalizePath(href) === currentNorm,
      order: intro.sidebarOrder ?? 0,
    };
    items.push(link);
  }

  for (const section of SECTION_ORDER) {
    const prefix = `${section.dir}/`;
    const children = sortEntries(visible.filter((e) => e.slug.startsWith(prefix)));
    if (children.length === 0) continue;

    const childLinks: SidebarLinkItem[] = children.map((child, idx) => {
      const href = entryHref(locale, child.slug);
      return {
        type: "link",
        label: entryLabel(child),
        href,
        isCurrent: normalizePath(href) === currentNorm,
        order: child.sidebarOrder ?? idx + 1,
      };
    });

    const group: SidebarGroupItem = {
      type: "group",
      label: ui.sidebar[section.key],
      order: section.order,
      children: childLinks,
    };
    items.push(group);
  }

  return items;
}

export function buildLocalizedBreadcrumbs(
  locale: string,
  slug: string,
  pageTitle: string,
): Breadcrumb[] {
  const ui = getUiStrings(locale);
  const crumbs: Breadcrumb[] = [
    { label: ui.site.homeLabel, href: localizePath("/", locale) },
  ];
  const section = SECTION_ORDER.find((s) => slug.startsWith(`${s.dir}/`));
  if (section) {
    crumbs.push({ label: ui.sidebar[section.key] });
  }
  crumbs.push({ label: pageTitle });
  return crumbs;
}

export function buildLocalizedPrevNext(
  sidebar: SidebarItem[],
  currentPath: string,
): PrevNext {
  const flat: SidebarLinkItem[] = [];
  const walk = (nodes: SidebarItem[]) => {
    for (const node of nodes) {
      if (node.type === "link") {
        flat.push(node);
      } else if (node.type === "group") {
        walk(node.children);
      }
    }
  };
  walk(sidebar);

  const currentNorm = normalizePath(currentPath);
  const idx = flat.findIndex((item) => normalizePath(item.href) === currentNorm);
  if (idx === -1) return {};

  const result: PrevNext = {};
  if (idx > 0) {
    result.prev = { label: flat[idx - 1].label, href: flat[idx - 1].href };
  }
  if (idx < flat.length - 1) {
    result.next = { label: flat[idx + 1].label, href: flat[idx + 1].href };
  }
  return result;
}
