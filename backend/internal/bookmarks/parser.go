// Package bookmarks parses the Netscape bookmarks.html format that every
// major browser exports. Browsers emit deprecated, lenient markup, so
// parsing never fails on content: only a file without any <DL> list is
// rejected as not-a-bookmarks-file.
package bookmarks

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// ErrNoBookmarks reports a file that contains no bookmarks list at all.
var ErrNoBookmarks = errors.New("no bookmarks list found in file")

// Link is one bookmarks.html entry.
type Link struct {
	Title   string
	URL     string
	AddDate *time.Time // ADD_DATE as a UTC instant, nil when missing
}

// Node is a folder; Parse returns a virtual root Node that holds the
// top-level links and folders.
type Node struct {
	Title   string
	Folders []*Node
	Links   []*Link
}

// Parse reads a bookmarks.html document into a folder tree.
func Parse(r io.Reader) (*Node, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}

	list := firstElement(doc, "dl")
	if list == nil {
		return nil, ErrNoBookmarks
	}

	root := &Node{}
	parseListInto(root, list)
	return root, nil
}

// parseListInto walks the direct children of a <DL> list: in this format
// every <DT> holds either a link (<A>) or a folder title (<H3>), and a
// folder's contents live in the <DL> that follows it.
func parseListInto(node *Node, list *html.Node) {
	for child := list.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != html.ElementNode || child.Data != "dt" {
			continue
		}

		if title := firstElement(child, "h3"); title != nil {
			folder := &Node{Title: textOf(title)}

			// Most exporters put the contents next to the <DT>, some nest
			// the list inside it
			var inner *html.Node
			if sibling := nextElement(child); sibling != nil && sibling.Data == "dl" {
				inner = sibling
			} else {
				inner = firstElement(child, "dl")
			}
			if inner != nil {
				parseListInto(folder, inner)
			}

			node.Folders = append(node.Folders, folder)
			continue
		}

		if anchor := firstElement(child, "a"); anchor != nil {
			if url := strings.TrimSpace(attr(anchor, "href")); url != "" {
				node.Links = append(node.Links, &Link{
					Title:   textOf(anchor),
					URL:     url,
					AddDate: addDate(anchor),
				})
			}
		}
	}
}

// firstElement returns the first descendant element with the given tag, in
// document order.
func firstElement(n *html.Node, data string) *html.Node {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == data {
			return child
		}
		if found := firstElement(child, data); found != nil {
			return found
		}
	}
	return nil
}

// nextElement returns the next sibling element, skipping text and comments.
func nextElement(n *html.Node) *html.Node {
	for sibling := n.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == html.ElementNode {
			return sibling
		}
	}
	return nil
}

// textOf concatenates a node's text content, outer whitespace trimmed.
func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
}

// attr reads an html.Node attribute; html.Parse lowercases attribute names
// so HREF and ADD_DATE are looked up as href / add_date.
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// addDate reads ADD_DATE, unix seconds since the epoch. Missing or
// nonsensical values yield nil, where the import falls back to "now".
func addDate(n *html.Node) *time.Time {
	sec, err := strconv.ParseInt(attr(n, "add_date"), 10, 64)
	if err != nil || sec <= 0 {
		return nil
	}
	t := time.Unix(sec, 0).UTC()
	return &t
}
