package messanger

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"sync"
	"time"
)

type Message struct {
	Author string
	Time   time.Time
	Text   string
	IsUser bool
	ID     string
}
type GrpcMessage struct {
	Id       string
	Username string
	Text     string
}

func NewMessangerWindow(app fyne.App,
	client *Client, loginForm fyne.Window) fyne.Window {
	// Каналы для принятия сообщений от сервера и отправки на него
	msgsChan := make(chan *Message, 100)
	sendChan := make(chan *Message, 100)

	msgsMU := &sync.Mutex{}
	// Проверяем, что мы передали не пустого клиента
	if client != nil {
		err := client.Connect(msgsChan, sendChan)
		if err != nil {
			NewTextForm(app, "Ошибка соединения с сервером")
		}
	}

	formW, formH := float32(800), float32(800)
	mw := app.NewWindow("MUX")
	mw.Resize(fyne.NewSize(formW, formH))
	mw.SetFixedSize(true)
	mw.CenterOnScreen()

	LogoutButton := widget.NewButtonWithIcon("Logout", theme.Icon(theme.IconNameLogout), func() {
		dialog.ShowConfirm("Подтверждение", "Вы уверены, что хотите выйти?", func(accepted bool) {
			if accepted {
				if client != nil {
					client.Close()
				}
				mw.Close()
				loginForm.Show()
			}
		}, mw)
	})

	settingContainer := container.New(layout.NewHBoxLayout(), widget.NewLabel("Coming soon"), layout.NewSpacer(),
		LogoutButton)
	settingContainer.Size().Add(fyne.NewSize(100, 100))

	//Основная интересная часть
	// Данные сообщений
	messages := make([]*Message, 0)
	messageList := widget.NewList(
		func() int {
			return len(messages)
		},
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabel("Author 15:04"),
				widget.NewLabel("текст сообщения"))
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			msg := messages[id]
			cont := object.(*fyne.Container)
			authorTimeLabel := cont.Objects[0].(*widget.Label)
			textLabel := cont.Objects[1].(*widget.Label)

			authorTimeLabel.SetText(msg.Author + " " + msg.Time.Format("15:04"))
			textLabel.SetText(msg.Text)
			if msg.IsUser {
				authorTimeLabel.Alignment = fyne.TextAlignTrailing
				authorTimeLabel.Alignment = fyne.TextAlignTrailing
				textLabel.Alignment = fyne.TextAlignTrailing
				textLabel.Alignment = fyne.TextAlignTrailing
			} else {
				authorTimeLabel.Alignment = fyne.TextAlignLeading
				authorTimeLabel.Alignment = fyne.TextAlignLeading
				textLabel.Alignment = fyne.TextAlignLeading
				textLabel.Alignment = fyne.TextAlignLeading
			}
		},
	)
	// Горутиной читаем канал с сообщениями, если получили добавляем в слайс с сообщениями
	go func() {
		for msg := range msgsChan {
			if msg.IsUser {
				continue
			}
			msgsMU.Lock()
			messages = append(messages, msg)
			fyne.Do(func() {
				messageList.Refresh()
				messageList.ScrollToBottom()
			})

			msgsMU.Unlock()
		}
	}()
	// Поле ввода сообщения
	inputEntry := widget.NewEntry()
	inputEntry.SetPlaceHolder("Type some message...")
	sendBTN := widget.NewButton("Send", func() {
		text := inputEntry.Text
		if text != "" && text != " " {
			newMessage := &Message{
				Author: client.Username,
				Time:   time.Now(),
				Text:   text,
				IsUser: true,
			}
			sendChan <- newMessage
			messages = append(messages, newMessage)
			messageList.Refresh()
			messageList.ScrollToBottom()
			inputEntry.SetText("")
		}
	})

	inputEntry.OnSubmitted = func(text string) {
		if text != "" && text != " " {
			newMessage := &Message{
				Author: client.Username,
				Time:   time.Now(),
				Text:   text,
				IsUser: true,
			}
			sendChan <- newMessage
			messages = append(messages, newMessage)
			messageList.Refresh()
			messageList.ScrollToBottom()
			inputEntry.SetText("")
		}
	}

	content := container.NewBorder(
		settingContainer,
		container.NewVBox(inputEntry, sendBTN),
		nil,
		nil,
		messageList,
	)

	mw.SetContent(content)

	return mw

}
