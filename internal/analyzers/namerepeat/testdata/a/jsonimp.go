package a

import "encoding/json"

// The rename of jsonStr to json would collide with the import in this file.
const jsonStr = "x"

var _ = json.Marshal
