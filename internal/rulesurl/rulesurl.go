package rulesurl

// Base is the URL of RULES.md, the rules' only copy, in the tricorder-lint skill.
const Base = "https://github.com/jacaudi/tricorder/blob/main/agent-plugin/skills/tricorder-lint/references/RULES.md"

// TR returns the URL of the RULES.md row of the analyzer name.
func TR(name string) string { return Base + "#tr-" + name }

// TM returns the URL of the RULES.md row of the module rule name.
func TM(name string) string { return Base + "#tm-" + name }
