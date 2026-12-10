package style

// ComponentRole says which kind of quantity a color component is, so that a
// missing component can move to the component of the same kind when a color
// changes space (CSS Color 4 section 13.4, the analogous components).
type ComponentRole uint8

// The component roles. HWB whiteness and blackness have no analogue in any
// other space; RoleNone is also what an out-of-range index reports.
const (
	RoleNone         ComponentRole = iota
	RoleRed                        // red, and X of the XYZ spaces
	RoleGreen                      // green, and Y
	RoleBlue                       // blue, and Z
	RoleLightness                  // lightness of hsl, lab, lch, oklab and oklch
	RoleColorfulness               // saturation of hsl, chroma of lch and oklch
	RoleHue                        // hue of hsl, hwb, lch and oklch
	RoleOpponentA                  // a of lab and oklab
	RoleOpponentB                  // b of lab and oklab
)

// RoleOf returns the role of component i (0 to 2) of space sp.
func RoleOf(sp Space, i int) ComponentRole {
	if i < 0 || i > 2 {
		return RoleNone
	}
	switch sp {
	case Lab, OKLab:
		return [3]ComponentRole{RoleLightness, RoleOpponentA, RoleOpponentB}[i]
	case LCH, OKLCH:
		return [3]ComponentRole{RoleLightness, RoleColorfulness, RoleHue}[i]
	case HSL:
		return [3]ComponentRole{RoleHue, RoleColorfulness, RoleLightness}[i]
	case HWB:
		return [3]ComponentRole{RoleHue, RoleNone, RoleNone}[i]
	}
	// The XYZ spaces count as super-saturated RGB spaces.
	return [3]ComponentRole{RoleRed, RoleGreen, RoleBlue}[i]
}

// carriedMissing returns the missing set of a color converted from space from
// to space to, given the source's missing bits: a missing component stays
// missing in the component of the same role, and when every component of the
// source that has no counterpart is missing, so are all the components of the
// target that have none (the remaining components form an analogous set).
func carriedMissing(from, to Space, miss uint8) (out uint8) {
	if miss == 0 {
		return 0
	}
	var srcRest, dstRest uint8
	for i := 0; i < 3; i++ {
		rs := RoleOf(from, i)
		matched := false
		for j := 0; j < 3; j++ {
			if rs != RoleNone && rs == RoleOf(to, j) {
				matched = true
				if miss&(1<<i) != 0 {
					out |= 1 << j
				}
			}
		}
		if !matched {
			srcRest |= 1 << i
		}
	}
	for j := 0; j < 3; j++ {
		rt := RoleOf(to, j)
		matched := false
		for i := 0; i < 3; i++ {
			if rt != RoleNone && rt == RoleOf(from, i) {
				matched = true
			}
		}
		if !matched {
			dstRest |= 1 << j
		}
	}
	if srcRest != 0 && miss&srcRest == srcRest {
		out |= dstRest
	}
	return out
}
