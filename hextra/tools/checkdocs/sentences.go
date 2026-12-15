package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// LongLine is a Markdown line that seems to hold more than one sentence.
type LongLine struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// sentenceEndRE matches the end of a sentence followed, on the same line, by
// the start of another: the word before the stop, the stop, and what follows.
var sentenceEndRE = regexp.MustCompile(`(\S*?)[.!?]["'”)*_]*\s+["'“(*_\[]*[A-Z]`)

// inlineCodeRE matches inline code spans, which may hold anything.
var inlineCodeRE = regexp.MustCompile("`[^`]*`")

// abbreviations end in a full stop without ending a sentence.
var abbreviations = map[string]bool{
	"e.g": true, "i.e": true, "etc": true, "vs": true, "cf": true,
	"no": true, "nr": true, "st": true, "mr": true, "mrs": true, "dr": true,
	"approx": true, "ca": true,
}

// checkSentences checks every Markdown file under dir. Paths in the report
// are relative to root.
func checkSentences(dir, root string) (int, []LongLine, error) {
	var long []LongLine
	files := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		files++
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		for _, l := range longLines(string(data)) {
			l.File = filepath.ToSlash(rel)
			long = append(long, l)
		}
		return nil
	})
	return files, long, err
}

// longLines returns the prose lines of a Markdown document that hold more
// than one sentence. Front matter, code blocks, HTML comments, tables,
// headings and shortcode lines are exempt.
func longLines(doc string) []LongLine {
	var long []LongLine
	inFront, inFence, inComment := false, false, false
	fence := ""
	n := 0
	for line := range strings.Lines(doc) {
		n++
		line = strings.TrimRight(line, "\r\n")
		t := strings.TrimSpace(line)
		switch {
		case n == 1 && t == "---":
			inFront = true
			continue
		case inFront:
			inFront = t != "---"
			continue
		case inFence:
			inFence = !strings.HasPrefix(t, fence)
			continue
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			inFence, fence = true, t[:3]
			continue
		case inComment:
			inComment = !strings.Contains(t, "-->")
			continue
		case strings.HasPrefix(t, "<!--"):
			inComment = !strings.Contains(t, "-->")
			continue
		case t == "", strings.HasPrefix(t, "|"), strings.HasPrefix(t, "#"), strings.HasPrefix(t, "{{"):
			continue
		}
		if hasTwoSentences(t) {
			long = append(long, LongLine{Line: n, Text: t})
		}
	}
	return long
}

func hasTwoSentences(t string) bool {
	t = inlineCodeRE.ReplaceAllString(t, "code")
	for _, m := range sentenceEndRE.FindAllStringSubmatch(t, -1) {
		word := strings.ToLower(strings.TrimLeft(m[1], `"'“(*_[`))
		if !abbreviations[word] && !isListNumber(word) {
			return true
		}
	}
	return false
}

// isListNumber reports whether word is the number of a numbered list item, like "1".
func isListNumber(word string) bool {
	if word == "" {
		return false
	}
	for _, r := range word {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
