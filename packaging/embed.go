// Package packaging embeds the freedesktop desktop entry and application icons
// so the single ConTeXt Studio binary can install and uninstall itself cleanly
// from its built-in graphical installer without any external shell scripts.
package packaging

import "embed"

//go:embed context-studio.desktop icons/*.png icons/context-studio.svg
var Assets embed.FS
