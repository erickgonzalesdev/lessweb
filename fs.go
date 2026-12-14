// Package lessweb is the embed root for the design system and starter.
package lessweb

import "embed"

// Files holds design CSS, fonts, HTMX, page templates, and component fragments.
//
//go:embed design/*.css static templates components/*.html
var Files embed.FS
