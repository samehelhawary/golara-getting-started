// Package help is the help centre: articles written in Markdown, in
// resources/help, one file each (episode 51). Reading and rendering them
// is work done once: the result stays in the cache, tagged "help", until
// an article changes and the tag is flushed.
package help

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/support/str"
)

// Tag is the cache tag of everything the help centre remembers.
const Tag = "help"

// Article is one answer of the help centre.
type Article struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Summary string `json:"summary"`        // the line under the title
	HTML    string `json:"html,omitempty"` // the rest, rendered; empty in List
}

// slugs are file names that can be articles: lowercase words and dashes,
// so an address can't reach another folder.
var slugs = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// store is the cache, tagged.
func store(ctx context.Context) (*cache.Repository, error) {
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return nil, err
	}
	return repo.Tags(Tag)
}

// dir is the folder of the articles.
func dir(ctx context.Context) string { return foundation.FromContext(ctx).ResourcePath("help") }

// List returns every article, without its text, by title.
func List(ctx context.Context) ([]Article, error) {
	tagged, err := store(ctx)
	if err != nil {
		return nil, err
	}
	return cache.RememberForever(ctx, tagged, "help:list", func(ctx context.Context) ([]Article, error) {
		files, err := filepath.Glob(filepath.Join(dir(ctx), "*.md"))
		if err != nil {
			return nil, err
		}
		list := make([]Article, 0, len(files))
		for _, f := range files {
			a, err := read(ctx, strings.TrimSuffix(filepath.Base(f), ".md"))
			if err != nil {
				return nil, err
			}
			a.HTML = ""
			list = append(list, a)
		}
		slices.SortFunc(list, func(a, b Article) int { return strings.Compare(a.Title, b.Title) })
		return list, nil
	})
}

// Find returns one article with its text; found is false for an unknown
// slug, which is not remembered.
func Find(ctx context.Context, slug string) (a Article, found bool, err error) {
	if !slugs.MatchString(slug) {
		return Article{}, false, nil
	}
	tagged, err := store(ctx)
	if err != nil {
		return Article{}, false, err
	}
	a, err = cache.RememberForever(ctx, tagged, "help:article:"+slug, func(ctx context.Context) (Article, error) {
		return read(ctx, slug)
	})
	if errors.Is(err, os.ErrNotExist) {
		return Article{}, false, nil
	}
	return a, err == nil, err
}

// Forget empties the help centre's part of the cache: after an article
// changes. "golara dock app cache:clear --tags=help" does the same.
func Forget(ctx context.Context) error {
	tagged, err := store(ctx)
	if err != nil {
		return err
	}
	return tagged.Flush(ctx)
}

// read reads and renders one file: the first line is the title ("# ..."),
// the first paragraph the summary, the rest the text.
func read(ctx context.Context, slug string) (Article, error) {
	src, err := os.ReadFile(filepath.Join(dir(ctx), slug+".md"))
	if err != nil {
		return Article{}, err
	}
	parts := strings.SplitN(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n\n", 3)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	html, err := str.Markdown(parts[2])
	if err != nil {
		return Article{}, err
	}
	return Article{
		Slug:    slug,
		Title:   strings.TrimSpace(strings.TrimPrefix(parts[0], "# ")),
		Summary: strings.TrimSpace(parts[1]),
		HTML:    html,
	}, nil
}
