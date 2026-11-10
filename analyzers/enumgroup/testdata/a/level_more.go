package a

// The first block is in another file; a later file's block is reported.
const ( // want `constants of Level are declared in more than one iota block`
	Panic Level = iota
)
