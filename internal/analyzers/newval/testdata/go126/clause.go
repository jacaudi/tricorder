package a

import "time"

// --- Declarations in a case or select clause body: the clause lists its
// statements like a block does. ---

func caseBody(op int) *int {
	switch op {
	case 1:
		x := 30
		return &x // want `x is declared only to take its address; use new\(30\)`
	}
	return nil
}

func defaultBody(op int) *int {
	switch op {
	default:
		x := 31
		return &x // want `x is declared only to take its address; use new\(31\)`
	}
}

func typeSwitchBody(v any) *int {
	switch v.(type) {
	case int:
		x := 32
		return &x // want `x is declared only to take its address; use new\(32\)`
	}
	return nil
}

func selectBody(ch chan int) *int {
	select {
	case <-ch:
		x := 33
		return &x // want `x is declared only to take its address; use new\(33\)`
	}
}

func selectDefault(ch chan int) *int {
	select {
	case <-ch:
		return nil
	default:
		x := 35
		return &x // want `x is declared only to take its address; use new\(35\)`
	}
}

// The statement shares the clause's colon line, so deleting its line would
// delete the case: reported, no fix.
func sameLineAsColon(op int) *int {
	switch op {
	case 1: x := 34
		return &x // want `x is declared only to take its address; use new\(34\)`
	}
	return nil
}

func sameLineAsComm(ch chan int) *int {
	select {
	case <-ch: x := 36
		return &x // want `x is declared only to take its address; use new\(36\)`
	}
}

func caseNonConstant(op int) *time.Time {
	switch op {
	case 1:
		s := time.Now()
		return &s // want `s is declared only to take its address; use new\(time.Now\(\)\) \(Go 1.26\)$`
	}
	return nil
}

func caseNonConstantGap(op int) *time.Time {
	switch op {
	case 1:
		s := time.Now()
		mutate()
		return &s
	}
	return nil
}

func caseLiteral(op int) *point {
	switch op {
	case 1:
		p := point{1, 2}
		return &p // want `p is declared only to take its address; use &point\{1, 2\} \(Effective Go`
	}
	return nil
}

func caseZero(op int) *point {
	switch op {
	case 1:
		var p point
		return &p // want `p is declared only to take its address; use new\(point\) \(Google style`
	}
	return nil
}

// A loop in the clause between the declaration and &x still bars the report.
func caseLoop(op int) []*int {
	var ps []*int
	switch op {
	case 1:
		x := 30
		for range 3 {
			ps = append(ps, &x)
		}
	}
	return ps
}

// A declaration in one clause is not in scope of the next.
func caseOtherClause(op int) *int {
	var p *int
	switch op {
	case 1:
		x := 30
		_ = x
	case 2:
		x := 40
		p = &x // want `x is declared only to take its address; use new\(40\)`
	}
	return p
}

// A loop around the switch re-runs the declaration with the clause.
func caseInLoop(ops []int) []*int {
	var ps []*int
	for _, op := range ops {
		switch op {
		case 1:
			x := 30
			ps = append(ps, &x) // want `x is declared only to take its address; use new\(30\)`
		}
	}
	return ps
}
