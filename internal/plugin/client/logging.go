package client

import (
	"bytes"
	"encoding/json/jsontext"
	"log/slog"
	"regexp"
	"strings"
)

type debugLogger struct {
	*slog.Logger
}

var re = regexp.MustCompile("jsonrpc2: (-->|<--) (?P<type>[a-z]*)")

func (l *debugLogger) Printf(format string, v ...any) {
	matches := re.FindStringSubmatch(format)
	switch matches[2] {
	case "request":
		l.Debug("jsonrpc request", slog.Any("count", v[0]), slog.Any("method", v[1]), payload("param", v, 2))
	case "result":
		l.Debug("jsonrpc response", slog.Any("count", v[0]), slog.Any("method", v[1]), payload("param", v, 2))
	case "notif":
		l.Debug("jsonrpc notification", slog.Any("method", v[0]), payload("param", v, 1))
	}
}

// payload renders the raw JSON at v[idx] pretty-printed, so multi-line output
// skips the quote-escape path in the text handler.
func payload(key string, v []any, idx int) slog.Attr {
	if idx < len(v) {
		if b, ok := v[idx].([]byte); ok {
			if out, ok := prettyJSON(b); ok {
				return slog.String(key, out)
			}
			return slog.String(key, string(b))
		}
	}
	return slog.Any(key, nil)
}

func prettyJSON(b []byte) (string, bool) {
	dec := jsontext.NewDecoder(bytes.NewReader(b), jsontext.PreserveRawStrings(true))
	v, err := dec.ReadValue()
	if err != nil {
		return "", false
	}
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf, jsontext.Multiline(true), jsontext.WithIndent("  "))
	if err := enc.WriteValue(v); err != nil {
		return "", false
	}
	return strings.TrimSuffix(buf.String(), "\n"), true
}
