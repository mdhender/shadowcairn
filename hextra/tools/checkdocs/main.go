// Command checkdocs checks the site for broken internal links and the
// Markdown content for lines holding more than one sentence.
//
// Build the site first (hugo --gc --minify), then run from anywhere in the
// project. It checks the folder that hugo.yaml's publishDir names:
//
//	go -C tools/checkdocs run .
//	go -C tools/checkdocs run . -links=false   # sentence check only
//
// It prints a JSON report and exits with status 1 if it finds a problem.
// It reads files only; it never changes them.
package main

import (
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// Report is the JSON summary printed on stdout.
type Report struct {
	PagesChecked  int          `json:"pages_checked"`
	FilesChecked  int          `json:"files_checked"`
	BrokenLinks   []BrokenLink `json:"broken_links"`
	LongSentences []LongLine   `json:"long_sentences"`
}

func main() {
	links := flag.Bool("links", true, "check internal links in the built site (hugo.yaml publishDir)")
	sentences := flag.Bool("sentences", true, "check one sentence per line in content/")
	flag.Parse()

	if err := run(*links, *sentences); err != nil {
		fmt.Fprintln(os.Stderr, "checkdocs:", err)
		os.Exit(2)
	}
}

func run(links, sentences bool) error {
	root, err := findRoot()
	if err != nil {
		return err
	}
	rep := Report{BrokenLinks: []BrokenLink{}, LongSentences: []LongLine{}}
	if links {
		cfg, err := readHugoConfig(filepath.Join(root, "hugo.yaml"))
		if err != nil {
			return err
		}
		dir := cfg.PublishDir
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(root, dir)
		}
		n, broken, err := checkLinks(dir, cfg.BaseURL)
		if err != nil {
			return err
		}
		rep.PagesChecked, rep.BrokenLinks = n, broken
	}
	if sentences {
		n, long, err := checkSentences(filepath.Join(root, "content"), root)
		if err != nil {
			return err
		}
		rep.FilesChecked, rep.LongSentences = n, long
	}
	out, err := json.Marshal(rep, json.Deterministic(true))
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	if len(rep.BrokenLinks) > 0 || len(rep.LongSentences) > 0 {
		os.Exit(1)
	}
	return nil
}

// findRoot walks up from the working directory to the folder holding hugo.yaml.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "hugo.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("hugo.yaml not found in any parent folder")
		}
		dir = parent
	}
}
