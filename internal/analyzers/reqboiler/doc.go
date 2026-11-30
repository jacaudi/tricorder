// Package reqboiler reports a package, typically an HTTP SDK, where 3 or
// more functions each build a request (http.NewRequest*, or the package's
// own newRequest) and send it (a Do, do or send method given a
// *http.Request) in their own body, instead of calling one unexported
// helper that builds, sends, decodes and wraps the error once
// (go-standards §15.1). Each copy is below dupl's threshold, so nothing
// else reports the repetition.
package reqboiler
