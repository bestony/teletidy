import en from "./ui/en.json";
import { DEFAULT_LOCALE, getLocaleInfo } from "./locales";

export type UiStrings = Omit<typeof en, "landing"> & {
  landing: Omit<typeof en.landing, "stageImageAlt"> & {
    stageImageAlt?: string;
  };
};

const modules = import.meta.glob<{ default: Partial<UiStrings> }>("./ui/*.json", {
  eager: true,
});

const uiMap = new Map<string, UiStrings>();
for (const [filePath, mod] of Object.entries(modules)) {
  const match = /\/([^/]+)\.json$/.exec(filePath);
  if (!match) continue;
  const code = match[1].toLowerCase();
  const data = mod.default ?? {};
  uiMap.set(code, mergeUiStrings(en, data));
}

function mergeUiStrings(base: UiStrings, override: Partial<UiStrings>): UiStrings {
  return {
    site: { ...base.site, ...(override.site ?? {}) },
    sidebar: { ...base.sidebar, ...(override.sidebar ?? {}) },
    landing: {
      ...base.landing,
      ...(override.landing ?? {}),
      stageImageAlt: override.landing?.stageImageAlt,
      tabs: {
        bot: { ...base.landing.tabs.bot, ...(override.landing?.tabs?.bot ?? {}) },
        channel: { ...base.landing.tabs.channel, ...(override.landing?.tabs?.channel ?? {}) },
        group: { ...base.landing.tabs.group, ...(override.landing?.tabs?.group ?? {}) },
        restricted: { ...base.landing.tabs.restricted, ...(override.landing?.tabs?.restricted ?? {}) },
        contact: { ...base.landing.tabs.contact, ...(override.landing?.tabs?.contact ?? {}) },
        productivity: {
          ...base.landing.tabs.productivity,
          ...(override.landing?.tabs?.productivity ?? {}),
        },
      },
      workflows:
        Array.isArray(override.landing?.workflows) && override.landing.workflows.length > 0
          ? override.landing.workflows
          : base.landing.workflows,
      faqs:
        Array.isArray(override.landing?.faqs) && override.landing.faqs.length > 0
          ? override.landing.faqs
          : base.landing.faqs,
    },
  };
}

export function getUiStrings(locale?: string): UiStrings {
  const code = getLocaleInfo(locale ?? DEFAULT_LOCALE).code;
  return uiMap.get(code) ?? en;
}
