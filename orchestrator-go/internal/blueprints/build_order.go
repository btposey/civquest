package blueprints

import civquestv1 "github.com/btposey/civquest/orchestrator-go/internal/proto/v1"

// BuildOrder lists the blocks that build vm at the anchor, layer by layer from the bottom up.
// A block set by its other half is left out.
func BuildOrder(vm *VoxelMatrix, anchorX, anchorY, anchorZ int) []*civquestv1.BuildBlockIntent {
	if vm == nil || vm.Dimensions.Width <= 0 || vm.Dimensions.Height <= 0 || vm.Dimensions.Length <= 0 {
		return nil
	}
	var order []*civquestv1.BuildBlockIntent
	for y := vm.Dimensions.MinY; y < vm.Dimensions.MinY+vm.Dimensions.Height; y++ {
		for z := 0; z < vm.Dimensions.Length; z++ {
			for x := 0; x < vm.Dimensions.Width; x++ {
				state, err := vm.Get(x, y, z)
				if err != nil || state.IsAir() || SetByOtherHalf(state.String()) {
					continue
				}
				order = append(order, &civquestv1.BuildBlockIntent{
					TargetVoxel: &civquestv1.BlockPosProto{
						X: int32(anchorX + x), Y: int32(anchorY + y), Z: int32(anchorZ + z),
					},
					BlockStateString: state.String(),
				})
			}
		}
	}
	return order
}
