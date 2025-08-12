package inner

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"
	
	"strings"
	"time"

	wmill "github.com/windmill-labs/windmill-go-client"
	"github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/api/bsky"
	"github.com/bluesky-social/indigo/lex/util"
	"github.com/bluesky-social/indigo/xrpc"
	"github.com/microcosm-cc/bluemonday"
	"github.com/mmcdole/gofeed"

	"net/http"
)

// Pin dependencies partially in go.mod with a comment starting with "//require":
//require rsc.io/quote v1.5.1

// the main must return (interface{}, error)

func main(x string, nested struct {

}) (interface{}, error) {
  bskyUser, _ := wmill.GetVariable("u/evanread98/bskyUsername")
  bskyPassword, _ := wmill.GetVariable("u/evanread98/bskyPassword")
  bskyURL, _ := wmill.GetVariable("u/evanread98/bskyURL")
	
  rssFeedURLs, err := getOPMLviaURL("https://raw.githubusercontent.com/alp1n3-dev/Application-Security-RSS-Feed/refs/heads/main/rss-feed.opml")
	if err != nil {
		fmt.Println("Error fetching OPML file:", err)
		//return
	}
	fmt.Println("Fetched OPML file...\n")

	postData, err := parseRSSFeeds(rssFeedURLs)
	if err != nil {
		fmt.Println("Error parsing RSS feeds:", err)
		//return
	}
	fmt.Println("Parsed RSS Feed URLs...\n")

	filteredPosts, err := filterPostData(postData)
	if err != nil {
		fmt.Println("Error filtering post data:", err)
		//return
	}//v, _ := wmill.GetVariable("u/evanread98/bskyPassword")
	fmt.Println("Filtered Post Data...\n")

	postToBSky(filteredPosts, bskyURL, bskyUser, bskyPassword)
	fmt.Println("Posted to Bluesky...\n")
  
  
  return x, nil
}


type Outline struct {
	Text     string    `xml:"text,attr"`
	Type     string    `xml:"type,attr"`
	XMLURL   string    `xml:"xmlUrl,attr"`
	HTMLURL  string    `xml:"htmlUrl,attr"`
	Title    string    `xml:"title,attr"`
	Outlines []Outline `xml:"outline"`
}

// Parse the RSS feed URLs from the OPML file.
type OPML struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Body    Body     `xml:"body"`
}

type Body struct {
	Outlines []Outline `xml:"outline"`
}



// Step 1: Fetch the OPML file from a URL (usually GitHub).
func getOPMLviaURL(url string) ([]string, error) {
	//targetURL := "https://raw.githubusercontent.com/alp1n3-dev/Application-Security-RSS-Feed/refs/heads/main/rss-feed.opml"

	// Fetch the OPML file from the URL.
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch OPML file: %w", err)
	}
	defer resp.Body.Close()

	var opml OPML
	if err := xml.NewDecoder(resp.Body).Decode(&opml); err != nil {
		return nil, fmt.Errorf("failed to parse OPML file: %w", err)
	}

	var rssFeedURLs []string

	// Print the list of extracted RSS feed URLs.
	for _, outline := range opml.Body.Outlines {
		for _, subOutline := range outline.Outlines {
			if subOutline.XMLURL != "" {
				//fmt.Println("Feed URL2:", subOutline.XMLURL)
				rssFeedURLs = append(rssFeedURLs, subOutline.XMLURL)
			}
		}
	}

	//fmt.Println(rssFeedURLs)

	return rssFeedURLs, nil
}

//return []string{}, nil
//}

// Step: Fetch then parse each RSS feed to extract articles.
func parseRSSFeeds(rssFeedURLs []string) (map[string]string, error) {
	p := bluemonday.NewPolicy()
	p.AllowRelativeURLs(true)
	p.AllowStandardURLs()

	// Initiate a map for BSky Posts
	bskyPosts := make(map[string]string)

	for _, feedURL := range rssFeedURLs {
		fp := gofeed.NewParser()
		feed, err := fp.ParseURL(feedURL)
		if err != nil {
			fmt.Printf("Error parsing feed %s: %v\n", feedURL, err)
			continue
		}
		//fmt.Printf("Feed Title: %s\n", feed.Title)
		//fmt.Printf("Feed Link: %s\n", feed.Link)
		//fmt.Printf("Feed Description: %s\n", feed.Description)

		// Print only articles from the last 24 hours.
		for _, item := range feed.Items {
			if item.PublishedParsed != nil && item.PublishedParsed.After(time.Now().Add(-24*time.Hour)) {
				//fmt.Printf("Article Title: %s\n", item.Title)
				//fmt.Printf("Article Link: %s\n", item.Link)
				//fmt.Printf("Article Published: %s\n", item.PublishedParsed)
				//fmt.Printf("Article Description: %s\n", item.Description)
				//fmt.Println("-----------------------------")
				bskyPosts[p.Sanitize(item.Title)] = p.Sanitize(item.Link)
			}

		}
	}
	//fmt.Println(bskyPosts)

	return bskyPosts, nil
}

func filterPostData(postData map[string]string) (map[string]string, error) {
	// Remove duplicates

	// Filtering by Title keywords further
	// If bounty is mentioned, but not bug, remove it:
	for title := range postData {
		if strings.Contains(strings.ToLower(title), "bounty") && !(strings.Contains(strings.ToLower(title), "bug bounty") || strings.Contains(strings.ToLower(title), "bug bounties")) {
			fmt.Println("Deleting title op1: ", title)
			delete(postData, title)
		}

		if strings.Contains(strings.ToLower(title), "bug") && !(strings.Contains(strings.ToLower(title), "bug bounty") || strings.Contains(strings.ToLower(title), "bug bounties")) {
			fmt.Println("Deleting title op2: ", title)
			delete(postData, title)
		}
	}

	fmt.Println(postData)

	return postData, nil
}

// Step: Format post content for Bluesky.
// BlueskyClient handles interactions with the Bluesky API using the official Indigo SDK
type BlueskyClient struct {
	Client   *xrpc.Client
	Username string
	Password string
	DID      string
}

func postToBSky(postData map[string]string, bskyURL, bskyUser, bskyPassword string) error {
	// Create the post format for each item.

	// Authenticate to BSky
	// Set envs
	// ex: export BSkyBaseURL=https://bsky.social

	// Retrieve username and password from environment variables using Go:
	//bURL := os.Getenv("BSkyBaseURL")   // e.g., "https://bsky.social", ex: https://calocybe.us-west.host.bsky.network
	//bUser := os.Getenv("BSkyUsername") // e.g., "your_username"
	//bPass := os.Getenv("BSkyPassword") // e.g., "your_password"

	if bskyUser == "" || bskyPassword == "" {
		log.Fatal("BLUESKY_USERNAME and BLUESKY_PASSWORD environment variables must be set")
	}

	//client := NewBlueskyClient(bURL, bUser, bPass)
	// Create Bluesky client
	blueskyClient := NewBlueskyClient(bskyURL, bskyUser, bskyPassword)
	fmt.Println(blueskyClient)

	if blueskyClient.Client.Auth.AccessJwt == "" {
		// Login to Bluesky
		if err := blueskyClient.Login(); err != nil {
			return fmt.Errorf("failed to login to Bluesky: %w", err)
		}
		fmt.Println("Logged in to Bluesky successfully")
	}

	// Post to BSky via the API.
	for title, link := range postData {
		postContent := fmt.Sprintf("🗞️ %s\n\n🔗 %s", title, link)
		if err := blueskyClient.CreatePost(postContent); err != nil {
			return fmt.Errorf("failed to create post: %w", err)
		}
		fmt.Printf("Posted to Bluesky: %s\n\n", postContent)
		// Add a sleep to avoid hitting rate limits
		time.Sleep(1 * time.Minute) // Adjust the sleep duration as needed
	}

	return nil
}

// Create a new Bluesky client using the Indigo SDK
func NewBlueskyClient(baseURL, username, password string) *BlueskyClient {
	client := &xrpc.Client{
		Host: baseURL,
		Auth: &xrpc.AuthInfo{}, // Initialize the Auth field
	}

	return &BlueskyClient{
		Client:   client,
		Username: username,
		Password: password,
	}
}

// Login to Bluesky using the Indigo SDK
func (c *BlueskyClient) Login() error {
	// Create session
	resp, err := atproto.ServerCreateSession(context.Background(), c.Client, &atproto.ServerCreateSession_Input{
		Identifier: c.Username,
		Password:   c.Password,
	})
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	// Set auth token and DID
	c.Client.Auth.AccessJwt = resp.AccessJwt
	c.Client.Auth.RefreshJwt = resp.RefreshJwt
	c.DID = resp.Did

	return nil
}

func (c *BlueskyClient) CreatePost(text string) error {
	if c.Client.Auth.AccessJwt == "" {
		return fmt.Errorf("not authenticated, call Login() first")
	}

	// Create the post record with proper timestamp format
	post := &bsky.FeedPost{
		Text:      text,
		CreatedAt: time.Now().Format(time.RFC3339),
		Langs:     []string{"en"},
	}

	// Detect and add facets for links
	facets := c.extractFacets(text)
	if len(facets) > 0 {
		post.Facets = facets
	}

	// Create the record
	_, err := atproto.RepoCreateRecord(context.Background(), c.Client, &atproto.RepoCreateRecord_Input{
		Repo:       c.DID,
		Collection: "app.bsky.feed.post",
		Record:     &util.LexiconTypeDecoder{Val: post},
	})

	if err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}

	return nil
}

func (c *BlueskyClient) extractFacets(text string) []*bsky.RichtextFacet {
	var facets []*bsky.RichtextFacet

	// Simple URL detection (this could be enhanced with a proper URL regex)
	words := strings.Fields(text)
	offset := 0

	for _, word := range words {
		if strings.HasPrefix(word, "http://") || strings.HasPrefix(word, "https://") {
			facet := &bsky.RichtextFacet{
				Index: &bsky.RichtextFacet_ByteSlice{
					ByteStart: int64(offset),
					ByteEnd:   int64(offset + len(word) + 1),
				},
				Features: []*bsky.RichtextFacet_Features_Elem{
					{
						RichtextFacet_Link: &bsky.RichtextFacet_Link{
							Uri: word,
						},
					},
				},
			}
			facets = append(facets, facet)
		}
		// Add 1 for the space after the word
		offset += len(word) + 1
	}

	return facets
}

