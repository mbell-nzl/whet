package display

var symbolSets = map[bool]map[string]string{
	true: {
		"success":   "\u2713",
		"error":     "\u2717",
		"warning":   "\u26a0",
		"scheduled": "\u25c6",
		"info":      "\u25cf",
		"birthday":  "\U0001f382",
		"nodata":    "\u25cb",
	},
	false: {
		"success":   "[OK]",
		"error":     "[!!]",
		"warning":   "[!]",
		"scheduled": "[>]",
		"info":      "[-]",
		"birthday":  "[BD]",
		"nodata":    "[ ]",
	},
}

// Symbol resolves a semantic symbol name using the renderer's unicode setting.
func (r Renderer) Symbol(name string) string {
	return symbolSets[r.Unicode][name]
}
