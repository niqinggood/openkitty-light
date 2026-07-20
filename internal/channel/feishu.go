package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"
)

// Feishu keeps only text receive/send over the official long connection.
type Feishu struct {
	appID     string
	appSecret string
	handle    Handler
	client    *lark.Client
	seen      sync.Map
	root      context.Context
}

func NewFeishu(appID, appSecret string, handle Handler) *Feishu {
	return &Feishu{appID: strings.TrimSpace(appID), appSecret: strings.TrimSpace(appSecret), handle: handle}
}

func (c *Feishu) Name() string { return "feishu" }

func (c *Feishu) Start(ctx context.Context) error {
	if c.appID == "" || c.appSecret == "" {
		return fmt.Errorf("FEISHU_APP_ID and FEISHU_APP_SECRET are required")
	}
	if c.handle == nil {
		return fmt.Errorf("feishu handler is nil")
	}
	c.root = ctx
	c.client = lark.NewClient(c.appID, c.appSecret)
	events := dispatcher.NewEventDispatcher("", "").OnP2MessageReceiveV1(
		func(_ context.Context, event *larkim.P2MessageReceiveV1) error {
			c.receive(event)
			return nil
		},
	)
	client := larkws.NewClient(
		c.appID,
		c.appSecret,
		larkws.WithEventHandler(events),
		larkws.WithLogLevel(larkcore.LogLevelInfo),
	)
	log.Printf("[feishu] long connection starting")
	return client.Start(ctx)
}

func (c *Feishu) receive(event *larkim.P2MessageReceiveV1) {
	if event == nil || event.Event == nil || event.Event.Message == nil {
		return
	}
	message := event.Event.Message
	if value(message.MessageType) != "text" || value(message.ChatId) == "" || value(message.Content) == "" {
		return
	}
	messageID := value(message.MessageId)
	if messageID != "" {
		if _, loaded := c.seen.LoadOrStore(messageID, struct{}{}); loaded {
			return
		}
		time.AfterFunc(10*time.Minute, func() { c.seen.Delete(messageID) })
	}

	var content struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(value(message.Content)), &content); err != nil {
		log.Printf("[feishu] parse message %s: %v", messageID, err)
		return
	}
	text := strings.TrimSpace(content.Text)
	chatID := value(message.ChatId)
	if text == "" {
		return
	}
	go c.respond(chatID, text)
}

func (c *Feishu) respond(chatID, text string) {
	ctx, cancel := context.WithTimeout(c.root, 2*time.Minute)
	defer cancel()
	reply, err := c.handle(ctx, "feishu:"+chatID, text)
	if err != nil {
		reply = "处理失败：" + err.Error()
	}
	if err := c.send(ctx, chatID, reply); err != nil {
		log.Printf("[feishu] send reply: %v", err)
	}
}

func (c *Feishu) send(ctx context.Context, chatID, text string) error {
	content, _ := json.Marshal(map[string]string{"text": text})
	response, err := c.client.Im.Message.Create(ctx,
		larkim.NewCreateMessageReqBuilder().
			ReceiveIdType(larkim.ReceiveIdTypeChatId).
			Body(larkim.NewCreateMessageReqBodyBuilder().
				MsgType(larkim.MsgTypeText).
				ReceiveId(chatID).
				Content(string(content)).
				Build()).
			Build(),
	)
	if err != nil {
		return err
	}
	if !response.Success() {
		return fmt.Errorf("code=%d message=%s", response.Code, response.Msg)
	}
	return nil
}

func value(pointer *string) string {
	if pointer == nil {
		return ""
	}
	return *pointer
}
