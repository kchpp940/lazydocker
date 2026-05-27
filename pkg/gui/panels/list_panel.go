package panels

import (
	"sort"

	"github.com/jesseduffield/gocui"
	lcUtils "github.com/jesseduffield/lazycore/pkg/utils"
)

type ListPanel[T comparable] struct {
	SelectedIdx    int
	SelectedIndices map[int]bool
	List           *FilteredList[T]
	View           *gocui.View
}

func (self *ListPanel[T]) SetSelectedLineIdx(value int) {
	clampedValue := 0
	if self.List.Len() > 0 {
		clampedValue = lcUtils.Clamp(value, 0, self.List.Len()-1)
	}

	self.SelectedIdx = clampedValue
}

func (self *ListPanel[T]) clampSelectedLineIdx() {
	clamped := lcUtils.Clamp(self.SelectedIdx, 0, self.List.Len()-1)

	if clamped != self.SelectedIdx {
		self.SelectedIdx = clamped
	}
}

// moves the cursor up or down by the given amount (up for negative values)
func (self *ListPanel[T]) moveSelectedLine(delta int) {
	self.SetSelectedLineIdx(self.SelectedIdx + delta)
}

func (self *ListPanel[T]) SelectNextLine() {
	self.moveSelectedLine(1)
}

func (self *ListPanel[T]) SelectPrevLine() {
	self.moveSelectedLine(-1)
}

func (self *ListPanel[T]) ToggleSelect() {
	if self.SelectedIndices == nil {
		self.SelectedIndices = make(map[int]bool)
	}
	if self.SelectedIndices[self.SelectedIdx] {
		delete(self.SelectedIndices, self.SelectedIdx)
	} else {
		self.SelectedIndices[self.SelectedIdx] = true
	}
}

func (self *ListPanel[T]) ClearSelection() {
	self.SelectedIndices = nil
}

func (self *ListPanel[T]) HasSelection() bool {
	return len(self.SelectedIndices) > 0
}

func (self *ListPanel[T]) GetSelectedItems() []T {
	if self.SelectedIndices == nil || len(self.SelectedIndices) == 0 {
		item, ok := self.List.TryGet(self.SelectedIdx)
		if !ok {
			return nil
		}
		return []T{item}
	}

	indices := make([]int, 0, len(self.SelectedIndices))
	for idx := range self.SelectedIndices {
		indices = append(indices, idx)
	}
	sort.Ints(indices)

	items := make([]T, 0, len(indices))
	for _, idx := range indices {
		item, ok := self.List.TryGet(idx)
		if ok {
			items = append(items, item)
		}
	}
	return items
}
