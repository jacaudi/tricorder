package a

import "net/http"

// Buffer implements io.Writer through a pointer receiver.
type Buffer struct{}

func (b *Buffer) Write(p []byte) (int, error) { return len(p), nil }

func (w *Buffer) Flush() {}

func (r *Buffer) Reset() {} // want `^receiver r does not abbreviate Buffer; use a one or two letter abbreviation of the type`

func (x *Buffer) Other() {} // want `^receiver x does not abbreviate Buffer; use a one or two letter abbreviation of the type`

// Sink implements io.Writer only on *Sink; the value receiver's type is judged
// by its pointer method set.
type Sink struct{}

func (s *Sink) Write(p []byte) (int, error) { return len(p), nil }

func (w Sink) Name() string { return "" }

// Source implements io.Reader.
type Source struct{}

func (s *Source) Read(p []byte) (int, error) { return 0, nil }

func (r *Source) Name() string { return "" }

func (w *Source) Wrong() {} // want `^receiver w does not abbreviate Source; use a one or two letter abbreviation of the type`

// Plain implements neither.
type Plain struct{}

func (w *Plain) Name() {} // want `^receiver w does not abbreviate Plain; use a one or two letter abbreviation of the type`

func (r *Plain) Size() {} // want `^receiver r does not abbreviate Plain; use a one or two letter abbreviation of the type`

// Stringy has a Write whose signature is not io.Writer's.
type Stringy struct{}

func (s *Stringy) Write(p string) (int, error) { return len(p), nil }

func (w *Stringy) Name() {} // want `^receiver w does not abbreviate Stringy; use a one or two letter abbreviation of the type`

// Fielded has a field named Write, not a method.
type Fielded struct {
	Write func(p []byte) (int, error)
}

func (w *Fielded) Name() {} // want `^receiver w does not abbreviate Fielded; use a one or two letter abbreviation of the type`

// Logger gets Write from the embedded Buffer.
type Logger struct{ Buffer }

func (w *Logger) Name() {}

type Plainer struct{ Plain }

func (w *Plainer) Name() {} // want `^receiver w does not abbreviate Plainer; use a one or two letter abbreviation of the type`

// Recorder implements http.ResponseWriter, which includes io.Writer.
type Recorder struct{ header http.Header }

func (r *Recorder) Header() http.Header { return r.header }

func (r *Recorder) Write(p []byte) (int, error) { return len(p), nil }

func (r *Recorder) WriteHeader(int) {}

func (w *Recorder) Status() int { return 0 }

// Metrics gets ResponseWriter from an embedded interface.
type Metrics struct{ http.ResponseWriter }

func (w *Metrics) Count() int { return 0 }

func (r *Metrics) Rate() int { return 0 } // want `^receiver r does not abbreviate Metrics; use a one or two letter abbreviation of the type`

// Drum is a generic type that implements io.Writer.
type Drum[T any] struct{}

func (d *Drum[T]) Write(p []byte) (int, error) { return len(p), nil }

func (w *Drum[T]) Name() {}

func (r *Drum[T]) Size() {} // want `^receiver r does not abbreviate Drum; use a one or two letter abbreviation of the type`

// Valve implements io.Writer; P is an alias for a pointer to it, so the
// receiver's type is *Valve spelled through an alias.
type Valve struct{}

func (v *Valve) Write(p []byte) (int, error) { return len(p), nil }

type P = *Valve

func (w P) Open() {}

func (v P) Close() {}

func (p P) Alias() {}

func (x P) Neither() {} // want `^receiver x does not abbreviate P; use a one or two letter abbreviation of the type`
