package category

import (
	"testing"

	"nexforum--git/pkg/idgen"
)

func TestWouldCycle(t *testing.T) {
	// 简单链：3 -> 2 -> 1 -> 0
	chain := map[idgen.ID]idgen.ID{3: 2, 2: 1, 1: 0}
	parentOf := func(id idgen.ID) (idgen.ID, error) { return chain[id], nil }

	cases := []struct {
		name         string
		self, parent idgen.ID
		want         bool
	}{
		{"直接挂到自己", 1, 1, true},
		{"挂到自己的下级", 1, 3, true},
		{"挂到自己的上级", 3, 1, false},
		{"根节点互相独立", 9, 0, false},
	}
	for _, tc := range cases {
		got, err := wouldCycle(tc.self, tc.parent, parentOf)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestWouldCycle_MalformedLoop(t *testing.T) {
	// 与 self 无关的脏环：5 -> 6 -> 5，必须终止且判定不成环。
	loop := map[idgen.ID]idgen.ID{5: 6, 6: 5}
	parentOf := func(id idgen.ID) (idgen.ID, error) { return loop[id], nil }
	if got, err := wouldCycle(1, 5, parentOf); err != nil || got {
		t.Fatalf("malformed loop: got (%v, %v), want (false, nil)", got, err)
	}
}

func TestBuildTree(t *testing.T) {
	rows := []Category{
		{Name: "root-b"},
		{Name: "root-a"},
		{Name: "child-1"},
	}
	rows[0].ID = 2
	rows[1].ID = 1
	rows[2].ID = 3
	rows[2].ParentID = 1

	tree := buildTree(rows)
	if len(tree) != 2 {
		t.Fatalf("roots = %d, want 2", len(tree))
	}
	if tree[0].Name != "root-b" || tree[1].Name != "root-a" {
		t.Errorf("order = %s,%s, want root-b,root-a", tree[0].Name, tree[1].Name)
	}
	if len(tree[1].Children) != 1 || tree[1].Children[0].Name != "child-1" {
		t.Errorf("children of root-a = %+v", tree[1].Children)
	}
	if tree[0].Children == nil {
		t.Error("children must be non-nil array")
	}
}
