package shared

import (
	"fmt"
	"os"
	"strings"

	"github.com/monotasker/rss-reader/internal/utils"
	"golang.org/x/term"
)

type PrintFormat struct {
	ScreenWidth  int
	ScreenHeight int
	GutterLeft   int
	GutterRight  int
	Checked      bool
}

type ListLine struct {
	Line    string
	Checked bool
}

type ListLines []ListLine

func GetTerminalSize() (int, int, error) {
	return term.GetSize(int(os.Stdin.Fd()))
}

// PrintLnCentred prints the provided string centred on the screen.
// If the string is shorter than the available screen width, the
// string is truncated.
func PrintLnCentred(s string, screenWidth int) error {
	stringWidth := utils.VisualLength(s)

	if stringWidth > screenWidth {
		fmt.Printf("%s\r\n", utils.Truncate(s, screenWidth))
		return nil
	}
	totalPadding := screenWidth - stringWidth
	leftPadding := totalPadding / 2
	rightPadding := totalPadding - leftPadding
	fmt.Printf(
		"%s%s%s\r\n",
		strings.Repeat(" ", leftPadding),
		s,
		strings.Repeat(" ", rightPadding))
	return nil
}

// PrintCentred prints the provided lines centred on the screen.
// For each string provided, if it is shorter than the available screen
// width, the string is truncated.
func PrintCentred(lines []string, format PrintFormat) error {
	var screenWidth int
	if format.ScreenWidth <= 0 {
		screenWidth = format.ScreenWidth
	} else {
		rawWidth, _, err := GetTerminalSize()
		if err != nil {
			return fmt.Errorf("print centred: get terminal size: %w", err)
		}
		screenWidth = rawWidth
	}
	for _, ln := range lines {
		PrintLnCentred(ln, screenWidth)
	}
	return nil
}

func PrintLnLeftAligned(s string, leftGutter int, screenWidth int, checked bool) error {
	stringWidth := utils.VisualLength(s)

	gutterString := strings.Repeat(" ", leftGutter)
	if checked {
		gutterString = strings.Repeat(" ", leftGutter-2) + "> "
	}
	if (stringWidth + leftGutter) > screenWidth {
		fmt.Printf("%s%s\r\n",
			gutterString,
			utils.Truncate(s, screenWidth-leftGutter-1))
		return nil
	}
	rightPadding := screenWidth - stringWidth - leftGutter
	fmt.Printf(
		"%s%s%s\r\n",
		gutterString,
		s,
		strings.Repeat(" ", rightPadding))
	return nil
}

// PrintLeftAligned prints the provided string aligned to the left.
// If the string is shorter than the available screen width, the
// string is truncated. Padding is optionally added to the left-hand
// gutter.
func PrintLeftAligned(lines ListLines, format PrintFormat) error {
	var screenWidth int
	if format.ScreenWidth <= 0 {
		screenWidth = format.ScreenWidth
	} else {
		rawWidth, _, err := GetTerminalSize()
		if err != nil {
			return fmt.Errorf("print centred: get terminal size: %w", err)
		}
		screenWidth = rawWidth
	}

	for _, ln := range lines {
		err := PrintLnLeftAligned(ln.Line, format.GutterLeft, screenWidth, ln.Checked)
		if err != nil {
			return fmt.Errorf("print left aligned line: %w", err)
		}
	}

	return nil
}
