package a

const TierSilver Tier = "silver"

func (r Region) MarshalJSON() ([]byte, error) { return []byte(`"region"`), nil }
