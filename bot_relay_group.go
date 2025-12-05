package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"satellabot/helpers"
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

var dataStanzaID []string
var dataParticipant []string

var targetGroup string
var targetStellar string
var targetStellarX2 string
var myNumber string

func main() {

	targetGroup = "120363327376577623@g.us"
	targetStellar = "6281717173021@s.whatsapp.net"
	targetStellarX2 = ""
	myNumber = "6281806287731@s.whatsapp.net"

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
	// getGroupJIDs()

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
		if parseSender(v.Info.Sender.String()) == myNumber {
			fmt.Printf("Message from mySelf %s \n", v.Info.Sender.String())
		} else {
			commandToBot(v)
		}
	}
}

func commandToBot(v *events.Message) {
	fmt.Printf("Message from user %s \n", v.Info.Chat.String())
	if parseSender(v.Info.Chat.String()) == targetGroup {
		targetStellarX2 = targetStellar

		if targetStellarX2 != "" {
			if v.Message.ImageMessage != nil {
				fmt.Printf("Image Message file: %v\n", v.Message.ImageMessage)
				err := helpers.ForwardMediaMessageImage(client, *v, targetStellarX2, "", false)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else if v.Message.AudioMessage != nil {
				fmt.Printf("Audio Message file: %v\n", v.Message.AudioMessage)
				err := helpers.ForwardMediaMessageAudio(client, *v, targetStellarX2, "", false)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else if v.Message.VideoMessage != nil {
				fmt.Printf("Video Message file: %v\n", v.Message.VideoMessage)
				err := helpers.ForwardMediaMessageVideo(client, *v, targetStellarX2, "", false)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}

			} else if v.Message.DocumentMessage != nil {
				fmt.Printf("Document Message file: %v\n", v.Message.DocumentMessage)
				err := helpers.ForwardMediaMessageDoc(client, *v, targetStellarX2, "", false)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else if v.Message.ExtendedTextMessage != nil {
				fmt.Printf("ExtendedText Message file: %v\n", v.Message.ExtendedTextMessage)
				err := helpers.ForwardExtendMessage(client, *v, targetStellarX2, "", false)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else {
				fmt.Printf("Text Message : %v\n", v.Message.GetConversation())
				err := helpers.ForwardMessage(client, *v, targetStellarX2, "", false)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}

			}
		}

		appendTodataStanzaID(proto.String(v.Info.ID))
		appendTodataParticipant(proto.String(v.Info.Sender.String()))
		fmt.Println("Updated StanzaID Map:", dataStanzaID)
		fmt.Println("Updated Participant Map:", dataParticipant)

	} else if parseSender(v.Info.Sender.String()) == targetStellar {
		targetStellarX2 = targetGroup

		if targetStellarX2 != "" && getValueFromdataStanzaID(0) != "" {
			contx := &waE2E.ContextInfo{
				StanzaID:    &dataStanzaID[0],    // The original message ID
				Participant: &dataParticipant[0], // The original sender
			}
			if v.Message.ImageMessage != nil {
				fmt.Printf("Image Message file: %v\n", v.Message.ImageMessage)
				err := helpers.ResponseMediaMessageImage(client, *v, targetStellarX2, contx)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else if v.Message.AudioMessage != nil {
				fmt.Printf("Audio Message file: %v\n", v.Message.AudioMessage)
				err := helpers.ResponseMediaMessageAudio(client, *v, targetStellarX2, contx)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else if v.Message.VideoMessage != nil {
				fmt.Printf("Video Message file: %v\n", v.Message.VideoMessage)
				err := helpers.ResponseMediaMessageVideo(client, *v, targetStellarX2, contx)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}

			} else if v.Message.DocumentMessage != nil {
				fmt.Printf("Document Message file: %v\n", v.Message.DocumentMessage)
				err := helpers.ResponseMediaMessageDoc(client, *v, targetStellarX2, contx)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else if v.Message.ExtendedTextMessage != nil {
				fmt.Printf("ExtendedText Message file: %v\n", v.Message.ExtendedTextMessage)
				err := helpers.ResponseExtendMessage(client, *v, targetStellarX2, contx)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}
			} else {
				fmt.Printf("Text Message : %v\n", v.Message.GetConversation())
				err := helpers.ResponseExtendMessage(client, *v, targetStellarX2, contx)
				if err != nil {
					log.Printf("Error forwarding message using waProto: %v", err)
				}

			}
		}

		removeFromdataStanzaID(0)
		removeFromdataParticipant(0)
		fmt.Println("Updated StanzaID Map:", dataStanzaID)
		fmt.Println("Updated Participant Map:", dataParticipant)
	}
}

func appendTodataStanzaID(id *string) {
	if id != nil {
		dataStanzaID = append(dataStanzaID, *id)
	}
}

func appendTodataParticipant(id *string) {
	if id != nil {
		dataParticipant = append(dataParticipant, *id)
	}
}

func removeFromdataStanzaID(index int) {
	if index >= 0 && index < len(dataStanzaID) {
		dataStanzaID = append(dataStanzaID[:index], dataStanzaID[index+1:]...)
	}
}

func removeFromdataParticipant(index int) {
	if index >= 0 && index < len(dataParticipant) {
		dataParticipant = append(dataParticipant[:index], dataParticipant[index+1:]...)
	}
}

func getValueFromdataStanzaID(index int) string {
	if index >= 0 && index < len(dataStanzaID) {
		return dataStanzaID[index] // Return the value at the specified index
	}
	return "" // Return an empty string if the index is out of range
}

func getValueFromdataParticipant(index int) string {
	if index >= 0 && index < len(dataParticipant) {
		return dataParticipant[index] // Return the value at the specified index
	}
	return "" // Return an empty string if the index is out of range
}
