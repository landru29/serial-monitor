package display

import (
	"context"
	"strings"
	"sync"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	enterCommandLabel = "Enter command"
)

// Screen is the main layout.
type Screen struct {
	display   *tview.Application
	userInput *tview.InputField
	logArea   *tview.TextView

	bufferData  string
	bufferMutex sync.Mutex
}

// New creates a screen.
func New(ctx context.Context, sender func(texts ...string)) *Screen {
	output := Screen{}

	output.buildView(ctx, sender)

	return &output
}

func (s *Screen) buildView(ctx context.Context, sender func(texts ...string)) {
	s.display = tview.NewApplication()

	s.logArea = tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true).
		SetScrollable(true).
		SetChangedFunc(func() {
			s.display.Draw()
			s.logArea.ScrollToEnd()
		})

	s.userInput = tview.NewInputField().
		SetLabel(enterCommandLabel + " ").
		SetFieldBackgroundColor(tcell.ColorBlack).
		SetFieldTextColor(tcell.ColorWhite).
		SetDoneFunc(func(_ tcell.Key) {
			text := s.userInput.GetText()

			if strings.ToLower(strings.TrimSpace(text)) == "exit" {
				s.display.Stop()
			}

			s.logArea.Write([]byte("[#00ff00]⇒ " + text + "\n"))

			sender(text)

			s.userInput.SetText("")
		})

	s.logArea.SetBorder(true)

	s.display = s.display.SetRoot(s.layout(ctx), true)
}

// Write implements the io.Writer interface.
func (s *Screen) Write(data []byte) (int, error) {
	s.bufferMutex.Lock()
	defer s.bufferMutex.Unlock()

	s.bufferData += string(data)

	splitter := strings.Split(s.bufferData, "\n")
	if len(splitter) < 2 { //nolint: mnd
		return len(data), nil
	}

	for _, line := range splitter {
		if strings.TrimSpace(line) == "" {
			continue
		}

		if line != "" {
			_, _ = s.logArea.Write([]byte("[#505050]" + line + "\n"))
		}
	}

	s.bufferData = splitter[len(splitter)-1]

	return len(data), nil
}

// Start launches the tview application.
func (s *Screen) Start() error {
	return s.display.Run()
}
