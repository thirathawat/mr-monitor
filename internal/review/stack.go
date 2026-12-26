package review

// branchKey names a branch of a project.
type branchKey struct {
	project string
	branch  string
}

// linkStacks notes on each open item which other open one it is stacked on.
func linkStacks(items []Item) {
	bySource := map[branchKey]*MergeRequest{}
	for i, item := range items {
		if item.State == StateOpen && !item.IsFromFork {
			bySource[branchKey{item.Project, item.SourceBranch}] = &items[i].MergeRequest
		}
	}
	for i, item := range items {
		if item.State == StateOpen {
			items[i].Base = bySource[branchKey{item.Project, item.TargetBranch}]
		}
	}
}

// gatherStacks puts the items of a stack next to each other, from the base up. A
// stack stands where its first item stood. The items between them can be in another
// group, so all holds the items of every one.
func gatherStacks(group, all []Item) []Item {
	byID := map[int64]Item{}
	above := map[int64][]Item{}
	for _, item := range all {
		byID[item.ID] = item
		if item.Base != nil {
			above[item.Base.ID] = append(above[item.Base.ID], item)
		}
	}
	isInGroup := map[int64]bool{}
	for _, item := range group {
		isInGroup[item.ID] = true
	}
	var gathered []Item
	isPlaced := map[int64]bool{}
	var place func(Item)
	place = func(item Item) {
		if isPlaced[item.ID] {
			return
		}
		isPlaced[item.ID] = true
		if isInGroup[item.ID] {
			gathered = append(gathered, item)
		}
		for _, next := range above[item.ID] {
			place(next)
		}
	}
	for _, item := range group {
		place(bottomOf(item, byID))
	}
	return gathered
}

// bottomOf goes down a stack to its base. Two branches can lead to each other, so
// it stops before it comes to an item again.
func bottomOf(item Item, byID map[int64]Item) Item {
	isSeen := map[int64]bool{item.ID: true}
	for item.Base != nil && !isSeen[item.Base.ID] {
		item = byID[item.Base.ID]
		isSeen[item.ID] = true
	}
	return item
}
