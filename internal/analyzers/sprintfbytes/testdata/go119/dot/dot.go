// Package dot calls fmt.Sprintf through a dot import, which the rule does
// not match (design D106).
package dot

import . "fmt"

func dotImported(n int) []byte {
	return []byte(Sprintf("n=%d", n))
}
