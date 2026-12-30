package assets

import _ "embed"

//go:embed "duck.png"
var TrayIconPNG []byte

//go:embed "duck-256.png"
var WindowIconPNG []byte
