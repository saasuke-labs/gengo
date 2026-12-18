package generator

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type Task interface {
	Execute() error
	Name() string
}

func getFullPath(baseDir, relativePath string) string {

	if relativePath == "" {
		return ""
	}

	return filepath.Join(baseDir, relativePath)
}

func scheduleTasks(manifest ManifestFile, baseDir, outDir string) []Task {
	tasks := make([]Task, 0)

	// Copy static files
	for _, asset := range manifest.StaticAssets {
		assetPath := getFullPath(baseDir, asset.Path)
		outPath := getFullPath(outDir, asset.Destination)
		tasks = append(tasks, &CopyTask{
			FromPath: assetPath,
			ToPath:   outPath,
		})
	}

	sections := make([]string, 0)
	for section, _ := range manifest.Sections {
		sections = append(sections, section)
	}

	if manifest.HomeTemplate != "" {
		homePath := filepath.Join(outDir, "index.html")

		tasks = append(tasks, &HomeTask{
			Title:          manifest.Title,
			Sections:       sections,
			OutputFile:     homePath,
			Template:       getFullPath(baseDir, manifest.HomeTemplate),
			LayoutTemplate: getFullPath(baseDir, manifest.DefaultLayoutTemplate),
			Metadata:       manifest.Metadata,
		})
	}

	for sectionName, section := range manifest.Sections {
		tags := make(map[string][]Page)

		sectionBasePath := getFullPath(outDir, sectionName)
		sectionTemplate := section.Template
		if sectionTemplate == "" {
			sectionTemplate = manifest.DefaultSectionTemplate
		}

		// Do not generate the section page if there is no template configured
		if sectionTemplate != "" {
			os.MkdirAll(sectionBasePath, 0755)

			outFile := getFullPath(sectionBasePath, "index.html")

			tasks = append(tasks, &SectionTask{
				Title:          manifest.Title,
				Section:        sectionName,
				Sections:       sections,
				OutputFile:     outFile,
				Template:       getFullPath(baseDir, sectionTemplate),
				LayoutTemplate: getFullPath(baseDir, manifest.DefaultLayoutTemplate),
				Pages:          section.Pages,
				Metadata:       merge(manifest.Metadata, section.Metadata),
			})
		}

		for i, page := range section.Pages {
			outputFilename := convertExtension(page.MarkdownPath, ".html")
			outPath := getFullPath(sectionBasePath, outputFilename)
			pageTemplate := page.Template
			if pageTemplate == "" {
				pageTemplate = section.PageTemplate
			}
			if pageTemplate == "" {
				pageTemplate = manifest.DefaultPageTemplate
			}

			pageTitle := page.Title
			if pageTitle == "" {
				pageTitle = manifest.Title
			}

			dataTasks := []DataTask{}

			for key, ref := range page.Data {
				source, ok := manifest.Sources[ref.Source]
				if !ok {
					fmt.Printf("Warning: source '%s' referenced by page '%s' is not defined\n", ref.Source, page.MarkdownPath)
					continue
				}
				dataTasks = append(dataTasks, DataTask{
					Key:     key,
					UrlTmpl: source.Url,
					Headers: source.Headers,
				})
			}

			tasks = append(tasks, PageTask{
				Title:          pageTitle,
				InputFile:      getFullPath(baseDir, page.MarkdownPath),
				OutputFile:     outPath,
				Url:            filepath.Join("/", sectionName, outputFilename),
				Template:       getFullPath(baseDir, pageTemplate),
				LayoutTemplate: getFullPath(baseDir, manifest.DefaultLayoutTemplate),
				Metadata:       merge(manifest.Metadata, page.Metadata),
				Tags:           page.Tags,
				Section:        sectionName,
				Sections:       sections,
				DataTasks:      dataTasks,
				Prev:           neighbourLink(sectionName, section.Pages, i-1),
				Next:           neighbourLink(sectionName, section.Pages, i+1),
			})

			for _, tag := range page.Tags {
				if _, ok := tags[tag]; !ok {
					tags[tag] = make([]Page, 0)
				}
				tags[tag] = append(tags[tag], page)
			}
		}

		tagsBasePath := filepath.Join(sectionBasePath, "tags")

		for tag, pages := range tags {
			tagOutputFile := filepath.Join(tagsBasePath, slugify(tag)+".html")
			os.MkdirAll(tagsBasePath, 0755)

			// TODO - Create specific task for tags
			if sectionTemplate != "" {
				tasks = append(tasks, &SectionTask{
					Title:          manifest.Title,
					OutputFile:     tagOutputFile,
					Template:       getFullPath(baseDir, sectionTemplate),
					LayoutTemplate: getFullPath(baseDir, manifest.DefaultLayoutTemplate),
					Pages:          pages,
					Section:        sectionName,
					Sections:       sections,
					Metadata:       merge(manifest.Metadata, section.Metadata),
				})
			}

		}
	}

	return tasks
}

// neighbourLink returns the link to the page at index i of a section, or nil
// when i is out of range. Pages keep the order they have in the section: the
// order of the manifest, then content globs in file name order.
func neighbourLink(sectionName string, pages []Page, i int) *PageLink {
	if i < 0 || i >= len(pages) {
		return nil
	}

	page := pages[i]
	outputFilename := convertExtension(page.MarkdownPath, ".html")

	title := page.Title
	if title == "" {
		title = strings.TrimSuffix(outputFilename, ".html")
	}

	return &PageLink{
		Title:       title,
		Url:         path.Join("/", sectionName, outputFilename),
		Description: page.Description,
		PublishedAt: page.PublishedAt,
	}
}
