package htmlutil

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

var whitespaceRegex = regexp.MustCompile(`[\s]+`)

func Attr(node *html.Node, key string) string {
	for _, a := range node.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func Text(node *html.Node) string {
	isTextNode := func(n *html.Node) bool {
		return n.Type == html.TextNode
	}
	nodes := FindNodes(node, isTextNode)
	text := make([]string, len(nodes))
	for i, n := range FindNodes(node, isTextNode) {
		text[i] = strings.TrimSpace(n.Data)
	}
	return strings.Join(text, " ")
}

func ExtractText(content string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(content))
	buffer := bytes.Buffer{}
	for {
		token := tokenizer.Next()
		if token == html.ErrorToken {
			break
		}
		if token == html.TextToken {
			buffer.WriteString(html.UnescapeString(string(tokenizer.Text())))
		}
	}
	text := buffer.String()
	text = strings.TrimSpace(text)
	text = whitespaceRegex.ReplaceAllLiteralString(text, " ")
	return text
}

func TruncateText(input string, size int) string {
	runes := []rune(input)
	if len(runes) <= size {
		return input
	}
	for i := size - 1; i > 0; i-- {
		if unicode.IsSpace(runes[i]) {
			return string(runes[:i]) + " ..."
		}
	}
	return string(runes[:size]) + " ..."
}
