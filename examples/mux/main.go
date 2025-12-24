package main

import (
	"fmt"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	out := storyline.Out()
	defer out.Flush()
	seqA := int64(1)
	seqB := int64(1)

	for i := 0; i < 6; i++ {
		_ = out.Append("alpha", seqA, map[string]storyline.Value{"level": storyline.V("info")}, fmt.Sprintf("alpha step %d", i))
		_ = out.Flush()
		seqA++

		_ = out.Put("beta", seqB, "beta.status", storyline.PutOptions{Layout: "flow", Wrap: "off"}, fmt.Sprintf("beta stage %d", i))
		_ = out.Flush()
		seqB++

		time.Sleep(250 * time.Millisecond)
	}

	_ = out.Del("beta", seqB, "beta.status")
	_ = out.Flush()
}
