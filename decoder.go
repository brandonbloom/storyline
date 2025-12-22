package storyline

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Event represents a parsed Storyline event.
type Event struct {
	Op     string
	Source string
	Seq    int64
	Path   string
	Key    string
	Parent string
	Label  string
	Fields map[string]Value
	Text   string
	Put    PutOptions
	View   TableView
}

// Decoder reads Storyline events from a stream.
type Decoder struct {
	scanner *bufio.Scanner
	lineNo  int
}

// NewDecoder creates a new Decoder.
func NewDecoder(r io.Reader) *Decoder {
	s := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	s.Buffer(buf, 1024*1024)
	return &Decoder{scanner: s}
}

// Next returns the next event.
func (d *Decoder) Next() (*Event, error) {
	for d.scanner.Scan() {
		d.lineNo++
		line := d.scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		return parseEvent(line)
	}
	if err := d.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

// DecodeTo sends events into the given Protocol.
func (d *Decoder) DecodeTo(p Protocol) error {
	for {
		ev, err := d.Next()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		switch ev.Op {
		case "append":
			if err := p.Append(ev.Source, ev.Seq, ev.Fields, ev.Text); err != nil {
				return err
			}
		case "put":
			if err := p.Put(ev.Source, ev.Seq, ev.Path, ev.Put, ev.Text); err != nil {
				return err
			}
		case "del":
			if err := p.Del(ev.Source, ev.Seq, ev.Path); err != nil {
				return err
			}
		case "tput":
			if err := p.TablePut(ev.Source, ev.Seq, ev.Path, ev.Key, ev.Fields); err != nil {
				return err
			}
		case "tdel":
			if err := p.TableDel(ev.Source, ev.Seq, ev.Path, ev.Key); err != nil {
				return err
			}
		case "tview":
			if err := p.TableView(ev.Source, ev.Seq, ev.Path, ev.View); err != nil {
				return err
			}
		case "nput":
			if err := p.NodePut(ev.Source, ev.Seq, ev.Path, ev.Key, ev.Parent, ev.Label); err != nil {
				return err
			}
		case "ndel":
			if err := p.NodeDel(ev.Source, ev.Seq, ev.Path, ev.Key); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown op %q", ev.Op)
		}
	}
}

func parseEvent(line string) (*Event, error) {
	left, raw := splitRaw(line)
	parts := strings.Fields(left)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty line")
	}
	op := parts[0]
	tokens := make(map[string]Value)
	flags := make(map[string]bool)
	for _, tok := range parts[1:] {
		if strings.Contains(tok, "=") {
			k, v, _ := strings.Cut(tok, "=")
			val, err := parseValue(v)
			if err != nil {
				return nil, err
			}
			tokens[k] = val
		} else {
			flags[tok] = true
		}
	}

	ev := &Event{Op: op}
	ev.Source = popString(tokens, "source")
	seqStr := popString(tokens, "seq")
	if seqStr != "" {
		seq, err := strconv.ParseInt(seqStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid seq: %w", err)
		}
		ev.Seq = seq
	}

	switch op {
	case "append":
		fields := make(map[string]Value)
		for k, v := range tokens {
			fields[k] = v
		}
		ev.Fields = fields
		ev.Text = raw
	case "put":
		ev.Path = popString(tokens, "path")
		ev.Put = PutOptions{
			Layout:    popString(tokens, "layout"),
			Wrap:      popString(tokens, "wrap"),
			OverflowX: popString(tokens, "overflow_x"),
		}
		ev.Text = raw
	case "del":
		ev.Path = popString(tokens, "path")
	case "tput":
		ev.Path = popString(tokens, "path")
		ev.Key = popString(tokens, "key")
		fields := make(map[string]Value)
		for k, v := range tokens {
			fields[k] = v
		}
		ev.Fields = fields
	case "tdel":
		ev.Path = popString(tokens, "path")
		ev.Key = popString(tokens, "key")
	case "tview":
		ev.Path = popString(tokens, "path")
		view := TableView{Fmt: map[string]string{}}
		if colsVal, ok := tokens["cols"]; ok {
			if cols, ok := colsVal.JSON.([]any); ok {
				for _, c := range cols {
					if s, ok := c.(string); ok {
						view.Cols = append(view.Cols, s)
					}
				}
			}
			delete(tokens, "cols")
		}
		view.Sort = popString(tokens, "sort")
		view.Dir = popString(tokens, "dir")
		for k, v := range tokens {
			if strings.HasPrefix(k, "fmt.") {
				view.Fmt[strings.TrimPrefix(k, "fmt.")] = valueString(v)
			}
		}
		if len(view.Fmt) == 0 {
			view.Fmt = nil
		}
		if flags["header"] || hasKey(tokens, "header") {
			view.Header = raw
		}
		ev.View = view
	case "nput":
		ev.Path = popString(tokens, "path")
		ev.Key = popString(tokens, "key")
		ev.Parent = popString(tokens, "parent")
		ev.Label = popString(tokens, "label")
	case "ndel":
		ev.Path = popString(tokens, "path")
		ev.Key = popString(tokens, "key")
	}

	return ev, nil
}

func splitRaw(line string) (string, string) {
	idx := strings.IndexRune(line, '|')
	if idx == -1 {
		return strings.TrimSpace(line), ""
	}
	left := strings.TrimSpace(line[:idx])
	raw := line[idx+1:]
	if strings.HasPrefix(raw, " ") {
		raw = raw[1:]
	}
	return left, raw
}

func parseValue(raw string) (Value, error) {
	if raw == "" {
		return V(""), nil
	}
	if raw == "true" || raw == "false" || raw == "null" || strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "[") || strings.HasPrefix(raw, "\"") {
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return V(raw), nil
		}
		return Value{Raw: raw, JSON: v, IsJSON: true}, nil
	}
	return V(raw), nil
}

func popString(tokens map[string]Value, key string) string {
	v, ok := tokens[key]
	if !ok {
		return ""
	}
	delete(tokens, key)
	return valueString(v)
}

func valueString(v Value) string {
	if v.IsJSON {
		if s, ok := v.JSON.(string); ok {
			return s
		}
	}
	return v.Raw
}

func hasKey(tokens map[string]Value, key string) bool {
	_, ok := tokens[key]
	return ok
}
