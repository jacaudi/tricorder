package a

type Frame struct {
	hdr [4]byte
}

func rangeInt(s, other []int, arr [3]int, p *[3]int, f *Frame) {
	for i := range len(s) { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
	for i := range len(other) { // bound of another slice
		s[i] = 0
	}
	for i := range 10 { // a constant bound
		s[i] = 0
	}
	for i := range len(arr) { // want `^loop zeroes every element of arr one at a time; use clear\(arr\[:\]\) \(Go 1\.21\)$`
		arr[i] = 0
	}
	for i := range len(p) { // want `^loop zeroes every element of p one at a time; use clear\(p\[:\]\) \(Go 1\.21\)$`
		p[i] = 0
	}
	for i := range len(f.hdr) { // want `use clear\(f\.hdr\[:\]\)`
		f.hdr[i] = 0
	}
	for i := range len(arr) { // not zero
		arr[i] = 1
	}
	for i := range len(p) { // a different array
		arr[i] = 0
	}
}
