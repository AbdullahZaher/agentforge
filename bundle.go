package agentforge

import "embed"

// Library holds the reviewed canonical instruction bundle.
//
//go:embed library
var Library embed.FS

const Version = "1.0.0"

// LegacyBundle freezes the public dev.2 and dev.3 canonical library.
//
//go:embed history/dev2-dev3.json
var LegacyBundle []byte

// LegacyDev4Tasks completes the frozen dev.4 inventory.
//
//go:embed history/dev4-tasks.json
var LegacyDev4Tasks []byte
