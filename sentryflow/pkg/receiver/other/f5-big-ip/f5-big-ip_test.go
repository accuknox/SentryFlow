// SPDX-License-Identifier: Apache-2.0
// Copyright 2024 Authors of SentryFlow

package f5bigip

import (
	"encoding/base64"
	"testing"

	"go.uber.org/zap"
)

func TestParseF5LogLineRejectsMissingBoundaryMarkers(t *testing.T) {
	logger := zap.NewNop().Sugar()

	if event := parseF5LogLine("an incomplete F5 log line", logger); event != nil {
		t.Fatalf("expected malformed line to be rejected, got %#v", event)
	}
}

func TestDecodeUTF8Body(t *testing.T) {
	tests := []struct {
		name string
		body []byte
		want string
	}{
		{name: "text", body: []byte("valid UTF-8 ✓"), want: "valid UTF-8 ✓"},
		{name: "binary", body: []byte{0x00, 0x01, 0xff, 0xfe}, want: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoded := base64.StdEncoding.EncodeToString(test.body)
			if got := decodeUTF8Body(encoded); got != test.want {
				t.Fatalf("decodeUTF8Body() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDecodeUTF8BodyRejectsInvalidBase64(t *testing.T) {
	if got := decodeUTF8Body("not-base64"); got != "" {
		t.Fatalf("decodeUTF8Body() = %q, want empty body", got)
	}
}

func TestParseF5LogLineRejectsTooFewFixedFields(t *testing.T) {
	logger := zap.NewNop().Sugar()
	line := HSL_START + " http / GET query 10.0.0.1 1234 10.0.0.2 80 HTTP/1.1 200 " + HSL_END

	if event := parseF5LogLine(line, logger); event != nil {
		t.Fatalf("expected line with fewer than 12 fixed fields to be rejected, got %#v", event)
	}
}
