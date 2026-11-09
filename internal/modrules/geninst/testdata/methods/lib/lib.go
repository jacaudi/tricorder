// Package lib is importable. A generic method is judged by its own name.
package lib

type secret struct{}

// Map is exported, so another module can reach it through New.
func (secret) Map[U any](u U) U { return u }

func New() secret { return secret{} }

type Open struct{}

func (Open) Map[U any](u U) U { return u }

// mapOne is unexported, whatever its receiver.
func (Open) mapOne[U any](u U) U { return u }

func use() {
	_ = secret{}.Map(1)
	_ = Open{}.Map("s")
	_ = Open{}.mapOne(1)
}
