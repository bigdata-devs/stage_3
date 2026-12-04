package runreport

import (
	"strconv"
	"strings"
	"time"
)

func parseLogfmt(line string) map[string]string {
	fields := map[string]string{}
	rest := strings.TrimSpace(line)
	for rest != "" {
		key, value, remainder := nextLogfmtField(rest)
		if key != "" {
			fields[key] = value
		}
		rest = strings.TrimSpace(remainder)
	}
	return fields
}

func nextLogfmtField(text string) (string, string, string) {
	equals := strings.IndexByte(text, '=')
	space := strings.IndexByte(text, ' ')
	if equals < 0 || (space >= 0 && space < equals) {
		if space < 0 {
			return "", "", ""
		}
		return "", "", text[space+1:]
	}
	key, text := text[:equals], text[equals+1:]
	if strings.HasPrefix(text, `"`) {
		value, remainder := quotedValue(text)
		return key, value, remainder
	}
	if space = strings.IndexByte(text, ' '); space < 0 {
		return key, text, ""
	}
	return key, text[:space], text[space+1:]
}

func quotedValue(text string) (string, string) {
	escaped := false
	for position := 1; position < len(text); position++ {
		switch {
		case escaped:
			escaped = false
		case text[position] == '\\':
			escaped = true
		case text[position] == '"':
			value, err := strconv.Unquote(text[:position+1])
			if err != nil {
				value = text[1:position]
			}
			return value, text[position+1:]
		}
	}
	return text[1:], ""
}

func parseTime(text string) (time.Time, bool) {
	moment, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, false
	}
	return moment.UTC(), true
}

func parseList(text string) []string {
	text = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "["), "]")
	items := []string{}
	for _, item := range strings.FieldsFunc(text, func(r rune) bool { return r == ' ' || r == ',' }) {
		items = append(items, item)
	}
	return items
}

func parseMap(text string) map[string]string {
	pairs := map[string]string{}
	text = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "map["), "]")
	for _, pair := range strings.Fields(text) {
		key, value, found := strings.Cut(pair, ":")
		if found {
			pairs[key] = value
		}
	}
	return pairs
}
