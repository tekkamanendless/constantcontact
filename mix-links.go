package constantcontact

// Linker is an interface implemented by HasLinks that is used to help implement pagination.
type Linker interface {
	// GetLink returns the link object for the given name.
	// If the link is not found, it returns nil.
	GetLink(name string) *Link
	// RemoveLink removes a link object.
	RemoveLink(name string)
}

// HasLinks can be embedded in a struct to add "_links" support.
type HasLinks struct {
	Links map[string]Link `json:"_links"` // The "_links" field is a map of link names to link objects.
}

// Link is a link object.
type Link struct {
	Href string `json:"href"` // The href of the link.
}

// GetLink returns the link object for the given name.
// If the link is not found, it returns nil.
func (h *HasLinks) GetLink(name string) *Link {
	link, ok := h.Links[name]
	if !ok {
		return nil
	}
	return &link
}

// RemoveLink removes a link object.
func (h *HasLinks) RemoveLink(name string) {
	delete(h.Links, name)
}
