package ui

import "github.com/egoist/mygo/internal/platform"

// primarySelectionSurface is implemented by surfaces with a system PRIMARY
// selection independent of the ordinary clipboard.
type primarySelectionSurface interface {
	SetPrimarySelection(text string)
}

func (e *engine) primarySelection() primarySelectionSurface {
	if h, ok := e.host.(interface {
		primarySelection() primarySelectionSurface
	}); ok {
		return h.primarySelection()
	}
	return nil
}

func (e *engine) publishPrimary(primary primarySelectionSurface, source Element, text string) {
	if source == e.primarySource && text == e.primaryText || text == "" && source != e.primarySource {
		return
	}
	e.primarySource, e.primaryText = source, text
	primary.SetPrimarySelection(text)
}

func (ed *textEdit) primarySelectionText(platform.TextInputState) string {
	if ed.password || ed.isComposing() {
		return ""
	}
	return ed.selected()
}

func (ed *clientEditor) primarySelectionText(platform.TextInputState) string {
	c := ed.client()
	if c == nil {
		return ""
	}
	if _, marked := c.MarkedRange(); marked {
		return ""
	}
	if p, ok := c.(interface{ PrimarySelectionText() string }); ok {
		return p.PrimarySelectionText()
	}
	r := c.Selection().Range
	if r.Start == r.End {
		return ""
	}
	text, _ := c.TextForRange(r)
	return text
}

func (c textClient) primarySelectionText(state platform.TextInputState) string {
	if p, ok := c.tc.(interface{ PrimarySelectionText() string }); ok {
		return p.PrimarySelectionText()
	}
	if state.Start < state.End {
		runes := []rune(state.Text)
		start := min(max(0, state.Start), len(runes))
		end := min(max(0, state.End), len(runes))
		return string(runes[start:end])
	}
	return ""
}
