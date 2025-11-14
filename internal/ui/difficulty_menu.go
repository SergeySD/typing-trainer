package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

// DifficultySelection holds the user's difficulty selection
type DifficultySelection struct {
	Language   textgen.Language
	Difficulty textgen.DifficultyLevel
	WordCount  int
}

// DifficultyMenu displays a menu for selecting difficulty and word count
type DifficultyMenu struct {
	form      *tview.Form
	onSelect  func(DifficultySelection)
	selection DifficultySelection
}

// NewDifficultyMenu creates a new difficulty selection menu
func NewDifficultyMenu(onSelect func(DifficultySelection)) *DifficultyMenu {
	menu := &DifficultyMenu{
		onSelect: onSelect,
		selection: DifficultySelection{
			Language:   textgen.English,
			Difficulty: textgen.Beginner,
			WordCount:  50,
		},
	}

	menu.buildForm()
	return menu
}

// buildForm creates the form UI
func (dm *DifficultyMenu) buildForm() {
	dm.form = tview.NewForm()

	// Language dropdown
	languageOptions := []string{
		textgen.GetLanguageName(textgen.English),
		textgen.GetLanguageName(textgen.Hebrew),
		textgen.GetLanguageName(textgen.Russian),
	}

	dm.form.AddDropDown("Language:", languageOptions, 0, func(option string, index int) {
		dm.selection.Language = textgen.Language(index)
	})

	// Difficulty dropdown
	difficultyOptions := []string{
		fmt.Sprintf("Beginner - %s", textgen.GetDifficultyDescription(textgen.Beginner)),
		fmt.Sprintf("Easy - %s", textgen.GetDifficultyDescription(textgen.Easy)),
		fmt.Sprintf("Medium - %s", textgen.GetDifficultyDescription(textgen.Medium)),
		fmt.Sprintf("Hard - %s", textgen.GetDifficultyDescription(textgen.Hard)),
	}

	dm.form.AddDropDown("Difficulty:", difficultyOptions, 0, func(option string, index int) {
		dm.selection.Difficulty = textgen.DifficultyLevel(index)
	})

	// Word count dropdown
	wordCountOptions := []string{"25 words", "50 words", "75 words", "100 words"}
	wordCountValues := []int{25, 50, 75, 100}

	dm.form.AddDropDown("Length:", wordCountOptions, 1, func(option string, index int) {
		dm.selection.WordCount = wordCountValues[index]
	})

	// Start button
	dm.form.AddButton("Start Session", func() {
		if dm.onSelect != nil {
			dm.onSelect(dm.selection)
		}
	})

	// Note: Quit button functionality will be handled via Ctrl+C/ESC global key handler

	// Style the form
	dm.form.
		SetBorder(true).
		SetTitle(" Typing Trainer - Select Difficulty ").
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.ColorGreen)

	dm.form.
		SetButtonsAlign(tview.AlignCenter).
		SetButtonBackgroundColor(tcell.ColorDarkGreen).
		SetButtonTextColor(tcell.ColorWhite)
}

// GetForm returns the tview.Form primitive
func (dm *DifficultyMenu) GetForm() *tview.Form {
	return dm.form
}
