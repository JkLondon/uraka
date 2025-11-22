package telegraph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// TelegraphClient handles communication with Telegraph API
type TelegraphClient struct {
	httpClient *http.Client
}

// NewTelegraphClient creates a new Telegraph client
func NewTelegraphClient() *TelegraphClient {
	return &TelegraphClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreatePageRequest represents Telegraph API createPage request
type CreatePageRequest struct {
	AccessToken   string `json:"access_token,omitempty"`
	Title         string `json:"title"`
	AuthorName    string `json:"author_name,omitempty"`
	AuthorURL     string `json:"author_url,omitempty"`
	Content       []Node `json:"content"`
	ReturnContent bool   `json:"return_content,omitempty"`
}

// Node represents Telegraph content node
type Node struct {
	Tag      string            `json:"tag,omitempty"`
	Attrs    map[string]string `json:"attrs,omitempty"`
	Children []Node            `json:"children,omitempty"`
	Text     string            `json:"-,omitempty"`
}

// CreatePageResponse represents Telegraph API response
type CreatePageResponse struct {
	OK     bool   `json:"ok"`
	Result *Page  `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Page represents a Telegraph page
type Page struct {
	Path        string `json:"path"`
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	AuthorName  string `json:"author_name"`
	AuthorURL   string `json:"author_url"`
	Views       int    `json:"views"`
	CanEdit     bool   `json:"can_edit"`
}

// CreatePage creates a new page on Telegraph
func (tc *TelegraphClient) CreatePage(title, content string) (string, error) {
	// Convert markdown-like content to HTML nodes
	nodes := tc.convertToNodes(content)

	reqBody := CreatePageRequest{
		Title:         title,
		AuthorName:    "Uraka Bot",
		Content:       nodes,
		ReturnContent: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := tc.httpClient.Post(
		"https://api.telegra.ph/createPage",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create page: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var pageResp CreatePageResponse
	if err := json.Unmarshal(body, &pageResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !pageResp.OK {
		return "", fmt.Errorf("telegraph API error: %s", pageResp.Error)
	}

	return pageResp.Result.URL, nil
}

// convertToNodes converts markdown content to Telegraph nodes
func (tc *TelegraphClient) convertToNodes(content string) []Node {
	lines := splitLines(content)
	var nodes []Node

	for _, line := range lines {
		line = trimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Check for headers (starts with #)
		if startsWith(line, "#") {
			level := countPrefix(line, '#')
			if level <= 6 && level > 0 {
				text := trimSpace(line[level:])
				if text != "" {
					nodes = append(nodes, Node{
						Tag:      fmt.Sprintf("h%d", level),
						Children: []Node{{Tag: "", Text: text}},
					})
				}
				continue
			}
		}

		// Check for horizontal rule
		if strings.HasPrefix(line, "─") || strings.HasPrefix(line, "-") {
			if len(line) > 10 {
				nodes = append(nodes, Node{
					Tag: "hr",
				})
				continue
			}
		}

		// Regular paragraph - split by emoji prefixes for formatting
		if startsWith(line, "📅") || startsWith(line, "⏰") {
			// Bold header with emoji
			nodes = append(nodes, Node{
				Tag: "p",
				Children: []Node{
					{Tag: "strong", Text: line},
				},
			})
		} else {
			// Regular paragraph
			nodes = append(nodes, Node{
				Tag:      "p",
				Children: []Node{{Tag: "", Text: line}},
			})
		}
	}

	return nodes
}

// Helper functions
func splitLines(s string) []string {
	var lines []string
	current := ""
	for _, char := range s {
		if char == '\n' {
			if current != "" {
				lines = append(lines, current)
				current = ""
			} else {
				lines = append(lines, "")
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func countPrefix(s string, char byte) int {
	count := 0
	for i := 0; i < len(s) && s[i] == char; i++ {
		count++
	}
	return count
}
