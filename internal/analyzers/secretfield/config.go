package secretfield

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// secretWords are the lower-cased name fragments that mark a secret.
func secretWords() []string {
	return []string{"password", "passwd", "secret", "token", "apikey", "privatekey", "credential"}
}

// locationSuffixes are the lower-cased name endings that mark a secret's
// location or digest rather than its value (TokenURL, PasswordFile).
func locationSuffixes() []string {
	return []string{"hash", "sealed", "id", "ref", "url", "uri", "path", "file", "name", "endpoint", "env"}
}

// checkConfigFields reports string or []byte fields, embedded ones included,
// with secret-like names in a struct that carries config tags, which marks
// it as config decoded from files and the environment.
func checkConfigFields(pass *analysis.Pass, tn *types.TypeName) {
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok || !hasConfigTag(st) {
		return
	}
	for f := range st.Fields() {
		if isSecret(f.Type()) || (!isString(f.Type()) && !isByteSlice(f.Type())) {
			continue
		}
		if looksSecret(f.Name()) {
			pass.Reportf(f.Pos(), "config field %s looks like a secret; make it a Secret (go-standards §15.2)", f.Name())
		}
	}
}

// hasConfigTag reports whether any field of st has a tag of a config
// decoder: mapstructure (Viper), env (caarlos0/env), envconfig or koanf.
func hasConfigTag(st *types.Struct) bool {
	for i := range st.NumFields() {
		for _, key := range []string{"mapstructure", "env", "envconfig", "koanf"} {
			if hasTagKey(st.Tag(i), key) {
				return true
			}
		}
	}
	return false
}

// hasTagKey reports whether the struct tag has key, in the conventional
// key:"value" form. It matches the key only at the start of the tag or after
// a space, so "xmapstructure" is not "mapstructure". (reflect.StructTag would
// do this, but depguard keeps reflect out of library code, go-standards §5.4.)
func hasTagKey(tag, key string) bool {
	for field := range strings.FieldsSeq(tag) {
		if strings.HasPrefix(field, key+`:"`) {
			return true
		}
	}
	return false
}

// looksSecret reports whether a field name contains a secret word and does
// not end in a location suffix.
func looksSecret(name string) bool {
	lower := strings.ToLower(name)
	if slices.ContainsFunc(locationSuffixes(), func(suffix string) bool { return strings.HasSuffix(lower, suffix) }) {
		return false
	}
	return slices.ContainsFunc(secretWords(), func(word string) bool { return strings.Contains(lower, word) })
}
