package bookmarks

import (
	"time"
)

// Plan is the flattened import ready for storage: folders by unique name and
// links assigned to the folder they were nested in ("" = top-level, kept
// loose).
type Plan struct {
	FolderNames []string
	Links       []PlannedLink
}

// PlannedLink is one link with its target app folder name.
type PlannedLink struct {
	Title   string
	URL     string
	AddDate *time.Time
	Folder  string
}

// Flatten maps the tree onto the app's flat folder model: every distinct
// folder name becomes one app folder, nesting collapses onto the nearest
// ancestor and same-named branches merge. Depth-first walking keeps each
// folder's links ahead of its subfolders' and preserves document order per
// folder. Unnamed folders and empty titles degrade gracefully: their links
// land loose.
func Flatten(root *Node) *Plan {
	plan := &Plan{FolderNames: []string{}, Links: []PlannedLink{}}
	seen := map[string]struct{}{}

	var walk func(*Node)
	walk = func(node *Node) {
		for _, folder := range node.Folders {
			if folder.Title != "" {
				if _, ok := seen[folder.Title]; !ok {
					seen[folder.Title] = struct{}{}
					plan.FolderNames = append(plan.FolderNames, folder.Title)
				}
			}

			for _, link := range folder.Links {
				title := link.Title
				if title == "" {
					title = link.URL
				}
				plan.Links = append(plan.Links, PlannedLink{
					Title:   title,
					URL:     link.URL,
					AddDate: link.AddDate,
					Folder:  folder.Title,
				})
			}

			walk(folder)
		}
	}
	walk(root)

	for _, link := range root.Links {
		title := link.Title
		if title == "" {
			title = link.URL
		}
		plan.Links = append(plan.Links, PlannedLink{
			Title:   title,
			URL:     link.URL,
			AddDate: link.AddDate,
		})
	}

	return plan
}
