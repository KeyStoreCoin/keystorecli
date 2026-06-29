package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

var JSONMode bool
var TableMode bool

// runeWidth returns display width: CJK chars = 2, others = 1.
func runeWidth(r rune) int {
	if r >= 0x1100 && (r <= 0x115f || r == 0x2329 || r == 0x232a ||
		(r >= 0x2e80 && r <= 0x303e) ||
		(r >= 0x3040 && r <= 0x33bf) ||
		(r >= 0x3400 && r <= 0x4dbf) ||
		(r >= 0x4e00 && r <= 0xa4cf) ||
		(r >= 0xa840 && r <= 0xa87f) ||
		(r >= 0xac00 && r <= 0xd7a3) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe10 && r <= 0xfe6f) ||
		(r >= 0xff01 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x20000 && r <= 0x2fffd) ||
		(r >= 0x30000 && r <= 0x3fffd)) {
		return 2
	}
	return 1
}

// displayWidth returns the display width of a string.
func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

// padRight pads string to target display width.
func padRight(s string, targetWidth int) string {
	dw := displayWidth(s)
	if dw >= targetWidth {
		return s
	}
	return s + strings.Repeat(" ", targetWidth-dw)
}

// PrintJSON prints raw JSON with indentation.
func PrintJSON(data []byte) {
	var obj any
	if err := json.Unmarshal(data, &obj); err != nil {
		fmt.Println(string(data))
		return
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(obj)
}

// PrintTable prints a table. Uses bordered style when --table flag is set.
func PrintTable(headers []string, rows [][]string) {
	if len(rows) == 0 {
		fmt.Println("(empty)")
		return
	}
	if TableMode {
		printBoxTable(headers, rows)
	} else {
		printPlainTable(headers, rows)
	}
}

func calcWidths(headers []string, rows [][]string) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = displayWidth(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) {
				w := displayWidth(cell)
				if w > widths[i] {
					widths[i] = w
				}
			}
		}
	}
	return widths
}

func printPlainTable(headers []string, rows [][]string) {
	widths := calcWidths(headers, rows)

	printPlainRow(headers, widths)
	sep := make([]string, len(headers))
	for i, w := range widths {
		sep[i] = strings.Repeat("-", w)
	}
	printPlainRow(sep, widths)
	for _, row := range rows {
		printPlainRow(row, widths)
	}
}

func printPlainRow(cells []string, widths []int) {
	parts := make([]string, len(cells))
	for i, cell := range cells {
		w := 10
		if i < len(widths) {
			w = widths[i]
		}
		parts[i] = padRight(cell, w)
	}
	fmt.Println(strings.Join(parts, "  "))
}

func printBoxTable(headers []string, rows [][]string) {
	widths := calcWidths(headers, rows)

	// Box drawing chars
	fmt.Println(boxLine(widths, "┌", "┬", "┐"))
	fmt.Println(boxRow(headers, widths))
	fmt.Println(boxLine(widths, "├", "┼", "┤"))
	for i, row := range rows {
		fmt.Println(boxRow(row, widths))
		if i < len(rows)-1 {
			fmt.Println(boxLine(widths, "├", "┼", "┤"))
		}
	}
	fmt.Println(boxLine(widths, "└", "┴", "┘"))
}

func boxLine(widths []int, left, mid, right string) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("─", w+2)
	}
	return left + strings.Join(parts, mid) + right
}

func boxRow(cells []string, widths []int) string {
	parts := make([]string, len(widths))
	for i := range widths {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}
		parts[i] = " " + padRight(cell, widths[i]) + " "
	}
	return "│" + strings.Join(parts, "│") + "│"
}

// PrintKV prints key-value pairs. Uses bordered style when --table flag is set.
func PrintKV(pairs [][2]string) {
	if TableMode {
		headers := []string{"Key", "Value"}
		rows := make([][]string, len(pairs))
		for i, p := range pairs {
			rows[i] = []string{p[0], p[1]}
		}
		printBoxTable(headers, rows)
		return
	}
	maxKey := 0
	for _, p := range pairs {
		w := displayWidth(p[0])
		if w > maxKey {
			maxKey = w
		}
	}
	for _, p := range pairs {
		fmt.Printf("%s  %s\n", padRight(p[0]+":", maxKey+1), p[1])
	}
}

// AutoOutput prints JSON if --json flag is set, otherwise calls the display function.
func AutoOutput(data []byte, displayFn func([]byte)) {
	if JSONMode {
		PrintJSON(data)
	} else {
		displayFn(data)
	}
}

// Ensure utf8 import is used
var _ = utf8.RuneLen
