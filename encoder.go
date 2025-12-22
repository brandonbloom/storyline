package storyline

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Encoder writes Storyline events to the wire format.
type Encoder struct {
	w *bufio.Writer
}

// NewEncoder creates a new Encoder.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: bufio.NewWriter(w)}
}

// Flush flushes buffered output.
func (e *Encoder) Flush() error {
	return e.w.Flush()
}

func (e *Encoder) writeLine(op string, tokens map[string]Value, raw string) error {
	var b strings.Builder
	b.WriteString(op)
	keys := make([]string, 0, len(tokens))
	for k := range tokens {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := tokens[k]
		b.WriteByte(' ')
		b.WriteString(k)
		if v.IsJSON || v.Raw != "" {
			enc, err := v.encode()
			if err != nil {
				return err
			}
			b.WriteByte('=')
			b.WriteString(enc)
		}
	}
	if raw != "" {
		b.WriteString(" | ")
		b.WriteString(raw)
	}
	b.WriteByte('\n')
	_, err := e.w.WriteString(b.String())
	return err
}

func (e *Encoder) Append(source string, seq int64, fields map[string]Value, text string) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
	}
	for k, v := range fields {
		if k == "source" || k == "seq" {
			continue
		}
		tokens[k] = v
	}
	return e.writeLine("append", tokens, text)
}

func (e *Encoder) Put(source string, seq int64, path string, opts PutOptions, text string) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
	}
	if opts.Layout != "" {
		tokens["layout"] = V(opts.Layout)
	}
	if opts.Wrap != "" {
		tokens["wrap"] = V(opts.Wrap)
	}
	if opts.OverflowX != "" {
		tokens["overflow_x"] = V(opts.OverflowX)
	}
	return e.writeLine("put", tokens, text)
}

func (e *Encoder) Del(source string, seq int64, path string) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
	}
	return e.writeLine("del", tokens, "")
}

func (e *Encoder) TablePut(source string, seq int64, path, key string, fields map[string]Value) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
		"key":    V(key),
	}
	for k, v := range fields {
		if k == "source" || k == "seq" || k == "path" || k == "key" {
			continue
		}
		tokens[k] = v
	}
	return e.writeLine("tput", tokens, "")
}

func (e *Encoder) TableDel(source string, seq int64, path, key string) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
		"key":    V(key),
	}
	return e.writeLine("tdel", tokens, "")
}

func (e *Encoder) TableView(source string, seq int64, path string, view TableView) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
	}
	if len(view.Cols) > 0 {
		cols := make([]string, len(view.Cols))
		copy(cols, view.Cols)
		tokens["cols"] = VJSON(cols)
	}
	if view.Sort != "" {
		tokens["sort"] = V(view.Sort)
	}
	if view.Dir != "" {
		tokens["dir"] = V(view.Dir)
	}
	if len(view.Fmt) > 0 {
		for k, v := range view.Fmt {
			tokens["fmt."+k] = V(v)
		}
	}
	if view.Header != "" {
		// header is encoded as a flag token with raw tail text
		tokens["header"] = V("")
		return e.writeLine("tview", tokens, view.Header)
	}
	return e.writeLine("tview", tokens, "")
}

func (e *Encoder) NodePut(source string, seq int64, path, key, parent, label string) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
		"key":    V(key),
	}
	if parent != "" {
		tokens["parent"] = V(parent)
	}
	if label != "" {
		tokens["label"] = V(label)
	}
	return e.writeLine("nput", tokens, "")
}

func (e *Encoder) NodeDel(source string, seq int64, path, key string) error {
	tokens := map[string]Value{
		"source": V(source),
		"seq":    V(fmt.Sprintf("%d", seq)),
		"path":   V(path),
		"key":    V(key),
	}
	return e.writeLine("ndel", tokens, "")
}
