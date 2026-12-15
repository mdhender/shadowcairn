package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// paramRef matches parameter names such as <target character>. Goldmark is
// configured to pass raw HTML through, so they must not reach the page bare.
var paramRef = regexp.MustCompile(`<[^<>\n]+>`)

// inline makes one line of legacy text safe as Markdown prose.
func inline(s string) string {
	s = paramRef.ReplaceAllStringFunc(s, func(m string) string { return "`" + m + "`" })
	if s != "" && strings.ContainsRune("#>+=", rune(s[0])) {
		s = `\` + s
	}
	return s
}

// cell makes legacy text safe inside a Markdown table cell.
func cell(s string) string {
	return strings.ReplaceAll(inline(strings.Join(strings.Fields(s), " ")), "|", `\|`)
}

var abbreviations = map[string]bool{
	"e.g.": true, "i.e.": true, "etc.": true, "vs.": true, "cf.": true,
	"approx.": true, "ca.": true, "incl.": true, "no.": true, "nr.": true,
}

// sentences splits a line of prose at sentence ends, for the one-sentence-per-line rule.
func sentences(s string) []string {
	words := strings.Fields(s)
	var out, cur []string
	for i, w := range words {
		cur = append(cur, w)
		if i+1 < len(words) && endsSentence(w) && startsSentence(words[i+1]) {
			out = append(out, strings.Join(cur, " "))
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, strings.Join(cur, " "))
	}
	return out
}

func endsSentence(w string) bool {
	if abbreviations[strings.ToLower(w)] {
		return false
	}
	t := strings.TrimRight(w, `")'*`)
	return strings.HasSuffix(t, ".") || strings.HasSuffix(t, "!") || strings.HasSuffix(t, "?")
}

func startsSentence(w string) bool {
	w = strings.TrimLeft(w, `"'(*`)
	r, _ := utf8.DecodeRuneInString(w)
	return unicode.IsUpper(r) || r == '<' || r == '$'
}

type lineKind int

const (
	blankLine lineKind = iota
	proseLine
	codeLine
	paramLine
)

// callLine matches a line that is a whole order call, such as an example in a
// description: set_date("21-Ice-501") ;comment, or IF ... THEN ...
var callLine = regexp.MustCompile(`^(?i:if\s+)?[A-Za-z_][A-Za-z0-9_]*\s*\(.*\)\s*(;.*)?$`)

var paramOnly = regexp.MustCompile(`^<[^<>]+>$`)

func classify(line string) lineKind {
	t := strings.TrimSpace(line)
	switch {
	case t == "":
		return blankLine
	case strings.HasPrefix(t, ";") || callLine.MatchString(t):
		return codeLine
	case paramOnly.MatchString(t):
		return paramLine
	}
	return proseLine
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// listMarker matches the start of a list item in legacy prose.
var listMarker = regexp.MustCompile(`^([-•*]|\d+[.)])\s+`)

// renderText turns a legacy free-text description into Markdown. Each source
// line becomes its own paragraph, with one sentence per line. Example order
// calls become code blocks, and a line holding only a parameter name becomes a
// bold label.
func renderText(text string) string {
	var b strings.Builder
	inCode := false
	block := func() {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
	}
	for _, line := range strings.Split(normalize(text), "\n") {
		k := classify(line)
		if k == codeLine {
			if !inCode {
				block()
				b.WriteString("```text\n")
				inCode = true
			}
			b.WriteString(strings.TrimSpace(line) + "\n")
			continue
		}
		if inCode {
			b.WriteString("```\n")
			inCode = false
		}
		switch k {
		case paramLine:
			block()
			b.WriteString("**" + inline(strings.TrimSpace(line)) + "**\n")
		case proseLine:
			block()
			writeProse(&b, strings.TrimSpace(line))
		}
	}
	if inCode {
		b.WriteString("```\n")
	}
	return b.String()
}

// writeProse writes one paragraph or list item with each sentence on its own line.
func writeProse(b *strings.Builder, line string) {
	prefix, indent := "", ""
	if m := listMarker.FindString(line); m != "" {
		line = line[len(m):]
		prefix, indent = "- ", "  "
		if c := strings.TrimSpace(m); c[0] >= '0' && c[0] <= '9' {
			prefix = strings.TrimSuffix(strings.TrimSuffix(c, "."), ")") + ". "
			indent = strings.Repeat(" ", len(prefix))
		}
	}
	for i, s := range sentences(line) {
		if i == 0 {
			b.WriteString(prefix + inline(s) + "\n")
		} else {
			b.WriteString(indent + inline(s) + "\n")
		}
	}
}

// firstSentence returns the first sentence of a description's first prose line.
func firstSentence(text string) string {
	for _, line := range strings.Split(normalize(text), "\n") {
		if classify(line) == proseLine {
			if s := sentences(listMarker.ReplaceAllString(strings.TrimSpace(line), "")); len(s) > 0 {
				return s[0]
			}
		}
	}
	return ""
}

func capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}
