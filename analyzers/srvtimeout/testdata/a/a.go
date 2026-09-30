package a

import (
	"net/http"
	"time"
)

var idle = 2 * time.Minute

func servers(h http.Handler) []*http.Server {
	return []*http.Server{
		{
			Addr:              ":8080",
			Handler:           h,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       idle,
		},
		{Addr: ":8081"}, // want `http.Server without ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout; set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout`
		{ReadHeaderTimeout: time.Second, ReadTimeout: time.Second}, // want `http.Server without WriteTimeout, IdleTimeout;`
		{
			ReadHeaderTimeout: time.Second,
			ReadTimeout:       time.Second,
			WriteTimeout:      0, // want `WriteTimeout <= 0 leaves it unset \(0 falls back to ReadTimeout or no limit; negative disables it\); set a positive duration`
			IdleTimeout:       -1, // want `IdleTimeout <= 0 leaves it unset`
		},
		&http.Server{}, // want `http.Server without ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout;`
	}
}

type server = http.Server

func aliased() *server { return &server{Addr: ":9"} } // want `http.Server without ReadHeaderTimeout`

type other struct{ ReadTimeout time.Duration }

func notServer() other { return other{} }

func assignedLater() *http.Server {
	srv := &http.Server{ // want `http.Server without ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout;`
		Addr: ":9090",
	}
	srv.ReadHeaderTimeout = time.Second
	srv.ReadTimeout = time.Second
	srv.WriteTimeout = time.Second
	srv.IdleTimeout = time.Second
	return srv
}
