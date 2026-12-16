import { defineCollection } from "astro:content";
import { glob } from "astro/loaders";
// `z` re-exported from `astro:content` is deprecated; import it from
// `astro/zod` (the pattern nimbus-docs' own schema helpers document).
import { z } from "astro/zod";
import {
  defineDocSchema,
  docsCollection,
  partialsCollection,
} from "@cloudflare/nimbus-docs/content";

export const collections = {
  docs: defineCollection(
    docsCollection({
      schemaFields: {
        // Nimbus docs are agent-friendly by default. Set `audience: human`
        // to flag a page that's written primarily for human readers.
        audience: z.literal("human").optional(),
      },
    }),
  ),
  i18n: defineCollection({
    loader: glob({ pattern: "**/*.mdx", base: "./src/i18n/content" }),
    schema: defineDocSchema({
      fields: {
        audience: z.literal("human").optional(),
      },
    }),
  }),
  partials: defineCollection(partialsCollection()),
};
