import type { APIRoute } from "astro";
import { withBase } from "@cloudflare/nimbus-docs/runtime";

export const prerender = true;

export const GET: APIRoute = ({ site }) => {
  const url = (path: string) =>
    new URL(withBase(path, import.meta.env.BASE_URL), site).href;

  const body = [
    "---",
    'title: "TeleTidy — Tidy up Telegram in seconds, not hours."',
    'description: "Pure-Go desktop app built with MyGo and gotd/td for bulk-cleaning Telegram bots, channels, groups, restricted chats, and contacts."',
    "---",
    "",
    "> Documentation Index",
    `> Fetch the complete documentation index at: ${url("/llms.txt")}`,
    "> Use this file to discover all available pages before exploring further.",
    "",
    "# TeleTidy",
    "",
    "> Tidy up Telegram in seconds, not hours.",
    "",
    "TeleTidy is a pure-Go native desktop application built with MyGo (`github.com/egoist/mygo/ui`) and `gotd/td` for bulk-cleaning Telegram bots, channels, groups, restricted chats, and contacts directly over MTProto.",
    "",
    "## Key links",
    "",
    "- [GitHub Repository](https://github.com/bestony/teletidy)",
    "- [Latest Releases & Downloads](https://github.com/bestony/teletidy/releases/latest)",
    `- [Introduction](${url("/introduction/index.md")})`,
    `- [Installation & Quickstart](${url("/getting-started/installation/index.md")})`,
    `- [Authentication & Session](${url("/getting-started/authentication/index.md")})`,
    `- [Privacy & Security](${url("/getting-started/privacy/index.md")})`,
    `- [Cleanup Tabs](${url("/guides/cleanup-tabs/index.md")})`,
    `- [Restricted Chats](${url("/guides/restricted-chats/index.md")})`,
    `- [Productivity Controls](${url("/guides/productivity-controls/index.md")})`,
    `- [llms.txt](${url("/llms.txt")})`,
    "",
  ].join("\n");

  return new Response(body, {
    headers: { "Content-Type": "text/markdown; charset=utf-8" },
  });
};
