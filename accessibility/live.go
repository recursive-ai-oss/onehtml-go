package accessibility

// LiveRegion describes the live region a node belongs to, with the container
// values WAI-ARIA 1.2 defines for the node: container-live, container-atomic
// and container-relevant (section 6.6.3).
type LiveRegion struct {
	// Root is the node that is the live region: the node itself, or its
	// nearest ancestor that states a live setting.
	Root Node
	// Live is the container-live value, "polite" or "assertive".
	Live string
	// Atomic is container-atomic: the nearest aria-atomic from the node up to
	// the region's root, else the region's own (true for alert and status).
	Atomic bool
	// Relevant is container-relevant: the nearest aria-relevant from the node
	// up to the region's root, else the region's own ("additions text" by
	// default), as a space-separated token list.
	Relevant string
}

// LiveRegion returns the live region the node is part of: the node itself when
// it is live (aria-live of polite or assertive, or the implicit setting of
// alert, log and status, whatever its role), else its nearest live ancestor.
// It reports false for a node outside every region, and for one whose nearest
// setting is aria-live="off".
func (n Node) LiveRegion() (LiveRegion, bool) {
	if n.t == nil || n.id < 0 || int(n.id) >= len(n.t.nodes) {
		return LiveRegion{}, false
	}
	atomicSet, relevantSet := false, false
	var atomic bool
	var relevant string
	for c := n; c.Valid(); c = c.Parent() {
		el := c.DOM()
		if el.IsElement() {
			if !atomicSet {
				if v, set := ariaBoolAttr(el, "aria-atomic"); set {
					atomic, atomicSet = v, true
				}
			}
			if !relevantSet {
				if r := trimSpace(attrOr(el, "aria-relevant")); r != "" {
					relevant, relevantSet = collapse(asciiLower(r)), true
				}
			}
			if live, regionAtomic, regionRelevant, ok := n.t.liveRegion(el, c.rec().role); ok {
				if !atomicSet {
					atomic = regionAtomic
				}
				if !relevantSet {
					relevant = regionRelevant
				}
				return LiveRegion{Root: c, Live: live, Atomic: atomic, Relevant: relevant}, true
			}
			if asciiLower(trimSpace(attrOr(el, "aria-live"))) == "off" {
				return LiveRegion{}, false
			}
		}
	}
	return LiveRegion{}, false
}

// ContainerBusy reports container-busy (WAI-ARIA 1.2 section 6.6.3): the node
// or an ancestor states aria-busy="true", so assistive technology may wait for
// its changes to finish.
func (n Node) ContainerBusy() bool {
	for c := n; c.Valid(); c = c.Parent() {
		if el := c.DOM(); el.IsElement() {
			if v, set := ariaBoolAttr(el, "aria-busy"); set && v {
				return true
			}
		}
	}
	return false
}
