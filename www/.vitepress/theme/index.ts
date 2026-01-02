import type { Theme } from "vitepress";
import DefaultTheme from "vitepress/theme";

import "./overrides.css";

export default {
  ...DefaultTheme,
} as Theme;
