package systemd

import _ "embed"

//go:embed groved@.service
var Template string
