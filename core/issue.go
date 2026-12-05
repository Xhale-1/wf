package core

// Status describes the current state of an Issue.
type Status string

const (
	Todo   Status = "todo"
	Active Status = "active"
	Done   Status = "done"
)

// Issue is the single node type used to represent a WF tree.
//
// Parent and children are intentionally unexported so that structural
// changes go through methods that preserve the tree invariants.
type Issue struct {
	Name        string
	Description string
	Status      Status

	parent   *Issue
	children []*Issue
}

// NewIssue creates a detached Issue. The caller decides where it belongs.
func NewIssue(name string) *Issue {
	return &Issue{Name: name}
}

// Parent returns the direct parent, or nil for a root/detached Issue.
func (i *Issue) Parent() *Issue {
	if i == nil {
		return nil
	}
	return i.parent
}

// Children returns a copy of the direct children slice.
// The Issue objects themselves are not copied.
func (i *Issue) Children() []*Issue {
	if i == nil {
		return nil
	}
	return append([]*Issue(nil), i.children...)
}

// Root returns the root of the tree containing i.
// A detached Issue is its own root.
func (i *Issue) Root() *Issue {
	if i == nil {
		return nil
	}

	current := i
	for current.parent != nil {
		current = current.parent
	}
	return current
}
