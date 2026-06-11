// Package output renders command results either as human-readable tables or as JSON.
//
// Format selection follows the wagapi convention: human tables when stdout is a
// terminal, JSON when stdout is piped — overridable with --json / --human. This makes
// the CLI friendly to both humans and agents (which simply pipe and parse JSON).
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"golang.org/x/term"
)

// Mode is the resolved output format.
type Mode int

const (
	// ModeAuto picks JSON when stdout is not a TTY, otherwise human tables.
	ModeAuto Mode = iota
	// ModeJSON always emits JSON.
	ModeJSON
	// ModeHuman always emits human-readable output.
	ModeHuman
)

// Writer renders results to an underlying stream in the resolved Mode.
type Writer struct {
	out  io.Writer
	mode Mode
}

// New builds a Writer for stdout. ModeAuto is resolved against whether stdout is a TTY.
func New(mode Mode) *Writer {
	return &Writer{out: os.Stdout, mode: resolve(mode, os.Stdout)}
}

// resolve collapses ModeAuto into a concrete mode based on the stream.
func resolve(mode Mode, f *os.File) Mode {
	if mode != ModeAuto {
		return mode
	}
	if term.IsTerminal(int(f.Fd())) {
		return ModeHuman
	}
	return ModeJSON
}

// IsJSON reports whether the writer will emit JSON.
func (w *Writer) IsJSON() bool { return w.mode == ModeJSON }

// JSON writes v as indented JSON. v may be a json.RawMessage (re-indented) or any value.
func (w *Writer) JSON(v any) error {
	if raw, ok := v.(json.RawMessage); ok {
		var buf any
		if err := json.Unmarshal(raw, &buf); err != nil {
			// Not decodable — emit the raw bytes verbatim.
			_, err := fmt.Fprintln(w.out, string(raw))
			return err
		}
		v = buf
	}
	enc := json.NewEncoder(w.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Table is a simple column/row projection used for human output.
type Table struct {
	Columns []string
	Rows    [][]string
}

// Table writes t as an aligned, tab-separated table. The header row is included.
// Rows are tab-joined and written line by line; the tabwriter buffers everything, so
// Flush is the single point where a write error surfaces.
func (w *Writer) Table(t Table) error {
	tw := tabwriter.NewWriter(w.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(t.Columns, "\t"))
	for _, row := range t.Rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	return tw.Flush()
}

// Println writes a plain line (used for simple human messages, never in JSON mode).
func (w *Writer) Println(a ...any) {
	fmt.Fprintln(w.out, a...)
}
