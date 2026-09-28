package a

import "crypto/tls"

func configs(v uint16) []*tls.Config {
	return []*tls.Config{
		{MinVersion: tls.VersionTLS13},
		{MinVersion: v},
		{}, // want `tls.Config allows TLS below 1.3`
		{ServerName: "example.com"}, // want `tls.Config allows TLS below 1.3`
		{MinVersion: tls.VersionTLS12}, // want `tls.Config allows TLS below 1.3`
		{MinVersion: 0x0303}, // want `tls.Config allows TLS below 1.3`
	}
}

type tlsConf = tls.Config

func aliased() *tlsConf { return &tlsConf{} } // want `tls.Config allows TLS below 1.3`
