package category

import "nexforum--git/pkg/idgen"

// Node 是树形分类节点，Children 恒为非 nil 数组，前端可直接遍历。
type Node struct {
	View
	Children []Node `json:"children"`
}

// buildTree 把扁平分类组装成树；父节点不在集合中的视为根。
func buildTree(rows []Category) []Node {
	nodes := make(map[idgen.ID]*Node, len(rows))
	for i := range rows {
		v := toView(&rows[i])
		nodes[rows[i].ID] = &Node{View: v}
	}
	children := make(map[idgen.ID][]*Node, len(rows))
	roots := make([]*Node, 0, len(rows))
	for i := range rows {
		n := nodes[rows[i].ID]
		if p := rows[i].ParentID; p != 0 && nodes[p] != nil {
			children[p] = append(children[p], n)
		} else {
			roots = append(roots, n)
		}
	}
	var build func(*Node) Node
	build = func(n *Node) Node {
		out := Node{View: n.View, Children: []Node{}}
		for _, c := range children[n.ID] {
			out.Children = append(out.Children, build(c))
		}
		return out
	}
	out := make([]Node, 0, len(roots))
	for _, r := range roots {
		out = append(out, build(r))
	}
	return out
}
