package main

import (
	"fmt"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	out := storyline.Out()
	defer out.Flush()
	seq := int64(1)

	for i := 0; i <= 40; i++ {
		bar := progressBar(i, 40)
		text := fmt.Sprintf("%s %d/40", bar, i)
		_ = out.Put("worker", seq, "build.progress", storyline.PutOptions{Layout: "flow", Wrap: "off"}, text)
		_ = out.Flush()
		seq++
		time.Sleep(120 * time.Millisecond)
	}

	_ = out.Del("worker", seq, "build.progress")
	_ = out.Flush()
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
