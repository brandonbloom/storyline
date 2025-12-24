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

	view := storyline.TableView{
		Cols:   []string{"name", "status"},
		Header: "Work queue",
	}
	_ = out.TableView("build", seq, "queue", view)
	_ = out.Flush()
	seq++

	_ = out.NodePut("build", seq, "work.tree", "root", "", "build")
	_ = out.Flush()
	seq++

	jobs := []string{"compile", "test", "package"}
	for _, job := range jobs {
		_ = out.TablePut("build", seq, "queue", job, map[string]storyline.Value{
			"name":   storyline.V(job),
			"status": storyline.V("queued"),
		})
		_ = out.NodePut("build", seq+1, "work.tree", job, "root", job)
		_ = out.Flush()
		seq += 2
		time.Sleep(200 * time.Millisecond)
		_ = out.Append("build", seq, map[string]storyline.Value{"level": storyline.V("info")}, fmt.Sprintf("enqueued %s", job))
		_ = out.Flush()
		seq++
	}

	for _, job := range jobs {
		_ = out.TablePut("build", seq, "queue", job, map[string]storyline.Value{
			"name":   storyline.V(job),
			"status": storyline.V("running"),
		})
		_ = out.Put("build", seq+1, "build.progress", storyline.PutOptions{Layout: "flow", Wrap: "off"}, fmt.Sprintf("running %s", job))
		_ = out.Flush()
		seq += 2
		time.Sleep(500 * time.Millisecond)
		_ = out.Append("build", seq, map[string]storyline.Value{"level": storyline.V("info")}, fmt.Sprintf("finished %s", job))
		_ = out.Flush()
		seq++
	}

	_ = out.Del("build", seq, "build.progress")
	_ = out.Flush()
}
