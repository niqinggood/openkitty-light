package channel

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tencent-connect/botgo"
	"github.com/tencent-connect/botgo/dto"
	qqmessage "github.com/tencent-connect/botgo/dto/message"
	"github.com/tencent-connect/botgo/event"
	"github.com/tencent-connect/botgo/openapi"
	"github.com/tencent-connect/botgo/token"
	"github.com/tencent-connect/botgo/websocket"
	"golang.org/x/oauth2"
)

// QQ keeps only text messages for C2C, groups, and guild channels.
type QQ struct {
	appID     string
	appSecret string
	handle    Handler
	api       openapi.OpenAPI
	tokens    oauth2.TokenSource
	root      context.Context
	seen      sync.Map
	sequence  atomic.Uint32
}

func NewQQ(appID, appSecret string, handle Handler) *QQ {
	return &QQ{appID: strings.TrimSpace(appID), appSecret: strings.TrimSpace(appSecret), handle: handle}
}

func (c *QQ) Name() string { return "qq" }

func (c *QQ) Start(ctx context.Context) error {
	if c.appID == "" || c.appSecret == "" {
		return fmt.Errorf("QQ_APP_ID and QQ_APP_SECRET are required")
	}
	if c.handle == nil {
		return fmt.Errorf("qq handler is nil")
	}
	c.root = ctx
	credentials := &token.QQBotCredentials{AppID: c.appID, AppSecret: c.appSecret}
	c.tokens = token.NewQQBotTokenSource(credentials)
	if err := token.StartRefreshAccessToken(ctx, c.tokens); err != nil {
		return fmt.Errorf("start token refresh: %w", err)
	}
	c.api = botgo.NewOpenAPI(c.appID, c.tokens).WithTimeout(10 * time.Second)
	info, err := c.api.WS(ctx, nil, "")
	if err != nil {
		return fmt.Errorf("get websocket gateway: %w", err)
	}
	intent := websocket.RegisterHandlers(c.c2cHandler(), c.groupHandler(), c.guildHandler())
	log.Printf("[qq] websocket connection starting")
	return botgo.NewSessionManager().Start(info, c.tokens, &intent)
}

func (c *QQ) c2cHandler() event.C2CMessageEventHandler {
	return func(_ *dto.WSPayload, data *dto.WSC2CMessageData) error {
		if data == nil || !c.first(data.ID) {
			return nil
		}
		text := strings.TrimSpace(data.Content)
		if text != "" {
			go c.respond(data.Author.ID, data.ID, "c2c", text)
		}
		return nil
	}
}

func (c *QQ) groupHandler() event.GroupATMessageEventHandler {
	return func(_ *dto.WSPayload, data *dto.WSGroupATMessageData) error {
		if data == nil || !c.first(data.ID) {
			return nil
		}
		text := strings.TrimSpace(qqmessage.ETLInput(data.Content))
		if text != "" {
			go c.respond(data.GroupID, data.ID, "group", text)
		}
		return nil
	}
}

func (c *QQ) guildHandler() event.ATMessageEventHandler {
	return func(_ *dto.WSPayload, data *dto.WSATMessageData) error {
		if data == nil || !c.first(data.ID) {
			return nil
		}
		text := strings.TrimSpace(qqmessage.ETLInput(data.Content))
		if text != "" {
			go c.respond(data.ChannelID, data.ID, "guild", text)
		}
		return nil
	}
}

func (c *QQ) respond(chatID, messageID, chatType, text string) {
	ctx, cancel := context.WithTimeout(c.root, 2*time.Minute)
	defer cancel()
	reply, err := c.handle(ctx, "qq:"+chatType+":"+chatID, text)
	if err != nil {
		reply = "处理失败：" + err.Error()
	}
	message := &dto.MessageToCreate{
		Content: reply,
		MsgID:   messageID,
		MsgSeq:  c.sequence.Add(1),
	}
	switch chatType {
	case "group":
		_, err = c.api.PostGroupMessage(ctx, chatID, message)
	case "c2c":
		_, err = c.api.PostC2CMessage(ctx, chatID, message)
	default:
		_, err = c.api.PostMessage(ctx, chatID, message)
	}
	if err != nil {
		log.Printf("[qq] send reply: %v", err)
	}
}

func (c *QQ) first(messageID string) bool {
	if strings.TrimSpace(messageID) == "" {
		return true
	}
	if _, loaded := c.seen.LoadOrStore(messageID, struct{}{}); loaded {
		return false
	}
	time.AfterFunc(10*time.Minute, func() { c.seen.Delete(messageID) })
	return true
}
