package main

import (
	"fmt"
	"strings"
)

type Label struct {
	Locale string `json:"locale"`
	Text   string `json:"text"`
}

type Input struct {
	Locales []string                     `json:"locales"`
	Items   map[string]map[string]string `json:"items"`
}

// Labels previews which translation shoppers will see when localized product names are missing.
func Labels(in Input) (map[string]Label, error) {
	var zero map[string]Label
	if len(in.Locales) == 0 {
		return zero, fmt.Errorf("missing locale list")
	}
	out := map[string]Label{}
	for sku, names := range in.Items {
		var chosen Label
		for _, tag := range in.Locales {
			if s := strings.TrimSpace(names[tag]); s != "" {
				chosen = Label{tag, s}
				break
			}
		}
		out[sku] = chosen
	}
	return out, nil
}
