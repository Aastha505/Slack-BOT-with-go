package main

import (
	"fmt"
	"net/smtp"
	"os"

	"github.com/slack-go/slack"
)

func main() {
	// Slack upload (your original part — unchanged)
	api := slack.New(os.Getenv("SLACK_BOT_TOKEN"))

	params := slack.FileUploadParameters{
		Channels: []string{os.Getenv("CHANNEL_ID")},
		File:     "Admit Card.pdf",
	}

	file, err := api.UploadFile(params)
	if err != nil {
		fmt.Printf("%s\n", err)
		return
	}

	fmt.Printf("Uploaded: %+v\n", file)

	// ✅ AUTH PART (minimal)
	auth := smtp.PlainAuth("", "youremail@gmail.com", "your-app-password", "smtp.gmail.com")

	err = smtp.SendMail(
		"smtp.gmail.com:587",
		auth,
		"youremail@gmail.com",
		[]string{"youremail@gmail.com"},
		[]byte("Test mail"),
	)

	if err != nil {
		fmt.Println("SMTP AUTH failed:", err)
	} else {
		fmt.Println("SMTP AUTH success")
	}
}