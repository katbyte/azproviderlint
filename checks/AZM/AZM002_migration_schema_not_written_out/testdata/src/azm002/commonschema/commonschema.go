// Package commonschema stands in for the shared schemas a provider and its helper libraries keep.
package commonschema

import "azm002/pluginsdk"

func Location() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeString, Required: true} }

func Tags() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeMap, Optional: true} }

func Identity() *pluginsdk.Resource { return &pluginsdk.Resource{} }

func Capybara() map[string]*pluginsdk.Schema { return map[string]*pluginsdk.Schema{} }

func Name() string { return "name" }
