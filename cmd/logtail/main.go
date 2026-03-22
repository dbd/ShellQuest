package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	ansiReset  = "\033[0m"
	ansiDim    = "\033[2m"
	ansiBold   = "\033[1m"
	ansiRed    = "\033[31m"
	ansiYellow = "\033[33m"
	ansiGreen  = "\033[32m"
	ansiCyan   = "\033[36m"
)

type entry struct {
	Ts           string         `json:"ts"`
	Level        string         `json:"level"`
	Scope        string         `json:"scope"`
	Kind         string         `json:"kind"`
	SpanID       uint64         `json:"spanID"`
	ParentSpanID uint64         `json:"parentSpanID"`
	Type         int            `json:"type"` // 0=instant 1=span start 2=span end
	Fields       map[string]any `json:"fields"`
	Data         map[string]any `json:"data"`
}

func levelRank(lvl string) int {
	switch strings.ToLower(lvl) {
	case "debug":
		return 0
	case "info":
		return 1
	case "warn":
		return 2
	case "error":
		return 3
	default:
		return 0
	}
}

func levelColor(lvl string) string {
	switch strings.ToLower(lvl) {
	case "debug":
		return ansiDim
	case "info":
		return ansiGreen
	case "warn":
		return ansiYellow
	case "error":
		return ansiBold + ansiRed
	default:
		return ""
	}
}

func spanMarker(typ int) string {
	switch typ {
	case 1:
		return ansiCyan + "┐" + ansiReset + " "
	case 2:
		return ansiCyan + "┘" + ansiReset + " "
	default:
		return "  "
	}
}

func formatFields(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(m))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(parts, " ")
}

func truncpad(s string, n int) string {
	if len(s) > n {
		return s[:n-1] + "…"
	}
	return s + strings.Repeat(" ", n-len(s))
}

func printEntry(e entry, minLevel int) {
	if levelRank(e.Level) < minLevel {
		return
	}

	ts, err := time.Parse(time.RFC3339Nano, e.Ts)
	tsStr := "??:??:??.???"
	if err == nil {
		tsStr = ts.Local().Format("15:04:05.000")
	}

	lvlStr := strings.ToUpper(e.Level)
	if len(lvlStr) > 5 {
		lvlStr = lvlStr[:5]
	}

	col := levelColor(e.Level)
	marker := spanMarker(e.Type)

	fields := formatFields(e.Fields)
	if fields == "" {
		fields = formatFields(e.Data)
	}

	line := fmt.Sprintf("%s%s [%-5s]%s %s%s%s%s",
		col,
		tsStr,
		lvlStr,
		ansiReset,
		marker,
		ansiDim+truncpad(e.Scope, 26)+ansiReset+" ",
		col+truncpad(e.Kind, 30)+ansiReset,
		"",
	)
	if fields != "" {
		line += "  " + ansiDim + fields + ansiReset
	}
	fmt.Println(line)
}

// seekLastN seeks f to just before the last n newlines.
func seekLastN(f *os.File, n int) error {
	const chunkSize = 4096
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	size := fi.Size()
	if size == 0 {
		return nil
	}

	found := 0
	pos := size
	buf := make([]byte, chunkSize)

	for pos > 0 {
		read := min(int64(chunkSize), pos)
		pos -= read
		if _, err := f.Seek(pos, io.SeekStart); err != nil {
			return err
		}
		if _, err := io.ReadFull(f, buf[:read]); err != nil {
			return err
		}
		for i := int(read) - 1; i >= 0; i-- {
			if buf[i] == '\n' {
				found++
				if found > n {
					if _, err := f.Seek(pos+int64(i)+1, io.SeekStart); err != nil {
						return err
					}
					return nil
				}
			}
		}
	}
	// fewer than n lines total: start from beginning
	_, err = f.Seek(0, io.SeekStart)
	return err
}

func main() {
	file := flag.String("f", "spsq_server.log", "log file to tail")
	nLines := flag.Int("n", 20, "initial lines to show (0 = skip to end)")
	minLevelStr := flag.String("level", "debug", "minimum level (debug/info/warn/error)")
	follow := flag.Bool("follow", true, "keep tailing for new lines")
	flag.Parse()

	minLevel := levelRank(*minLevelStr)

	f, err := os.Open(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logtail: open %s: %v\n", *file, err)
		os.Exit(1)
	}
	defer f.Close() //nolint:errcheck

	if *nLines == 0 {
		if _, err := f.Seek(0, io.SeekEnd); err != nil {
			fmt.Fprintf(os.Stderr, "logtail: seek: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := seekLastN(f, *nLines); err != nil {
			fmt.Fprintf(os.Stderr, "logtail: seek: %v\n", err)
			os.Exit(1)
		}
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for {
		for scanner.Scan() {
			line := scanner.Bytes()
			if len(line) == 0 {
				continue
			}
			var e entry
			if err := json.Unmarshal(line, &e); err != nil {
				fmt.Println(ansiDim + string(line) + ansiReset)
				continue
			}
			printEntry(e, minLevel)
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "logtail: read error: %v\n", err)
			os.Exit(1)
		}
		if !*follow {
			break
		}
		time.Sleep(50 * time.Millisecond)
		// Reset scanner to read new data appended to file
		scanner = bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	}
}
