// Package slackclient wraps just the two Slack Web API calls this tool
// needs: posting a new message, and replying into an existing thread.
package slackclient

import "github.com/slack-go/slack"

// Poster is the subset of Slack behaviour the webhook handler needs. Defined
// as an interface so handler tests can use a fake instead of hitting Slack.
type Poster interface {
	// PostNew posts a new top-level message to channel and returns the
	// timestamp to thread future replies onto.
	PostNew(channel, text string) (threadTS string, err error)

	// PostReply posts text into the thread identified by threadTS.
	PostReply(channel, threadTS, text string) error
}

// Client is a Poster backed by the real Slack Web API.
type Client struct {
	api *slack.Client
}

// New returns a Client authenticated with botToken (xoxb-...).
func New(botToken string) *Client {
	return &Client{api: slack.New(botToken)}
}

// PostNew implements Poster.
func (c *Client) PostNew(channel, text string) (string, error) {
	_, ts, err := c.api.PostMessage(channel, slack.MsgOptionText(text, false))
	return ts, err
}

// PostReply implements Poster.
func (c *Client) PostReply(channel, threadTS, text string) error {
	_, _, err := c.api.PostMessage(
		channel,
		slack.MsgOptionText(text, false),
		slack.MsgOptionTS(threadTS),
	)
	return err
}
