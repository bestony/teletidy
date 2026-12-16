/**
 * MDX globals registry — components available inside MDX without `import`.
 * Wired via `<Content components={components} />` in `[...slug].astro`.
 * Add new components here as you build (or install) them.
 */

import { Aside } from "./components/ui/aside";
import DownloadButton from "./components/DownloadButton.astro";
import DownloadMatrix from "./components/DownloadMatrix.astro";
import LocalizedScreenshot from "./components/LocalizedScreenshot.astro";
import Render from "./components/Render.astro";
import { Card } from "./components/ui/card";
import { CardGrid } from "./components/ui/card-grid";
import { PackageManagers } from "./components/ui/package-managers";
import { Step, Steps } from "./components/ui/steps";
import { Tabs, TabItem } from "./components/ui/tabs";

export const components = {
  Aside,
  Card,
  CardGrid,
  DownloadButton,
  DownloadMatrix,
  LocalizedScreenshot,
  PackageManagers,
  Render,
  Step,
  Steps,
  TabItem,
  Tabs,
};
