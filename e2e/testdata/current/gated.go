package fixture

import "fmt"

func timeout() *int {
	t := 30
	return &t
}

func render(n int) []byte {
	return []byte(fmt.Sprintf("n=%d", n))
}

func renderAll(format string, args []any) []byte {
	return []byte(fmt.Sprintf(format, args...))
}

func label(n int) *string {
	s := fmt.Sprint(n)
	return &s
}
