//go:build !race

package style

// raceScale loosens the wall-clock bounds of the stress tests under the race detector.
const raceScale = 1
