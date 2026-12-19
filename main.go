package main

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/yosssi/gohtml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"go.abhg.dev/goldmark/anchor"
)

type PageData struct {
	Title   string
	Style   template.CSS
	Content template.HTML
}

type PageLink struct {
	PageLink  string
	PageTitle string
}

type IndexData struct {
	Title string
	Style template.CSS
	Pages []PageLink
}

func cleanFileName(str string) string {
	var b strings.Builder
	b.Grow(len(str))

	lastWasHyphen := true

	for _, r := range str {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastWasHyphen = false
		} else if (unicode.IsSpace(r) || r == '-') && !lastWasHyphen {
			b.WriteByte('-')
			lastWasHyphen = true
		}
	}

	return strings.TrimSuffix(b.String(), "-")
}

func createDir(path string) {
	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		log.Println(err)
	}
}

func printStats(files int, time float64) {
	switch files {
	case 1:
		fmt.Printf("Wrote 1 file in %f seconds\n", time)
	case 0:
		fmt.Println("No files written")
	default:
		fmt.Printf("Wrote %d files in %f seconds\n", files, time)
	}
}

func genPage(file string) {
	fileContent, fileErr := os.ReadFile(file)
	if fileErr != nil {
		panic(fileErr)
	}
	style, _ := os.ReadFile("./template/style.css")

	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithExtensions(&anchor.Extender{}),
	)

	var buf bytes.Buffer
	if err := md.Convert(fileContent, &buf); err != nil {
		panic(err)
	}

	templateContent, _ := os.ReadFile("./template/page.html")
	tmpl := template.Must(template.New("index").Parse(string(templateContent)))
	pageTitle, _, _ := strings.Cut(string(fileContent), "\n")
	pageTitle = pageTitle[2:]

	data := PageData{
		Title:   pageTitle,
		Style:   template.CSS(style),
		Content: template.HTML(gohtml.Format(buf.String())),
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		panic(err)
	}

	formatted := gohtml.Format(output.String())
	finalPath := fmt.Sprintf("./out/pages/%s.html", strings.ToLower(cleanFileName(pageTitle)))
	if err := os.WriteFile(finalPath, []byte(formatted), 0644); err != nil {
		panic(err)
	}
}

func genIndex(out string, loc string, rel string) {
	entries, err := os.ReadDir(loc)
	if err != nil {
		log.Fatal(err)
	}
	var pageLinks []PageLink

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		page, err := os.ReadFile(filepath.Join(loc, entry.Name()))
		if err != nil {
			panic(err)
		}
		_, rest, _ := strings.Cut(string(page), "<title>")
		pageTitle, _, found := strings.Cut(rest, "</title>")
		if !found {
			panic(fmt.Errorf("could not find page title in %s", entry.Name()))
		}
		pageLinks = append(pageLinks, PageLink{
			PageLink:  filepath.ToSlash(filepath.Join(rel, entry.Name())),
			PageTitle: html.UnescapeString(strings.Join(strings.Fields(pageTitle), " ")),
		})
	}

	style, err := os.ReadFile("./template/index-style.css")
	if err != nil {
		panic(err)
	}
	indexTemplate := template.Must(template.ParseFiles("./template/index.html"))
	data := IndexData{
		Title: "WikiGo",
		Style: template.CSS(style),
		Pages: pageLinks,
	}

	var output bytes.Buffer
	if err := indexTemplate.Execute(&output, data); err != nil {
		panic(err)
	}

	finalPath := filepath.Join(out, "index.html")
	if err := os.WriteFile(finalPath, []byte(gohtml.Format(output.String())), 0644); err != nil {
		panic(err)
	}
}

func main() {
	generatedPages := 0
	start := time.Now()
	dir := "./in/pages/"
	outDir := "./out/"
	gpDir := "./out/pages"
	relOutDir := "./pages"

	createDir(dir)
	createDir(outDir)
	createDir(gpDir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		fullPath := filepath.Join(dir, entry.Name())
		genPage(fullPath)
		generatedPages++
	}
	if len(entries) != 0 {
		genIndex(outDir, gpDir, relOutDir)
	}
	elapsed := time.Since(start)
	printStats(generatedPages, elapsed.Seconds())
}
