package Area4hexagon
const sqrt3 = 1.7320508075688772

func RegularHexagon(SideLength float64) (float64, error) {
	a := 3.0 * SideLength * SideLength
	b := a * sqrt3
	c := b / 2.0
	return c, nil
}