package tests

import (
	"GrpcMessangerApp/internal/messanger"
	"fyne.io/fyne/v2/app"
)

func RunTestForms(formString string) {
	TestApp := app.New()
	client := &messanger.Client{}
	client = nil
	switch formString {
	case "MessengerForm":

		TestMessengerForm(TestApp, client)
	case "LoginForm":

	case "CodeForm":

	default:
		return
	}
}
