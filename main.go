package main

import (
	"bytes"
	"fmt"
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
	if files == 1 {
		fmt.Println(fmt.Sprintf("Wrote %d file in %f seconds", files, time))
	} else {
		fmt.Println(fmt.Sprintf("Wrote %d files in %f seconds", files, time))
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

func genIndex(path string) {
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}
	links := ""

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fullPath := filepath.Join(path, entry.Name())
		links += (fullPath + "\n")
	}
	fmt.Println(links)
}

func main() {
	generatedPages := 0
	start := time.Now()
	dir := "./in/pages/"
	outDir := "./out/pages"

	createDir(dir)
	createDir(outDir)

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
	genIndex(outDir)
	elapsed := time.Since(start)
	printStats(generatedPages, elapsed.Seconds())
}
