package mcp

import (
	"testing"
	"time"
)

// TestTaskUsageCountsInWords keeps a limit or a continue count of one from
// reading "1 minutes" or "continued 1 times" in a task's status.
func TestTaskUsageCountsInWords(t *testing.T) {
	for _, tc := range []struct {
		name string
		t    Task
		want string
	}{
		{
			name: "limits of one",
			t:    Task{Model: "m", MaxSteps: 1, MaxTok: 1, MaxTime: time.Minute},
			want: "m: 0 of 1 step, 0 of 1 minute, 0 of 1 token",
		},
		{
			name: "continued once",
			t: Task{Model: "m", Steps: 3, MaxSteps: 25, Elapsed: 2 * time.Minute, Continues: 1,
				Tokens: 1200, MaxTok: 4000, MaxTime: 20 * time.Minute},
			want: "m: 3 steps, 2 minutes and 1200 tokens in all; continued once, each time within 25 steps, 20 minutes and 4000 tokens",
		},
		{
			name: "continued once, one of each",
			t: Task{Model: "m", Steps: 1, MaxSteps: 25, Elapsed: time.Minute, Continues: 1,
				Tokens: 1, MaxTok: 4000, MaxTime: 20 * time.Minute},
			want: "m: 1 step, 1 minute and 1 token in all; continued once, each time within 25 steps, 20 minutes and 4000 tokens",
		},
		{
			name: "continued twice, a limit of one minute",
			t: Task{Model: "m", Steps: 2, MaxSteps: 25, Elapsed: 2 * time.Minute, Continues: 2,
				Tokens: 500, MaxTok: 4000, MaxTime: time.Minute},
			want: "m: 2 steps, 2 minutes and 500 tokens in all; continued 2 times, each time within 25 steps, 1 minute and 4000 tokens",
		},
		{
			name: "many of each",
			t: Task{Model: "m", Steps: 2, MaxSteps: 100, Elapsed: 10 * time.Minute,
				Tokens: 500, MaxTok: 10000, MaxTime: 20 * time.Minute},
			want: "m: 2 of 100 steps, 10 of 20 minutes, 500 of 10000 tokens",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := taskUsage(tc.t); got != tc.want {
				t.Errorf("taskUsage = %q, want %q", got, tc.want)
			}
		})
	}
}
