package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

const Version = "1.2.3"

// APIEndpoint is the Cubox save API endpoint (full URL including token).
var APIEndpoint string

var httpClient = &http.Client{Timeout: 60 * time.Second}

// apiEndpointFromFile loads the save URL from ~/.config/cubox/api or ~/.cubox_api (first non-empty, non-# line).
func apiEndpointFromFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	paths := []string{
		filepath.Join(home, ".config", "cubox", "api"),
		filepath.Join(home, ".cubox_api"),
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			return line
		}
	}
	return ""
}

// apiSaveBody matches Cubox Open API JSON: https://help.cubox.cc/save/api/
type apiSaveBody struct {
	Type        string   `json:"type"`
	Content     string   `json:"content"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Folder      string   `json:"folder,omitempty"`
}

// SaveResponse represents the API response
type SaveResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func parseCommaTags(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func saveToCubox(body apiSaveBody) (*SaveResponse, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, APIEndpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %s: %s", resp.Status, string(raw))
	}

	var saveResp SaveResponse
	if err := json.Unmarshal(raw, &saveResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %s", string(raw))
	}

	return &saveResp, nil
}

func importRSSFeed(rssURL string, defaultTags string, folder string, delay int, limit int) error {
	fp := gofeed.NewParser()
	feed, err := fp.ParseURL(rssURL)
	if err != nil {
		return fmt.Errorf("failed to parse RSS feed: %v", err)
	}

	items := feed.Items
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	fmt.Printf("Found %d items in feed: %s\n", len(feed.Items), feed.Title)
	if limit > 0 && limit < len(feed.Items) {
		fmt.Printf("Importing %d item(s) (-rss-limit %d; use 0 for all)\n", len(items), limit)
	}
	fmt.Println()

	successCount := 0
	failCount := 0
	total := len(items)

	for i, item := range items {
		itemURL := ""
		if item.Link != "" {
			itemURL = item.Link
		} else if len(item.Links) > 0 {
			itemURL = item.Links[0]
		}

		if itemURL == "" {
			fmt.Printf("[%d/%d] Skipped: %s (no URL found)\n", i+1, total, item.Title)
			failCount++
			continue
		}

		title := item.Title
		description := ""
		if item.Description != "" {
			description = item.Description
		} else if item.Content != "" {
			// Truncate content if it's too long
			if len(item.Content) > 500 {
				description = item.Content[:500] + "..."
			} else {
				description = item.Content
			}
		}

		// Combine user-provided tags with feed categories
		tags := parseCommaTags(defaultTags)
		for _, cat := range item.Categories {
			cat = strings.TrimSpace(cat)
			if cat != "" {
				tags = append(tags, cat)
			}
		}

		req := apiSaveBody{
			Type:        "url",
			Content:     itemURL,
			Title:       title,
			Description: description,
			Tags:        tags,
			Folder:      folder,
		}

		resp, err := saveToCubox(req)
		if err != nil {
			fmt.Printf("[%d/%d] Failed: %s - %v\n", i+1, total, title, err)
			failCount++
		} else if resp.Code != 0 && resp.Code != 200 {
			fmt.Printf("[%d/%d] Failed: %s - API error %d: %s\n", i+1, total, title, resp.Code, resp.Message)
			failCount++
		} else {
			fmt.Printf("[%d/%d] Success: %s\n", i+1, total, title)
			successCount++
		}

		// Delay between requests (except after the last item)
		if delay > 0 && i < total-1 {
			time.Sleep(time.Duration(delay) * time.Second)
		}
	}

	fmt.Println()
	fmt.Printf("Import complete: %d succeeded, %d failed\n", successCount, failCount)
	return nil
}

func printHelp() {
	fmt.Printf("Cubox CLI v%s\n", Version)
	fmt.Println("Usage:")
	fmt.Println("  Save a URL:        cubox [options] <url>")
	fmt.Println("  Save a memo:       cubox -memo [options] <text>")
	fmt.Println("  Import RSS feed:   cubox -rss [options] <feed-url>")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -memo                Save plain-text memo (content is first arg)")
	fmt.Println("  -title string        Title (URL or memo mode)")
	fmt.Println("  -desc string         Description (URL mode only)")
	fmt.Println("  -tags string         Comma-separated tags")
	fmt.Println("  -folder string       Target folder name (optional)")
	fmt.Println("  -rss                 RSS import mode (first arg is feed URL)")
	fmt.Println("  -rss-limit int       RSS mode: import at most N items (0 = all)")
	fmt.Println("  -delay int           Delay between RSS imports in seconds (default 1)")
	fmt.Println("  -api string          Full Cubox save URL (or CUBOX_API env / ~/.config/cubox/api)")
	fmt.Println("  -version             Show version")
	fmt.Println("  -help                Show this help message")
	fmt.Println()
	fmt.Println("API uses JSON POST as documented at https://help.cubox.cc/save/api/")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  cubox https://example.com -title \"Example Site\" -tags \"blog, example\"")
	fmt.Println("  cubox -memo \"Quick note\" -tags \"idea\"")
	fmt.Println("  cubox -rss -tags \"rss, blog\" https://example.com/feed.xml")
	fmt.Println("  cubox -rss -rss-limit 5 -tags \"blog\" https://stephango.com/feed.xml")
}

func main() {
	APIEndpoint = strings.TrimSpace(os.Getenv("CUBOX_API"))
	if APIEndpoint == "" {
		APIEndpoint = apiEndpointFromFile()
	}

	// Parse flags
	memoFlag := flag.Bool("memo", false, "Save as memo (plain text content)")
	titleFlag := flag.String("title", "", "Title of the bookmark")
	descFlag := flag.String("desc", "", "Description of the bookmark")
	tagsFlag := flag.String("tags", "", "Comma-separated tags")
	folderFlag := flag.String("folder", "", "Target folder name")
	apiFlag := flag.String("api", "", "Cubox API endpoint")
	rssFlag := flag.Bool("rss", false, "RSS import mode")
	rssLimitFlag := flag.Int("rss-limit", 0, "RSS mode: max items to import (0 = all)")
	delayFlag := flag.Int("delay", 1, "Delay between imports in seconds")
	versionFlag := flag.Bool("version", false, "Show version")
	helpFlag := flag.Bool("help", false, "Show help message")

	flag.Parse()

	// Override API endpoint if provided as flag
	if *apiFlag != "" {
		APIEndpoint = *apiFlag
	}

	// Handle flags
	if *versionFlag {
		fmt.Printf("Cubox CLI v%s\n", Version)
		os.Exit(0)
	}

	if *helpFlag || flag.NArg() == 0 && APIEndpoint == "" {
		printHelp()
		os.Exit(0)
	}

	// Check if API endpoint is configured
	if APIEndpoint == "" {
		fmt.Println("Error: API endpoint not configured.")
		fmt.Println("  1) mkdir -p ~/.config/cubox && echo 'https://cubox.pro/c/api/save/<token>' > ~/.config/cubox/api")
		fmt.Println("  2) Or add to ~/.zshrc:  export CUBOX_API='…'  then:  source ~/.zshrc")
		fmt.Println("  3) Or once:  cubox -api \"https://…\" -memo \"…\"")
		fmt.Println("  See https://help.cubox.cc/save/api/")
		fmt.Println()
		printHelp()
		os.Exit(1)
	}

	// Get URL from arguments
	url := strings.TrimSpace(flag.Arg(0))
	if url == "" {
		fmt.Println("Error: missing URL, memo text, or feed URL (required positional argument).")
		fmt.Println("  Save memo:  cubox -memo \"your text\" -tags \"a,b\"")
		fmt.Println("  With -api:  cubox -api \"$CUBOX_API\" -memo \"your text\"   (-api does not replace this argument)")
		fmt.Println()
		printHelp()
		os.Exit(1)
	}

	// RSS import mode
	if *rssFlag {
		err := importRSSFeed(url, *tagsFlag, *folderFlag, *delayFlag, *rssLimitFlag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	tags := parseCommaTags(*tagsFlag)
	var body apiSaveBody
	if *memoFlag {
		body = apiSaveBody{
			Type:        "memo",
			Content:     url,
			Title:       *titleFlag,
			Description: *descFlag,
			Tags:        tags,
			Folder:      *folderFlag,
		}
	} else {
		body = apiSaveBody{
			Type:        "url",
			Content:     url,
			Title:       *titleFlag,
			Description: *descFlag,
			Tags:        tags,
			Folder:      *folderFlag,
		}
	}

	resp, err := saveToCubox(body)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if resp.Code != 0 && resp.Code != 200 {
		fmt.Printf("Error: API returned code %d - %s\n", resp.Code, resp.Message)
		os.Exit(1)
	}

	fmt.Println("Success! Content saved to Cubox.")
}
