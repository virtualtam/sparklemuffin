// Copyright VirtualTam 2022, 2026
// SPDX-License-Identifier: MIT

package view

import (
	"fmt"
	"html/template"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v3/formatters/html"
	"github.com/rs/zerolog/log"
	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

var (
	// Initialize the Markdown renderer.
	markdownParser = parser.New(
		parser.WithExtensions(
			// https://github.com/yuin/goldmark#linkify-extension
			extension.NewLinkifyParser(
				extension.WithAllowedProtocols(
					[][]byte{
						[]byte("http:"),
						[]byte("https:"),
					},
				),
			),

			highlighting.NewParser(),
		),
	)

	markdownRenderer = html.New(
		html.WithExtensions(
			// Renders only CSS classes, no inline style: colours are defined
			// entirely by the esbuild assets pipeline (internal/http/www/assets),
			// which keeps this renderer CSP-compliant and theme-agnostic.
			highlighting.NewHTMLRenderer(
				highlighting.WithFormatterOptions(
					chromahtml.WithLineNumbers(true),
					chromahtml.WithClasses(true),
				),
			),
		),
	)
)

// MarkdownToHTML renders a Markdown string as HTML.
func MarkdownToHTML(str string) (string, error) {
	source := []byte(str)
	doc := markdownParser.Parse(source)

	var buf strings.Builder
	if err := markdownRenderer.Render(&buf, source, doc); err != nil {
		return "", fmt.Errorf("failed to render Markdown as HTML: %w", err)
	}

	return buf.String(), nil
}

// MarkdownToHTMLFunc returns a function suitable for usage with html/template.
func MarkdownToHTMLFunc() func(str string) template.HTML {
	return func(str string) template.HTML {
		rendered, err := MarkdownToHTML(str)
		if err != nil {
			log.Error().Err(err).Msg("failed to render Markdown as HTML")
			return ""
		}

		return template.HTML(rendered)
	}
}
