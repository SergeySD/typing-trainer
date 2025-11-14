package ui

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/siarheistsiapanau/typing-trainer/internal/stats"
)

// ResultsScreen displays session results
type ResultsScreen struct {
	modal         *tview.Modal
	metrics       *stats.Metrics
	onNewSession  func()
	onExit        func()
	autoExit      *time.Timer
}

// NewResultsScreen creates a new results screen with options
func NewResultsScreen(metrics *stats.Metrics, onNewSession func(), onExit func()) *ResultsScreen {
	rs := &ResultsScreen{
		metrics:      metrics,
		onNewSession: onNewSession,
		onExit:       onExit,
	}

	rs.buildModal()
	return rs
}

// buildModal creates the modal with results
func (rs *ResultsScreen) buildModal() {
	// Format the results text
	resultsText := fmt.Sprintf(
		"Session Complete!\n\n"+
			"Total Time: %.1f seconds\n"+
			"Correct Characters: %d\n"+
			"Errors: %d\n"+
			"Accuracy: %.1f%%",
		rs.metrics.ElapsedTime.Seconds(),
		rs.metrics.CorrectCharacters,
		rs.metrics.ErrorCount,
		rs.metrics.AccuracyPercent,
	)

	rs.modal = tview.NewModal().
		SetText(resultsText).
		AddButtons([]string{"New Session", "Exit"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			// Cancel auto-exit timer if active
			if rs.autoExit != nil {
				rs.autoExit.Stop()
			}

			if buttonIndex == 0 { // New Session
				if rs.onNewSession != nil {
					rs.onNewSession()
				}
			} else { // Exit
				if rs.onExit != nil {
					rs.onExit()
				}
			}
		}).
		SetBackgroundColor(tcell.ColorDefault).
		SetTextColor(tcell.ColorWhite)

	rs.modal.SetBorderColor(tcell.ColorGreen)
}

// GetModal returns the tview modal
func (rs *ResultsScreen) GetModal() *tview.Modal {
	return rs.modal
}

// StartAutoExit starts a timer to auto-go to new session after 5 seconds
func (rs *ResultsScreen) StartAutoExit(app *tview.Application) {
	rs.autoExit = time.AfterFunc(5*time.Second, func() {
		if rs.onNewSession != nil {
			// Use QueueUpdate to safely call from goroutine
			app.QueueUpdate(func() {
				rs.onNewSession()
			})
		}
	})
}
