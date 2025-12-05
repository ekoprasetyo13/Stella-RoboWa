package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3" // SQLite3 driver
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore" // Import the types package for JID
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log" // Import the whatsapp types
	"google.golang.org/protobuf/proto"
	// Import the whatsapp types
)

var client *whatsmeow.Client

func main() {
	// SQLite3 file path (this will create an SQLite database file)
	dbPath := "file:stellar.db?_foreign_keys=on"
	// Initialize the SQLStore using SQLite3
	dbLog := waLog.Stdout("Database", "INFO", true)
	storeContainer, err := sqlstore.New("sqlite3", dbPath, dbLog)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer storeContainer.Close()

	// Get the first device from the SQLStore
	device, err := storeContainer.GetFirstDevice()
	if err != nil {
		log.Fatalf("Failed to get device: %v", err)
	}

	// Initialize the Whatsmeow client with the Device
	clientLog := waLog.Stdout("Client", "INFO", true)
	client = whatsmeow.NewClient(device, clientLog)

	// Listen to new messages
	client.AddEventHandler(handleEvent)

	// Check if client is logged in
	if client.Store.ID == nil {
		// No ID stored, so we must log in
		qrChan, _ := client.GetQRChannel(context.Background())
		err = client.Connect()
		if err != nil {
			log.Fatalf("Failed to connect: %v", err)
		}
		fmt.Println("Scan the QR code:")
		for evt := range qrChan {
			if evt.Event == "code" {
				// Display the QR code in the terminal using qrterminal
				qrterminal.Generate(evt.Code, qrterminal.L, os.Stdout)
			} else {
				fmt.Println("Login event:", evt.Event)
			}
		}
	} else {
		err = client.Connect()
		if err != nil {
			log.Fatalf("Failed to connect: %v", err)
		}
	}

	// Run until stopped
	select {}
}

func parseSender(sender string) string {
	senderN := strings.Split(sender, "@")
	senderExt := senderN[1]
	senderName := strings.Split(senderN[0], ":")[0]

	returen := senderName + "@" + senderExt

	return returen
}

func handleEvent(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		targetUser := "6281806287731@s.whatsapp.net"

		fmt.Printf("Message from user %s \n", v.Info.Sender.String())
		if parseSender(v.Info.Sender.String()) == targetUser {

			fmt.Printf("Message from user %s and be hanlde ..\n", v.Info.Sender.String())
			// time.Sleep(10 * time.Second)

			handleIncomingMessage(v)

		}

	}
}

// handleIncomingMessage replies to any text message received
func handleIncomingMessage(event *events.Message) {
	if event.Info.IsFromMe {
		// Ignore messages sent by the bot itself
		return
	}

	if event.Message.ImageMessage != nil {
		fmt.Printf("Received message[IMAGE] from %s: %s\n", event.Info.Sender.String(), event.Message.GetImageMessage().GetCaption())
	} else if event.Message.VideoMessage != nil {
		fmt.Printf("Received message[VIDEO] from %s: %s\n", event.Info.Sender.String(), event.Message.GetVideoMessage().GetCaption())
	} else if event.Message.AudioMessage != nil {
		fmt.Printf("Received message[AUDIO] from %s\n", event.Info.Sender.String())
	} else if event.Message.DocumentMessage != nil {
		fmt.Printf("Received message[DOC] from %s: %s\n", event.Info.Sender.String(), event.Message.GetDocumentMessage().GetCaption())
	} else {
		// Extract the text from the received message
		message := event.Message.GetConversation()
		if message == "" {
			// Handle cases where it's not a text message
			return
		}
		// Log received message
		fmt.Printf("Received message from %s: %s\n", event.Info.Sender.String(), message)
	}

	// Create a reply message
	replyText := "This is an automatic reply fro Simulate Stellar AI."

	// Set up the reply with context to the original message
	_, err := client.SendMessage(context.Background(), event.Info.Chat, &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: proto.String(replyText),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:    proto.String(event.Info.ID),              // The original message ID
				Participant: proto.String(event.Info.Sender.String()), // The original sender
			},
		},
	})

	if err != nil {
		fmt.Println("Error sending reply:", err)
	} else {
		fmt.Println("Reply sent successfully")
	}
}
