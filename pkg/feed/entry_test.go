// Copyright VirtualTam 2022, 2026
// SPDX-License-Identifier: MIT

package feed

import (
	"encoding/xml"
	"errors"
	"testing"
	"time"

	"github.com/jaswdr/faker/v2"
	"github.com/mmcdole/gofeed"
	"github.com/segmentio/ksuid"

	"github.com/virtualtam/sparklemuffin/internal/test/assert"
)

func TestEntryNormalize(t *testing.T) {
	t.Run("Remove HTML tags from content and description", func(t *testing.T) {
		cases := []struct {
			tname           string
			description     string
			content         string
			wantDescription string
			wantContent     string
		}{
			{
				tname: "empty content and description",
			},
			{
				tname:           "plain text content and description",
				description:     "A short description",
				content:         "Some plain text content",
				wantDescription: "A short description",
				wantContent:     "Some plain text content",
			},
			{
				tname:           "HTML content and description",
				description:     `A <strong>short</strong> description with <a href="https://example.com">link</a>`,
				content:         `<p>Some <em>formatted</em> content with a <a href="https://example.com">link</a></p>`,
				wantDescription: "A short description with link",
				wantContent:     "Some formatted content with a link",
			},
			{
				tname:       "multiline HTML content",
				description: "<p>Description</p>",
				content: `<article>
	<h1>Title</h1>
	<p>First paragraph</p>
	<p>Second paragraph</p>
	<ul>
		<li>Item 1</li>
		<li>Item 2</li>
	</ul>
</article>`,
				wantDescription: "Description",
				wantContent:     "Title\n\n First paragraph\n\n Second paragraph\n\n \n - Item 1 \n - Item 2",
			},
			{
				tname:           "invalid HTML",
				description:     "<p>Unclosed paragraph",
				content:         "<div>Unclosed div",
				wantDescription: "Unclosed paragraph",
				wantContent:     "Unclosed div",
			},
		}

		for _, tc := range cases {
			t.Run(tc.tname, func(t *testing.T) {
				e := Entry{
					description: tc.description,
					content:     tc.content,
				}

				e.Normalize()

				if e.description != tc.wantDescription {
					t.Errorf("want %q, got %q", tc.wantDescription, e.description)
				}

				if e.content != tc.wantContent {
					t.Errorf("want %q, got %q", tc.wantContent, e.content)
				}
			})
		}
	})

	t.Run("Replace zero values for PublishedAt and UpdatedAt", func(t *testing.T) {
		now := time.Now()
		lastMonth := now.AddDate(0, -1, 0)
		tomorrow := now.AddDate(0, 0, 1)

		cases := []struct {
			tname           string
			publishedAt     time.Time
			updatedAt       time.Time
			wantPublishedAt time.Time
			wantUpdatedAt   time.Time
		}{
			{
				tname:           "replace zero values",
				wantPublishedAt: now,
				wantUpdatedAt:   now,
			},
			{
				tname:           "replace zero value for PublishedAt",
				updatedAt:       tomorrow,
				wantPublishedAt: now,
				wantUpdatedAt:   tomorrow,
			},
			{
				tname:           "replace zero value for UpdatedAt",
				publishedAt:     lastMonth,
				wantPublishedAt: lastMonth,
				wantUpdatedAt:   lastMonth,
			},
		}

		for _, tc := range cases {
			t.Run(tc.tname, func(t *testing.T) {
				e := Entry{
					PublishedAt: tc.publishedAt,
					UpdatedAt:   tc.updatedAt,
				}
				e.Normalize()

				assert.TimeAlmostEquals(t, "PublishedAt", e.PublishedAt, tc.wantPublishedAt, assert.TimeComparisonDelta)
				assert.TimeAlmostEquals(t, "UpdatedAt", e.UpdatedAt, tc.wantUpdatedAt, assert.TimeComparisonDelta)
			})
		}
	})
}

func TestEntrySummarize(t *testing.T) {
	cases := []struct {
		tname       string
		description string
		content     string
		want        string
	}{
		{
			tname: "empty content and description",
		},
		{
			tname:       "short content",
			description: "A description",
			content:     "A very short content that should be kept as is",
			want:        "A very short content that should be kept as is",
		},
		{
			tname: "long content",
			content: `Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do
eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad
minim veniam, quis nostrud exercitation ullamco laboris nisi ut
aliquip ex ea commodo consequat. Duis aute irure dolor in
reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla
pariatur. Excepteur sint occaecat cupidatat non proident, sunt in
culpa qui officia deserunt mollit anim id est laborum.`,
			want: "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui…",
		},
		{
			tname:       "fallback to description when no content",
			description: "A short description that should be used as summary",
			want:        "A short description that should be used as summary",
		},
		{
			tname: "long description fallback",
			description: `Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do
eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad
minim veniam, quis nostrud exercitation ullamco laboris nisi ut
aliquip ex ea commodo consequat. Duis aute irure dolor in
reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla
pariatur. Excepteur sint occaecat cupidatat non proident, sunt in
culpa qui officia deserunt mollit anim id est laborum.`,
			want: "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui…",
		},
	}

	for _, tc := range cases {
		t.Run(tc.tname, func(t *testing.T) {
			e := Entry{
				description: tc.description,
				content:     tc.content,
			}

			e.Normalize()
			e.summarize()

			if got := e.Summary; got != tc.want {
				t.Errorf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestEntryValidateForAddition(t *testing.T) {
	now := time.Now().UTC()
	fake := faker.New()
	feedUUID := fake.UUID().V4()

	cases := []struct {
		tname   string
		entry   Entry
		wantErr error
	}{
		// error cases
		{
			tname: "empty URL",
			entry: Entry{
				URL: "",
			},
			wantErr: ErrEntryURLRequired,
		},
		{
			tname: "invalid URL (no scheme)",
			entry: Entry{
				URL: "invalid",
			},
			wantErr: ErrEntryURLNoScheme,
		},
		{
			tname: "invalid URL (unsupported scheme)",
			entry: Entry{
				URL: "ftp://example.com",
			},
			wantErr: ErrEntryURLUnsupportedScheme,
		},
		{
			tname: "invalid URL (no host)",
			entry: Entry{
				URL: "https://",
			},
			wantErr: ErrEntryURLNoHost,
		},
		{
			tname: "empty title",
			entry: Entry{
				URL:   "https://example.com",
				Title: "",
			},
			wantErr: ErrEntryTitleRequired,
		},
		{
			tname: "publication date has a zero value",
			entry: Entry{
				UID:         ksuid.New().String(),
				FeedUUID:    feedUUID,
				URL:         "https://example.com",
				Title:       "Example Post",
				PublishedAt: time.Time{},
			},
			wantErr: ErrEntryPublishedAtIsZero,
		},
		{
			tname: "publication date in the future",
			entry: Entry{
				UID:         ksuid.New().String(),
				FeedUUID:    feedUUID,
				URL:         "https://example.com",
				Title:       "Example Post",
				PublishedAt: now.Add(7 * 24 * time.Hour).UTC(),
			},
			wantErr: ErrEntryPublishedAtInTheFuture,
		},
		{
			tname: "update date has a zero value",
			entry: Entry{
				UID:         ksuid.New().String(),
				FeedUUID:    feedUUID,
				URL:         "https://example.com",
				Title:       "Example Post",
				PublishedAt: now,
			},
			wantErr: ErrEntryUpdatedAtIsZero,
		},
		{
			tname: "update date in the future",
			entry: Entry{
				UID:         ksuid.New().String(),
				FeedUUID:    feedUUID,
				URL:         "https://example.com",
				Title:       "Example Post",
				PublishedAt: now,
				UpdatedAt:   now.Add(7 * 24 * time.Hour).UTC(),
			},
			wantErr: ErrEntryUpdatedAtInTheFuture,
		},
	}

	for _, tc := range cases {
		t.Run(tc.tname, func(t *testing.T) {
			err := tc.entry.ValidateForAddition(now)

			if err == nil {
				t.Fatalf("want error %q, got nil", tc.wantErr)
			}

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("want error %q, got %q", tc.wantErr, err)
			}
		})
	}
}

func TestNewEntryFromItem(t *testing.T) {
	now := time.Now().UTC()
	fake := faker.New()
	feedUUID := fake.UUID().V4()

	const defaultFeedURL = "https://example.com/"

	cases := []struct {
		name        string
		feedURL     string
		item        *gofeed.Item
		wantContent string
		wantDesc    string
		wantURL     string
	}{
		{
			name: "item with content and description",
			item: &gofeed.Item{
				Title:       "Test Title",
				Link:        "https://example.com/post",
				Content:     "<p>Full content</p>",
				Description: "<p>Short description</p>",
			},
			wantContent: "Full content",
			wantDesc:    "Short description",
			wantURL:     "https://example.com/post",
		},
		{
			name: "item with description only",
			item: &gofeed.Item{
				Title:       "Test Title",
				Link:        "https://example.com/post",
				Description: "<p>Short description</p>",
			},
			wantDesc: "Short description",
			wantURL:  "https://example.com/post",
		},
		{
			name: "item with content only",
			item: &gofeed.Item{
				Title:   "Test Title",
				Link:    "https://example.com/post",
				Content: "<p>Full content</p>",
			},
			wantContent: "Full content",
			wantURL:     "https://example.com/post",
		},
		{
			name: "item with a relative URL is resolved against the feed URL",
			item: &gofeed.Item{
				Title: "Test Title",
				Link:  "/2026/05/04/im-sunny",
			},
			wantURL: "https://example.com/2026/05/04/im-sunny",
		},
		{
			name: "item with a protocol-relative URL is resolved against the feed URL scheme",
			item: &gofeed.Item{
				Title: "Test Title",
				Link:  "//other.example.com/post",
			},
			wantURL: "https://other.example.com/post",
		},
		{
			name:    "item with a relative URL and an unparsable feed URL is left unresolved",
			feedURL: "://bad-url",
			item: &gofeed.Item{
				Title: "Test Title",
				Link:  "/2026/05/04/im-sunny",
			},
			wantURL: "/2026/05/04/im-sunny",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			feedURL := tt.feedURL
			if feedURL == "" {
				feedURL = defaultFeedURL
			}

			entry := NewEntryFromItem(feedUUID, feedURL, now, tt.item)

			if entry.content != tt.wantContent {
				t.Errorf("want %q, got %q", tt.wantContent, entry.content)
			}

			if entry.description != tt.wantDesc {
				t.Errorf("want %q, got %q", tt.wantDesc, entry.description)
			}

			if entry.FeedUUID != feedUUID {
				t.Errorf("want %q, got %q", feedUUID, entry.FeedUUID)
			}

			if entry.Title != tt.item.Title {
				t.Errorf("want %q, got %q", tt.item.Title, entry.Title)
			}

			if entry.URL != tt.wantURL {
				t.Errorf("want %q, got %q", tt.wantURL, entry.URL)
			}
		})
	}
}

func TestNewEntryFromFetchedItem(t *testing.T) {
	const feedURL = "https://example.org/feed.xml"
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		name                string
		content             string
		wantFeedTitle       string
		wantFeedDescription string
		wantURL             string
		wantTitle           string
		wantDescription     string
		wantContent         string
		wantPublishedAt     time.Time
		wantUpdatedAt       time.Time
		wantErr             error
	}{
		// Nominal cases
		{
			name: "RSS item with content:encoded and an RFC 822 date with a named zone",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
  <channel>
    <title>RSS Feed</title>
    <description>RSS feed description</description>
    <item>
      <title>RSS Item</title>
      <link>https://example.org/rss-item</link>
      <description>&lt;p&gt;Short description&lt;/p&gt;</description>
      <content:encoded><![CDATA[<p>Full content</p>]]></content:encoded>
      <pubDate>Mon, 02 Jan 2006 15:04:05 EST</pubDate>
    </item>
  </channel>
</rss>`,
			wantFeedTitle:       "RSS Feed",
			wantFeedDescription: "RSS feed description",
			wantURL:             "https://example.org/rss-item",
			wantTitle:           "RSS Item",
			wantDescription:     "Short description",
			wantContent:         "Full content",
			wantPublishedAt:     time.Date(2006, time.January, 2, 20, 4, 5, 0, time.UTC),
			wantUpdatedAt:       time.Date(2006, time.January, 2, 20, 4, 5, 0, time.UTC),
		},
		{
			name: "Atom entry with summary only and RFC 3339 dates",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Atom Feed</title>
  <subtitle>Atom feed subtitle</subtitle>
  <entry>
    <title>Atom Entry</title>
    <id>urn:uuid:00000000-0000-0000-0000-000000000001</id>
    <link href="https://example.org/atom-entry"/>
    <summary>Entry summary</summary>
    <published>2025-01-02T03:04:05+02:00</published>
    <updated>2025-01-03T03:04:05+02:00</updated>
  </entry>
</feed>`,
			wantFeedTitle:       "Atom Feed",
			wantFeedDescription: "Atom feed subtitle",
			wantURL:             "https://example.org/atom-entry",
			wantTitle:           "Atom Entry",
			wantDescription:     "Entry summary",
			wantPublishedAt:     time.Date(2025, time.January, 2, 1, 4, 5, 0, time.UTC),
			wantUpdatedAt:       time.Date(2025, time.January, 3, 1, 4, 5, 0, time.UTC),
		},

		// Edge cases
		{
			name: "Atom entry with several links",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Atom Feed</title>
  <entry>
    <title>Atom Entry</title>
    <id>urn:uuid:00000000-0000-0000-0000-000000000002</id>
    <link rel="related" href="https://example.org/related"/>
    <link rel="alternate" href="https://example.org/alternate"/>
    <link rel="self" href="https://example.org/self"/>
    <updated>2025-01-03T03:04:05Z</updated>
  </entry>
</feed>`,
			wantFeedTitle:   "Atom Feed",
			wantURL:         "https://example.org/alternate",
			wantTitle:       "Atom Entry",
			wantPublishedAt: time.Date(2025, time.January, 3, 3, 4, 5, 0, time.UTC),
			wantUpdatedAt:   time.Date(2025, time.January, 3, 3, 4, 5, 0, time.UTC),
		},
		{
			name: "Atom entry with a relative link and xml:base",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xml:base="https://example.org/blog/">
  <title>Atom Feed</title>
  <entry>
    <title>Atom Entry</title>
    <id>urn:uuid:00000000-0000-0000-0000-000000000003</id>
    <link href="posts/1"/>
    <updated>2025-01-03T03:04:05Z</updated>
  </entry>
</feed>`,
			wantFeedTitle:   "Atom Feed",
			wantURL:         "https://example.org/blog/posts/1",
			wantTitle:       "Atom Entry",
			wantPublishedAt: time.Date(2025, time.January, 3, 3, 4, 5, 0, time.UTC),
			wantUpdatedAt:   time.Date(2025, time.January, 3, 3, 4, 5, 0, time.UTC),
		},
		{
			name: "RSS feed encoded in ISO-8859-1",
			content: "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n" +
				"<rss version=\"2.0\"><channel><title>Caf\xe9</title>" +
				"<item><title>Cr\xe8me br\xfbl\xe9e</title><link>https://example.org/creme</link></item>" +
				"</channel></rss>",
			wantFeedTitle:   "Café",
			wantURL:         "https://example.org/creme",
			wantTitle:       "Crème brûlée",
			wantPublishedAt: now,
			wantUpdatedAt:   now,
		},
		{
			name: "RSS date in the IST zone",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>RSS Feed</title>
<item><title>RSS Item</title><link>https://example.org/ist</link><pubDate>Mon, 02 Jan 2006 15:04:05 IST</pubDate></item>
</channel></rss>`,
			wantFeedTitle:   "RSS Feed",
			wantURL:         "https://example.org/ist",
			wantTitle:       "RSS Item",
			wantPublishedAt: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
			wantUpdatedAt:   time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
		},
		{
			name: "RSS date in the MET zone",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>RSS Feed</title>
<item><title>RSS Item</title><link>https://example.org/met</link><pubDate>Mon, 02 Jan 2006 15:04:05 MET</pubDate></item>
</channel></rss>`,
			wantFeedTitle:   "RSS Feed",
			wantURL:         "https://example.org/met",
			wantTitle:       "RSS Item",
			wantPublishedAt: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
			wantUpdatedAt:   time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
		},
		{
			name: "RSS date without seconds",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>RSS Feed</title>
<item><title>RSS Item</title><link>https://example.org/no-seconds</link><pubDate>Mon, 02 Jan 2006 15:04 +0100</pubDate></item>
</channel></rss>`,
			wantFeedTitle:   "RSS Feed",
			wantURL:         "https://example.org/no-seconds",
			wantTitle:       "RSS Item",
			wantPublishedAt: time.Date(2006, time.January, 2, 14, 4, 0, 0, time.UTC),
			wantUpdatedAt:   time.Date(2006, time.January, 2, 14, 4, 0, 0, time.UTC),
		},

		// Error cases
		{
			name: "RSS description with an illegal character reference",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>RSS Feed</title>
<item><title>RSS Item</title><link>https://example.org/illegal</link><description>Hello&#x08;World</description></item>
</channel></rss>`,
			wantErr: &xml.SyntaxError{Msg: "illegal character code U+0008", Line: 3},
		},
		{
			name: "RSS item with an unparseable date",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>RSS Feed</title>
<item><title>RSS Item</title><link>https://example.org/bad-date</link><pubDate>not a date</pubDate></item>
</channel></rss>`,
			wantFeedTitle:   "RSS Feed",
			wantURL:         "https://example.org/bad-date",
			wantTitle:       "RSS Item",
			wantPublishedAt: now,
			wantUpdatedAt:   now,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsedFeed, err := gofeed.NewParser().ParseString(tc.content)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("want error %q, got nil", tc.wantErr)
				}
				if err.Error() != tc.wantErr.Error() {
					t.Errorf("want error %q, got %q", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("want no error, got %q", err)
			}

			if parsedFeed.Title != tc.wantFeedTitle {
				t.Errorf("want feed title %q, got %q", tc.wantFeedTitle, parsedFeed.Title)
			}

			if parsedFeed.Description != tc.wantFeedDescription {
				t.Errorf("want feed description %q, got %q", tc.wantFeedDescription, parsedFeed.Description)
			}

			if len(parsedFeed.Items) != 1 {
				t.Fatalf("want 1 item, got %d", len(parsedFeed.Items))
			}

			entry := NewEntryFromItem("feed-uuid", feedURL, now, parsedFeed.Items[0])

			if entry.URL != tc.wantURL {
				t.Errorf("want URL %q, got %q", tc.wantURL, entry.URL)
			}

			if entry.Title != tc.wantTitle {
				t.Errorf("want title %q, got %q", tc.wantTitle, entry.Title)
			}

			if entry.description != tc.wantDescription {
				t.Errorf("want description %q, got %q", tc.wantDescription, entry.description)
			}

			if entry.content != tc.wantContent {
				t.Errorf("want content %q, got %q", tc.wantContent, entry.content)
			}

			if !entry.PublishedAt.Equal(tc.wantPublishedAt) {
				t.Errorf("want PublishedAt %s, got %s", tc.wantPublishedAt, entry.PublishedAt)
			}

			if !entry.UpdatedAt.Equal(tc.wantUpdatedAt) {
				t.Errorf("want UpdatedAt %s, got %s", tc.wantUpdatedAt, entry.UpdatedAt)
			}
		})
	}
}
