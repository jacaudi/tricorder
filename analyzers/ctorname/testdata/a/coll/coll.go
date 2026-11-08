package coll

// Coll is the package's type.
type Coll struct{}

// New is already taken, so New cannot be advised for NewColl.
func New() *Coll { return nil }

// NewColl would collide with New.
func NewColl() *Coll { return nil }

// NewThing is already taken, so NewThing cannot be advised for NewCollThing.
func NewThing() *Coll { return nil }

// NewCollThing would collide with NewThing.
func NewCollThing() *Coll { return nil }

// NewCollOther has a free advised name.
func NewCollOther() *Coll { return nil } // want `^NewCollOther repeats the package name; call it NewOther \(Google style: repetitive with package\)$`
