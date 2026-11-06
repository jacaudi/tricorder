package a

import . "a/other"

// A dot import makes another package's type look local; it is still
// cross-package.
type dotThing = Thing
