package accessibility

// Work is the name work a tree has counted against its limit.
func Work(t *AXTree) int { return t.spentBefore + t.work }
