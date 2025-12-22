package main

import (
	"fmt"
	"os"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	enc := storyline.NewEncoder(os.Stdout)
	seq := int64(1)

	for i := 0; i <= 40; i++ {
		bar := progressBar(i, 40)
		text := fmt.Sprintf("%s %d/40", bar, i)
		_ = enc.Put("worker", seq, "build.progress", storyline.PutOptions{Layout: "flow", Wrap: "off"}, text)
		_ = enc.Flush()
		seq++
		time.Sleep(120 * time.Millisecond)
	}

	_ = enc.Del("worker", seq, "build.progress")
	_ = enc.Flush()
}

func progressBar(done, total int) string {
	width := 20
	filled := width * done / total
	out := make([]byte, 0, width+2)
	out = append(out, '[')
	for i := 0; i < width; i++ {
		if i < filled {
			out = append(out, '=')
		} else {
			out = append(out, ' ')
		}
	}
	out = append(out, ']')
	return string(out)
}
