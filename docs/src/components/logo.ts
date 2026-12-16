/**
 * The site's logo, drawn once for every place it appears: the header and the
 * docs layout (Logo.astro) and the social cards (src/pages/og/_card.ts).
 * Replace the drawing here to rebrand them all. Keep it a single-colour
 * mark; each place fills it with its own text colour.
 */
export const logo = {
  /** The drawing's box; callers size it by height and keep the ratio. */
  width: 32,
  height: 32,
  paths: [
    "M28.6 4.4L3.8 14.1C2.6 14.6 2.6 16.3 3.9 16.7L10.3 18.8L23.5 9.9L13.4 20.4L13.4 26.2C13.4 27.4 14.9 28 15.7 27.1L19.1 23.6L24.5 25.4C25.5 25.7 26.6 25.1 26.8 24L30.2 6C30.4 4.8 29.5 4 28.6 4.4Z",
  ],
};
