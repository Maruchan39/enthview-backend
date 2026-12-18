package url

import (
	"fmt"
	"net/url"
	"strings"
)

// Parse extracts url query array params to a string map based on a given array key
func Parse(values url.Values, key string) map[string]string {
	list := make(map[string]string)
	for k, v := range values {
		if strings.HasPrefix(k, fmt.Sprintf("%s[", key)) && strings.HasSuffix(k, "]") {
			field := k[len(key)+1 : len(k)-1] // extract what's inside the brackets
			list[field] = v[0]                // use the first value only
		}
	}
	return list
}
