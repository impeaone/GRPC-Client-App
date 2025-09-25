package main

import (
	"GrpcMessangerApp/internal/RegLogForm/logForm"

	"GrpcMessangerApp/pkg/logger/logger"

	"fyne.io/fyne/v2/app"
)

func main() {
	//tests.RunTestForms("MessengerForm")

	myApp := app.New()
	log := logger.NewLog()

	LoginForm := logForm.NewLogForm(myApp, log)
	LoginForm.ShowAndRun()

}
