package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"satellabot/dbmain"
	"satellabot/helpers"
	"strings"

	_ "github.com/mattn/go-sqlite3" // SQLite3 driver
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore" // Import the types package for JID
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log" // Import the whatsapp types
	"google.golang.org/protobuf/proto"
	// Import the whatsapp types
)

var client *whatsmeow.Client

var dataStanzaID []string
var dataParticipant []string

var accrelayStella string
var accRespUser string
var myNumber string

const filename = "./dbmain/user_db.json"

func main() {

	accrelayStella = "6281806287731@s.whatsapp.net"
	accRespUser = ""
	myNumber = "6285770525842@s.whatsapp.net"

	// SQLite3 file path (this will create an SQLite database file)
	dbPath := "file:main_bot.db?_foreign_keys=on"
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

	users, err := dbmain.LoadUsers(filename)
	if err != nil {
		log.Fatalf("Error loading users: %v", err)
	}
	fmt.Println("Users loaded from file:", users)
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

func checkUser(senderName string) (bool, bool) {
	findU, err := dbmain.SearchUserByNumberJID(filename, senderName)
	if err != nil {
		log.Printf("Error searching user: %v", err)
	} else {
		fmt.Printf("User found with number %s:\n", findU.Number)
		// fmt.Printf("NumberJID: %s\n", findU.NumberJID)
		// fmt.Printf("IsAdmin: %t\n", findU.IsAdmin)
		// fmt.Printf("Poin: %d\n", findU.Poin)

		if findU.IsAdmin {
			return true, true
		}
		return true, false
	}
	return false, false
}

func handleEvent(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		senderName := parseSender(v.Info.Sender.String())
		accRespUser = senderName

		fmt.Printf("Message from number:%s \n", senderName)

		if senderName == myNumber {
			fmt.Printf("Message from mySelf %s \n", v.Info.Sender.String())
		} else if senderName == accrelayStella {
			fmt.Printf("Message from satellaRelay %s \n", v.Info.Sender.String())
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

			if text != "" {
				comd := strings.Split(text, "__")
				if len(comd) > 1 {
					if comd[0] == "!!!!resp" {
						responseFromBot(v, comd[1])
					}
				} else {
					ckUser, usrAdm := checkUser(senderName)
					if ckUser {
						if usrAdm {
							fmt.Printf("User (Admin) found with number %s \n", senderName)
						} else {
							fmt.Printf("User found with number %s \n", senderName)
						}
						fmt.Printf("Forward to bot.\n")
						commandToBot(v)
					}
				}
			}

		} else {
			if v.Message.GetConversation() != "" {
				fmt.Println("Received a text message:", v.Message.GetConversation())
				ckUser, usrAdm := checkUser(senderName)
				if ckUser {
					fmt.Printf("User found with number %s \n", senderName)
					cmdHot := commandList(*v, usrAdm)
					if cmdHot {
						fmt.Printf("Forward to bot.\n")
						commandToBot(v)
					}
				}
			} else {
				fmt.Println("Received a non-text message")
				ckUser, usrAdm := checkUser(senderName)
				if ckUser {
					if usrAdm {
						fmt.Printf("User (Admin) found with number %s \n", senderName)
					} else {
						fmt.Printf("User found with number %s \n", senderName)
					}
					fmt.Printf("Forward to bot.\n")
					commandToBot(v)
				}
			}
		}
	}
}

func commandList(evt events.Message, isAdm bool) bool {
	comd := strings.Split(evt.Message.GetConversation(), " ")

	contx := &waE2E.ContextInfo{
		StanzaID:    proto.String(evt.Info.ID),              // The original message ID
		Participant: proto.String(evt.Info.Sender.String()), // The original sender
	}

	var com strings.Builder

	switch comd[0] {
	case "!help":
		com.WriteString("Usage :\r\n")
		com.WriteString("* type message for chat with BOT")
		if isAdm {
			com.WriteString("\r\n\r\nAdmin Command :\r\n")
			com.WriteString("* !help (help command)\r\n")
			com.WriteString("* !list (list all user)\r\n")
			com.WriteString("* !add [number] (add user)\r\n")
			com.WriteString("* !del [number] (delete user)")
		}
		ResponseCommandMessage(com.String(), evt.Info.Sender.String(), contx)
	case "!list":
		if isAdm {
			allUsers, err := dbmain.ShowAllUsers(filename)
			if err != nil {
				com.WriteString(fmt.Sprintf("Error showing users: %v", err))
			}
			com.WriteString(allUsers)
			ResponseCommandMessage(com.String(), evt.Info.Sender.String(), contx)
		}
	case "!add":
		if len(comd) >= 2 && isAdm {
			newUser := dbmain.User{
				Number:    comd[1],
				NumberJID: comd[1] + "@s.whatsapp.net",
				IsAdmin:   false,
				Poin:      10,
			}

			err := dbmain.AddUser(filename, newUser)
			if err != nil {
				com.WriteString(fmt.Sprintf("Error adding user: %v", err))
			} else {
				com.WriteString(fmt.Sprintf("Added new user: %v", comd[1]))
			}
			ResponseCommandMessage(com.String(), evt.Info.Sender.String(), contx)
		}
	case "!del":
		if len(comd) >= 2 && isAdm {
			err := dbmain.DeleteUserByNumber(filename, comd[1])
			if err != nil {
				com.WriteString(fmt.Sprintf("Error deleting user: %v", err))
			} else {
				com.WriteString(fmt.Sprintf("Deleted user %s\n", comd[1]))
			}
			ResponseCommandMessage(com.String(), evt.Info.Sender.String(), contx)
		}
	default:
		return true
	}

	return false
}

func responseFromBot(v *events.Message, messa string) {
	fmt.Printf("Message from user %s \n", v.Info.Chat.String())

	if len(dataStanzaID) > 0 {
		accRespUser = getValueFromdataParticipant(0)

		contx := &waE2E.ContextInfo{
			StanzaID:    &dataStanzaID[0],    // The original message ID
			Participant: &dataParticipant[0], // The original sender
		}
		if v.Message.ImageMessage != nil {
			fmt.Printf("Image Message file: %v\n", v.Message.ImageMessage)
			err := helpers.ResponseMediaMessageImage(client, *v, accRespUser, contx, messa)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.AudioMessage != nil {
			fmt.Printf("Audio Message file: %v\n", v.Message.AudioMessage)
			err := helpers.ResponseMediaMessageAudio(client, *v, accRespUser, contx)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.VideoMessage != nil {
			fmt.Printf("Video Message file: %v\n", v.Message.VideoMessage)
			err := helpers.ResponseMediaMessageVideo(client, *v, accRespUser, contx, messa)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.DocumentMessage != nil {
			fmt.Printf("Document Message file: %v\n", v.Message.DocumentMessage)
			err := helpers.ResponseMediaMessageDoc(client, *v, accRespUser, contx, messa)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else if v.Message.ExtendedTextMessage != nil {
			fmt.Printf("ExtendedText Message file: %v\n", v.Message.ExtendedTextMessage)
			err := helpers.ResponseExtendMessage(client, *v, accRespUser, contx, messa)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		} else {
			fmt.Printf("Text Message : %v\n", v.Message.GetConversation())
			err := helpers.ResponseExtendMessage(client, *v, accRespUser, contx, messa)
			if err != nil {
				log.Printf("Error forwarding message using waProto: %v", err)
			}
		}

		removeFromdataStanzaID(0)
		removeFromdataParticipant(0)
		fmt.Println("Updated StanzaID Map:", dataStanzaID)
		fmt.Println("Updated Participant Map:", dataParticipant)
	}
}

func commandToBot(v *events.Message) {
	fmt.Printf("Message from user %s \n", v.Info.Chat.String())

	if v.Message.ImageMessage != nil {
		fmt.Printf("Image Message file: %v\n", v.Message.ImageMessage)
		err := helpers.ForwardMediaMessageImage(client, *v, accrelayStella, "!!!req__"+v.Info.Sender.String()+"__", false)
		if err != nil {
			log.Printf("Error forwarding message using waProto: %v", err)
		}
	} else if v.Message.AudioMessage != nil {
		fmt.Printf("Audio Message file: %v\n", v.Message.AudioMessage)
		// err := helpers.ForwardMediaMessageAudio(client, *v, accrelayStella, "!!!req")
		// if err != nil {
		// 	log.Printf("Error forwarding message using waProto: %v", err)
		// }
	} else if v.Message.VideoMessage != nil {
		fmt.Printf("Video Message file: %v\n", v.Message.VideoMessage)
		err := helpers.ForwardMediaMessageVideo(client, *v, accrelayStella, "!!!req__"+v.Info.Sender.String()+"__", false)
		if err != nil {
			log.Printf("Error forwarding message using waProto: %v", err)
		}
	} else if v.Message.DocumentMessage != nil {
		fmt.Printf("Document Message file: %v\n", v.Message.DocumentMessage)
		err := helpers.ForwardMediaMessageDoc(client, *v, accrelayStella, "!!!req__"+v.Info.Sender.String()+"__", false)
		if err != nil {
			log.Printf("Error forwarding message using waProto: %v", err)
		}
	} else if v.Message.ExtendedTextMessage != nil {
		fmt.Printf("ExtendedText Message file: %v\n", v.Message.ExtendedTextMessage)
		err := helpers.ForwardExtendMessage(client, *v, accrelayStella, "!!!req__"+v.Info.Sender.String()+"__", false)
		if err != nil {
			log.Printf("Error forwarding message using waProto: %v", err)
		}
	} else {
		fmt.Printf("Text Message : %v\n", v.Message.GetConversation())
		err := helpers.ForwardMessage(client, *v, accrelayStella, "!!!req__"+v.Info.Sender.String()+"__", false)
		if err != nil {
			log.Printf("Error forwarding message using waProto: %v", err)
		}
	}

	appendTodataStanzaID(proto.String(v.Info.ID))
	appendTodataParticipant(proto.String(v.Info.Sender.String()))
	fmt.Println("Updated StanzaID Map:", dataStanzaID)
	fmt.Println("Updated Participant Map:", dataParticipant)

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

func ResponseCommandMessage(message string, destinationJID string, coxtInfo *waE2E.ContextInfo) error {
	// Convert string JID to types.JID
	jid, err := types.ParseJID(destinationJID)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	textMessage := message

	newMessage := &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text:        &textMessage,
			ContextInfo: coxtInfo,
		},
	}

	// Step 3: Send the media message to the destination JID
	_, err = client.SendMessage(context.Background(), jid, newMessage)
	if err != nil {
		return fmt.Errorf("error sending text message: %v", err)
	}

	log.Printf("Text Response to %s successfully", destinationJID)

	return nil
}
