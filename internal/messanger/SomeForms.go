package messanger

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func NewTextForm(app fyne.App, text string) {
	formW, formH := float32(200), float32(50)
	er := app.NewWindow("Error")
	er.CenterOnScreen()
	er.Resize(fyne.NewSize(formW, formH))
	er.SetFixedSize(true)
	ErrorLabel := widget.NewLabel(text)
	ErrorLabel.Resize(fyne.NewSize(formW, 40))
	ErrorLabel.Move(fyne.NewPos(0, 0))

	content := container.NewWithoutLayout(ErrorLabel)
	er.SetContent(content)

	er.Show()
}
