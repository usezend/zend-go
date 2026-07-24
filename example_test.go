package zend_test

import (
	"fmt"
	"log"

	zend "github.com/usezend/zend-go"
)

func Example() {
	client, err := zend.New("sent_live_...")
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Messages.Send(zend.SendMessageParams{
		To:                "+233201234567",
		Body:              "Hello from Zend!",
		PreferredChannels: []zend.Channel{zend.ChannelSMS},
		SenderID:          "MyBrand",
		FallbackEnabled:   zend.Bool(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("message %s (%s)\n", res.ID, res.Status)
}

func ExampleEmailsService_Send() {
	client, _ := zend.New("sent_live_...")
	email, err := client.Emails.Send(zend.SendEmailParams{
		From:    "you@example.com",
		To:      "user@gmail.com",
		Subject: "Hello world",
		HTML:    "<p>It works!</p>",
		Text:    "It works!",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("email %s sent\n", email.ID)
}

func ExampleVoiceService_Send() {
	client, _ := zend.New("sent_live_...")
	_, err := client.Voice.Send(zend.SendVoiceParams{
		Recipients: []string{"+233201234567"},
		Text:       "Your order has shipped.",
		Voice:      "female",
		Retry:      zend.Bool(true),
		Fallback:   &zend.VoiceFallback{SMS: true, SMSText: "Your order has shipped."},
	})
	if err != nil {
		log.Fatal(err)
	}
}
