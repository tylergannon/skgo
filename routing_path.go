package skgo

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Kit decode_pathname splits on literal %25, decodes URI (not component)
// escapes, then rejoins. Reserved escapes such as %2F must survive matching.
// All dynamic request paths use this before execMatchedParams decodes captures.
func decodePathname(path string) (string, error) {
	parts := strings.Split(path, "%25")
	for i, part := range parts {
		var b strings.Builder
		for j := 0; j < len(part); {
			if part[j] != '%' {
				b.WriteByte(part[j])
				j++
				continue
			}
			if j+2 >= len(part) {
				return "", fmt.Errorf("malformed pathname")
			}
			decoded, err := url.PathUnescape(part[j : j+3])
			if err != nil {
				return "", err
			}
			if strings.ContainsRune(";/?:@&=+$,#", rune(decoded[0])) {
				b.WriteString(part[j : j+3])
			} else {
				b.WriteString(decoded)
			}
			j += 3
		}
		parts[i] = b.String()
		if !utf8.ValidString(parts[i]) {
			return "", fmt.Errorf("malformed pathname UTF-8")
		}
	}
	return strings.Join(parts, "%25"), nil
}

func requestRoutingPath(u *url.URL) (string, bool) {
	path, err := decodePathname(u.EscapedPath())
	if err != nil {
		return "", false
	}
	return normalizePath(path)
}

// Kit emits a negative lookahead for a required parameter separated
// from another by a literal. RE2 has no lookahead. Match lazily, then
// reject a capture that skipped the first separator to match a later one.
type kitRoute struct {
	pattern *regexp.Regexp
	stops   []paramStop
}

type paramStop struct {
	group     int
	separator *regexp.Regexp
}

func compileKitRoute(src string) (*kitRoute, error) {
	const prefix = "([^/](?:(?!"
	const suffix = ")[^/])*?)"
	var route kitRoute
	var b strings.Builder
	group := 0
	for len(src) != 0 {
		switch {
		case src[0] == '\\' && len(src) > 1:
			b.WriteString(src[:2])
			src = src[2:]
		case strings.HasPrefix(src, "[^]"):
			// JavaScript's rest class includes newlines.
			b.WriteString(`[\s\S]`)
			src = src[3:]
		case strings.HasPrefix(src, prefix):
			separator, rest, ok := strings.Cut(src[len(prefix):], suffix)
			if !ok || separator == "" {
				return nil, fmt.Errorf("invalid Kit route separator")
			}
			re, err := regexp.Compile(separator)
			if err != nil {
				return nil, err
			}
			group++
			route.stops = append(route.stops, paramStop{group, re})
			b.WriteString("([^/]+?)")
			src = rest
		default:
			if src[0] == '(' && !strings.HasPrefix(src, "(?:") {
				group++
			}
			b.WriteByte(src[0])
			src = src[1:]
		}
	}
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, err
	}
	if len(route.stops) > 0 && group != re.NumSubexp() {
		return nil, fmt.Errorf("unexpected Kit route capture count")
	}
	route.pattern = re
	return &route, nil
}

func (r *kitRoute) FindStringSubmatchIndex(path string) []int {
	loc := r.pattern.FindStringSubmatchIndex(path)
	if loc == nil {
		return nil
	}
	for _, stop := range r.stops {
		start, end := loc[2*stop.group], loc[2*stop.group+1]
		if start < 0 {
			continue
		}
		// The first character is mandatory even when it is the separator.
		_, size := utf8.DecodeRuneInString(path[start:end])
		from := start + size
		if m := stop.separator.FindStringIndex(path[from:]); m != nil && from+m[0] < end {
			return nil
		}
	}
	return loc
}

func (r *kitRoute) MatchString(path string) bool {
	if len(r.stops) == 0 {
		return r.pattern.MatchString(path)
	}
	return r.FindStringSubmatchIndex(path) != nil
}
