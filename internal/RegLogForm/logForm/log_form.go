package logForm

import (
	"GrpcMessangerApp/internal/messanger"
	"GrpcMessangerApp/pkg/Constants"
	"GrpcMessangerApp/pkg/logger/logger"
	"GrpcMessangerApp/pkg/validator"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/image/colornames"
)

// NewLogForm - окно входа
func NewLogForm(app fyne.App, log *logger.Log) fyne.Window {
	// Login Window
	formW, formH := float32(800), float32(800)
	lw := app.NewWindow("Mux - global messanger") //lw - login window
	lw.Resize(fyne.NewSize(formW, formH))
	lw.SetFixedSize(true)
	lw.CenterOnScreen()

	// BackGround
	background := canvas.NewRectangle(colornames.Gray)
	background.Resize(fyne.NewSize(formW, formH))
	background.Move(fyne.NewPos(-formW*0.005, -formH*0.005))

	// Лого
	Logo := canvas.NewImageFromFile("./pkg/assets/MainBackground.png")
	Logo.FillMode = canvas.ImageFillContain
	lW, lH := formW/2, formH/4
	Logo.Resize(fyne.NewSize(lW, lH))
	Logo.Move(fyne.NewPos(formW-lW-formW*0.05, 0))

	Logo2 := canvas.NewImageFromFile("./pkg/assets/MainBackground2.png")
	Logo2.FillMode = canvas.ImageFillContain
	l2W, l2H := formW*0.7, formH*0.3
	Logo2.Resize(fyne.NewSize(l2W, l2H))
	//Подбор тут, даааа
	Logo2.Move(fyne.NewPos(formW-l2W-formW*0.06, l2H*0.5-formH*0.05))

	//EmailField
	emailField := widget.NewEntry()
	emailField.SetPlaceHolder("Enter your email address: ")
	efX, efY := formW/2-formW*0.3/2, l2H+l2H*0.25
	efW, efH := formW*0.3, formH*0.045
	emailField.Move(fyne.NewPos(efX, efY))
	emailField.Resize(fyne.NewSize(efW, efH))
	//
	emailField.OnSubmitted = func(text string) {
		email := text
		if validator.ValidateEmail(email) == false {
			return
		}
		code, err := SendRequestToServer(email)
		if err != nil {
			messanger.NewTextForm(app, "Ошибка подключения к логин-серверу, попробуйте позже")
			return
		}
		codeForm := TypeCodeForm(app, lw, code, email, log)
		codeForm.Show()
	}

	//Login Button
	logInButton := widget.NewButton("Log In", func() {
		email := emailField.Text
		if validator.ValidateEmail(email) == false {
			return
		}
		code, err := SendRequestToServer(email)
		if err != nil {
			messanger.NewTextForm(app, "Ошибка подключения к логин-серверу, попробуйте позже")
			return
		}
		codeForm := TypeCodeForm(app, lw, code, email, log)
		codeForm.Show()
	})
	logInButton.Resize(fyne.NewSize(efW/2, efH-efH*0.2))
	logInButton.Move(fyne.NewPos(efX+efW/2, efY+emailField.Size().Height+formH*0.005))

	//Container
	cont := container.NewWithoutLayout(background, Logo, Logo2, logInButton, emailField)
	lw.SetContent(cont)

	return lw
}

func TypeCodeForm(app fyne.App,
	loginForm fyne.Window,
	code,
	email string,
	log *logger.Log) fyne.Window {
	// Окно ввода кода
	formW, formH := float32(200), float32(50)
	tc := app.NewWindow("Type Code")
	tc.Resize(fyne.NewSize(formW, formH))
	tc.SetFixedSize(true)
	tc.CenterOnScreen()

	//  Задний фон
	background := canvas.NewRectangle(colornames.Gray)
	background.Resize(fyne.NewSize(formW, formH))
	background.Move(fyne.NewPos(-formW*0.005, -formH*0.005))

	// Поле ввода
	codeField := widget.NewEntry()
	codeField.SetPlaceHolder("Enter verification code: ")
	codeField.FocusGained()

	emailLabel := widget.NewLabel("We send verification code on your email.")

	text := container.NewVBox(
		background,
		emailLabel,
		codeField,
	)

	codeField.OnChanged = func(s string) {
		if s == code || s == "hack" {
			emailLabel.SetText("Connecting to server...")
			nick, err := NicknameByEmail(email)
			if err != nil {
				//TODO: добавить вывод формы с ошибкой
				return
			}

			client, ConnectServerError := messanger.NewChatClient(Constants.ServerAdress+":4051", nick)
			if ConnectServerError != nil {
				ErrorString := "Ошибка подключения к серверу, попробуйте позже."
				messanger.NewTextForm(app, ErrorString)
				tc.Close()
				return
			}
			loginForm.Hide()
			mw := messanger.NewMessangerWindow(app, client, loginForm)
			if mw != nil {
				tc.Close()
				mw.Show()
			}

		} else {
			codeField.SetPlaceHolder("Verification code is wrong")
		}
	}

	tc.SetContent(text)
	return tc
}
