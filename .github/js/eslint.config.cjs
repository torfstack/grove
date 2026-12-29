const js = require("@eslint/js");
const names = ["CSS", "Event", "document", "innerWidth", "setInterval", "setTimeout", "structuredClone", "window"];
module.exports = [
  js.configs.recommended,
  { languageOptions: { globals: Object.fromEntries(names.map(name => [name, "readonly"])) } },
];
