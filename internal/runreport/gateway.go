package runreport

import (
	"bufio"
	"io"
	"strings"
	"time"
)

const membershipMarker = "[GATEWAY] routing membership search_replicas="

// MembershipChange is one change of the gateway's routing pool: the time, on the gateway
// machine's clock, and the search backends (address:port) it routes to from then on.
type MembershipChange struct {
	At       time.Time
	Backends []string
}

// ParseGateway reads a gateway container log and keeps its routing membership lines.
func ParseGateway(reader io.Reader) ([]MembershipChange, error) {
	changes := []MembershipChange{}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		stamp, members, found := strings.Cut(scanner.Text(), " "+membershipMarker)
		if !found {
			continue
		}
		if at, isTime := parseTime(strings.TrimSpace(stamp)); isTime {
			changes = append(changes, MembershipChange{At: at, Backends: parseList(members)})
		}
	}
	return changes, scanner.Err()
}
