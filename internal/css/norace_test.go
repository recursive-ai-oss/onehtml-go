//go:build !race

package css

// raceScale loosens the wall-clock bounds of the stress tests under the race detector.
const raceScale = 1
