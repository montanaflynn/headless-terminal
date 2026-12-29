package main

import (
	"strings"
	"testing"
)

func TestSendLiteralLessThanHint(t *testing.T) {
	for _, tc := range []struct{ input, cause string }{
		{"<", "unterminated"},
		{`:%s/\<parse_timeout\>/parse_duration/g<CR>`, "unknown key name"},
	} {
		err := cmdSend([]string{"S", tc.input})
		if err == nil || !strings.Contains(err.Error(), tc.cause) || !strings.Contains(err.Error(), "<lt>") || !strings.Contains(err.Error(), "--raw") {
			t.Errorf("send %q: want %q with <lt> and --raw hints, got %v", tc.input, tc.cause, err)
		}
	}
}
