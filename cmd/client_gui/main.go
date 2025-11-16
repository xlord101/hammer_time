package main

import (
	
	"log"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"time"

	// import your internal packages here
)

func main() {
	a := app.New()
	w := a.NewWindow("HammerTime File Transfer")

	serverEntry := widget.NewEntry()
	serverEntry.SetPlaceHolder("Server IP:Port")
	fileLabel := widget.NewLabel("No file selected")

	progress := widget.NewProgressBar()
	progress.Hide()

	startBtn := widget.NewButton("Select File", func() {
		fd := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil || r == nil {
				return
			}
			path := r.URI().Path()
			fileLabel.SetText(filepath.Base(path))
			// Store path for later use
			r.Close()
		}, w)
		fd.Show()
	})

	transferBtn := widget.NewButton("Start Transfer", func() {
		server := serverEntry.Text
		filePath := fileLabel.Text
		if server == "" || filePath == "No file selected" {
			dialog.ShowInformation("Error", "Please specify server and select file first", w)
			return
		}

		progress.Show()
		progress.SetValue(0)
		
		// TODO: Insert your transfer logic here 
		// Use goroutine to avoid blocking UI
		go func() {
			// Placeholder: simulate transfer with dummy progress
			for i := 0; i <= 100; i++ {
				progress.SetValue(float64(i) / 100)
				// Sleep to simulate progress
				time.Sleep(50 * time.Millisecond)
			}
			log.Println("Transfer complete")
		}()
	})

	content := container.NewVBox(
		serverEntry,
		fileLabel,
		startBtn,
		transferBtn,
		progress,
	)

	w.SetContent(content)
	w.Resize(fyne.NewSize(400, 200))
	w.ShowAndRun()
}
