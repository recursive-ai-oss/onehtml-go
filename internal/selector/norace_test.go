//go:build !race

package selector

// raceScale loosens the wall-clock bounds of the stress tests under the race detector.
const raceScale = 1
