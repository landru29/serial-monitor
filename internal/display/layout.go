package display

import (
	"context"

	"github.com/rivo/tview"
)

func (s *Screen) layout(_ context.Context) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(tview.NewFlex().
			AddItem(s.logArea, 0, 1, false),
			0, 8, false). //nolint: mnd
		AddItem(s.userInput, 0, 1, true)
}
