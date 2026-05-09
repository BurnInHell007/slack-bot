package slackbot

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"

	"slack-app/config"
	"slack-app/models"
)

type Bot struct {
	cfg          *config.Config
	api          *slack.Client
	socketClient *socketmode.Client
}

func New(cfg *config.Config) *Bot {
	api := slack.New(
		cfg.SlackBotToken,
		slack.OptionAppLevelToken(cfg.SlackSocketToken),
	)
	socketClient := socketmode.New(api)

	return &Bot{
		cfg:          cfg,
		api:          api,
		socketClient: socketClient,
	}
}

func (b *Bot) Run(ctx context.Context) error {
	go b.handleEvents(ctx)
	return b.socketClient.RunContext(ctx)
}

func (b *Bot) handleEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-b.socketClient.Events:
			switch event.Type {
			case socketmode.EventTypeInteractive:
				b.handleInteractive(event)
			}
		}
	}
}

func (b *Bot) handleInteractive(event socketmode.Event) {
	data, ok := event.Data.(slack.InteractionCallback)
	if !ok {
		return
	}

	b.socketClient.Ack(*event.Request)

	switch data.Type {
	case slack.InteractionTypeBlockActions:
		b.handleBlockAction(data)
	case slack.InteractionTypeViewSubmission:
		b.handleViewSubmission(data)
	}
}

func (b *Bot) handleBlockAction(data slack.InteractionCallback) {
	for _, action := range data.ActionCallback.BlockActions {
		switch action.ActionID {
		case "open_feedback_modal":
			b.openFeedbackModal(data)
		}
	}
}

func (b *Bot) openFeedbackModal(data slack.InteractionCallback) {
	meta := struct {
		ChannelID string `json:"channel_id"`
		MessageTS string `json:"message_ts"`
	}{
		ChannelID: data.Channel.ID,
		MessageTS: data.MessageTs,
	}
	metaJSON, _ := json.Marshal(meta)

	modal := slack.ModalViewRequest{
		Type:  slack.VTModal,
		Title: slack.NewTextBlockObject("plain_text", "Add Feedback", false, false),
		Submit: slack.NewTextBlockObject("plain_text", "Submit", false, false),
		Close:  slack.NewTextBlockObject("plain_text", "Cancel", false, false),
		PrivateMetadata: string(metaJSON),
		Blocks: slack.Blocks{
			BlockSet: []slack.Block{
				slack.NewInputBlock(
					"feedback_block",
					slack.NewTextBlockObject("plain_text", "Your Feedback", false, false),
					slack.NewTextBlockObject("plain_text", "Enter your thoughts on this analysis", false, false),
					slack.NewPlainTextInputBlockElement(
						slack.NewTextBlockObject("plain_text", "Type your feedback here...", false, false),
						"feedback_input",
					),
				),
			},
		},
	}

	if _, err := b.api.OpenView(data.TriggerID, modal); err != nil {
		log.Printf("Error opening feedback modal: %v", err)
	}
}

func (b *Bot) handleViewSubmission(data slack.InteractionCallback) {
	var meta struct {
		ChannelID string `json:"channel_id"`
		MessageTS string `json:"message_ts"`
	}
	if err := json.Unmarshal([]byte(data.View.PrivateMetadata), &meta); err != nil {
		log.Printf("Error parsing modal metadata: %v", err)
		return
	}

	feedback := data.View.State.Values["feedback_block"]["feedback_input"].Value

	_, _, err := b.api.PostMessage(
		meta.ChannelID,
		slack.MsgOptionText(fmt.Sprintf("Feedback: %s", feedback), false),
		slack.MsgOptionTS(meta.MessageTS),
	)
	if err != nil {
		log.Printf("Error posting feedback reply: %v", err)
	}
}

func (b *Bot) PostAnalysis(result *models.AnalyzeResponse) (string, error) {
	blocks := []slack.Block{
		slack.NewHeaderBlock(
			slack.NewTextBlockObject("plain_text", "Analysis Result", false, false),
		),
		slack.NewDividerBlock(),
		slack.NewSectionBlock(
			slack.NewTextBlockObject("mrkdwn", fmt.Sprintf("*Summary*\n%s", result.Summary), false, false),
			nil, nil,
		),
		slack.NewDividerBlock(),
		slack.NewSectionBlock(
			slack.NewTextBlockObject("mrkdwn", fmt.Sprintf("*Description*\n%s", result.Description), false, false),
			nil, nil,
		),
		slack.NewDividerBlock(),
		slack.NewActionBlock(
			"actions_block",
			slack.NewButtonBlockElement(
				"open_feedback_modal",
				"feedback",
				slack.NewTextBlockObject("plain_text", "Add Feedback", false, false),
			),
		),
	}

	_, ts, err := b.api.PostMessage(
		b.cfg.SlackChannel,
		slack.MsgOptionBlocks(blocks...),
	)

	return ts, err
}
