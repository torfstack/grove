import js from "@eslint/js";
import ts from "typescript-eslint";
import svelte from "eslint-plugin-svelte";

const names = ["CSS", "Event", "document", "innerWidth", "setInterval", "setTimeout", "structuredClone", "window"];

export default [
  js.configs.recommended,
  {
    files: ["**/*.js"],
    languageOptions: { globals: Object.fromEntries(names.map((name) => [name, "readonly"])) },
  },
  ...ts.configs.recommended.map((config) => ({ ...config, files: ["**/*.ts", "**/*.svelte"] })),
  ...svelte.configs.recommended,
  {
    files: ["**/*.svelte", "**/*.svelte.ts"],
    languageOptions: { parserOptions: { parser: ts.parser } },
  },
];
