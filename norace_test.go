//go:build !race

package onehtml_test

// raceScale loosens the wall-clock bounds of the stress tests under the race detector.
const raceScale = 1
