package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// BrokenLink is an internal link whose target page or anchor doesn't exist.
type BrokenLink struct {
	Page   string `json:"page"`
	Href   string `json:"href"`
	Reason string `json:"reason"`
}

// attrRE matches href and id attributes, quoted or (in minified HTML) not.
var attrRE = regexp.MustCompile(`\s(href|id)=("[^"]*"|'[^']*'|[^\s>]+)`)

// site is the built site, with the anchors of each page loaded on demand.
type site struct {
	dir     string
	anchors map[string]map[string]bool // file path -> ids
}

// checkLinks checks every internal href in the HTML files under dir.
// base is the site's baseURL; links starting with it, or with its path, count as internal.
func checkLinks(dir, base string) (int, []BrokenLink, error) {
	if _, err := os.Stat(dir); err != nil {
		return 0, nil, fmt.Errorf("%s: build the site first: %w", dir, err)
	}
	s := &site{dir: dir, anchors: map[string]map[string]bool{}}
	var broken []BrokenLink
	pages := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		pages++
		rel, _ := filepath.Rel(dir, p)
		pageURL := "/" + filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range attrRE.FindAllStringSubmatch(string(data), -1) {
			if m[1] != "href" {
				continue
			}
			href := unquote(m[2])
			if reason := s.check(pageURL, href, base); reason != "" {
				broken = append(broken, BrokenLink{Page: pageURL, Href: href, Reason: reason})
			}
		}
		return nil
	})
	return pages, broken, err
}

// check returns why href, found on pageURL, is broken, or "" if it is fine or external.
// pageURL is relative to the site root, which is the path of base (for example /docs/).
func (s *site) check(pageURL, href, base string) string {
	b, _ := url.Parse(base)
	if b != nil && b.Host != "" {
		if rest, ok := strings.CutPrefix(href, b.Scheme+"://"+b.Host); ok && (rest == "" || strings.HasPrefix(rest, "/")) {
			href = cmp.Or(rest, "/")
		}
	}
	if strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//") && b != nil {
		rest, ok := strings.CutPrefix(href, strings.TrimSuffix(b.Path, "/"))
		if !ok || (rest != "" && !strings.ContainsAny(rest[:1], "/?#")) {
			return "outside the site"
		}
		href = cmp.Or(rest, "/")
	}
	u, err := url.Parse(href)
	if err != nil {
		return "unparsable: " + err.Error()
	}
	if u.Scheme != "" || u.Host != "" || href == "" || href == "#" {
		return ""
	}
	target := (&url.URL{Path: pageURL}).ResolveReference(u)
	file, ok := s.file(target.Path)
	if !ok {
		return "no such page"
	}
	if u.Fragment != "" && !s.hasAnchor(file, u.Fragment) {
		return "no such anchor"
	}
	return ""
}

// file maps a URL path to the file serving it.
func (s *site) file(p string) (string, bool) {
	p = path.Clean("/" + p)
	f := filepath.Join(s.dir, filepath.FromSlash(p))
	if fi, err := os.Stat(f); err == nil {
		if !fi.IsDir() {
			return f, true
		}
		f = filepath.Join(f, "index.html")
		if _, err := os.Stat(f); err == nil {
			return f, true
		}
	}
	return "", false
}

func (s *site) hasAnchor(file, id string) bool {
	ids, ok := s.anchors[file]
	if !ok {
		ids = map[string]bool{}
		if f, err := os.Open(file); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(nil, 64<<20)
			for sc.Scan() {
				for _, m := range attrRE.FindAllStringSubmatch(sc.Text(), -1) {
					if m[1] == "id" {
						ids[unquote(m[2])] = true
					}
				}
			}
			f.Close()
		}
		s.anchors[file] = ids
	}
	if ids[id] {
		return true
	}
	dec, err := url.PathUnescape(id)
	return err == nil && ids[dec]
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
		v = v[1 : len(v)-1]
	}
	return strings.ReplaceAll(v, "&amp;", "&")
}

// hugoConfig holds the top-level hugo.yaml settings the link check needs.
type hugoConfig struct {
	BaseURL    string
	PublishDir string
}

// readHugoConfig reads baseURL and publishDir from hugo.yaml.
// publishDir defaults to public, as in Hugo.
func readHugoConfig(file string) (hugoConfig, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return hugoConfig{}, err
	}
	cfg := hugoConfig{PublishDir: "public"}
	for line := range strings.Lines(string(data)) {
		key, v, ok := strings.Cut(line, ":")
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch {
		case !ok || v == "":
		case key == "baseURL":
			cfg.BaseURL = v
		case key == "publishDir":
			cfg.PublishDir = v
		}
	}
	return cfg, nil
}
