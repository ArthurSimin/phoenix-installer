// Package assets holds images embedded by more than one package.
package assets

import _ "embed"

// IconPNG is the 256x256 Phoenix icon used by the installer window and as the
// fallback Linux desktop/AppImage icon when a distro ships none.
//
//go:embed icon.png
var IconPNG []byte
