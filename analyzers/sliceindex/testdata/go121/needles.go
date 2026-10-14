package a

type Config struct {
	Name string
	Item *item
	item
}

type ptrWrap struct {
	*item
}

var defaultName = "x"

// slices.Index evaluates its needle before the search, where the loop
// evaluates it only for a non-empty slice: a needle that can panic takes the
// IndexFunc message (design §5.2, gate B1).
func directNeedles(s []string, ids []int, cfg Config, pcfg *Config) (int, int, int, int) {
	var a, b, c, d int
	a = func() int {
		for i, v := range s { // want `use slices\.Index\(s, cfg\.Name\)`
			if v == cfg.Name {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range s { // want `use slices\.Index\(s, defaultName\)`
			if v == defaultName {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range s { // want `use slices\.Index\(s, "a" \+ "b"\)`
			if v == "a"+"b" {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == pcfg.Item.ID {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d
}

func panickyNeedles(s []string, ids []int, o *item, m map[int]string, k int, p, q int, w ptrWrap, cfg Config) (int, int, int, int, int) {
	var a, b, c, d, e int
	a = func() int {
		for i, v := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if v == o.Name {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if v == m[k] {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == p/q {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == w.ID {
				return i
			}
		}
		return -1
	}()
	e = func() int {
		for i, v := range ids { // want `use slices\.IndexFunc\(ids, <predicate>\)`
			if v == cfg.Item.ID {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d, e
}
