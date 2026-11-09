package views

import (
	"context"
	"fmt"
	"strings"

	"github.com/monotasker/rss-reader/internal/service"
	"github.com/monotasker/rss-reader/internal/tui/shared"
)

type CoverView struct {
	app   *service.App
	state *shared.AppState
}

func NewCoverView(a *service.App, s *shared.AppState) (*CoverView, error) {
	newCoverView := &CoverView{
		app:   a,
		state: s,
	}
	return newCoverView, nil
}

func (v *CoverView) Name() string {
	return "CoverView"
}

func (v *CoverView) Render(ctx context.Context) error {
	width, height, err := shared.GetTerminalSize()
	if err != nil {
		return fmt.Errorf("get terminal size: %w", err)
	}

	fmt.Print(strings.Repeat("\r\n", (height-2)/2))
	lines := []string{
		"=== RSS Reader ===",
		" ",
		"Press i for items list",
		"Press q to quit",
	}
	widthArg := shared.PrintFormat{ScreenWidth: width}
	shared.PrintCentred(lines, widthArg)
	// shared.PrintCentred("=== RSS Reader ===", widthArg)
	// fmt.Println(" ")
	// shared.PrintCentred("Press i for items list", widthArg)
	// shared.PrintCentred("Press q to quit", widthArg)
	// fmt.Print(strings.Repeat("\n", (height-4)/2))
	return nil
}

func (v *CoverView) HandleKey(ctx context.Context, key string) (ViewState, error) {
	switch key {
	case "q":
		return nil, nil
	case "i":
		return NewItemsView(v.app, v.state)
	case "f":
		return NewFeedsView(v.app, v.state)
	default:
		return v, nil
	}
}
