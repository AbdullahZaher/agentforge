package agentforge

import "embed"

// Library holds the reviewed canonical instruction bundle.
//go:embed library
var Library embed.FS

const Version = "0.1.0-dev.4"

// LegacyBundle freezes the public dev.2 and dev.3 canonical library.
//go:embed history/dev2-dev3.json
var LegacyBundle []byte
