package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestLobbyRelayFallbackOrderingAndCancellation(t *testing.T) {
	direct := errors.New("direct")
	unavailable := errors.New("relay unavailable")
	auth := errors.New("auth")
	final := errors.New("second direct")
	for _, tc := range []struct {
		name                       string
		relayErr                   error
		cancelBefore, cancelDuring bool
		want                       error
		calls                      []string
	}{
		{"successful relay", nil, false, false, nil, []string{"log direct", "relay"}},
		{"retry direct", unavailable, false, false, final, []string{"log direct", "relay", "log relay", "direct retry"}},
		{"auth/cooldown", auth, false, false, auth, []string{"log direct", "relay"}},
		{"canceled before", unavailable, true, false, context.Canceled, nil},
		{"canceled during", unavailable, false, true, unavailable, []string{"log direct", "relay"}},
		{"canceled error", context.Canceled, false, false, context.Canceled, []string{"log direct", "relay"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancelBefore {
				cancel()
			}
			var calls []string
			got := runRelayFallback(ctx, direct, func() error {
				calls = append(calls, "relay")
				if tc.cancelDuring {
					cancel()
				}
				return tc.relayErr
			}, func() error { calls = append(calls, "direct retry"); return final }, func(err error) bool { return errors.Is(err, unavailable) }, func(err error) {
				if errors.Is(err, direct) {
					calls = append(calls, "log direct")
				} else if errors.Is(err, unavailable) {
					calls = append(calls, "log relay")
				}
			})
			if !errors.Is(got, tc.want) || !reflect.DeepEqual(calls, tc.calls) {
				t.Fatal(got, calls)
			}
		})
	}
}
