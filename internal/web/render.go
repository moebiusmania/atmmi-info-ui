package web

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/moebiusmania/atmmi-info-ui/internal/jsutil"
)

var funcs = template.FuncMap{
	"degrees": degrees,
	"hour":    hour,
	"lower":   strings.ToLower,
	"round":   jsutil.Round,
	"num":     num,
	"rain": func(p *float64) string {
		if p == nil || *p == 0 || *p != *p {
			return ""
		}
		return "💧" + num(*p) + "%"
	},
}

// num formats a number like JavaScript's String(number) does for everyday values.
func num(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// jsxWhitespace applies JSX whitespace rules to a template source, so templates can be indented
// freely: each line is trimmed, blank lines are dropped, and consecutive lines are joined with a
// space only when both sides are text (not a tag or a template action).
func jsxWhitespace(src string) string {
	var b strings.Builder
	prev := ""
	for line := range strings.Lines(src) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if prev != "" &&
			!strings.HasSuffix(prev, ">") && !strings.HasSuffix(prev, "}}") &&
			!strings.HasPrefix(line, "<") && !strings.HasPrefix(line, "{{") {
			b.WriteByte(' ')
		}
		b.WriteString(line)
		prev = line
	}
	return b.String()
}

var inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// parseTemplates parses index.html and returns the CSP hash sources ('sha256-...') of its inline
// scripts, which must therefore be static text.
func parseTemplates(fsys fs.FS) (*template.Template, []string, error) {
	raw, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		return nil, nil, err
	}
	src := jsxWhitespace(string(raw))
	var hashes []string
	for _, m := range inlineScript.FindAllStringSubmatch(src, -1) {
		if strings.Contains(m[1], "{{") {
			return nil, nil, fmt.Errorf("index.html: inline scripts cannot contain template actions (CSP hash)")
		}
		sum := sha256.Sum256([]byte(m[1]))
		hashes = append(hashes, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	tmpl, err := template.New("index.html").Funcs(funcs).Parse(src)
	return tmpl, hashes, err
}

// contentSecurityPolicy allows only same-origin resources, the given inline script hashes and the
// metro map image. Inline styles stay allowed for the style="--i: ..." animation attributes.
func contentSecurityPolicy(scriptHashes []string) string {
	return strings.Join([]string{
		"default-src 'self'",
		strings.Join(append([]string{"script-src 'self'"}, scriptHashes...), " "),
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' https://giromilano.atm.it",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'none'",
		"frame-ancestors 'none'",
	}, "; ")
}
