package storage

import "strings"

// MediaURL builds a public URL for a storage key.
// When publicBase is set (direct object/CDN URL), returns {base}/{key}.
// Otherwise uses /media/ proxy path, optionally prefixed by publicURL (site CDN).
func MediaURL(key, publicURL, publicBase string) string {
	key = strings.TrimPrefix(key, "/")
	if publicBase != "" {
		return strings.TrimSuffix(publicBase, "/") + "/" + key
	}
	if publicURL == "" {
		return "/media/" + key
	}
	return strings.TrimSuffix(publicURL, "/") + "/media/" + key
}
