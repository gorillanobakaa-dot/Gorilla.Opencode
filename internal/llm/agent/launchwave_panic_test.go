package agent

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestAPanicInOneResearchLaneDoesNotEndTheRun(t *testing.T) {
	var done int32
	launchWave(context.Background(), []int{0, 1, 2}, func(i int) {
		if i == 0 {
			panic("lane crashed")
		}
		atomic.AddInt32(&done, 1)
	})
	if done != 2 {
		t.Fatalf("the other lanes should finish, %d did", done)
	}
}
