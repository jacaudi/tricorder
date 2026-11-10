package a

import (
	"net/http"
	"time"
)

var timeout = 5 * time.Second

func clients() []*http.Client {
	return []*http.Client{
		{Timeout: 30 * time.Second},
		{Timeout: timeout},
		{}, // want `http.Client without a Timeout`
		{Transport: http.DefaultTransport}, // want `http.Client without a Timeout`
		{Timeout: 0}, // want `http.Client without a Timeout`
		{Timeout: -1}, // want `http.Client without a Timeout`
		&http.Client{}, // want `http.Client without a Timeout`
	}
}

type client = http.Client

func aliased() *client { return &client{} } // want `http.Client without a Timeout`
