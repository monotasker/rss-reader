package views

import (
	"context"
	"fmt"
	"slices"

	"github.com/monotasker/rss-reader/internal/service"
	"github.com/monotasker/rss-reader/internal/tui/shared"
)

type ItemsView struct {
	app   *service.App
	state *shared.AppState
}

func NewItemsView(a *service.App, s *shared.AppState) (*ItemsView, error) {
	newItemsView := &ItemsView{
		app:   a,
		state: s,
	}
	return newItemsView, nil
}

func (v *ItemsView) Name() string {
	return "ItemsView"
}

func (v *ItemsView) Render(ctx context.Context) error {
	items, err := v.app.ListItems(ctx, v.state.Filter)
	if err != nil {
		return fmt.Errorf("render items view: %w", err)
	}
	v.state.Items = items
	if len(v.state.SelectedItems) <= 0 {
		v.state.SelectedItems = append(v.state.SelectedItems, v.state.Items[0].ID)
	}

	width, height, err := shared.GetTerminalSize()
	if err != nil {
		return fmt.Errorf("get terminal size: %w", err)
	}

	displayItems := items
	if len(v.state.Items)+2 > height {
		displayItems = items[:height-4]
	}

	formatter := shared.PrintFormat{ScreenWidth: width, GutterLeft: 4}
	lines := []string{
		"=== Items ===",
		"Press q to quit",
	}
	shared.PrintCentred(lines, formatter)
	itemLines := shared.ListLines{}
	for _, i := range displayItems {
		checked := false
		if slices.Contains(v.state.SelectedItems, i.ID) {
			checked = true
		}
		itemLines = append(itemLines, shared.ListLine{Line: i.Title, Checked: checked})
	}
	shared.PrintLeftAligned(itemLines, formatter)
	return nil
}

func (v *ItemsView) HandleKey(ctx context.Context, key string) (ViewState, error) {
	switch key {
	case "j", "down":
		v.moveDown()
	case "k", "up":
		v.moveUp()
	case "r":
		v.refresh()
	case "q":
		return nil, nil
	case "f":
		return NewFeedsView(v.app, v.state)
	default:
		return v, nil
	}
	return v, nil
}

func (v *ItemsView) moveUp() error {
	return nil
}

func (v *ItemsView) moveDown() error {
	return nil
}

func (v *ItemsView) refresh() error {
	return nil
}
