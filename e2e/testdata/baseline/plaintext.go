// Package baseline plants plaintext transports (GS-55) and hard-coded secrets (GS-54).
package baseline

import (
	"net/http"
	"time"

	"example.com/baseline/credentials/insecure"
	"example.com/baseline/grpc"
)

// Serve starts plaintext listeners.
func Serve(h http.Handler) error {
	if err := http.ListenAndServe(":8080", h); err != nil {
		return err
	}
	srv := &http.Server{Addr: ":8081", Handler: h, ReadHeaderTimeout: time.Second}
	return srv.ListenAndServe()
}

// ServeTLS serves TLS: no finding.
func ServeTLS(h http.Handler) error {
	srv := &http.Server{Addr: ":8443", Handler: h, ReadHeaderTimeout: time.Second}
	return srv.ListenAndServeTLS("cert.pem", "key.pem")
}

// ServeBehindIngress opts out of TLS with a reason: no finding.
func ServeBehindIngress(h http.Handler) error {
	srv := &http.Server{Addr: ":8082", Handler: h, ReadHeaderTimeout: time.Second}
	return srv.ListenAndServe() //nolint:forbidigo // TLS terminates at the ingress
}

// Dial returns plaintext gRPC options.
func Dial() (grpc.DialOption, insecure.Credentials) {
	return grpc.WithInsecure(), insecure.NewCredentials()
}
