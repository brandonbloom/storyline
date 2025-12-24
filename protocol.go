package storyline

// Protocol defines the operations for the Storyline event stream.
type Protocol interface {
	Append(source string, seq int64, fields map[string]Value, text string) error
	Put(source string, seq int64, path string, opts PutOptions, text string) error
	Del(source string, seq int64, path string) error
	TablePut(source string, seq int64, path, key string, fields map[string]Value) error
	TableDel(source string, seq int64, path, key string) error
	TableView(source string, seq int64, path string, view TableView) error
	NodePut(source string, seq int64, path, key, parent, label string) error
	NodeDel(source string, seq int64, path, key string) error
	Flush() error
}

// PutOptions controls layout hints for put events.
type PutOptions struct {
	Layout    string
	Wrap      string
	OverflowX string
}

// TableView controls presentation hints for a table.
type TableView struct {
	Cols   []string
	Sort   string
	Dir    string
	Fmt    map[string]string
	Header string
}
