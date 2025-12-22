package main

import (
	"fmt"
	"os"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	enc := storyline.NewEncoder(os.Stdout)
	seqA := int64(1)
	seqB := int64(1)

	for i := 0; i < 6; i++ {
		_ = enc.Append("alpha", seqA, map[string]storyline.Value{"level": storyline.V("info")}, fmt.Sprintf("alpha step %d", i))
		_ = enc.Flush()
		seqA++

		_ = enc.Put("beta", seqB, "beta.status", storyline.PutOptions{Layout: "flow", Wrap: "off"}, fmt.Sprintf("beta stage %d", i))
		_ = enc.Flush()
		seqB++

		time.Sleep(250 * time.Millisecond)
	}

	_ = enc.Del("beta", seqB, "beta.status")
	_ = enc.Flush()
}
