package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestAccountRead(t *testing.T) {
	// Other buckets and notifications must not replace Codex's own windows.
	responses := `{"id":1,"result":{}}
{"method":"account/updated","params":{}}
{"id":2,"result":{"account":{"type":"chatgpt","email":"alex@example.com"}}}
{"id":3,"result":{"rateLimits":{"primary":{"windowDurationMins":300,"usedPercent":3}},"rateLimitsByLimitId":{"codex":{"primary":{"windowDurationMins":10080,"usedPercent":100,"resetsAt":1800500000},"secondary":{"windowDurationMins":300,"usedPercent":38,"resetsAt":1800000000}}}}}
`
	var requests strings.Builder
	client := appServer{&requests, bufio.NewScanner(strings.NewReader(responses))}
	var b balance
	if err := client.read(&b, nil); err != nil {
		t.Fatal(err)
	}
	if b.Email != "alex***@example.com" || b.FiveHour == nil || *b.FiveHour != 62 || b.Weekly == nil || *b.Weekly != 0 {
		t.Fatalf("unexpected account result: %+v", b)
	}
	if b.FiveHourResetsAt != 1800000000 || b.WeeklyResetsAt != 1800500000 {
		t.Fatalf("unexpected reset times: %+v", b)
	}
	decoder := json.NewDecoder(strings.NewReader(requests.String()))
	for _, method := range []string{"initialize", "initialized", "account/read", "account/rateLimits/read"} {
		var call struct{ Method string }
		if err := decoder.Decode(&call); err != nil || call.Method != method {
			t.Fatalf("wanted %s, got %s (%v)", method, call.Method, err)
		}
	}
}

func TestMaskEmail(t *testing.T) {
	for email, want := range map[string]string{
		"alexander@example.com": "alex***@example.com",
		"ab@example.org":        "ab***@example.org",
		"我的账号名@example.net":     "我的账号***@example.net",
		"missing-domain":        "",
	} {
		if got := maskEmail(email); got != want {
			t.Errorf("maskEmail(%q) = %q, want %q", email, got, want)
		}
	}
}

func TestSingleBucketWindows(t *testing.T) {
	tests := []struct {
		name   string
		bucket string
		want   string
	}{
		{"weekly only", `{"primary":{"windowDurationMins":10080,"usedPercent":21}}`, `[null,79]`},
		{"unused", `{"primary":{"windowDurationMins":300,"usedPercent":0}}`, `[100,null]`},
		{"over limit", `{"primary":{"windowDurationMins":300,"usedPercent":102}}`, `[0,null]`},
		{"missing usage", `{"primary":{"windowDurationMins":300}}`, `[null,null]`},
		{"unrelated window", `{"primary":{"windowDurationMins":60,"usedPercent":12}}`, `[null,null]`},
		{"other bucket", `{"limitId":"other","primary":{"windowDurationMins":300,"usedPercent":40}}`, `[null,null]`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var r limitResponse
			if err := json.Unmarshal([]byte(tc.bucket), &r.Single); err != nil {
				t.Fatal(err)
			}
			var b balance
			r.applyTo(&b)
			got, err := json.Marshal([]*float64{b.FiveHour, b.Weekly})
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %s, want %s (%v)", got, tc.want, err)
			}
		})
	}
}

func TestSignedOutDoesNotQueryQuotas(t *testing.T) {
	replies := `{"id":1,"result":{}}
{"id":2,"result":{"account":null}}
`
	var requests strings.Builder
	client := appServer{&requests, bufio.NewScanner(strings.NewReader(replies))}
	if err := client.read(&balance{}, nil); !errors.Is(err, errLogin) {
		t.Fatalf("got %v, want login required", err)
	}
	if strings.Contains(requests.String(), "rateLimits") {
		t.Fatal("queried quotas for a signed-out account")
	}
}
