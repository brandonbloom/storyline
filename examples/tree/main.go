package main

import (
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	out := storyline.Out()
	defer out.Flush()
	seq := int64(1)

	_ = out.NodePut("proc", seq, "proc.tree", "root", "", "root")
	_ = out.Flush()
	seq++

	_ = out.NodePut("proc", seq, "proc.tree", "worker-1", "root", "worker-1")
	_ = out.Flush()
	seq++

	_ = out.NodePut("proc", seq, "proc.tree", "worker-2", "root", "worker-2")
	_ = out.Flush()
	seq++

	_ = out.NodePut("proc", seq, "proc.tree", "task-a", "worker-1", "task-a")
	_ = out.Flush()
	seq++

	_ = out.NodePut("proc", seq, "proc.tree", "task-b", "worker-2", "task-b")
	_ = out.Flush()
	seq++

	time.Sleep(800 * time.Millisecond)
	_ = out.NodeDel("proc", seq, "proc.tree", "task-a")
	_ = out.Flush()
}
