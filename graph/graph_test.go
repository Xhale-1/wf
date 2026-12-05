package graph

import "testing"

func link(t *testing.T, g *Graph, parent, child *Issue) {
	t.Helper()
	if err := g.AddChild(parent.ID, child.ID); err != nil {
		t.Fatal(err)
	}
}

func TestCreateRoot(t *testing.T) {
	g := NewGraph()
	root := g.CreateIssue("work")
	if g.RootID != root.ID || g.Parent(root.ID) != nil {
		t.Fatal("invalid root")
	}
}

func TestBuildAndFindNestedTree(t *testing.T) {
	g := NewGraph()
	work := g.CreateIssue("work")
	vpn := g.CreateIssue("vpn")
	base := g.CreateIssue("base")
	ssh := g.CreateIssue("ssh")
	link(t, g, work, vpn)
	link(t, g, vpn, base)
	link(t, g, base, ssh)
	if g.Find("vpn/base/ssh") != ssh || g.Parent(ssh.ID) != base {
		t.Fatal("invalid hierarchy")
	}
}

func TestIndependentRelations(t *testing.T) {
	g := NewGraph()
	work := g.CreateIssue("work")
	vpn := g.CreateIssue("vpn")
	infra := g.CreateIssue("infra")
	link(t, g, work, vpn)
	link(t, g, work, infra)
	if err := g.AddRelation(vpn.ID, infra.ID, DependsOn); err != nil {
		t.Fatal(err)
	}
	if g.Parent(vpn.ID) != work || len(g.Relations) != 3 {
		t.Fatal("dependency changed hierarchy")
	}
}

func TestRejectCycle(t *testing.T) {
	g := NewGraph()
	g.CreateIssue("work")
	a := g.CreateIssue("a")
	b := g.CreateIssue("b")
	link(t, g, a, b)
	if err := g.AddChild(b.ID, a.ID); err == nil {
		t.Fatal("cycle accepted")
	}
}

func TestRejectSecondParent(t *testing.T) {
	g := NewGraph()
	work := g.CreateIssue("work")
	a := g.CreateIssue("a")
	b := g.CreateIssue("b")
	link(t, g, work, a)
	if err := g.AddChild(b.ID, a.ID); err == nil {
		t.Fatal("second parent accepted")
	}
}
