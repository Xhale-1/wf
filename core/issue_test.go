package core

import "testing"

func mustAdd(t *testing.T, parent *Issue, name string) *Issue {
	t.Helper()

	child, err := parent.Add(name)
	if err != nil {
		t.Fatal(err)
	}
	return child
}

func TestCreateRoot(t *testing.T) {
	root := NewIssue("work")

	if root.Name != "work" {
		t.Fatalf("expected root name work, got %q", root.Name)
	}
	if root.Parent() != nil {
		t.Fatal("root must not have a parent")
	}
	if root.Root() != root {
		t.Fatal("root must return itself")
	}
}

func TestBuildAndFindNestedTree(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	mustAdd(t, root, "infra")
	base := mustAdd(t, vpn, "base")
	mustAdd(t, vpn, "routing")
	ssh := mustAdd(t, base, "ssh")
	mustAdd(t, base, "vps")

	if got := root.Find("vpn/base/ssh"); got != ssh {
		t.Fatal("nested issue was not found")
	}
	if got := ssh.Path(); got != "work/vpn/base/ssh" {
		t.Fatalf("unexpected path: %q", got)
	}
	if got := ssh.Root(); got != root {
		t.Fatal("nested issue returned incorrect root")
	}
}

func TestAddNestedIssue(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	base := mustAdd(t, vpn, "base")

	wireguard := mustAdd(t, root.Find("vpn/base"), "wireguard")
	if root.Find("vpn/base/wireguard") != wireguard {
		t.Fatal("new nested issue was not reachable from root")
	}
	if wireguard.Parent() != base {
		t.Fatal("new issue has incorrect parent")
	}
}

func TestEditNestedIssue(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	base := mustAdd(t, vpn, "base")
	ssh := mustAdd(t, base, "ssh")

	if err := ssh.Rename("ssh-setup"); err != nil {
		t.Fatal(err)
	}
	if err := ssh.SetStatus(Done); err != nil {
		t.Fatal(err)
	}
	ssh.Description = "SSH configured"

	if root.Find("vpn/base/ssh-setup") != ssh {
		t.Fatal("renamed issue not found at new path")
	}
	if root.Find("vpn/base/ssh") != nil {
		t.Fatal("old path still resolves")
	}
	if ssh.Status != Done || ssh.Description != "SSH configured" {
		t.Fatal("issue properties were not updated")
	}
}

func TestSearchDuplicateNamesInDifferentBranches(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	infra := mustAdd(t, root, "infra")
	mustAdd(t, vpn, "setup")
	mustAdd(t, infra, "setup")

	results := root.Search("setup")
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Path() != "work/vpn/setup" || results[1].Path() != "work/infra/setup" {
		t.Fatalf("unexpected search results: %q, %q", results[0].Path(), results[1].Path())
	}
}

func TestMoveSubtreeByDetachAndAttach(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	infra := mustAdd(t, root, "infra")
	base := mustAdd(t, vpn, "base")

	if err := vpn.Detach(); err != nil {
		t.Fatal(err)
	}
	if err := infra.Attach(vpn); err != nil {
		t.Fatal(err)
	}

	if root.Find("vpn") != nil {
		t.Fatal("old location still resolves")
	}
	if root.Find("infra/vpn/base") != base {
		t.Fatal("moved subtree was not preserved")
	}
}

func TestDetachSubtree(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	base := mustAdd(t, vpn, "base")

	if err := vpn.Detach(); err != nil {
		t.Fatal(err)
	}
	if root.Find("vpn") != nil {
		t.Fatal("detached branch is still reachable from root")
	}
	if vpn.Find("base") != base {
		t.Fatal("detaching parent must preserve its subtree")
	}
	if vpn.Root() != vpn {
		t.Fatal("detached issue must become its own root")
	}
}

func TestChildrenReturnsSliceCopy(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")

	children := root.Children()
	children[0] = NewIssue("corrupted")

	if root.Children()[0] != vpn {
		t.Fatal("caller modified internal children slice")
	}
}

func TestRejectDuplicateSibling(t *testing.T) {
	root := NewIssue("work")
	mustAdd(t, root, "vpn")

	if _, err := root.Add("vpn"); err == nil {
		t.Fatal("duplicate sibling name was allowed")
	}
}

func TestRejectInvalidName(t *testing.T) {
	root := NewIssue("work")

	for _, name := range []string{"", "  ", ".", "..", "vpn/base"} {
		if _, err := root.Add(name); err == nil {
			t.Errorf("invalid name %q was accepted", name)
		}
	}
}

func TestRejectCycle(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	base := mustAdd(t, vpn, "base")

	if err := base.Attach(root); err == nil {
		t.Fatal("cyclic hierarchy was allowed")
	}
}

func TestRejectSecondParent(t *testing.T) {
	root := NewIssue("work")
	vpn := mustAdd(t, root, "vpn")
	infra := mustAdd(t, root, "infra")
	base := mustAdd(t, vpn, "base")

	if err := infra.Attach(base); err == nil {
		t.Fatal("issue with an existing parent was attached again")
	}
}

func TestRenameRejectsDuplicateSibling(t *testing.T) {
	root := NewIssue("work")
	mustAdd(t, root, "vpn")
	infra := mustAdd(t, root, "infra")

	if err := infra.Rename("vpn"); err == nil {
		t.Fatal("rename created duplicate sibling name")
	}
}

func TestSetStatus(t *testing.T) {
	issue := NewIssue("ssh")

	if err := issue.SetStatus(Active); err != nil {
		t.Fatal(err)
	}
	if issue.Status != Active {
		t.Fatal("status was not updated")
	}
	if err := issue.SetStatus(Status("blocked")); err == nil {
		t.Fatal("unsupported status was accepted")
	}
}
