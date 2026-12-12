package tui

type sessionState struct {
	Selection    [modeCount]string
	PreviewWidth int
	HidePreview  bool
}
