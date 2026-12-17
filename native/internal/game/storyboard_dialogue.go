package game

import (
	"slices"
	"strings"

	"github.com/openkakutou/character/storyboard"
)

// The dialogue of a scene is its text layers in the order a skip walks them
// (storyboard.go:734-819 and 874-910 @ 54d4148a): a skip brings the next
// layer to its start, finishes its typing, then moves on to the following
// layer; once every layer is done a skip advances the scene.

// buildDialogue lists the scene's text layers by start time, then by the
// number in their key, then by key (buildDialogueQueue, storyboard.go:
// 734-780). A layer is in it with text, whether its font loaded or not.
func (p *StoryboardPlayer) buildDialogue(scene *storyboard.Scene) {
	p.dialogue, p.dialoguePos = p.dialogue[:0], 0
	for i, t := range p.texts[p.scene] {
		if t != nil {
			p.dialogue = append(p.dialogue, i)
		}
	}
	slices.SortStableFunc(p.dialogue, func(a, b int) int {
		la, lb := &scene.Layers[a], &scene.Layers[b]
		if la.StartTime != lb.StartTime {
			return la.StartTime - lb.StartTime
		}
		if ia, ib := dialogueIndex(la.Key), dialogueIndex(lb.Key); ia != ib {
			return ia - ib
		}
		return strings.Compare(strings.ToLower(la.Key), strings.ToLower(lb.Key))
	})
}

// syncDialogue moves the cursor past the layers whose window is over
// (syncDialoguePosToTime, storyboard.go:782-800).
func (p *StoryboardPlayer) syncDialogue(scene *storyboard.Scene) {
	for p.dialoguePos < len(p.dialogue) {
		layer := &scene.Layers[p.dialogue[p.dialoguePos]]
		if layer.EndTime > 0 && p.counter >= layer.EndTime {
			p.dialoguePos++
			continue
		}
		break
	}
}

// skipDialogue answers a skip press (storyboard.go:882-910) and reports
// whether the skip advances the scene: it does when no layer is left.
// 1) a layer that has not started yet is brought to its start, 2) one that is
// typing is finished, 3) one that is typed gives way to the next, which is
// brought to its start.
func (p *StoryboardPlayer) skipDialogue(scene *storyboard.Scene) bool {
	if p.dialoguePos >= len(p.dialogue) {
		return true
	}
	index := p.dialogue[p.dialoguePos]
	layer, t := &scene.Layers[index], p.texts[p.scene][index]
	switch {
	case p.counter < layer.StartTime:
		p.counter = layer.StartTime - 1
	case (layer.EndTime <= 0 || p.counter < layer.EndTime) && !t.full:
		p.revealText(t)
	default:
		p.dialoguePos++
		p.syncDialogue(scene)
		if p.dialoguePos >= len(p.dialogue) {
			return true
		}
		if next := &scene.Layers[p.dialogue[p.dialoguePos]]; p.counter < next.StartTime {
			p.counter = next.StartTime - 1
		}
	}
	return false
}
