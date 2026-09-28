// Package up021 shows import renames that break naming rules.
package up021

import (
	u "net/url"        // UP-21: alias differs across files (resolve.go uses nurl)
	str_conv "strconv" // UP-21: alias breaks package-name rules (underscore)

	dur "google.golang.org/protobuf/types/known/durationpb" // UP-21: proto import alias lacks pb suffix
)

// Seconds returns d's seconds as text.
func Seconds(d *dur.Duration) string { return str_conv.FormatInt(d.GetSeconds(), 10) }

// Scheme returns the scheme of raw.
func Scheme(raw string) (string, error) {
	p, err := u.Parse(raw)
	if err != nil {
		return "", err
	}
	return p.Scheme, nil
}
