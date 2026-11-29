package site

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// maxFeedEntries is the number of newest posts the Atom feed carries.
const maxFeedEntries = 20

// feedEpoch is the feed's updated time when there are no posts; a fixed value
// keeps builds reproducible.
var feedEpoch = time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)

type post struct {
	Slug, Title, Description, Author string
	Date                             time.Time
	src                              []byte
}

func (p post) dateText() string { return p.Date.Format("2 January 2006") }
func (p post) dateISO() string  { return p.Date.Format("2006-01-02") }

func (p post) timeTag() string {
	return `<time datetime="` + p.dateISO() + `">` + p.dateText() + `</time>`
}

// loadPosts reads content/blog/*.md, skips drafts and returns the posts newest first.
func (b *builder) loadPosts() ([]post, error) {
	files, err := filepath.Glob(filepath.Join(b.opt.ContentDir, "blog", "*.md"))
	if err != nil {
		return nil, err
	}
	var posts []post
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		fm, body := splitFrontMatter(src)
		if fm["draft"] == "true" {
			continue
		}
		if fm["title"] == "" {
			return nil, fmt.Errorf("%s: blog post needs a title in its front matter", f)
		}
		date, err := time.Parse("2006-01-02", fm["date"])
		if err != nil {
			return nil, fmt.Errorf("%s: blog post needs a date in its front matter, written YYYY-MM-DD (got %q)", f, fm["date"])
		}
		posts = append(posts, post{
			Slug: strings.TrimSuffix(filepath.Base(f), ".md"), Title: fm["title"],
			Description: fm["description"], Author: fm["author"], Date: date, src: body,
		})
	}
	sort.Slice(posts, func(i, j int) bool {
		if !posts[i].Date.Equal(posts[j].Date) {
			return posts[i].Date.After(posts[j].Date)
		}
		return posts[i].Slug < posts[j].Slug
	})
	return posts, nil
}

func (b *builder) blogPages() error {
	posts, err := b.loadPosts()
	if err != nil {
		return err
	}
	for _, p := range posts {
		slug := "blog/" + p.Slug + "/"
		body, _, hasH1, err := renderMarkdown(p.src, siteLinks(rootFor(slug)))
		if err != nil {
			return fmt.Errorf("blog/%s.md: %w", p.Slug, err)
		}
		byline := `<p class="byline">` + p.timeTag()
		if p.Author != "" {
			byline += " by " + template.HTMLEscapeString(p.Author)
		}
		byline += "</p>\n"
		if i := strings.Index(body, "</h1>"); hasH1 && i >= 0 {
			i += len("</h1>")
			body = body[:i] + "\n" + byline + body[i:]
		} else {
			body = "<h1>" + template.HTMLEscapeString(p.Title) + "</h1>\n" + byline + body
		}
		body += `<p class="blog-back"><a href="../">All blog posts</a></p>` + "\n"
		if err := b.write(slug, Page{Title: p.Title, Description: p.Description, Nav: "blog", Body: template.HTML(body)}); err != nil {
			return err
		}
	}

	var sb strings.Builder
	sb.WriteString("<h1>Blog</h1>\n")
	if len(posts) == 0 {
		sb.WriteString("<p>No posts yet.</p>\n")
	} else {
		sb.WriteString(`<ul class="post-list">` + "\n")
		for _, p := range posts {
			sb.WriteString(`<li><a href="` + template.HTMLEscapeString(p.Slug) + `/">` + template.HTMLEscapeString(p.Title) + `</a>`)
			sb.WriteString(`<p class="byline">` + p.timeTag() + `</p>`)
			if p.Description != "" {
				sb.WriteString(`<p>` + template.HTMLEscapeString(p.Description) + `</p>`)
			}
			sb.WriteString("</li>\n")
		}
		sb.WriteString("</ul>\n")
	}
	sb.WriteString(`<p><a href="feed.xml">Atom feed</a></p>` + "\n")
	if err := b.write("blog/", Page{Title: "Blog", Description: "News and notes about Radio 2.0.", Nav: "blog", Body: template.HTML(sb.String())}); err != nil {
		return err
	}
	return b.writeFeed(posts)
}

type atomLink struct {
	Rel  string `xml:"rel,attr,omitempty"`
	Href string `xml:"href,attr"`
}

type atomText struct {
	Type string `xml:"type,attr,omitempty"`
	Text string `xml:",chardata"`
}

type atomName struct {
	Name string `xml:"name"`
}

type atomEntry struct {
	ID        string    `xml:"id"`
	Title     string    `xml:"title"`
	Link      atomLink  `xml:"link"`
	Published string    `xml:"published"`
	Updated   string    `xml:"updated"`
	Author    *atomName `xml:"author"`
	Summary   string    `xml:"summary,omitempty"`
	Content   atomText  `xml:"content"`
}

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Links   []atomLink  `xml:"link"`
	Updated string      `xml:"updated"`
	Entries []atomEntry `xml:"entry"`
}

func (b *builder) writeFeed(posts []post) error {
	base := strings.TrimRight(b.opt.BaseURL, "/")
	if base == "" {
		base = DefaultBaseURL
	}
	updated := feedEpoch
	if len(posts) > 0 {
		updated = posts[0].Date
	}
	const stamp = "2006-01-02T15:04:05Z"
	feed := atomFeed{
		ID:    base + "/blog/",
		Title: "Radio 2.0 blog",
		Links: []atomLink{
			{Rel: "self", Href: base + "/blog/feed.xml"},
			{Rel: "alternate", Href: base + "/blog/"},
		},
		Updated: updated.Format(stamp),
	}
	for i, p := range posts {
		if i >= maxFeedEntries {
			break
		}
		body, _, _, err := renderMarkdown(p.src, siteLinks(base+"/"))
		if err != nil {
			return err
		}
		u := base + "/blog/" + p.Slug + "/"
		e := atomEntry{
			ID: u, Title: p.Title, Link: atomLink{Rel: "alternate", Href: u},
			Published: p.Date.Format(stamp), Updated: p.Date.Format(stamp),
			Summary: p.Description, Content: atomText{Type: "html", Text: body},
		}
		if p.Author != "" {
			e.Author = &atomName{Name: p.Author}
		}
		feed.Entries = append(feed.Entries, e)
	}
	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return err
	}
	data := append([]byte(xml.Header), out...)
	return os.WriteFile(filepath.Join(b.opt.OutDir, "blog", "feed.xml"), append(data, '\n'), 0o644)
}
