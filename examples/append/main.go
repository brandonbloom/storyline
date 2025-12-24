package main

import (
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	out := storyline.Out()
	defer out.Flush()
	seq := int64(1)

	lines := []struct {
		level string
		text  string
	}{
		{"info", "starting up"},
		{"info", "connecting to upstream"},
		{"warn", "slow response"},
		{"info", "ready"},
	}

	for _, line := range lines {
		_ = out.Append("app", seq, map[string]storyline.Value{"level": storyline.V(line.level)}, line.text)
		_ = out.Flush()
		seq++
		time.Sleep(300 * time.Millisecond)
	}
}
