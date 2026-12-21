// Package mailtheme is how Porter's mail looks: the CSS of its mail theme
// and its logo, built into the program.
package mailtheme

import _ "embed"

// Name is the theme's name, MAIL_MARKDOWN_THEME in .env.
const Name = "porter"

// CSS is Golara's default mail theme in Porter's colours. Golara puts it
// into each tag's style attribute, because mail apps ignore style sheets.
//
//go:embed porter.css
var CSS string

// Logo is Porter's logo as a 64 pixel PNG: many mail apps don't show SVG.
//
//go:embed logo.png
var Logo []byte
