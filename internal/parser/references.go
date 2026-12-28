package parser

// WalkComponentRefs visits component tags, route targets and layouts by their
// local names. Redirect destinations are paths, not component references.
func (f *File) WalkComponentRefs(visit func(string)) {
	var walkNode func(n Node)
	walkNode = func(n Node) {
		switch x := n.(type) {
		case *ElementNode:
			if x == nil {
				return
			}
			if x.IsComponent {
				visit(x.Tag)
			}
			for _, ch := range x.Children {
				walkNode(ch)
			}
		case *GoBlockNode:
			if x == nil {
				return
			}
			for _, seg := range x.Segments {
				if seg.Element != nil {
					walkNode(seg.Element)
				}
			}
		}
	}

	for _, comp := range f.Components {
		if comp == nil {
			continue
		}
		walkNode(comp.View)
		for _, er := range comp.EarlyReturns {
			walkNode(er.View)
		}
	}

	var walkRoutes func(entries []RouteEntry)
	walkRoutes = func(entries []RouteEntry) {
		for _, e := range entries {
			if e.Kind != RouteRedirect && e.Kind != RouteGroup {
				visit(e.Target)
			}
			for _, lay := range e.Layouts {
				visit(lay)
			}
			walkRoutes(e.Children)
		}
	}
	for _, rb := range f.Routes {
		for _, layout := range rb.Layouts {
			visit(layout)
		}
		walkRoutes(rb.Entries)
	}
}
