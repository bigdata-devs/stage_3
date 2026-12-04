package runreport

import "time"

type countPoint struct {
	At    time.Time
	Count int
}

// PoolChanges is how a pool of search backends (the probe's ready instances or the gateway's
// routing pool) reacted to a fault: its size when the first machine fell, its smallest size
// while the machines were down, when it first shrank and when it reached that smallest size, and
// when it first grew again and when it was back to its size before the fault. Zero times mean it
// did not happen.
type PoolChanges struct {
	Before    int
	Smallest  int
	FirstLeft time.Time
	AllLeft   time.Time
	FirstBack time.Time
	AllBack   time.Time
	Observed  bool
}

func readyPoints(changes []ReadyChange) []countPoint {
	points := make([]countPoint, 0, len(changes))
	for _, change := range changes {
		points = append(points, countPoint{At: change.At, Count: len(change.Instances)})
	}
	return points
}

func routingPoints(changes []MembershipChange) []countPoint {
	points := make([]countPoint, 0, len(changes))
	for _, change := range changes {
		points = append(points, countPoint{At: change.At, Count: len(change.Backends)})
	}
	return points
}

func countAt(points []countPoint, moment time.Time) (int, bool) {
	count, found := 0, false
	for _, point := range points {
		if !point.At.After(moment) {
			count, found = point.Count, true
		}
	}
	return count, found
}

func poolChanges(points []countPoint, kill time.Time, restore time.Time) PoolChanges {
	before, found := countAt(points, kill)
	if !found || kill.IsZero() {
		return PoolChanges{}
	}
	changes := PoolChanges{Before: before, Smallest: smallestBetween(points, kill, restore, before), Observed: true}
	for _, point := range points {
		changes.record(point, kill, restore)
	}
	return changes
}

func smallestBetween(points []countPoint, from time.Time, to time.Time, start int) int {
	smallest := start
	for _, point := range points {
		if point.At.After(from) && (to.IsZero() || point.At.Before(to)) {
			smallest = min(smallest, point.Count)
		}
	}
	return smallest
}

func (changes *PoolChanges) record(point countPoint, kill time.Time, restore time.Time) {
	if !point.At.After(kill) {
		return
	}
	if changes.FirstLeft.IsZero() && point.Count < changes.Before {
		changes.FirstLeft = point.At
	}
	if changes.AllLeft.IsZero() && point.Count == changes.Smallest && changes.Smallest < changes.Before {
		changes.AllLeft = point.At
	}
	if restore.IsZero() || point.At.Before(restore) {
		return
	}
	if changes.FirstBack.IsZero() && point.Count > changes.Smallest {
		changes.FirstBack = point.At
	}
	if changes.AllBack.IsZero() && point.Count >= changes.Before {
		changes.AllBack = point.At
	}
}
