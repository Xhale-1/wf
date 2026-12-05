package graph

import (
	"fmt"
	"strconv"
	"strings"
)

type Status string
type RelationType string

const (
	ChildOf RelationType = "child_of"
	DependsOn RelationType = "depends_on"
	RelatedTo RelationType = "related_to"
)

type Issue struct {
	ID string
	Name string
	Description string
	Status Status
}

type Relation struct {
	From string
	To string
	Type RelationType
}

type Graph struct {
	RootID string
	Issues map[string]*Issue
	Relations []Relation
	next int
}

func NewGraph() *Graph {
	return &Graph{Issues: make(map[string]*Issue)}
}

func (g *Graph) CreateIssue(name string) *Issue {
	g.next++
	i := &Issue{ID: strconv.Itoa(g.next), Name: name}
	g.Issues[i.ID] = i
	if g.RootID == "" {
		g.RootID = i.ID
	}
	return i
}

func (g *Graph) Parent(id string) *Issue {
	for _, r := range g.Relations {
		if r.Type == ChildOf && r.From == id {
			return g.Issues[r.To]
		}
	}
	return nil
}

func (g *Graph) Children(id string) []*Issue {
	var result []*Issue
	for _, r := range g.Relations {
		if r.Type == ChildOf && r.To == id {
			result = append(result, g.Issues[r.From])
		}
	}
	return result
}

func (g *Graph) AddChild(parent, child string) error {
	return g.AddRelation(child, parent, ChildOf)
}

func (g *Graph) AddRelation(from, to string, kind RelationType) error {
	if g.Issues[from] == nil || g.Issues[to] == nil || from == to {
		return fmt.Errorf("invalid endpoints")
	}
	switch kind {
	case ChildOf:
		if from == g.RootID || g.Parent(from) != nil {
			return fmt.Errorf("invalid parent assignment")
		}
		for p := g.Issues[to]; p != nil; p = g.Parent(p.ID) {
			if p.ID == from {
				return fmt.Errorf("hierarchy cycle")
			}
		}
		for _, c := range g.Children(to) {
			if c.Name == g.Issues[from].Name {
				return fmt.Errorf("duplicate sibling")
			}
		}
	case DependsOn, RelatedTo:
	default:
		return fmt.Errorf("unknown relation type")
	}
	for _, r := range g.Relations {
		if r.From == from && r.To == to && r.Type == kind {
			return fmt.Errorf("duplicate relation")
		}
	}
	g.Relations = append(g.Relations, Relation{From: from, To: to, Type: kind})
	return nil
}

func (g *Graph) Find(path string) *Issue {
	current := g.Issues[g.RootID]
	for _, name := range strings.Split(path, "/") {
		if current == nil {
			return nil
		}
		var next *Issue
		for _, c := range g.Children(current.ID) {
			if c.Name == name {
				next = c
				break
			}
		}
		current = next
	}
	return current
}
