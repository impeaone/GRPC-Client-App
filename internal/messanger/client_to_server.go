package messanger

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	ssov1 "github.com/impeaone/GrpcChatSSO/gen/go/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"io"
	"log"
	"time"
)

type Client struct {
	Username string
	conn     *grpc.ClientConn
	client   ssov1.ChatClient
}

func NewChatClient(serverAddr, username string) (*Client, error) {
	conn, err := grpc.Dial(serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(5*time.Second),
	)
	if err != nil {
		return nil, errors.New("connection failed: " + err.Error())
	}

	return &Client{
		client:   ssov1.NewChatClient(conn),
		conn:     conn,
		Username: username,
	}, nil
}

func (c *Client) Connect(msgsChan chan<- *Message, sendChan chan *Message) error {
	ctx := context.Background()
	stream, err := c.client.Connect(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}

	// Отправляем аутентификационное сообщение
	authMsg := &ssov1.Message{
		Username: c.Username,
		Text:     "JOIN", // Специальное сообщение для присоединения
		Id:       uuid.New().String(),
	}

	if err := stream.Send(authMsg); err != nil {
		return fmt.Errorf("failed to send auth: %v", err)
	}

	// Запускаем обработку входящих сообщений
	go c.receiveMessages(stream, msgsChan)

	go c.sendMessages(stream, sendChan)

	return nil
}
func (c *Client) receiveMessages(stream ssov1.Chat_ConnectClient, msgsChan chan<- *Message) {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			log.Println("Server closed connection")
			return
		}
		if err != nil {
			log.Printf("Receive error: %v", err)
			return
		}
		var isUser bool
		if c.Username == msg.Username {
			isUser = true
		} else {
			isUser = false
		}
		message := &Message{
			Author: msg.Username,
			Text:   msg.Text,
			Time:   time.Now(),
			IsUser: isUser,
			ID:     msg.Id,
		}
		msgsChan <- message
	}
}

func (c *Client) sendMessages(stream ssov1.Chat_ConnectClient, sendChan <-chan *Message) {
	for {
		select {
		case msg, ok := <-sendChan:
			if !ok {
				return
			}
			grpcMsg := &ssov1.Message{
				Username: c.Username,
				Text:     msg.Text,
				Id:       msg.ID,
			}
			if err := stream.Send(grpcMsg); err != nil {
				log.Printf("Send error: %v", err)
				return
			}
		case <-stream.Context().Done():
			return
		}
	}
}
func (c *Client) Close() {
	err := c.conn.Close()
	if err != nil {
		log.Printf("Close error: %v", err)
	}
}
