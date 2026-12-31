package Area4hexagon

import "errors"
const sqrt3 = 1.7320508075688772

func RegularHexagon(SideLength float64) (float64, error) {
	if SideLength <= 0 {
        return 0, errors.New("side length must be positive")	
	}
	return  3 * sqrt3 * SideLength * SideLength / 2, nil
}