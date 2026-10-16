package at

func plain() int {
	return 0 // want `visible: new clear$`
}

func shadowed() int {
	new := 1
	return new // want `visible: clear$`
}

// A name declared after pos does not shadow the builtin at pos.
func declaredLater() int {
	if true {
		return 0 // want `visible: new clear$`
	}
	new := 2
	return new // want `visible: clear$`
}

func param(clear int) int {
	return clear // want `visible: new$`
}
