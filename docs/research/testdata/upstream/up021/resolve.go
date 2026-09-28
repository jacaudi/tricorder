package up021

import nurl "net/url" // UP-21: collision with local var url renamed without pkg suffix (want urlpkg)

// Resolve returns the path of raw.
func Resolve(raw string) (string, error) {
	url, err := nurl.Parse(raw)
	if err != nil {
		return "", err
	}
	return url.Path, nil
}
