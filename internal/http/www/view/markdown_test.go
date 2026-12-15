// Copyright VirtualTam 2022, 2026
// SPDX-License-Identifier: MIT

package view

import (
	"testing"
)

func TestMarkdownToHTML(t *testing.T) {
	cases := []struct {
		tname string
		input string
		want  string
	}{
		// Nominal cases
		{
			tname: "fenced code block",
			input: "```go\nx := 1\n```\n",
			want: `<pre class="chroma"><code><span class="line"><span class="ln">1</span><span class="cl"><span class="nx">x</span><span class="w"> </span><span class="o">:=</span><span class="w"> </span><span class="mi">1</span><span class="w">
</span></span></span></code></pre>`,
		},
		{
			tname: "linkify HTTPS URL",
			input: "See https://example.org for details\n",
			want:  "<p>See <a href=\"https://example.org\">https://example.org</a> for details</p>\n",
		},

		// Edge cases
		{
			tname: "do not linkify FTP URL",
			input: "See ftp://example.org for details\n",
			want:  "<p>See ftp://example.org for details</p>\n",
		},
		{
			tname: "omit raw HTML",
			input: "<script>alert(1)</script>\n",
			want:  "<!-- raw HTML omitted -->\n",
		},
		{
			tname: "filter JavaScript link",
			input: "[click](javascript:alert(1))\n",
			want:  "<p><a href=\"\">click</a></p>\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.tname, func(t *testing.T) {
			got, err := MarkdownToHTML(tc.input)
			if err != nil {
				t.Fatalf("want no error, got %q", err)
			}

			if got != tc.want {
				t.Errorf("want %q, got %q", tc.want, got)
			}
		})
	}
}
