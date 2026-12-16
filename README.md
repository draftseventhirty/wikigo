# wikigo

turn your markdown pages into a wiki

wikigo turns a folder of markdown files into a static html wiki. each page is one self-contained html file with the stylesheet inlined, so it works opened from disk or sent to someone.

no db, server, or build step

## usage

the input and output directories have to exist first:

```sh
mkdir -p in/pages out/pages
```

put pages in `in/pages/`, then run:

```sh
go run .
```

output goes to `out/pages/`

## writing pages

- each file in `in/pages/` is one page. subfolders are skipped.
- the first line must be a level-1 heading, like `# Getting Started`. it becomes the title and the filename: `getting-started.html`.
- the rest is gfm markdown.
- no frontmatter. titles that slugify to the same name overwrite each other.

## templates

- `template/page.html` is the shell every page is rendered into
- `template/style.css` is inlined into every page

## layout

```
main.go        the generator
in/pages/      markdown source
template/      page shell and stylesheet
out/pages/     generated html (safe to delete and regenerate)
```

## dependencies

- [goldmark](https://github.com/yuin/goldmark) for markdown
- [gohtml](https://github.com/yosssi/gohtml) for formatting output

## stuff to add later

- paths are fixed in `main.go`, no flags or config file
- links and navigation are written by hand
- errors stop the run instead of leaving a partial wiki
