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

	"github.com/BurntSushi/toml"
	"github.com/yosssi/gohtml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.abhg.dev/goldmark/anchor"
)

type Heading struct {
	Level int
	ID    string
	Text  string
}

type PageData struct {
	Title    string
	Style    template.CSS
	Content  template.HTML
	Headings []Heading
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

type Config struct {
	Title     string `toml:"title"`
	InputDir  string `toml:"inputDir"`
	OutputDir string `toml:"outputDir"`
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

func initConfig(path string) (Config, error) {
	cfg := Config{
		OutputDir: "public",
	}

	meta, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("decode config %q: %w", path, err)
	}

	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		return Config{}, fmt.Errorf("unknown keys in %q: %v", path, undecoded)
	}

	return cfg, nil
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

func collectHeadings(source []byte) []Heading {
	// Parse without the anchor extender so heading text stays free of the
	// trailing "¶" anchor that it injects into the AST.
	md := goldmark.New(goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	doc := md.Parser().Parse(text.NewReader(source))

	var headings []Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		// Level 1 is the page title, so the list starts at the first section.
		if !ok || h.Level < 2 {
			return ast.WalkContinue, nil
		}
		id, _ := h.AttributeString("id")
		headings = append(headings, Heading{
			Level: h.Level,
			ID:    fmt.Sprintf("%s", id),
			Text:  string(h.Text(source)),
		})
		return ast.WalkContinue, nil
	})
	return headings
}

func genPage(file string, out string) {
	fileContent, fileErr := os.ReadFile(file)
	if fileErr != nil {
		panic(fileErr)
	}
	style, _ := os.ReadFile("./template/style.css")

	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithExtensions(&anchor.Extender{Texter: anchor.Text("#")}),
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
		Title:    pageTitle,
		Style:    template.CSS(style),
		Content:  template.HTML(gohtml.Format(buf.String())),
		Headings: collectHeadings(fileContent),
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		panic(err)
	}

	formatted := gohtml.Format(output.String())
	finalPath := fmt.Sprintf("%s/%s.html", out, strings.ToLower(cleanFileName(pageTitle)))
	if err := os.WriteFile(finalPath, []byte(formatted), 0644); err != nil {
		panic(err)
	}
}

func genIndex(out string, loc string, rel string) {
	cfg, err := initConfig("./config.toml")
	if err != nil {
		log.Fatal(err)
	}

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
		Title: cfg.Title,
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
	cfg, err := initConfig("./config.toml")
	if err != nil {
		log.Fatal(err)
	}
	generatedPages := 0
	start := time.Now()
	dir := cfg.InputDir
	outDir := cfg.OutputDir
	gpDir := cfg.OutputDir + "/pages"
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
		genPage(fullPath, gpDir)
		generatedPages++
	}
	if len(entries) != 0 {
		genIndex(outDir, gpDir, relOutDir)
	}
	elapsed := time.Since(start)
	printStats(generatedPages, elapsed.Seconds())
}
