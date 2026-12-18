package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScheduleTasks_PrevNextFollowSectionOrder(t *testing.T) {
	manifest := ManifestFile{
		DefaultLayoutTemplate: "layout.html",
		Sections: map[string]Section{
			"blog": {
				Pages: []Page{
					{Title: "First", MarkdownPath: "posts/first.md", Description: "One", PublishedAt: "2025-01-01"},
					{MarkdownPath: "posts/second.md"},
					{Title: "Third", MarkdownPath: "third.md"},
				},
			},
		},
	}

	tasks := scheduleTasks(manifest, "/base", "/out")
	require.Len(t, tasks, 3)

	first := tasks[0].(PageTask)
	second := tasks[1].(PageTask)
	third := tasks[2].(PageTask)

	assert.Nil(t, first.Prev)
	assert.Equal(t, &PageLink{Title: "second", Url: "/blog/second.html"}, first.Next)

	assert.Equal(t, &PageLink{Title: "First", Url: "/blog/first.html", Description: "One", PublishedAt: "2025-01-01"}, second.Prev)
	assert.Equal(t, &PageLink{Title: "Third", Url: "/blog/third.html"}, second.Next)

	assert.Equal(t, "/blog/second.html", third.Prev.Url)
	assert.Nil(t, third.Next)
}

func TestScheduleTasks_PrevNextStayWithinSection(t *testing.T) {
	manifest := ManifestFile{
		DefaultLayoutTemplate: "layout.html",
		Sections: map[string]Section{
			"blog":   {Pages: []Page{{Title: "Post", MarkdownPath: "post.md"}}},
			"cities": {Pages: []Page{{Title: "Lisbon", MarkdownPath: "lisbon.md"}}},
		},
	}

	for _, task := range scheduleTasks(manifest, "/base", "/out") {
		pageTask := task.(PageTask)
		assert.Nil(t, pageTask.Prev, pageTask.Title)
		assert.Nil(t, pageTask.Next, pageTask.Title)
	}
}

// Prev and Next reach both the page template and the layout template.
func TestPrevNext_EndToEnd(t *testing.T) {
	baseDir := t.TempDir()
	outDir := t.TempDir()

	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(baseDir, name), []byte(content), 0644))
	}

	write("layout.html", `<main>{{ .HTML }}</main>{{ with .Next }}<a rel="next" href="{{ .Url }}">{{ .Title }}</a>{{ end }}`)
	write("page.html", `{{ with .Prev }}<a rel="prev" href="{{ .Url }}">{{ .Title }}</a>{{ end }}{{ .HTML }}`)
	write("a.md", "# A\n")
	write("b.md", "# B\n")

	manifest := ManifestFile{
		DefaultLayoutTemplate: "layout.html",
		DefaultPageTemplate:   "page.html",
		Sections: map[string]Section{
			"blog": {Pages: []Page{
				{Title: "Post A", MarkdownPath: "a.md"},
				{Title: "Post B", MarkdownPath: "b.md"},
			}},
		},
	}

	for _, task := range scheduleTasks(manifest, baseDir, outDir) {
		require.NoError(t, task.Execute())
	}

	a, err := os.ReadFile(filepath.Join(outDir, "blog", "a.html"))
	require.NoError(t, err)
	assert.NotContains(t, string(a), `rel="prev"`)
	assert.Contains(t, string(a), `<a rel="next" href="/blog/b.html">Post B</a>`)

	b, err := os.ReadFile(filepath.Join(outDir, "blog", "b.html"))
	require.NoError(t, err)
	assert.Contains(t, string(b), `<a rel="prev" href="/blog/a.html">Post A</a>`)
	assert.NotContains(t, string(b), `rel="next"`)
}
