package config

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

var regions = [][3]string{
	{"HK", "香港", "🇭🇰|Hong Kong|HongKong|港区"},
	{"JP", "日本", "🇯🇵|Japan|东京|大阪"},
	{"US", "美国", "🇺🇸|United States|美国|洛杉矶|纽约"},
	{"SG", "新加坡", "🇸🇬|Singapore|狮城"},
	{"MY", "马来西亚", "🇲🇾|Malaysia|吉隆坡"},
	{"TH", "泰国", "🇹🇭|Thailand|曼谷"},
	{"ID", "印度尼西亚", "🇮🇩|Indonesia|印尼|雅加达"},
	{"PH", "菲律宾", "🇵🇭|Philippines|马尼拉"},
	{"KR", "韩国", "🇰🇷|Korea|首尔"},
	{"TW", "台湾", "🇹🇼|Taiwan|台北"},
	{"GB", "英国", "🇬🇧|London|伦敦"},
	{"DE", "德国", "🇩🇪|Germany"},
	{"FR", "法国", "🇫🇷|France"},
	{"CA", "加拿大", "🇨🇦|Canada"},
	{"AU", "澳大利亚", "🇦🇺|Australia|澳洲"},
}

var regionAliases = func() [][]string {
	aliases := make([][]string, len(regions))
	for i, v := range regions {
		aliases[i] = strings.Split(strings.ToUpper(v[2]), "|")
	}
	return aliases
}()

func NodeRegion(s string) (string, string) {
	u := strings.ToUpper(s)
	for i, v := range regions {
		if strings.HasPrefix(u, v[0]) || strings.Contains(s, v[1]) || strings.Contains(u, " "+v[0]+" ") {
			return v[0], v[1]
		}
		for _, alias := range regionAliases[i] {
			if strings.Contains(u, alias) {
				return v[0], v[1]
			}
		}
	}
	return "", "其他"
}

// Windows fonts may render a flag such as 🇸🇬 as the letters SG. The UI
// draws its own icon, so keep that decoration out of the displayed name.
var FlagEmoji = regexp.MustCompile(`[\x{1F1E6}-\x{1F1FF}]{2}\x{FE0F}?`)

func NodeLabel(name string) string {
	// A provider may put a medal before the flag or put the flag last.
	label := name
	if FlagEmoji.MatchString(name) {
		label = strings.TrimSpace(FlagEmoji.ReplaceAllString(name, ""))
	}
	if label == "" {
		return name
	}
	start := strings.IndexFunc(label, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
	if start < 0 {
		return label
	}
	tail := label[start:]
	if len(tail) < 2 || tail[0] >= 128 || tail[1] >= 128 {
		return label
	}
	// Also handle literal "sgAWS-新加坡" while retaining identifiers like
	// SG01, MY-Office and US-West that do not repeat a country name.
	for _, v := range regions {
		if !strings.EqualFold(tail[:2], v[0]) {
			continue
		}
		rest := strings.TrimLeft(tail[2:], " -_|·")
		if strings.HasPrefix(rest, v[1]) || strings.HasPrefix(strings.ToUpper(rest), "AWS") && strings.Contains(rest, v[1]) {
			return label[:start] + rest
		}
		break
	}
	return label
}

func yamlField(node *yaml.Node, key string) *yaml.Node {
	if node != nil && node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				return node.Content[i+1]
			}
		}
	}
	return nil
}

// Rewrite only unambiguous inline node identifiers and their references.
// Provider-managed names and names used by flag filters keep their original
// identity. NodeLabel still handles these and previously cached profiles.
func NormalizeDownload(body string) (string, map[string]string, error) {
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(body), &document); err != nil {
		return "", nil, err
	}
	if len(document.Content) == 0 {
		return body, nil, nil
	}
	root := document.Content[0]
	nodes := yamlField(root, "proxies")
	if nodes == nil || nodes.Kind != yaml.SequenceNode {
		return readableIcons(body, &document), nil, nil
	}
	counts := map[string]int{"DIRECT": 1, "REJECT": 1, "GLOBAL": 1, "REJECT-DROP": 1, "PASS": 1, "COMPATIBLE": 1}
	if groups := yamlField(root, "proxy-groups"); groups != nil {
		for _, g := range groups.Content {
			if n := yamlField(g, "name"); n != nil {
				counts[n.Value]++
			}
			for _, k := range []string{"filter", "exclude-filter"} {
				if f := yamlField(g, k); f != nil && FlagEmoji.MatchString(f.Value) {
					return readableIcons(body, &document), nil, nil
				}
			}
		}
	}
	names := map[string]string{}
	for _, p := range nodes.Content {
		if n := yamlField(p, "name"); n != nil && n.Kind == yaml.ScalarNode {
			label := NodeLabel(n.Value)
			counts[label]++
			if label != n.Value && n.Tag == "!!str" {
				names[n.Value] = label
			}
		}
	}
	for old, label := range names {
		if counts[label] != 1 {
			delete(names, old)
		}
	}
	if len(names) == 0 {
		return readableIcons(body, &document), nil, nil
	}
	rename := func(n *yaml.Node) {
		if n == nil || n.Kind != yaml.ScalarNode {
			return
		}
		if next, ok := names[n.Value]; ok {
			n.Value = next
		}
	}
	for _, p := range nodes.Content {
		rename(yamlField(p, "name"))
		if nodes.Style&yaml.FlowStyle == 0 && p.Kind == yaml.MappingNode {
			p.Style &^= yaml.FlowStyle
		}
	}
	var visit func(n *yaml.Node, key string)
	visit = func(n *yaml.Node, key string) {
		switch n.Kind {
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				k := n.Content[i].Value
				if key == "sub-rules" {
					k = "rules"
				}
				visit(n.Content[i+1], k)
			}
		case yaml.SequenceNode:
			for _, item := range n.Content {
				visit(item, key)
			}
		case yaml.ScalarNode:
			switch key {
			case "proxies", "dialer-proxy", "proxy":
				rename(n)
			case "rules":
				parts := strings.Split(n.Value, ",")
				i := len(parts) - 1
				if strings.TrimSpace(parts[i]) == "no-resolve" {
					i--
				}
				if i > 0 {
					if next, ok := names[strings.TrimSpace(parts[i])]; ok {
						parts[i] = next
						n.Value = strings.Join(parts, ",")
					}
				}
			}
		}
	}
	visit(root, "")
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&document); err != nil {
		return "", nil, err
	}
	if err := enc.Close(); err != nil {
		return "", nil, err
	}
	return DisplayYAML(buf.String()), names, nil
}

// yaml.v3 emits supplementary characters (such as medals) as \U0001F947.
// Decode only real YAML escapes inside quoted scalars. Literal backslashes,
// plain values, comments and block strings must keep their original meaning.
func DisplayYAML(body string) string {
	if !strings.Contains(body, `\U000`) {
		return body
	}
	var document yaml.Node
	if yaml.Unmarshal([]byte(body), &document) != nil {
		return body
	}
	return readableIcons(body, &document)
}

func readableIcons(body string, document *yaml.Node) string {
	if !strings.Contains(body, `\U000`) {
		return body
	}
	var out strings.Builder
	// Walk in source order. yaml.Node columns are rune counts, not bytes.
	line, col, offset, copyFrom := 1, 1, 0, 0
	var visit func(*yaml.Node)
	visit = func(n *yaml.Node) {
		for _, child := range n.Content {
			visit(child)
		}
		if n.Kind != yaml.ScalarNode || n.Style&yaml.DoubleQuotedStyle == 0 ||
			strings.IndexFunc(n.Value, func(r rune) bool { return r > 0xffff }) < 0 {
			return
		}
		for offset < len(body) && (line < n.Line || line == n.Line && col < n.Column) {
			r, size := utf8.DecodeRuneInString(body[offset:])
			offset += size
			if r == '\n' {
				line++
				col = 1
			} else {
				col++
			}
		}
		if offset < copyFrom || offset >= len(body) || body[offset] != '"' {
			return
		}
		for i := offset + 1; i < len(body) && body[i] != '"'; i++ {
			if body[i] != '\\' {
				continue
			}
			if i+10 <= len(body) && body[i+1] == 'U' {
				code, err := strconv.ParseUint(body[i+2:i+10], 16, 32)
				if err == nil && code > 0xffff && code <= utf8.MaxRune {
					out.WriteString(body[copyFrom:i])
					out.WriteRune(rune(code))
					copyFrom = i + 10
					i += 9
					continue
				}
			}
			i++ // escaped backslash or quote
		}
	}
	visit(document)
	if copyFrom == 0 {
		return body
	}
	out.WriteString(body[copyFrom:])
	return out.String()
}
