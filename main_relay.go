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
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types" // Import the types package for JID
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log" // Import the whatsapp types
	"google.golang.org/protobuf/proto"
	// Import the whatsapp types
)

var client *whatsmeow.Client

func main() {
	// SQLite3 file path (this will create an SQLite database file)
	dbPath := "file:whatsapp.db?_foreign_keys=on"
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

	// // Create a new Device object with custom DeviceProps
	// deviceProps := &waCompanionReg.DeviceProps{
	// 	Os:                proto.String("Linux"),
	// 	Version:           &waCompanionReg.DeviceProps_AppVersion{},
	// 	HistorySyncConfig: &waCompanionReg.DeviceProps_HistorySyncConfig{},
	// }

	// // Assign the custom DeviceProps to the device
	// device.DeviceProps = deviceProps // Set custom DeviceProps here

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

	// After login, fetch the list of groups
	getGroupJIDs()

	// Run until stopped
	select {}
}

func getGroupJIDs() {
	// Fetch all chats (including groups)
	chats, err := client.GetJoinedGroups()
	if err != nil {
		log.Fatalf("Failed to get groups: %v", err)
	}

	// Iterate over the groups and print their JIDs and names
	for _, chat := range chats {
		fmt.Printf("Group Name: %s, Group JID: %s\n", chat.Name, chat.JID.String())
	}
}

func handleEvent(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		// Replace these values with the actual JID of the group and the user you want to filter
		targetGroupJID := "120363327376577623@g.us"     // Replace with actual group JID
		targetUserJID := "6285770525842@s.whatsapp.net" // Replace with actual user JID
		// forwardToJID := "12064869113@s.whatsapp.net"      // Replace with actual user JID

		fmt.Printf("Message from user %s \n", v.Info.Sender.String())
		if strings.Contains(v.Info.Sender.String(), targetUserJID) {
			fmt.Printf("Message from user %s out group %s: %s\n", v.Info.Sender.String(), targetGroupJID, v.Message.GetConversation())
			handleIncomingMessage(v)
		}

		// Check if the message is from the specific group
		if v.Info.Chat.String() == targetGroupJID {
			fmt.Printf("Message from user %s in group %s: %s\n", v.Info.Sender.String(), targetGroupJID, v.Message.GetConversation())
			// Check if the message is from the specific user
			if v.Info.Sender.String() == targetUserJID {
				// Process the message here (e.g., print the message)
				fmt.Printf("Message from user %s in groupTar %s: %s\n", targetUserJID, targetGroupJID, v.Message.GetConversation())

				// handleIncomingMessage(v)

				// Send a response message
				// sendMessage(forwardToJID, "Thank you for your message!")
				// Forward the message to another user or group
				// forwardMessage(forwardToJID, v)

				// message := *v // Dereference the pointer
				// fmt.Printf("Error creating destination file: %v\n", v.Message.ImageMessage)

				// if v.Message.ImageMessage != nil {
				// 	fmt.Printf("Image Message file: %v\n", v.Message.ImageMessage)
				// 	err := ForwardMediaMessageImage(*v, forwardToJID)
				// 	if err != nil {
				// 		log.Printf("Error forwarding message using waProto: %v", err)
				// 	}
				// } else if v.Message.AudioMessage != nil {
				// 	fmt.Printf("Audio Message file: %v\n", v.Message.AudioMessage)
				// 	err := ForwardMediaMessageAudio(*v, forwardToJID)
				// 	if err != nil {
				// 		log.Printf("Error forwarding message using waProto: %v", err)
				// 	}
				// } else if v.Message.VideoMessage != nil {
				// 	fmt.Printf("Video Message file: %v\n", v.Message.VideoMessage)
				// 	err := ForwardMediaMessageVideo(*v, forwardToJID)
				// 	if err != nil {
				// 		log.Printf("Error forwarding message using waProto: %v", err)
				// 	}

				// } else if v.Message.DocumentMessage != nil {
				// 	fmt.Printf("Document Message file: %v\n", v.Message.DocumentMessage)
				// 	err := ForwardMediaMessageDoc(*v, forwardToJID)
				// 	if err != nil {
				// 		log.Printf("Error forwarding message using waProto: %v", err)
				// 	}
				// } else {
				// 	err := forwardMessage(forwardToJID, v)
				// 	if err != nil {
				// 		log.Printf("Error forwarding message using waProto: %v", err)
				// 	}

				// }

			}
		}
	}
}

// Function to forward a message to a specific JID
func forwardMessage(to string, message *events.Message) error {

	textMessage := message.Message.GetConversation() // Getting the text from the original message

	// Convert string JID to types.JID
	jid, err := types.ParseJID(to)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	// Prepare the message to send
	msg := waE2E.Message{
		Conversation: &textMessage, // Set the conversation text
	}
	// Create a text message from the original message

	_, err = client.SendMessage(context.Background(), jid, &msg)
	if err != nil {
		log.Printf("Failed to forward message: %v", err)
	} else {
		fmt.Printf("Message forwarded to %s: %s\n", to, textMessage)
	}

	return nil
}

// ForwardMediaMessageWithoutDownload forwards a media message without downloading the media
func ForwardMediaMessageImage(message events.Message, destinationJID string) error {
	// Extract the media message (image, video, etc.)
	msg := message.Message

	// Convert string JID to types.JID
	jid, err := types.ParseJID(destinationJID)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	// Check if it's a media message (e.g., image, video)
	// This example handles an image message; you can extend it for video, audio, etc.
	if msg.GetImageMessage() != nil {
		mediaMessage := msg.GetImageMessage()

		// Step 1: Extract the media metadata from the original message
		mediaURL := mediaMessage.GetURL()
		mediaKey := mediaMessage.GetMediaKey()
		mimeType := mediaMessage.GetMimetype()
		caption := mediaMessage.GetCaption()
		directPath := mediaMessage.GetDirectPath()
		fileLength := mediaMessage.GetFileLength()
		fileSHA256 := mediaMessage.GetFileSHA256()
		fileEncSHA256 := mediaMessage.GetFileEncSHA256()

		newMessage := &waE2E.Message{
			ImageMessage: &waE2E.ImageMessage{
				URL:           proto.String(mediaURL),
				MediaKey:      mediaKey,
				Mimetype:      proto.String(mimeType),
				Caption:       proto.String(caption),
				DirectPath:    proto.String(directPath),
				FileLength:    proto.Uint64(fileLength),
				FileSHA256:    fileSHA256,
				FileEncSHA256: fileEncSHA256,
			},
		}

		// Step 3: Send the media message to the destination JID
		_, err = client.SendMessage(context.Background(), jid, newMessage)
		if err != nil {
			return fmt.Errorf("error sending media message: %v", err)
		}

		log.Printf("Media forwarded to %s successfully", destinationJID)
	} else {
		log.Println("The message does not contain media.")
	}

	return nil
}

func ForwardMediaMessageVideo(message events.Message, destinationJID string) error {
	// Extract the media message (image, video, etc.)
	msg := message.Message

	// Convert string JID to types.JID
	jid, err := types.ParseJID(destinationJID)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	// Check if it's a media message (e.g., image, video)
	// This example handles an image message; you can extend it for video, audio, etc.
	if msg.GetVideoMessage() != nil {
		mediaMessage := msg.GetVideoMessage()

		// Step 1: Extract the media metadata from the original message
		mediaURL := mediaMessage.GetURL()
		mediaKey := mediaMessage.GetMediaKey()
		mimeType := mediaMessage.GetMimetype()
		caption := mediaMessage.GetCaption()
		directPath := mediaMessage.GetDirectPath()
		fileLength := mediaMessage.GetFileLength()
		fileSHA256 := mediaMessage.GetFileSHA256()
		fileEncSHA256 := mediaMessage.GetFileEncSHA256()

		newMessage := &waE2E.Message{
			VideoMessage: &waE2E.VideoMessage{
				URL:           proto.String(mediaURL),
				MediaKey:      mediaKey,
				Mimetype:      proto.String(mimeType),
				Caption:       proto.String(caption),
				DirectPath:    proto.String(directPath),
				FileLength:    proto.Uint64(fileLength),
				FileSHA256:    fileSHA256,
				FileEncSHA256: fileEncSHA256,
			},
		}

		// Step 3: Send the media message to the destination JID
		_, err = client.SendMessage(context.Background(), jid, newMessage)
		if err != nil {
			return fmt.Errorf("error sending media message: %v", err)
		}

		log.Printf("Media forwarded to %s successfully", destinationJID)
	} else {
		log.Println("The message does not contain media.")
	}

	return nil
}

func ForwardMediaMessageAudio(message events.Message, destinationJID string) error {
	// Extract the media message (image, video, etc.)
	msg := message.Message

	// Convert string JID to types.JID
	jid, err := types.ParseJID(destinationJID)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	// Check if it's a media message (e.g., image, video)
	// This example handles an image message; you can extend it for video, audio, etc.
	if msg.GetAudioMessage() != nil {
		mediaMessage := msg.GetAudioMessage()

		// Step 1: Extract the media metadata from the original message
		mediaURL := mediaMessage.GetURL()
		mediaKey := mediaMessage.GetMediaKey()
		mimeType := mediaMessage.GetMimetype()
		directPath := mediaMessage.GetDirectPath()
		fileLength := mediaMessage.GetFileLength()
		fileSHA256 := mediaMessage.GetFileSHA256()
		fileEncSHA256 := mediaMessage.GetFileEncSHA256()

		newMessage := &waE2E.Message{
			AudioMessage: &waE2E.AudioMessage{
				URL:           proto.String(mediaURL),
				MediaKey:      mediaKey,
				Mimetype:      proto.String(mimeType),
				DirectPath:    proto.String(directPath),
				FileLength:    proto.Uint64(fileLength),
				FileSHA256:    fileSHA256,
				FileEncSHA256: fileEncSHA256,
			},
		}

		// Step 3: Send the media message to the destination JID
		_, err = client.SendMessage(context.Background(), jid, newMessage)
		if err != nil {
			return fmt.Errorf("error sending media message: %v", err)
		}

		log.Printf("Media forwarded to %s successfully", destinationJID)
	} else {
		log.Println("The message does not contain media.")
	}

	return nil
}

func ForwardMediaMessageDoc(message events.Message, destinationJID string) error {
	// Extract the media message (image, video, etc.)
	msg := message.Message

	// Convert string JID to types.JID
	jid, err := types.ParseJID(destinationJID)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	// Check if it's a media message (e.g., image, video)
	// This example handles an image message; you can extend it for video, audio, etc.
	if msg.GetDocumentMessage() != nil {
		mediaMessage := msg.GetDocumentMessage()

		// Step 1: Extract the media metadata from the original message
		mediaURL := mediaMessage.GetURL()
		mediaKey := mediaMessage.GetMediaKey()
		mimeType := mediaMessage.GetMimetype()
		caption := mediaMessage.GetCaption()
		directPath := mediaMessage.GetDirectPath()
		fileLength := mediaMessage.GetFileLength()
		fileSHA256 := mediaMessage.GetFileSHA256()
		fileEncSHA256 := mediaMessage.GetFileEncSHA256()
		fileName := mediaMessage.GetFileName()

		newMessage := &waE2E.Message{
			DocumentMessage: &waE2E.DocumentMessage{
				URL:           proto.String(mediaURL),
				MediaKey:      mediaKey,
				Mimetype:      proto.String(mimeType),
				Caption:       proto.String(caption),
				DirectPath:    proto.String(directPath),
				FileLength:    proto.Uint64(fileLength),
				FileName:      proto.String(fileName),
				FileSHA256:    fileSHA256,
				FileEncSHA256: fileEncSHA256,
			},
		}

		// Step 3: Send the media message to the destination JID
		_, err = client.SendMessage(context.Background(), jid, newMessage)
		if err != nil {
			return fmt.Errorf("error sending media message: %v", err)
		}

		log.Printf("Media forwarded to %s successfully", destinationJID)
	} else {
		log.Println("The message does not contain media.")
	}

	return nil
}

// handleIncomingMessage replies to any text message received
func handleIncomingMessage(event *events.Message) {
	if event.Info.IsFromMe {
		// Ignore messages sent by the bot itself
		return
	}

	if event.Message.ImageMessage != nil {
		fmt.Printf("Received message from %s: %s\n", event.Info.Sender.String(), event.Message.GetImageMessage().GetCaption())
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
	replyText := "This is an automatic reply."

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
	// fmt.Println("Reply message")
}
