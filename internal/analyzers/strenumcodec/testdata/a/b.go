package a

func (c *Color) UnmarshalText(text []byte) error { *c = Color(text); return nil }
