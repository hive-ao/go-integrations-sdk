// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"html"
	"net/url"
	"regexp"
	"strings"
)

// Rule is a rule with its description converted to plain text.
type Rule struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Severity    string   `json:"severity"`
	Type        string   `json:"type"`
	Language    string   `json:"language"`
	Description string   `json:"description"`
	HowToFix    string   `json:"howToFix,omitempty"`
	Impacts     []Impact `json:"impacts,omitempty"`
}

// GetRule returns a rule (GET api/rules/show). On Cloud the organization is added.
func (c *Client) GetRule(ctx context.Context, key string) (*Rule, error) {
	q := url.Values{"key": {key}}
	c.withOrg(q)
	var resp struct {
		Rule struct {
			Key         string   `json:"key"`
			Name        string   `json:"name"`
			Severity    string   `json:"severity"`
			Type        string   `json:"type"`
			Lang        string   `json:"lang"`
			LangName    string   `json:"langName"`
			HTMLDesc    string   `json:"htmlDesc"`
			Impacts     []Impact `json:"impacts"`
			Description []struct {
				Key     string `json:"key"`
				Content string `json:"content"`
			} `json:"descriptionSections"`
		} `json:"rule"`
	}
	if err := c.get(ctx, "/api/rules/show", q, &resp); err != nil {
		return nil, err
	}
	r := resp.Rule
	out := &Rule{
		Key: r.Key, Name: r.Name, Type: r.Type, Language: r.LangName, Impacts: r.Impacts,
		Severity: normalizeSeverity(r.Severity, r.Impacts),
	}
	if out.Language == "" {
		out.Language = r.Lang
	}
	var intro []string
	for _, s := range r.Description {
		switch s.Key {
		case "introduction", "root_cause":
			intro = append(intro, htmlToText(s.Content))
		case "how_to_fix":
			if out.HowToFix != "" {
				out.HowToFix += "\n\n"
			}
			out.HowToFix += htmlToText(s.Content)
		}
	}
	if len(intro) > 0 {
		out.Description = strings.TrimSpace(strings.Join(intro, "\n\n"))
	} else {
		out.Description = htmlToText(r.HTMLDesc)
	}
	return out, nil
}

var (
	reBreak = regexp.MustCompile(`(?i)<\s*(br\s*/?|/p|/div|/h[1-6]|/pre|/ul|/ol|/tr)\s*>`)
	reLi    = regexp.MustCompile(`(?i)<\s*li[^>]*>`)
	reTag   = regexp.MustCompile(`<[^>]*>`)
	reBlank = regexp.MustCompile(`\n{3,}`)
)

// htmlToText strips tags from SonarQube rule HTML, keeping paragraph and list structure.
func htmlToText(s string) string {
	s = reBreak.ReplaceAllString(s, "\n")
	s = reLi.ReplaceAllString(s, "\n- ")
	s = reTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = reBlank.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
