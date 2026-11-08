package fixture

// DocphraseReady returns true if the fixture is ready; docphrase wants "reports whether".
func DocphraseReady() bool { return true }

// DocphraseOld returns one. Deprecated: use DocphraseNew; docphrase wants its own paragraph.
func DocphraseOld() int { return 1 }

// DocphraseNew returns two.
func DocphraseNew() int {
	// TODO: docphrase wants an owner.
	return 2
}
