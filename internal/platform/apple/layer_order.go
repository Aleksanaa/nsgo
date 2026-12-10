package apple

// SublayerInsertIndex returns the insertion index in a layer's sublayers array
// (after excluding skipIdx, or -1 if not present) that keeps a layer with
// zPosition z ordered for CALayer.renderInContext:.
//
// It inserts immediately after the last remaining sublayer with zPosition <= z,
// preserving FIFO order among equal zPositions and keeping content, selection,
// and span-background layers ordered even if another helper inserted a higher-z
// layer at index 0.
func SublayerInsertIndex(existingZ []float64, skipIdx int, z float64) uint32 {
	var pos, insertAt uint32
	for i, subZ := range existingZ {
		if i == skipIdx {
			continue
		}
		pos++
		if subZ <= z {
			insertAt = pos
		}
	}
	return insertAt
}
