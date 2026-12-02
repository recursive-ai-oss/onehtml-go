//go:build !race

package accessibility_test

// raceScale loosens the wall-clock bounds of the stress tests under the race detector.
const raceScale = 1
