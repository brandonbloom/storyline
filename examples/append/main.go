package main

import (
	"os"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	enc := storyline.NewEncoder(os.Stdout)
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
		_ = enc.Append("app", seq, map[string]storyline.Value{"level": storyline.V(line.level)}, line.text)
		_ = enc.Flush()
		seq++
		time.Sleep(300 * time.Millisecond)
	}
}
