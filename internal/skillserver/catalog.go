package skillserver

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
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

// mdLink finds the target of an inline Markdown link or image: [text](target).
var mdLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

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
		uri := skillScheme + p
		sum := sha256.Sum256(data)
		resources = append(resources, skillResource{uri, "sha256:" + hex.EncodeToString(sum[:]), int64(len(data))})
		c.files[uri] = skillContent{data, mimeType(p)}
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
	if len(resources) > maxResources {
		return skillEntry{}, fmt.Errorf("skill %s has %d resources; the limit is %d", dir, len(resources), maxResources)
	}
	if total > maxSkillBytes {
		return skillEntry{}, fmt.Errorf("skill %s is %d bytes; the limit is %d", dir, total, maxSkillBytes)
	}
	fm, err := parseFrontmatter(skillMD.data)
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
	if err := c.checkLinks(dir, skillMD.data); err != nil {
		return skillEntry{}, fmt.Errorf("%s/%s: %w", dir, skillFile, err)
	}
	return skillEntry{URI: uri, Frontmatter: fm, Resources: resources}, nil
}

// checkLinks requires every relative link of a skill's SKILL.md to name a file of
// that skill: a host follows it as a skill:// resource, and only the skill's own
// files are served. A link with a scheme, a mailto: link and a bare #anchor are not
// relative links; a #fragment on a relative one is dropped.
func (c *catalog) checkLinks(dir string, skillMD []byte) error {
	for _, m := range mdLink.FindAllSubmatch(skillMD, -1) {
		link := string(m[1])
		if strings.Contains(link, "://") || strings.HasPrefix(link, "#") || strings.HasPrefix(link, "mailto:") {
			continue
		}
		target, _, _ := strings.Cut(link, "#")
		clean := path.Clean(target)
		if !fs.ValidPath(clean) {
			return fmt.Errorf("link %s leaves the skill directory", link)
		}
		if _, ok := c.files[skillScheme+dir+"/"+clean]; !ok {
			return fmt.Errorf("link %s does not resolve to a file of the skill", link)
		}
	}
	return nil
}

// mimeType is the MIME type of the skill file p: text/markdown for Markdown,
// text/x-shellscript for a shell script and text/plain for every other file
// (PowerShell scripts, licenses and version files).
func mimeType(p string) string {
	switch path.Ext(p) {
	case ".md":
		return "text/markdown"
	case ".sh":
		return "text/x-shellscript"
	}
	return "text/plain"
}
