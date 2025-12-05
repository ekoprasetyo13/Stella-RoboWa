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
	"go.mau.fi/whatsmeow/store/sqlstore" // Import the types package for JID
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log" // Import the whatsapp types
	// Import the whatsapp types
)

var client *whatsmeow.Client

var dataUserBot []string

var realayAccountBot string
var targetStellar string
var targetStellarX2 string
var myNumber string

func main() {

	realayAccountBot = "6285770525842@s.whatsapp.net"
	targetStellar = "6281717173021@s.whatsapp.net"
	targetStellarX2 = ""
	myNumber = "6281806287731@s.whatsapp.net"

	// SQLite3 file path (this will create an SQLite database file)
	dbPath := "file:relay_bot.db?_foreign_keys=on"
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
		if parseSender(v.Info.Sender.String()) == myNumber {
			fmt.Printf("Message from mySelf %s \n", v.Info.Sender.String())
		} else {

			commandToBot(v)
		}
	}
}

func commandToBot(v *events.Message) {
	fmt.Printf("Message from user %s \n", v.Info.Sender.String())

	thMessa := ""

	text := ""
	if v.Message.GetConversation() != "" {
		text = v.Message.GetConversation()
	} else if v.Message.GetExtendedTextMessage() != nil {
		text = v.Message.GetExtendedTextMessage().GetText()
	} else if v.Message.GetImageMessage() != nil {
		text = v.Message.GetImageMessage().GetCaption()
	} else if v.Message.GetVideoMessage() != nil {
		text = v.Message.GetVideoMessage().GetCaption()
	} else if v.Message.GetDocumentMessage() != nil {
		text = v.Message.GetDocumentMessage().GetCaption()
	}

	if parseSender(v.Info.Sender.String()) == realayAccountBot {
		targetStellarX2 = targetStellar

		if text != "" {
			comd := strings.Split(text, "__")
			if len(comd) > 2 {
				if comd[0] == "!!!req" {
					appendTodataUserBot(&comd[1])
					thMessa = comd[2]
					fmt.Println("Updated dataUserBot Map:", dataUserBot)
				}
			}
		}

	} else if parseSender(v.Info.Sender.String()) == targetStellar {
		targetStellarX2 = realayAccountBot

		if len(dataUserBot) > 0 {
			removeFromdataUserBot(0)
			// thMessa = text
			thMessa = "!!!!resp__" + text
			fmt.Println("Updated dataUserBot Map:", dataUserBot)
		}
	}

	// edit forwarded message
	if thMessa != "" {
		if v.Message.ImageMessage != nil {
			fmt.Printf("Image Message file: %v\n", v.Message.ImageMessage)
			err := helpers.ForwardMediaMessageImage(client, *v, targetStellarX2, thMessa, true)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.AudioMessage != nil {
			fmt.Printf("Audio Message file: %v\n", v.Message.AudioMessage)
			// err := helpers.ForwardMediaMessageAudio(client, *v, targetStellarX2)
			// if err != nil {
			// 	log.Printf("Error forwarding message using waProto: %v", err)
			// }
		} else if v.Message.VideoMessage != nil {
			fmt.Printf("Video Message file: %v\n", v.Message.VideoMessage)
			err := helpers.ForwardMediaMessageVideo(client, *v, targetStellarX2, thMessa, true)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.DocumentMessage != nil {
			fmt.Printf("Document Message file: %v\n", v.Message.DocumentMessage)
			err := helpers.ForwardMediaMessageDoc(client, *v, targetStellarX2, thMessa, true)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.ExtendedTextMessage != nil {
			fmt.Printf("ExtendedText Message file: %v\n", v.Message.ExtendedTextMessage)
			err := helpers.ForwardExtendMessage(client, *v, targetStellarX2, thMessa, true)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else {
			fmt.Printf("Text Message : %v\n", v.Message.GetConversation())
			err := helpers.ForwardMessage(client, *v, targetStellarX2, thMessa, true)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		}
	}
}

func appendTodataUserBot(id *string) {
	if id != nil {
		dataUserBot = append(dataUserBot, *id)
	}
}

func removeFromdataUserBot(index int) {
	if index >= 0 && index < len(dataUserBot) {
		dataUserBot = append(dataUserBot[:index], dataUserBot[index+1:]...)
	}
}
