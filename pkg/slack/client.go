// @author Seok Kyun. Choi.
// @since 2026-08-23
package slack

import (
	"net/http"
	"time"

	"github.com/slack-go/slack"
)

// Client is a Slack client scoped to sending and reading messages — no
// Socket Mode / event subscription, and no message deletion.
type Client struct {
	api *slack.Client

	// Used by Call, which slack-go has no public equivalent for.
	token  string
	hc     *http.Client
	apiURL string // empty means defaultAPIURL
}

// NewClient builds a Slack client authenticated with a bot token
// ("xoxb-..."). An app token ("xapp-...") is not accepted — it is only
// needed for Socket Mode (receiving), which this package does not do.
func NewClient(botToken string, timeoutSeconds int) *Client {
	timeout := time.Duration(timeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	hc := &http.Client{Timeout: timeout}
	return &Client{
		api:   slack.New(botToken, slack.OptionHTTPClient(hc)),
		token: botToken,
		hc:    hc,
	}
}
