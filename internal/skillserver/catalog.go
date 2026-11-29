package skillserver

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	skillScheme = "skill://"
	skillFile   = "SKILL.md"

	// The per-skill limits of the MCP Skills extension ("Limits").
	maxResources  = 512
	maxSkillBytes = 16 << 20

	// The Agent Skills specification's length limits (https://agentskills.io/specification).
	maxNameLen        = 64
	maxDescriptionLen = 1024
)

// skillName is the Agent Skills name rule the extension applies to a skill's final
// URI segment: lowercase letters, digits and single hyphens, none leading or trailing.
var skillName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// The Markdown syntax checkLinks reads, each with its target in group 1 (written in
// angle brackets) or group 2 (bare).
var (
	// mdLink is an inline link or image: [text](target) or [text](target "title"), the
	// title in double quotes, single quotes or parentheses.
	mdLink = regexp.MustCompile(`\]\(\s*(?:<([^>\n]*)>|([^)\s]+))(?:\s+(?:"[^"]*"|'[^']*'|\([^)]*\)))?\s*\)`)

	// mdDefinition is a link reference definition, a whole line: [label]: target and an
	// optional title. A label that starts with ^ is a footnote.
	mdDefinition = regexp.MustCompile(`(?m)^ {0,3}\[[^\]^\n][^\]\n]*\]:[ \t]*(?:<([^>\n]*)>|(\S+))(?:[ \t]+(?:"[^"\n]*"|'[^'\n]*'|\([^)\n]*\)))?[ \t]*\r?$`)

	// mdFence opens or closes a fenced code block: three or more backticks, with no
	// backtick after them on the line (CommonMark), or three or more tildes.
	mdFence = regexp.MustCompile("^[ \t]*(?:(`{3,})[^`]*$|(~{3,}))")

	// mdCodeSpan is an inline code span on one line, delimited by one, two or three backticks.
	mdCodeSpan = regexp.MustCompile("`{3}.+?`{3}|`{2}.+?`{2}|`[^`]+`")
)

// skillResource is one file of a skill with the digest and size of its bytes.
type skillResource struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// skillEntry is the Skill entry of the MCP Skills extension that skills/list and
// skills/get return.
type skillEntry struct {
	URI         string          `json:"uri"`
	Frontmatter map[string]any  `json:"frontmatter"`
	Resources   []skillResource `json:"resources"`
}

// skillContent is a served file: its bytes and the MIME type resources/read reports.
type skillContent struct {
	data     []byte
	mimeType string
}

// catalog holds every skill entry and file, read once from an fs.FS.
type catalog struct {
	skills []skillEntry
	files  map[string]skillContent
}

// newCatalog reads each top-level directory of fsys as one skill. A directory that
// is not a valid skill, or breaks a limit of the extension, is an error: a server
// must not start serving a skill hosts may refuse.
func newCatalog(fsys fs.FS) (*catalog, error) {
	dirs, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read skills root: %w", err)
	}
	c := &catalog{files: map[string]skillContent{}}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		entry, err := c.addSkill(fsys, d.Name())
		if err != nil {
			return nil, err
		}
		c.skills = append(c.skills, entry)
	}
	if len(c.skills) == 0 {
		return nil, errors.New("no skills found: every top-level directory is one skill")
	}
	return c, nil
}

// addSkill reads the skill in directory dir, records its files and returns its entry.
func (c *catalog) addSkill(fsys fs.FS, dir string) (skillEntry, error) {
	var resources []skillResource
	var total int64
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if err := checkFileURI(p); err != nil {
			return err
		}
		uri := skillScheme + p
		sum := sha256.Sum256(data)
		resources = append(resources, skillResource{uri, "sha256:" + hex.EncodeToString(sum[:]), int64(len(data))})
		c.files[uri] = skillContent{data, mimeType(p, data)}
		total += int64(len(data))
		return nil
	})
	if err != nil {
		return skillEntry{}, fmt.Errorf("read skill %s: %w", dir, err)
	}
	uri := skillScheme + dir + "/" + skillFile
	skillMD, ok := c.files[uri]
	if !ok {
		return skillEntry{}, fmt.Errorf("%s: no %s", dir, skillFile)
	}
	if err := checkLimits(dir, len(resources), total); err != nil {
		return skillEntry{}, err
	}
	fm, body, err := parseFrontmatter(skillMD.data)
	if err != nil {
		return skillEntry{}, fmt.Errorf("%s/%s: %w", dir, skillFile, err)
	}
	if name, _ := fm["name"].(string); name != dir {
		return skillEntry{}, fmt.Errorf("%s/%s: name %q must equal its directory %q", dir, skillFile, name, dir)
	}
	if !skillName.MatchString(dir) || len(dir) > maxNameLen {
		return skillEntry{}, fmt.Errorf("%s: not a valid skill name; the Agent Skills naming rules allow 1 to %d lowercase letters, digits and single hyphens, none leading or trailing", dir, maxNameLen)
	}
	desc, _ := fm["description"].(string)
	if strings.TrimSpace(desc) == "" || utf8.RuneCountInString(desc) > maxDescriptionLen {
		return skillEntry{}, fmt.Errorf("%s/%s: frontmatter description must be 1 to %d characters", dir, skillFile, maxDescriptionLen)
	}
	if err := c.checkLinks(dir, body); err != nil {
		return skillEntry{}, fmt.Errorf("%s/%s: %w", dir, skillFile, err)
	}
	return skillEntry{URI: uri, Frontmatter: fm, Resources: resources}, nil
}

// checkLinks requires every relative link of a skill's SKILL.md to name a file of
// that skill: a host follows it as a skill:// resource, and only the skill's own
// files are served. A link with a scheme, a mailto: link and a bare #anchor are not
// relative links; a #fragment on a relative one is dropped.
//
// It reads inline links and images (with an optional title) and link reference
// definitions, outside code fences and code spans.
// ponytail: a regexp over the text, not a Markdown parser; it misses an indented code
// block and a code span that spans lines, and reads Go such as m[k](arg) outside code
// as a link. Replace it with a CommonMark parser if skill authors hit those.
func (c *catalog) checkLinks(dir string, body []byte) error {
	text, err := stripCode(string(body))
	if err != nil {
		return err
	}
	for _, re := range []*regexp.Regexp{mdLink, mdDefinition} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if err := c.checkLink(dir, cmp.Or(m[1], m[2])); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkLimits holds skill dir, with n files of total bytes, to the per-skill limits of
// the extension.
func checkLimits(dir string, n int, total int64) error {
	if n > maxResources {
		return fmt.Errorf("skill %s has %d resources; the limit is %d", dir, n, maxResources)
	}
	if total > maxSkillBytes {
		return fmt.Errorf("skill %s is %d bytes; the limit is %d", dir, total, maxSkillBytes)
	}
	return nil
}

// checkLink checks one link target of dir's SKILL.md; see checkLinks.
func (c *catalog) checkLink(dir, link string) error {
	if strings.Contains(link, "://") || strings.HasPrefix(link, "#") || strings.HasPrefix(link, "mailto:") {
		return nil
	}
	target, _, _ := strings.Cut(link, "#")
	clean := path.Clean(target)
	if !fs.ValidPath(clean) {
		return fmt.Errorf("link %s leaves the skill directory", link)
	}
	if _, ok := c.files[skillScheme+dir+"/"+clean]; !ok {
		return fmt.Errorf("link %s does not resolve to a file of the skill", link)
	}
	return nil
}

// stripCode removes the fenced code blocks and inline code spans of Markdown text:
// what they hold is code, never a link. A fence left open is an error: it would hide
// every link after it.
func stripCode(md string) (string, error) {
	var out strings.Builder
	var fence string // the opening fence while inside a block
	for line := range strings.Lines(md) {
		m := mdFence.FindStringSubmatch(line)
		switch {
		case fence == "" && m != nil:
			fence = cmp.Or(m[1], m[2])
		case fence != "":
			if closesFence(line, fence) {
				fence = ""
			}
		default:
			out.WriteString(mdCodeSpan.ReplaceAllString(line, ""))
		}
	}
	if fence != "" {
		return "", fmt.Errorf("unclosed code fence %s", fence)
	}
	return out.String(), nil
}

// closesFence reports whether line closes a code block that fence opened: a line of
// nothing but the fence's character, at least as many times.
func closesFence(line, fence string) bool {
	run := strings.TrimSpace(line)
	return len(run) >= len(fence) && strings.Trim(run, fence[:1]) == ""
}

// checkFileURI requires the skill file p to make a plain skill:// URI. The SDK panics
// on a resource URI it cannot parse, and a client would read a name with a space, #, ?
// or % as a different path.
func checkFileURI(p string) error {
	uri := skillScheme + p
	if u, err := url.Parse(uri); err != nil || u.String() != uri || u.Host+u.Path != p {
		return fmt.Errorf("file %s does not make a plain skill:// URI; rename it without spaces, #, ?, %% or non-ASCII characters", p)
	}
	return nil
}

// mimeType is the MIME type of the skill file p with contents data: text/markdown for
// Markdown, text/x-shellscript for a shell script, text/plain for every other text file
// (PowerShell scripts, licenses and version files) and application/octet-stream for a
// file that is not valid UTF-8, which read sends as a blob.
func mimeType(p string, data []byte) string {
	if !utf8.Valid(data) {
		return "application/octet-stream"
	}
	switch path.Ext(p) {
	case ".md":
		return "text/markdown"
	case ".sh":
		return "text/x-shellscript"
	}
	return "text/plain"
}
