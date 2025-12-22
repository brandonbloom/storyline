package main

import (
	"os"
	"time"

	"github.com/brandonbloom/storyline"
)

func main() {
	enc := storyline.NewEncoder(os.Stdout)
	seq := int64(1)

	_ = enc.NodePut("proc", seq, "proc.tree", "root", "", "root")
	_ = enc.Flush()
	seq++

	_ = enc.NodePut("proc", seq, "proc.tree", "worker-1", "root", "worker-1")
	_ = enc.Flush()
	seq++

	_ = enc.NodePut("proc", seq, "proc.tree", "worker-2", "root", "worker-2")
	_ = enc.Flush()
	seq++

	_ = enc.NodePut("proc", seq, "proc.tree", "task-a", "worker-1", "task-a")
	_ = enc.Flush()
	seq++

	_ = enc.NodePut("proc", seq, "proc.tree", "task-b", "worker-2", "task-b")
	_ = enc.Flush()
	seq++

	time.Sleep(800 * time.Millisecond)
	_ = enc.NodeDel("proc", seq, "proc.tree", "task-a")
	_ = enc.Flush()
}
