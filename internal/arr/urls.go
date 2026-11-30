package arr

import "strings"

func trimURL(base string) string {
	return strings.TrimRight(base, "/")
}

// SonarrSeriesURL builds a UI deep link.
func SonarrSeriesURL(base, slug string, id int) string {
	if slug != "" {
		return trimURL(base) + "/series/" + slug
	}
	return trimURL(base) + "/series/" + itoa(id)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}