package core

import (
	"fmt"
	"strings"
)

func validName(name string) bool {
	name = strings.TrimSpace(name)
	return name != "" &&
		!strings.Contains(name, "/") &&
		name != "." &&
		name != ".."
}

// Add creates a new child Issue and attaches it to i.
func (i *Issue) Add(name string) (*Issue, error) {
	if i == nil {
		return nil, fmt.Errorf("nil parent issue")
	}

	child := NewIssue(name)
	if err := i.Attach(child); err != nil {
		return nil, err
	}
	return child, nil
}

// Attach attaches an existing detached Issue as a child of i.
func (i *Issue) Attach(child *Issue) error {
	if i == nil {
		return fmt.Errorf("nil parent issue")
	}
	if child == nil {
		return fmt.Errorf("nil child issue")
	}
	if !validName(child.Name) {
		return fmt.Errorf("invalid issue name %q", child.Name)
	}
	if child.parent != nil {
		return fmt.Errorf("issue %q already has a parent", child.Name)
	}

	// Attaching one of our ancestors below us would create a cycle.
	for ancestor := i; ancestor != nil; ancestor = ancestor.parent {
		if ancestor == child {
			return fmt.Errorf("cyclic hierarchy")
		}
	}

	if i.Child(child.Name) != nil {
		return fmt.Errorf("duplicate child: %s", child.Name)
	}

	child.parent = i
	i.children = append(i.children, child)
	return nil
}

// Child returns a direct child by name.
func (i *Issue) Child(name string) *Issue {
	if i == nil {
		return nil
	}
	for _, child := range i.children {
		if child.Name == name {
			return child
		}
	}
	return nil
}

// Find resolves a slash-separated path relative to i.
// Example: root.Find("vpn/base/ssh").
func (i *Issue) Find(path string) *Issue {
	if i == nil || path == "" {
		return nil
	}

	current := i
	for _, name := range strings.Split(path, "/") {
		current = current.Child(name)
		if current == nil {
			return nil
		}
	}
	return current
}

// Search returns every Issue in the subtree rooted at i with the given name.
func (i *Issue) Search(name string) []*Issue {
	if i == nil {
		return nil
	}

	var result []*Issue
	if i.Name == name {
		result = append(result, i)
	}
	for _, child := range i.children {
		result = append(result, child.Search(name)...)
	}
	return result
}

// Path returns the slash-separated path from the root to i.
func (i *Issue) Path() string {
	if i == nil {
		return ""
	}
	if i.parent == nil {
		return i.Name
	}
	return i.parent.Path() + "/" + i.Name
}

// Rename changes the Issue name while preserving sibling-name uniqueness.
func (i *Issue) Rename(name string) error {
	if i == nil {
		return fmt.Errorf("nil issue")
	}
	if !validName(name) {
		return fmt.Errorf("invalid issue name %q", name)
	}
	if i.parent != nil {
		existing := i.parent.Child(name)
		if existing != nil && existing != i {
			return fmt.Errorf("duplicate sibling name: %s", name)
		}
	}
	i.Name = name
	return nil
}

// Detach removes i from its parent. The detached subtree remains intact.
func (i *Issue) Detach() error {
	if i == nil {
		return fmt.Errorf("nil issue")
	}
	if i.parent == nil {
		return fmt.Errorf("issue has no parent")
	}

	parent := i.parent
	for index, child := range parent.children {
		if child == i {
			parent.children = append(parent.children[:index], parent.children[index+1:]...)
			i.parent = nil
			return nil
		}
	}
	return fmt.Errorf("inconsistent hierarchy")
}

// SetStatus assigns a supported status. An empty status means "unset".
func (i *Issue) SetStatus(status Status) error {
	if i == nil {
		return fmt.Errorf("nil issue")
	}

	switch status {
	case "", Todo, Active, Done:
		i.Status = status
		return nil
	default:
		return fmt.Errorf("invalid status %q", status)
	}
}
