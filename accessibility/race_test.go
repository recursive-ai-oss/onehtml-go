//go:build race

package accessibility_test

// raceScale loosens the wall-clock bounds of the stress tests: the race
// detector slows them by an order of magnitude or more, more on shared CI runners.
const raceScale = 10
