package cmddoc

import "testing"

func TestCommandName(t *testing.T) {
	tests := []struct {
		name    string
		pkgPath string
		dir     string
		want    string
	}{
		{name: "last_path_element", pkgPath: "example.com/m/cmd/serve", dir: "/src/other", want: "Serve"},
		{name: "module_root", pkgPath: "example.com/fleet-cli", dir: "/src/humorous-armadillo", want: "Fleet-cli"},
		{name: "hyphen_kept", pkgPath: "example.com/m/cmd/diyddns-client", dir: "/src/x", want: "Diyddns-client"},
		{name: "major_version_skipped", pkgPath: "example.com/foo/v2", dir: "/src/foo", want: "Foo"},
		{name: "v1_is_a_name", pkgPath: "example.com/foo/v1", dir: "/src/foo", want: "V1"},
		{name: "leading_zero_is_a_name", pkgPath: "example.com/foo/v02", dir: "/src/foo", want: "V02"},
		{name: "single_element_version_is_a_name", pkgPath: "v2", dir: "/src/foo", want: "V2"},
		{name: "file_arguments_use_the_directory", pkgPath: "command-line-arguments", dir: "/src/étoile", want: "Étoile"},
		{name: "file_arguments_skip_a_version_directory", pkgPath: "command-line-arguments", dir: "/src/foo/v3", want: "Foo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := commandName(tt.pkgPath, tt.dir); got != tt.want {
				t.Errorf("commandName(%q, %q) = %q, want %q", tt.pkgPath, tt.dir, got, tt.want)
			}
		})
	}
}
