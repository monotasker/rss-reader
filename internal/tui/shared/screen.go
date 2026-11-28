package shared

import (
	"fmt"
	"os"
	"strings"

	"github.com/monotasker/rss-reader/internal/utils"
	"golang.org/x/term"
)

// Line is one row of characters for screen display.
type Line []string

func makeEmptyLines(count int, width int) (error, []Line) {
	newLines := make([]Line, count)
	for i := range newLines {
		newLines[i] = make(Line, width)
		for x := range width {
			newLines[i][x] = " "
		}
	}
	return nil, newLines
}

// Frame is one array of screen characters with a rectangular visible area.
// A Frame may represent the top-level terminal display. It may also represent
// a smaller section of a larger Frame. One frame may be "applied" to another
// frame to mutate the display data and/or the visible characters.
//
// Properties:
//
//		XOffset (int): horizontal offset from any parent Frame's visible area
//		YOffset (int): vertical offset from any parent Frame's visible area
//		VisHeight (int): height of the Frame's visible area
//		VisWidth (int): width of the Frame's visible area
//		VisLines ([]Line): 2-dimensional nested array of characters (length-1 strings)
//		  filling the visible area of the terminal
//		XDataOffset (int): vertical offset of the visual area in relation to the Frame's own data
//		YDataOffset (int): horizontal offset of the visual area in relation to the Frame's own data
//		Data ([]Line): 2-dimensional nested array of characters (length-1 strings) representing
//		  the available character data for display. Must be at least as large as VisLines,
//		  but may be larger.
//	 DataHeight (int): length of the data's top-level array
//	 DataWidth (int): length of each of the data's 2nd-level arrays
//
// The separation of visible characters (Lines) from available character data
// (Data) facilitates easy scrolling and resizing. It also allows simple double-
// buffering if a second frame updates only the visible characters of the
// target frame and not its Data. This allows for easy movement of "floating
// windows" on top of a parent Frame's visible content.
//
// Since overlaid Frames also differentiate between their own visible characters
// and their own data, floating windows may also be easily scrolled and resized.
type Frame struct {
	XOffset     int
	YOffset     int
	VisHeight   int
	VisWidth    int
	VisLines    []Line
	XDataOffset int
	YDataOffset int
	Data        []Line
	DataHeight  int
	DataWidth   int
}

func NewFrame(width, height int) *Frame {
	screenLines := make([]Line, height)
	for n, _ := range screenLines {
		screenLines[n] = make(Line, width)
	}
	return &Frame{
		XOffset:     0,
		YOffset:     0,
		VisHeight:   height,
		VisWidth:    width,
		VisLines:    screenLines,
		XDataOffset: 0,
		YDataOffset: 0,
		Data:        screenLines,
		DataHeight:  height,
		DataWidth:   width,
	}
}

func (f *Frame) AddEmptyDataLines(count int, width ...int) (error, *Frame) {
	lineWidth := f.DataWidth
	if len(width) > 0 {
		lineWidth = width[0]
	}
	err, newLines := makeEmptyLines(count, lineWidth)
	if err != nil {
		return fmt.Errorf("making empty lines to add to Data: %w", err), f
	}
	f.Data = append(f.Data, newLines...)
	f.DataHeight += count
	return nil, f
}

func (f *Frame) AddEmptyVisLines(count int, width ...int) (error, *Frame) {
	lineWidth := f.VisWidth
	if len(width) > 0 {
		lineWidth = width[0]
	}
	err, newLines := makeEmptyLines(count, lineWidth)
	if err != nil {
		return fmt.Errorf("making empty lines to add to VisLines: %w", err), f
	}
	f.VisLines = append(f.VisLines, newLines...)
	f.VisHeight += count
	return nil, f
}

// AddEmptyLines adds count lines filled with spaces to both Data and VisLines.
//
// Parameters:
//   - count: number of lines to add
//   - width: variadic widths for new lines
//   - 0 args: use f.VisWidth and f.DataHeight respectively
//   - 1 arg: use for both visual and data width
//   - 2+ args: width[0] for visual width, width[1] for data width
func (f *Frame) AddEmptyLines(count int, width ...int) (error, *Frame) {
	visWidth := f.VisWidth
	dataWidth := f.DataWidth
	if len(width) == 1 {
		visWidth = width[0]
		dataWidth = width[0]
	} else if len(width) > 1 {
		visWidth = width[0]
		dataWidth = width[1]
	}
	if err, _ := f.AddEmptyVisLines(count, visWidth); err != nil {
		return err, f
	}
	if err, _ := f.AddEmptyDataLines(count, dataWidth); err != nil {
		return err, f
	}
	return nil, f
}

// Scroll moves the visible area by dx, dy relative to the underlying data.
// Positive dx/dy means moving the viewport right/down (showing content further
// in the data array). Negative values move left/up. Clamping ensures the
// visible area never goes outside the data bounds.
func (f *Frame) Scroll(dx, dy int) error {
	// Calculate new offset positions
	newXDataOffset := f.XDataOffset + dx
	newYDataOffset := f.YDataOffset + dy

	// Clamp to stay within data bounds
	maxXDataOffset := f.DataWidth - f.VisWidth
	maxYDataOffset := f.DataHeight - f.VisHeight

	if newXDataOffset < 0 {
		newXDataOffset = 0
	} else if newXDataOffset > maxXDataOffset {
		newXDataOffset = maxXDataOffset
	}

	if newYDataOffset < 0 {
		newYDataOffset = 0
	} else if newYDataOffset > maxYDataOffset {
		newYDataOffset = maxYDataOffset
	}

	f.XDataOffset = newXDataOffset
	f.YDataOffset = newYDataOffset

	return nil
}

// Resize resizes the visible area of a Frame
// If shrinking, it does not change the size of the underlying data array.
// If growing, it pads the underlying data array with spaces as necessary.
func (f *Frame) Resize(newWidth, newHeight int) (error, *Frame) {
	deltaRows := newHeight - f.VisHeight
	deltaCols := newWidth - f.VisWidth
	newData := append([]Line{}, f.Data...)
	deltaDataHeight := 0
	if newHeight > f.DataHeight+f.YDataOffset {
		deltaDataHeight = newHeight - f.DataHeight - f.YDataOffset
	}
	deltaDataWidth := 0
	if newWidth > f.DataWidth-f.XDataOffset {
		deltaDataWidth = newWidth - f.DataWidth - f.XDataOffset
	}

	// NOTE: Handle height first so that x-padding applies to new rows
	// growing taller
	if deltaRows > 0 {
		dataYEnd := f.DataHeight - f.YDataOffset
		if newHeight < dataYEnd {
			dataYEnd = newHeight
		}
		// Data diff betw curr visHeight and newDataHeight
		// i.e., the Data that will be retained, beyond current vis
		dataYPadding := f.Data[f.VisHeight:dataYEnd]
		// trim that data overflow to vis width
		for n := range dataYPadding {
			dataYPadding[n] = dataYPadding[n][:f.VisWidth]
		}
		// add Lines from the data overflow to fill new vis height
		f.VisLines = append(f.VisLines, dataYPadding...)
		// calculate how much data offset changed

		// data overflow wasn't enough to fill larger area
		if deltaDataHeight > 0 {
			if err, f := f.AddEmptyLines(deltaDataHeight); err != nil {
				return err, f
			}
		}
	} else if deltaRows < 0 { // shrinking in height
		f.VisLines = f.VisLines[0:newHeight]
		// Data doesn't change when visible area shrinks
	}

	// growing wider (Data grows if necessary)
	if deltaCols > 0 {
		for n := 0; n < f.DataHeight; n++ {
			// if line is within visible area
			if n < f.VisHeight {
				// find right border of new visual area on Data
				// visEndOnData is higher Data x when offset is negative (leftward)
				// visEndOnData is lower Data x when offset is positive (rightward)
				visEndOnData := f.DataWidth - f.XDataOffset
				// if new vis width is narrower than available data
				if newWidth < f.DataWidth-f.XDataOffset {
					visEndOnData = newWidth + f.XDataOffset
				}
				// pad visual lines with data first
				dataPadding := f.Data[n][f.VisWidth:visEndOnData]
				f.VisLines[n] = append(f.VisLines[n], dataPadding...)

				// then spaces if new vis width is wider than available data
				if deltaDataWidth > 0 {
					padding := strings.Repeat(" ", deltaDataWidth)
					// additional padding for visual lines beyond data padding
					f.VisLines[n] = append(f.VisLines[n], strings.Split(padding, "")...)
					// pad data too, since we're past data end
					f.Data[n] = append(f.Data[n], strings.Split(padding, "")...)
				}
			} else { // beyond visual Y boundary, only pad Data
				padding := strings.Repeat(" ", deltaDataWidth)
				f.Data[n] = append(f.Data[n], strings.Split(padding, "")...)
			}

		}
	} else if deltaCols < 0 { // shrinking in width (visual only)
		for n := 0; n < newHeight; n++ {
			f.VisLines[n] = f.VisLines[n][:newWidth]
		}
	}

	f.VisHeight = newHeight
	f.VisWidth = newWidth
	f.DataWidth = f.DataWidth + deltaDataWidth
	f.DataHeight = f.DataHeight + deltaDataHeight
	return nil, f
}

func (f *Frame) Get(row, col int) (error, string) {
	if row < f.VisHeight && row >= 0 && col < f.VisWidth && col >= 0 {
		return nil, f.VisLines[row][col]
	}
	return fmt.Errorf("Attempted to access out of bounds screen index: (%d, %d)", row, col), ""
}

func (f *Frame) GetLine(row int) (error, Line) {
	if row < f.VisHeight && row >= 0 {
		return nil, f.VisLines[row]
	}
	return fmt.Errorf("Attempted to access out of bounds screen line: %d", row), make(Line, f.VisWidth)
}

func (f *Frame) GetData(row, col int) (error, string) {
	if row < len(f.Data) && row >= 0 && col < len(f.Data[0]) && col >= 0 {
		return nil, f.Data[row][col]
	}
	return fmt.Errorf("Attempted to access out of bounds screen Data index: (%d, %d)", row, col), ""
}

func (f *Frame) GetDataLine(row int) (error, Line) {
	if row < len(f.Data) && row >= 0 {
		return nil, f.Data[row]
	}
	return fmt.Errorf("Attempted to access out of bounds screen Data line: %d", row), make(Line, s.Width)
}

func (f *Frame) Set(row, col int, val string) error {
	if row < f.DataHeight && row >= 0 && col < f.DataWidth && col >= 0 {
		f.Data[row][col] = val
		if row < f.VisHeight && col < f.VisWidth {
			f.VisLines[row][col] = val
		}
		return nil
	}
	return fmt.Errorf("Attempted to access out of bounds screen index: (%d, %d)", row, col)
}

func (f *Frame) SetData(row, col int, val string) error {
	if row < f.DataHeight && row >= 0 && col < f.DataWidth && col >= 0 {
		f.Data[row][col] = val
		return nil
	}
	return fmt.Errorf("Attempted to access out of bounds data index: (%d, %d)", row, col)
}

func (f *Frame) SetVis(row, col int, val string) error {
	if row < f.VisHeight && row >= 0 && col < f.VisWidth && col >= 0 {
		f.VisLines[row][col] = val
		return nil
	}
	return fmt.Errorf("Attempted to access out of bounds visual screen index: (%d, %d)", row, col)
}

func (f *Frame) SetLine(row int, line Line) error {
	if len(line) < 1 {
		return fmt.Errorf("Attempted to set empty line")
	}
	if len(line) < f.VisWidth {
		padding := strings.Repeat(" ", f.VisWidth)
		line = append(line, strings.Split(padding, "")...)
	}
	if row < f.VisHeight && row >= 0 {
		newFrame := Frame{
			XOffset:     row,
			YOffset:     0,
			VisWidth:    f.VisWidth,
			VisHeight:   1,
			VisLines:    []Line{line[:f.VisWidth]},
			Data:        []Line{line[:f.DataWidth]},
			DataWidth:   f.DataWidth,
			DataHeight:  f.DataHeight,
			XDataOffset: 0,
			YDataOffset: 0,
		}
		err, _ := f.ApplyFrame(newFrame)
		if err != nil {
			return fmt.Errorf("Could not apply frame: %w", err)
		}
	}
	return fmt.Errorf("Attempted to set out of bounds line: %d", row)
}

// ApplyFrame applies one set of changes to a Screen's state.
// If visOnly is true (visOnly=true), only the visible area (VisLines) is updated
// from the source frame's VisLines, and the Data array is not modified.
// Otherwise, both Data and VisLines are updated from the source frame's Data.
// The target Frame will grow its Data to accommodate the source frame as needed.
func (f *Frame) ApplyFrame(newFrame *Frame, visOnly ...bool) (error, *Frame) {
	applyData := true
	if len(visOnly) > 0 && visOnly[0] {
		applyData = false
	}

	frameDataEndLine := newFrame.YOffset + newFrame.DataHeight + newFrame.YDataOffset
	frameDataEndCol := newFrame.XOffset + newFrame.DataWidth + newFrame.XDataOffset
	dataXDelta := frameDataEndCol - f.DataWidth
	if dataXDelta < 0 {
		dataXDelta = 0
	}
	dataYDelta := frameDataEndLine - f.DataHeight
	if dataYDelta < 0 {
		dataYDelta = 0
	}

	// Grow Data to accommodate newFrame if needed
	if dataYDelta > 0 {
		newDataRows := make([]Line, dataYDelta)
		for n := range newDataRows {
			spaces := strings.Repeat(" ", f.DataWidth)
			newLine := strings.Split(spaces, "")
			newDataRows[n] = newLine
		}
		f.Data = append(f.Data, newDataRows...)
		f.DataHeight = f.DataHeight + dataYDelta
	}
	if dataXDelta > 0 {
		padding := strings.Repeat(" ", dataXDelta)
		for n := 0; n < f.DataHeight; n++ {
			f.Data[n] = append(f.Data[n], strings.Split(padding, "")...)
		}
		f.DataWidth = f.DataWidth + dataXDelta
	}

	// Apply changes to Data (unless in visOnly mode)
	if applyData {
		for r := newFrame.YOffset; r < frameDataEndLine && r < len(newFrame.Data); r++ {
			for c := newFrame.XOffset; c < frameDataEndCol; c++ {
				newDataRow := r - newFrame.YOffset + newFrame.YDataOffset
				newDataCol := c - newFrame.XOffset + newFrame.XDataOffset
				if newDataCol < len(newFrame.Data[newDataRow]) {
					f.Set(r, c, newFrame.Data[newDataRow][newDataCol])
				}
			}
		}
	}

	// Apply changes to VisLines (always - this updates the visible area)
	for r := newFrame.YOffset; r < frameDataEndLine && r < len(newFrame.VisLines); r++ {
		for c := newFrame.XOffset; c < frameDataEndCol; c++ {
			if r < f.VisHeight && c < f.VisWidth {
				newVisRow := r - newFrame.YOffset
				newVisCol := c - newFrame.XOffset
				if newVisCol < len(newFrame.VisLines[newVisRow]) {
					f.Set(r, c, newFrame.VisLines[newVisRow][newVisCol])
				}
			}
		}
	}

	return nil, f
}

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
