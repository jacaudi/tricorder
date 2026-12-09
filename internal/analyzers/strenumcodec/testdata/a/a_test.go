package a

const TierSilver Tier = "silver"

func (r Region) MarshalJSON() ([]byte, error) { return []byte(`"region"`), nil }

func (h *Hue) UnmarshalText(text []byte) error { *h = Hue(text); return nil }
