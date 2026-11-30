// Package things stands in for a generated SDK package.
package things

type ThingId struct {
	ResourceGroupName string
	ThingName         string
}

func (ThingId) ID() string { return "" }

func ParseThingID(input string) (*ThingId, error) { return &ThingId{}, nil }

type Thing struct {
	Name          *string
	ResourceGroup string
	Properties    *Properties
}

type Properties struct {
	Description *string
}

type Response struct{ Model *Thing }

func Get(id ThingId) Response { return Response{} }
