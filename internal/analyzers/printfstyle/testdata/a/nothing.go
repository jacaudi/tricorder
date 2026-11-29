package a

import (
	"fmt"
	"io"
	"log"
	"testing"
)

// logger has printf methods with non-f siblings.
type logger struct{}

func (logger) Infof(format string, args ...any) { log.Printf(format, args...) }

func (logger) Info(args ...any) { log.Print(args...) }

func (logger) Debugf(format string, args ...any) { log.Printf(format, args...) }

// Debug takes a prefix, so it is not Debugf's sibling.
func (logger) Debug(prefix string, args ...any) { log.Print(args...) }

// outer gets Info and Infof from its embedded logger.
type outer struct{ logger }

// Warnf has a sibling; tracef has none.
func Warnf(format string, args ...any) { log.Printf(format, args...) }

func Warn(args ...any) { log.Print(args...) }

func tracef(format string, args ...any) { log.Printf(format, args...) }

// wrapf is an Errorf wrapper; wrap is its sibling.
func wrapf(format string, args ...any) error { return fmt.Errorf(format, args...) }

func wrap(args ...any) error { return fmt.Errorf("%v", fmt.Sprint(args...)) }

// genericf has explicit type arguments at its call.
func genericf[T any](format string, args ...any) { log.Printf(format, args...) }

func generic[T any](args ...any) { log.Print(args...) }

// UP-108: a call with nothing to format, or exactly "%v" and one operand,
// whose callee has a non-f sibling.

func nothing(w io.Writer, t *testing.T, l logger, o outer, x int, err error) {
	fmt.Printf("hello\n")     // want `^fmt\.Printf has nothing to format; call fmt\.Print instead \(Google style: logging\)$`
	fmt.Fprintf(w, "hello")   // want `^fmt\.Fprintf has nothing to format; call fmt\.Fprint instead`
	_ = fmt.Appendf(nil, "a") // want `^fmt\.Appendf has nothing to format; call fmt\.Append instead`
	log.Printf("done\n")      // want `^log\.Printf has nothing to format; call log\.Print instead`
	log.Fatalf("stop")        // want `^log\.Fatalf has nothing to format; call log\.Fatal instead`
	t.Errorf("failed")        // want `^t\.Errorf has nothing to format; call t\.Error instead`
	(*testing.T).Logf(t, "m") // want `^\(\*testing\.T\)\.Logf has nothing to format; call \(\*testing\.T\)\.Log instead`
	l.Infof("ready")          // want `^l\.Infof has nothing to format; call l\.Info instead`
	o.Infof("ready")          // want `^o\.Infof has nothing to format; call o\.Info instead`
	Warnf("careful")          // want `^Warnf has nothing to format; call Warn instead`
	fmt.Printf("%v", x)       // want `^fmt\.Printf formats one operand with "%v"; call fmt\.Print\(x\) instead \(Google style: logging\)$`
	fmt.Fprintf(w, "%v", x+1) // want `^fmt\.Fprintf formats one operand with "%v"; call fmt\.Fprint\(w, x \+ 1\) instead`
	t.Fatalf("%v", err)       // want `^t\.Fatalf formats one operand with "%v"; call t\.Fatal\(err\) instead`
	l.Infof("%v", x)          // want `^l\.Infof formats one operand with "%v"; call l\.Info\(x\) instead`
	const verb = "%v"
	fmt.Printf(verb, x) // want `^fmt\.Printf formats one operand with "%v"; call fmt\.Print\(x\) instead`
	aVeryLongLoggerVariableNameForThisTest := l
	aVeryLongLoggerVariableNameForThisTest.Infof("ready") // want `^…\.Infof has nothing to format; call …\.Info instead`
}

// Not reported: Errorf, Sprintf, callees without a qualifying sibling, a
// newline that a testing or other non-fmt, non-log sibling would double,
// constant identifiers, formats with directives, other operand counts,
// spread calls and explicit type arguments.

func notNothing(w io.Writer, t *testing.T, l logger, x, y int, args []any) {
	_ = fmt.Errorf("aborted")
	_ = wrapf("aborted")
	_ = fmt.Sprintf("label")
	_ = fmt.Sprintf("%v", x)
	tracef("trace")
	l.Debugf("debug")
	t.Errorf("failed\n")
	l.Infof("ready\n")
	const msg = "hello"
	fmt.Printf(msg)
	fmt.Printf("100%%")
	fmt.Printf("%d", x)
	fmt.Printf("%v %v", x, y)
	fmt.Printf("%v", args...)
	fmt.Printf("x", args...)
	fmt.Printf("%+v", x)
	genericf[int]("generic")
	fmt.Print("x")
	_ = wrap
	generic[int]()
}
