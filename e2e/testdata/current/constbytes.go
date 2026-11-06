package fixture

import "io"

// constbytesRepeat converts the header on every iteration; constbytes wants
// it converted once before the loop.
func constbytesRepeat(w io.Writer, n int) error {
	for range n {
		if _, err := w.Write([]byte("header")); err != nil {
			return err
		}
	}
	return nil
}
