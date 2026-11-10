package main

import (
	"encoding/json"
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// The defaults before -ldflags -X injection or the build info fills them in.
const (
	devVersion = "dev"
	unknown    = "unknown"
)

// Set by -ldflags -X (go-standards §9.2).
var (
	version = devVersion
	commit  = unknown
	date    = unknown
)

// versionInfo is what the version command prints and the server reports as its version.
type versionInfo struct {
	Version, Commit, Date string
}

// withBuildInfo fills each field still at its default from the build info, as a
// binary built without -ldflags (go install module@vX, or a plain go build) carries
// it (personal Go standards §9.2). A nil info changes nothing. It is the pattern of
// cmd/tricorder-module/version.go.
func (v versionInfo) withBuildInfo(info *debug.BuildInfo) versionInfo {
	if info == nil {
		return v
	}
	if v.Version == devVersion && info.Main.Version != "" && info.Main.Version != "(devel)" {
		v.Version = info.Main.Version
	}
	for _, s := range info.Settings {
		switch {
		case s.Key == "vcs.revision" && v.Commit == unknown:
			v.Commit = s.Value
		case s.Key == "vcs.time" && v.Date == unknown:
			v.Date = s.Value
		}
	}
	return v
}

// currentVersion returns the -ldflags values, or the build info's.
func currentVersion() versionInfo {
	info, _ := debug.ReadBuildInfo() // nil when the binary carries none
	return versionInfo{version, commit, date}.withBuildInfo(info)
}

// versionJSON is the version command's --json shape.
type versionJSON struct {
	Message string `json:"message"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

func newVersionCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the tricorder-mcp version",
		Long: `Print the version, commit and build date of tricorder-mcp: one line of text,
or with --json an object holding a message, the version, the commit and the
date.

  tricorder-mcp version
  tricorder-mcp version --json`,
		Example: `  tricorder-mcp version
  tricorder-mcp version --json`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			v := currentVersion()
			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(versionJSON{"tricorder-mcp " + v.Version, v.Version, v.Commit, v.Date})
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "tricorder-mcp %s (commit %s, built %s)\n", v.Version, v.Commit, v.Date)
			return err
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the version as JSON")
	return cmd
}
