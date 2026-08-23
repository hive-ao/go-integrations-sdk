// @author Seok Kyun. Choi.
// @since 2026-08-23
package slack

import "github.com/slack-go/slack"

// User is a Slack workspace member.
type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RealName string `json:"real_name,omitempty"`
	IsBot    bool   `json:"is_bot"`
	Deleted  bool   `json:"deleted"`
}

func newUser(u slack.User) User {
	return User{ID: u.ID, Name: u.Name, RealName: u.RealName, IsBot: u.IsBot, Deleted: u.Deleted}
}

// ListUsers lists every user in the workspace. Fully paginated internally
// by slack-go.
func (c *Client) ListUsers() ([]User, error) {
	users, err := c.api.GetUsers()
	if err != nil {
		return nil, &APIError{Op: "list users", Err: err}
	}

	result := make([]User, len(users))
	for i, u := range users {
		result[i] = newUser(u)
	}
	return result, nil
}

// GetUser fetches a single user by ID.
func (c *Client) GetUser(id string) (*User, error) {
	u, err := c.api.GetUserInfo(id)
	if err != nil {
		return nil, &APIError{Op: "get user", Err: err}
	}
	result := newUser(*u)
	return &result, nil
}
