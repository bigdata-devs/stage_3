package runreport

import (
	"bufio"
	"io"
	"maps"
	"slices"
	"strconv"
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

// GatewayAnswer is one request line of the gateway's access log (deploy/gateway/nginx.conf): when
// it ended, to the second, on the gateway machine's clock; its status; the instances it tried, in
// order, more than one when the gateway retried it on another instance (statement §5.2); and the
// snapshot the answer came from (Design A; 0 when the instance named none).
type GatewayAnswer struct {
	At           time.Time
	Status       int
	Upstreams    []string
	IndexVersion int
	Stale        bool
}

// Retried reports whether the gateway sent the request to more than one instance.
func (answer GatewayAnswer) Retried() bool {
	return len(answer.Upstreams) > 1
}

// GatewayLog is what a gateway container log holds: the routing membership changes and the
// request lines.
type GatewayLog struct {
	Membership []MembershipChange
	Answers    []GatewayAnswer
}

// ParseGateway reads a gateway container log. It keeps the routing membership lines and the
// request lines, and marks an answer stale when it came from an older snapshot than the newest
// one the gateway had already answered with.
func ParseGateway(reader io.Reader) (GatewayLog, error) {
	log := GatewayLog{Membership: []MembershipChange{}, Answers: []GatewayAnswer{}}
	newest := 0
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if stamp, members, found := strings.Cut(line, " "+membershipMarker); found {
			if at, isTime := parseTime(strings.TrimSpace(stamp)); isTime {
				log.Membership = append(log.Membership, MembershipChange{At: at, Backends: parseList(members)})
			}
			continue
		}
		answer, isAnswer := parseGatewayAnswer(line)
		if !isAnswer {
			continue
		}
		answer.Stale = answer.Status == 200 && answer.IndexVersion > 0 && answer.IndexVersion < newest
		if answer.Status == 200 {
			newest = max(newest, answer.IndexVersion)
		}
		log.Answers = append(log.Answers, answer)
	}
	return log, scanner.Err()
}

func parseGatewayAnswer(line string) (GatewayAnswer, bool) {
	stamp, rest, found := strings.Cut(line, " request_id=")
	if !found {
		return GatewayAnswer{}, false
	}
	at, isTime := parseTime(stamp)
	_, afterRequest, closed := strings.Cut(rest, `" `)
	upstreams, hasUpstream := between(rest, " upstream=", " served_by=")
	if !isTime || !closed || !hasUpstream {
		return GatewayAnswer{}, false
	}
	fields := strings.Fields(afterRequest)
	if len(fields) == 0 {
		return GatewayAnswer{}, false
	}
	status, err := strconv.Atoi(fields[0])
	if err != nil {
		return GatewayAnswer{}, false
	}
	version, _ := between(rest, " index_version=", " ")
	indexVersion, _ := strconv.Atoi(version)
	return GatewayAnswer{At: at, Status: status, Upstreams: upstreamList(upstreams), IndexVersion: indexVersion}, true
}

func between(text string, start string, end string) (string, bool) {
	_, after, found := strings.Cut(text, start)
	if !found {
		return "", false
	}
	value, _, _ := strings.Cut(after, end)
	return value, true
}

func upstreamList(text string) []string {
	upstreams := []string{}
	for _, upstream := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' }) {
		if upstream != "-" && upstream != ":" {
			upstreams = append(upstreams, upstream)
		}
	}
	return upstreams
}

const answeringWindow = 30 * time.Second

// RoutingChanges lists the changes of the gateway's routing pool. The gateway logs its pool only
// when it changes, so a log collected from the start of the block may record none before the
// first kill: then the list starts with InferredPool.
func (run Run) RoutingChanges() []MembershipChange {
	inferred, found := run.InferredPool()
	if !found {
		return run.Membership
	}
	return append([]MembershipChange{inferred}, run.Membership...)
}

// InferredPool is the gateway's routing pool before the first kill when its log records no pool
// at or before that kill: the backends that answered searches through the gateway, with status
// 200, in the 30 s before the kill, dated at the start of those 30 s. Found is false when the log
// records the pool, when no machine was failed, or when no search was answered in those 30 s.
func (run Run) InferredPool() (MembershipChange, bool) {
	kill := run.FirstKill()
	if kill.IsZero() || slices.ContainsFunc(run.Membership, func(change MembershipChange) bool { return !change.At.After(kill) }) {
		return MembershipChange{}, false
	}
	from := kill.Add(-answeringWindow)
	backends := answeringBackends(run.GatewayAnswers, from, kill)
	if len(backends) == 0 {
		return MembershipChange{}, false
	}
	return MembershipChange{At: from, Backends: backends}, true
}

func answeringBackends(answers []GatewayAnswer, from time.Time, to time.Time) []string {
	answering := map[string]bool{}
	for _, answer := range answers {
		if answer.Status == 200 && len(answer.Upstreams) > 0 && !answer.At.Before(from) && answer.At.Before(to) {
			answering[answer.Upstreams[len(answer.Upstreams)-1]] = true
		}
	}
	return slices.Sorted(maps.Keys(answering))
}
