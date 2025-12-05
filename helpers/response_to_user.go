package helpers

import (
	"context"
	"fmt"
	"log"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types" // Import the types package for JID
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// ForwarderMessage
func ResponseMessage(client *whatsmeow.Client, message events.Message, destinationJID string, coxtInfo *waE2E.ContextInfo, messa string) error {

	textMessage := message.Message.GetConversation() // Getting the text from the original message

	if messa != "" {
		textMessage = messa
	}
	// Convert string JID to types.JID
	jid, err := types.ParseJID(destinationJID)
	if err != nil {
		log.Printf("Failed to parse JID: %v", err)
		return nil
	}

	// Prepare the message to send
	msg := waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text:        &textMessage,
			ContextInfo: coxtInfo,
		},
	}
	// Create a text message from the original message

	_, err = client.SendMessage(context.Background(), jid, &msg)
	if err != nil {
		log.Printf("Failed to forward message: %v", err)
	} else {
		fmt.Printf("Message forwarded to %s: %s\n", destinationJID, textMessage)
	}

	return nil
}

func ResponseMediaMessageImage(client *whatsmeow.Client, message events.Message, destinationJID string, coxtInfo *waE2E.ContextInfo, messa string) error {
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

		if messa != "" {
			caption = messa
		}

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
				ContextInfo:   coxtInfo,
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

func ResponseMediaMessageVideo(client *whatsmeow.Client, message events.Message, destinationJID string, coxtInfo *waE2E.ContextInfo, messa string) error {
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

		if messa != "" {
			caption = messa
		}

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
				ContextInfo:   coxtInfo,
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

func ResponseMediaMessageAudio(client *whatsmeow.Client, message events.Message, destinationJID string, coxtInfo *waE2E.ContextInfo) error {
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
				ContextInfo:   coxtInfo,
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

func ResponseMediaMessageDoc(client *whatsmeow.Client, message events.Message, destinationJID string, coxtInfo *waE2E.ContextInfo, messa string) error {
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

		if messa != "" {
			caption = messa
		}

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
				ContextInfo:   coxtInfo,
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

func ResponseExtendMessage(client *whatsmeow.Client, message events.Message, destinationJID string, coxtInfo *waE2E.ContextInfo, messa string) error {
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
	if msg.GetExtendedTextMessage() != nil {
		mediaMessage := msg.GetExtendedTextMessage()

		// Step 1: Extract the media metadata from the original message
		textMessage := mediaMessage.GetText()

		if messa != "" {
			textMessage = messa
		}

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

		log.Printf("Text forwarded to %s successfully", destinationJID)
	} else {
		if msg.GetConversation() != "" {
			textMessage := msg.GetConversation()

			if messa != "" {
				textMessage = messa
			}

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

			log.Printf("Text forwarded to %s successfully", destinationJID)
		} else {
			log.Println("The message does not contain text.")
		}
	}

	return nil
}
