package storyline

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/term"
)

// Renderer renders Storyline state to a TTY without alternate screen mode.
type Renderer struct {
	out io.Writer
	w   *bufio.Writer

	puts       map[string]*putState
	putOrder   []string
	tables     map[string]*tableState
	tableOrder []string
	trees      map[string]*treeState
	treeOrder  []string

	tailLines int
}

// NewRenderer creates a new Renderer.
func NewRenderer(w io.Writer) *Renderer {
	return &Renderer{
		out:        w,
		w:          bufio.NewWriter(w),
		puts:       map[string]*putState{},
		tables:     map[string]*tableState{},
		trees:      map[string]*treeState{},
		putOrder:   []string{},
		tableOrder: []string{},
		treeOrder:  []string{},
	}
}

// Flush flushes buffered output.
func (r *Renderer) Flush() error {
	return r.w.Flush()
}

func (r *Renderer) Append(source string, seq int64, fields map[string]Value, text string) error {
	if err := r.clearTail(); err != nil {
		return err
	}
	line := text
	if line == "" {
		line = formatFields(fields)
	}
	if source != "" {
		line = "[" + source + "] " + line
	}
	if text != "" {
		if level := valueString(fields["level"]); level != "" {
			line = strings.ToUpper(level) + ": " + line
		}
	}
	if _, err := r.w.WriteString(line + "\n"); err != nil {
		return err
	}
	return r.drawTail()
}

func (r *Renderer) Put(source string, seq int64, path string, opts PutOptions, text string) error {
	key := source + "|" + path
	state, ok := r.puts[key]
	if !ok {
		state = &putState{Source: source, Path: path}
		r.puts[key] = state
		r.putOrder = append(r.putOrder, key)
	}
	state.Text = text
	state.Opts = opts
	return r.redrawTail()
}

func (r *Renderer) Del(source string, seq int64, path string) error {
	key := source + "|" + path
	delete(r.puts, key)
	r.putOrder = removeKey(r.putOrder, key)
	return r.redrawTail()
}

func (r *Renderer) TablePut(source string, seq int64, path, key string, fields map[string]Value) error {
	state := r.ensureTable(source, path)
	if _, ok := state.Rows[key]; !ok {
		state.RowOrder = append(state.RowOrder, key)
	}
	state.Rows[key] = fields
	return r.redrawTail()
}

func (r *Renderer) TableDel(source string, seq int64, path, key string) error {
	state, ok := r.tables[tableKey(source, path)]
	if !ok {
		return nil
	}
	delete(state.Rows, key)
	state.RowOrder = removeKey(state.RowOrder, key)
	return r.redrawTail()
}

func (r *Renderer) TableView(source string, seq int64, path string, view TableView) error {
	state := r.ensureTable(source, path)
	state.View = view
	return r.redrawTail()
}

func (r *Renderer) NodePut(source string, seq int64, path, key, parent, label string) error {
	state := r.ensureTree(source, path)
	if _, ok := state.Nodes[key]; !ok {
		state.Order = append(state.Order, key)
	}
	state.Nodes[key] = &nodeState{Key: key, Parent: parent, Label: label}
	return r.redrawTail()
}

func (r *Renderer) NodeDel(source string, seq int64, path, key string) error {
	state, ok := r.trees[treeKey(source, path)]
	if !ok {
		return nil
	}
	delete(state.Nodes, key)
	state.Order = removeKey(state.Order, key)
	return r.redrawTail()
}

func (r *Renderer) redrawTail() error {
	if err := r.clearTail(); err != nil {
		return err
	}
	return r.drawTail()
}

func (r *Renderer) clearTail() error {
	if r.tailLines == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(r.w, "\x1b[%dA", r.tailLines); err != nil {
		return err
	}
	if _, err := r.w.WriteString("\x1b[J"); err != nil {
		return err
	}
	r.tailLines = 0
	return nil
}

func (r *Renderer) drawTail() error {
	lines := r.renderTailLines()
	for _, line := range lines {
		if _, err := r.w.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	r.tailLines = len(lines)
	return r.w.Flush()
}

func (r *Renderer) renderTailLines() []string {
	width := r.termWidth()
	sources := r.liveSources()
	showSource := len(sources) > 1

	var lines []string
	for _, key := range r.putOrder {
		state, ok := r.puts[key]
		if !ok {
			continue
		}
		prefix := state.Path + ": "
		if showSource {
			prefix = state.Source + " " + prefix
		}
		contentWidth := width - len(prefix)
		if contentWidth < 1 {
			contentWidth = 1
		}
		for _, line := range renderTextBlock(state.Text, state.Opts, contentWidth) {
			lines = append(lines, clipLine(prefix+line, width, "ellipsis"))
		}
	}

	for _, key := range r.tableOrder {
		state, ok := r.tables[key]
		if !ok {
			continue
		}
		header := state.View.Header
		if header == "" {
			header = "table " + state.Path
		}
		if showSource {
			header = state.Source + " " + header
		}
		lines = append(lines, clipLine(header, width, "ellipsis"))
		lines = append(lines, r.renderTable(state, width)...)
	}

	for _, key := range r.treeOrder {
		state, ok := r.trees[key]
		if !ok {
			continue
		}
		header := "tree " + state.Path
		if showSource {
			header = state.Source + " " + header
		}
		lines = append(lines, clipLine(header, width, "ellipsis"))
		lines = append(lines, r.renderTree(state, width)...)
	}

	return lines
}

func (r *Renderer) renderTable(state *tableState, width int) []string {
	cols := state.View.Cols
	if len(cols) == 0 {
		cols = tableColumns(state.Rows)
	}
	if len(cols) == 0 {
		return nil
	}
	rows := state.RowOrder
	if state.View.Sort != "" {
		rows = append([]string{}, rows...)
		col := state.View.Sort
		desc := strings.ToLower(state.View.Dir) == "desc"
		sort.SliceStable(rows, func(i, j int) bool {
			ai := valueString(state.Rows[rows[i]][col])
			aj := valueString(state.Rows[rows[j]][col])
			if desc {
				return ai > aj
			}
			return ai < aj
		})
	}

	var lines []string
	head := strings.Join(cols, " | ")
	lines = append(lines, clipLine(head, width, "ellipsis"))
	for _, key := range rows {
		row := state.Rows[key]
		var cells []string
		for _, col := range cols {
			cells = append(cells, valueString(row[col]))
		}
		lines = append(lines, clipLine(strings.Join(cells, " | "), width, "ellipsis"))
	}
	return lines
}

func (r *Renderer) renderTree(state *treeState, width int) []string {
	children := map[string][]string{}
	for _, key := range state.Order {
		n := state.Nodes[key]
		if n == nil {
			continue
		}
		parent := n.Parent
		if parent != "" {
			if _, ok := state.Nodes[parent]; !ok {
				parent = ""
			}
		}
		children[parent] = append(children[parent], key)
	}
	var lines []string
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		for _, key := range children[parent] {
			n := state.Nodes[key]
			label := n.Label
			if label == "" {
				label = key
			}
			indent := strings.Repeat("  ", depth)
			lines = append(lines, clipLine(indent+label, width, "ellipsis"))
			walk(key, depth+1)
		}
	}
	walk("", 0)
	return lines
}

func (r *Renderer) termWidth() int {
	if f, ok := r.out.(*os.File); ok {
		if w, _, err := term.GetSize(int(f.Fd())); err == nil && w > 0 {
			return w
		}
	}
	return 80
}

func (r *Renderer) liveSources() []string {
	set := map[string]bool{}
	for _, key := range r.putOrder {
		if state, ok := r.puts[key]; ok && state.Source != "" {
			set[state.Source] = true
		}
	}
	for _, key := range r.tableOrder {
		if state, ok := r.tables[key]; ok && state.Source != "" {
			set[state.Source] = true
		}
	}
	for _, key := range r.treeOrder {
		if state, ok := r.trees[key]; ok && state.Source != "" {
			set[state.Source] = true
		}
	}
	var sources []string
	for s := range set {
		sources = append(sources, s)
	}
	sort.Strings(sources)
	return sources
}

func formatFields(fields map[string]Value) string {
	if len(fields) == 0 {
		return ""
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+valueString(fields[k]))
	}
	return strings.Join(parts, " ")
}

type putState struct {
	Source string
	Path   string
	Text   string
	Opts   PutOptions
}

type tableState struct {
	Source   string
	Path     string
	Rows     map[string]map[string]Value
	RowOrder []string
	View     TableView
}

type treeState struct {
	Source string
	Path   string
	Nodes  map[string]*nodeState
	Order  []string
}

type nodeState struct {
	Key    string
	Parent string
	Label  string
}

func (r *Renderer) ensureTable(source, path string) *tableState {
	key := tableKey(source, path)
	state, ok := r.tables[key]
	if !ok {
		state = &tableState{Source: source, Path: path, Rows: map[string]map[string]Value{}}
		r.tables[key] = state
		r.tableOrder = append(r.tableOrder, key)
	}
	return state
}

func (r *Renderer) ensureTree(source, path string) *treeState {
	key := treeKey(source, path)
	state, ok := r.trees[key]
	if !ok {
		state = &treeState{Source: source, Path: path, Nodes: map[string]*nodeState{}}
		r.trees[key] = state
		r.treeOrder = append(r.treeOrder, key)
	}
	return state
}

func tableKey(source, path string) string {
	return source + "|" + path
}

func treeKey(source, path string) string {
	return source + "|" + path
}

func removeKey(order []string, key string) []string {
	for i, v := range order {
		if v == key {
			return append(order[:i], order[i+1:]...)
		}
	}
	return order
}

func tableColumns(rows map[string]map[string]Value) []string {
	set := map[string]bool{}
	for _, row := range rows {
		for k := range row {
			set[k] = true
		}
	}
	cols := make([]string, 0, len(set))
	for k := range set {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	return cols
}
