package urlext

import "net/url"

func IsLocalFile(val *url.URL) (p string, ok bool) {
	if val == nil {
		return "", false
	}

	if val.IsAbs() {
		if val.Scheme == "file" && val.Host == "" {
			return val.Path, true
		}

		return "", false
	}

	return val.Path, true
}
