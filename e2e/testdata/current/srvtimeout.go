package fixture

import "net/http"

func newServer() *http.Server { return &http.Server{Addr: ":8080"} }
