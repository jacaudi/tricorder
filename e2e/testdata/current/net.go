package fixture

import (
	"crypto/tls"
	"net/http"
)

func client() *http.Client {
	return &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}},
	}
}
