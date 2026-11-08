package a

type Shape struct{}

func (b *Shape) Wrong() {} // want `^receiver b does not abbreviate Shape; use a one or two letter abbreviation of the type \(Google style: receiver names\)$`

func (b Shape) WrongValue() {} // want `^receiver b does not abbreviate Shape; use a one or two letter abbreviation of the type \(Google style: receiver names\)$`

func (b (*Shape)) WrongParen() {} // want `^receiver b does not abbreviate Shape; use a one or two letter abbreviation of the type`

func (s *Shape) Right() {}

func (S *Shape) RightUpper() {}

// Only the first letter is compared.
func (sx *Shape) FirstLetter() {}

func (xs *Shape) FirstLetterWrong() {} // want `^receiver xs does not abbreviate Shape; use a one or two letter abbreviation of the type`

// Any word of the type name counts.
type ServerRunner struct{}

func (sr *ServerRunner) First() {}

func (rs *ServerRunner) Second() {}

func (x *ServerRunner) None() {} // want `^receiver x does not abbreviate ServerRunner; use a one or two letter abbreviation of the type`

type HTTPServer struct{}

func (h *HTTPServer) Initialism() {}

func (s *HTTPServer) AfterInitialism() {}

func (x *HTTPServer) Neither() {} // want `^receiver x does not abbreviate HTTPServer; use a one or two letter abbreviation of the type`

type S3Bucket struct{}

func (b *S3Bucket) Digits() {}

func (x *S3Bucket) DigitsWrong() {} // want `^receiver x does not abbreviate S3Bucket; use a one or two letter abbreviation of the type`

// The type's base name is the one without type arguments.
type List[T any] struct{}

func (l *List[T]) Right() {}

func (x *List[T]) Wrong() {} // want `^receiver x does not abbreviate List; use a one or two letter abbreviation of the type`

type Pair[K comparable, V any] struct{}

func (p *Pair[K, V]) Right() {}

func (x *Pair[K, V]) Wrong() {} // want `^receiver x does not abbreviate Pair; use a one or two letter abbreviation of the type`

// An alias counts under its own name and under the name of the type it stands for.
type Widget struct{}

type Thing = Widget

func (w *Thing) Target() {}

func (t *Thing) Alias() {}

func (x *Thing) Neither() {} // want `^receiver x does not abbreviate Thing; use a one or two letter abbreviation of the type`

// Three or more letters are revive receiver-naming's, and so are the blank and
// the missing name.
func (this *Shape) This() {}

func (self *Shape) Self() {}

func (shape *Shape) Long() {}

func (_ *Shape) Blank() {}

func (*Shape) Unnamed() {}

func (Shape) UnnamedValue() {}
