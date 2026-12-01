// README section order (README standard §3, which wins over go-standards §11.1 on README layout),
// checked by readme:check with markdownlint MD043 alone. Lenient, as the owner decided: headings match
// case-insensitively, and other sections (## Credits) may sit between the required ones. Not at the
// repo root, so an editor's markdownlint does not pick up `default: false`.
const required = [
  "## What It Does",
  "## Features",
  "## Quick Start",
  "## How It Works",
  "## Documentation",
  "## License",
];

module.exports = {
  config: {
    default: false,
    // "?" is the title, "*" any number of other headings.
    MD043: { headings: ["?", "*", ...required.flatMap((h) => [h, "*"])], match_case: false },
  },
};
