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

	view := storyline.TableView{
		Cols:   []string{"name", "status"},
		Header: "Work queue",
	}
	_ = enc.TableView("build", seq, "queue", view)
	_ = enc.Flush()
	seq++

	_ = enc.NodePut("build", seq, "work.tree", "root", "", "build")
	_ = enc.Flush()
	seq++

	jobs := []string{"compile", "test", "package"}
	for _, job := range jobs {
		_ = enc.TablePut("build", seq, "queue", job, map[string]storyline.Value{
			"name":   storyline.V(job),
			"status": storyline.V("queued"),
		})
		_ = enc.NodePut("build", seq+1, "work.tree", job, "root", job)
		_ = enc.Flush()
		seq += 2
		time.Sleep(200 * time.Millisecond)
		_ = enc.Append("build", seq, map[string]storyline.Value{"level": storyline.V("info")}, fmt.Sprintf("enqueued %s", job))
		_ = enc.Flush()
		seq++
	}

	for _, job := range jobs {
		_ = enc.TablePut("build", seq, "queue", job, map[string]storyline.Value{
			"name":   storyline.V(job),
			"status": storyline.V("running"),
		})
		_ = enc.Put("build", seq+1, "build.progress", storyline.PutOptions{Layout: "flow", Wrap: "off"}, fmt.Sprintf("running %s", job))
		_ = enc.Flush()
		seq += 2
		time.Sleep(500 * time.Millisecond)
		_ = enc.Append("build", seq, map[string]storyline.Value{"level": storyline.V("info")}, fmt.Sprintf("finished %s", job))
		_ = enc.Flush()
		seq++
	}

	_ = enc.Del("build", seq, "build.progress")
	_ = enc.Flush()
}
