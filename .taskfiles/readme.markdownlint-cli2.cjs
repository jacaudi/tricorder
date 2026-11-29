// README section order (go-standards §11.1, Appendix H; A6), checked by readme:check with markdownlint
// MD043 alone. Lenient, as the owner decided: headings match case-insensitively, other sections may sit
// between the required ones, and ## Examples is required only when examples/ exists. Not at the repo root,
// so an editor's markdownlint does not pick up `default: false`.
const fs = require("node:fs");

const required = [
  "## Quick Start",
  "## Prerequisites",
  ...(fs.existsSync("examples") ? ["## Examples"] : []),
  "## Architecture",
  "## Installation",
  "## Contributing",
];

module.exports = {
  config: {
    default: false,
    // "?" is the title, "*" any number of other headings.
    MD043: { headings: ["?", "*", ...required.flatMap((h) => [h, "*"])], match_case: false },
  },
};
