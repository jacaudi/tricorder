package rulesurl

import "testing"

func TestTRAndTM(t *testing.T) {
	if got, want := TR("ctxname"), Base+"#tr-ctxname"; got != want {
		t.Errorf("TR(ctxname) = %q, want %q", got, want)
	}
	if got, want := TM("singleimpl"), Base+"#tm-singleimpl"; got != want {
		t.Errorf("TM(singleimpl) = %q, want %q", got, want)
	}
}
