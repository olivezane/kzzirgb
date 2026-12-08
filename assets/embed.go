// Package assets holds the device data of the KZZI keyboards: the key layouts
// and options of every model (dev/<PID>/kb.ini), their pictures, the light
// effect key groups and the interface strings. tools/import_assets.py makes
// it from the original driver's install folder.
package assets

import "embed"

//go:embed cfg.ini text dev et img
var FS embed.FS
