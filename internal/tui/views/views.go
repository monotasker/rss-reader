/*
	Package views

TUI views for rss-reader.
*/
package views

import "context"

type ViewState interface {
	Render(ctx context.Context) error
	HandleKey(ctx context.Context, key string) (ViewState, error)
	Name() string
}
