package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	out := storyline.Out()
	defer out.Flush()
	seq := int64(1)

	view := storyline.TableView{
		Cols:   []string{"name", "ms"},
		Sort:   "ms",
		Dir:    "desc",
		Fmt:    map[string]string{"ms": "duration"},
		Header: "Slowest tests",
	}
	_ = out.TableView("runner", seq, "rank.tests", view)
	_ = out.Flush()
	seq++

	tests := []string{"Login", "Checkout", "Search", "Sync", "Billing"}
	for i := 0; i < 8; i++ {
		test := tests[i%len(tests)]
		ms := 80 + rand.Intn(120)
		fields := map[string]storyline.Value{
			"name": storyline.V(test),
			"ms":   storyline.V(fmt.Sprintf("%d", ms)),
		}
		_ = out.TablePut("runner", seq, "rank.tests", fmt.Sprintf("%s-%d", test, i), fields)
		_ = out.Flush()
		seq++
		time.Sleep(200 * time.Millisecond)
	}
}
