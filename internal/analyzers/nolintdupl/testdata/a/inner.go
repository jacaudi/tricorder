package a

//nolint:dupl // twin of allowlist.go by design // want `^//nolint:dupl is not on the line before package`
func inner() {}

//nolint:gocyclo // other linters are not checked
func other() {}

func _() {
	_ = inner //nolint:dupl // twin of allowlist.go // want `^//nolint:dupl is not on the line before package`
}

//nolint:lll,dupl // twin of allowlist.go // want `^//nolint:dupl is not on the line before package`
func listed() {}
