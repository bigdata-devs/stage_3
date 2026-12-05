package runreport

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func at(text string) time.Time {
	moment, _ := time.Parse(time.RFC3339Nano, text)
	return moment.UTC()
}

func TestParseLogfmtReadsQuotedAndBareValues(t *testing.T) {
	fields := parseLogfmt(`time=2026-12-04T23:12:33.646Z level=INFO msg="[CONTROL] ready search instances" batch=fault-1 ` +
		`instances="[a b]" note="say \"hi\"" empty=`)

	want := map[string]string{"time": "2026-12-04T23:12:33.646Z", "level": "INFO", "msg": "[CONTROL] ready search instances",
		"batch": "fault-1", "instances": "[a b]", "note": `say "hi"`, "empty": ""}
	if !reflect.DeepEqual(fields, want) {
		t.Fatalf("fields = %v, want %v", fields, want)
	}
}

func TestParseBlockSeparatesSettingsTimesAndExits(t *testing.T) {
	block, err := ParseBlock(strings.NewReader("run r1\nblock fault\nfailed pc-1424,pc-1416\nk6 grafana/k6:2.4.0 (docker)\n" +
		"clients 25 levels 1,25 repetitions 3 ramp_s 10\nsecond_0 2026-12-04T10:00:00.000Z\nk6_fault_exit 103\n"))

	if err != nil {
		t.Fatal(err)
	}
	if block.Kind() != "fault" || block.Settings["k6"] != "grafana/k6:2.4.0 (docker)" || block.Settings["repetitions"] != "3" {
		t.Fatalf("settings = %v", block.Settings)
	}
	if !reflect.DeepEqual(block.FailedMachines(), []string{"pc-1424", "pc-1416"}) || block.Exits["k6_fault"] != 103 {
		t.Fatalf("failed %v, exits %v", block.FailedMachines(), block.Exits)
	}
	if !block.Origin().Equal(at("2026-12-04T10:00:00Z")) {
		t.Fatalf("origin = %v, want second 0", block.Origin())
	}
}

func TestParseFaultKeepsTheTimesOfTheKillAndTheRestoration(t *testing.T) {
	fault, err := ParseFault(strings.NewReader("run r1\nmachine pc-1424\nplanned_kill_at 2026-12-04T10:01:00.000Z\n" +
		"kill_started_at 2026-12-04T10:01:00.004Z\nkilled boogle-pc-1424-worker-1,boogle-pc-1424-consul-1\n" +
		"restore_started_at 2026-12-04T10:03:00.002Z\nhealthy_at 2026-12-04T10:03:20.500Z\n"))

	if err != nil {
		t.Fatal(err)
	}
	if fault.Machine != "pc-1424" || len(fault.Killed) != 2 || !fault.Healthy.Equal(at("2026-12-04T10:03:20.5Z")) {
		t.Fatalf("fault = %+v", fault)
	}
}

func TestParseControlCollectsReadinessBatchAndReconcileLines(t *testing.T) {
	log, err := ParseControl("batch", strings.NewReader(
		`time=2026-12-04T10:00:00.100Z level=INFO msg="[CONTROL] ready search instances" instances="[s-1 s-2]"`+"\n"+
			`time=2026-12-04T10:00:00.200Z level=INFO msg="[CONTROL] batch submitted" books=20`+"\n"+
			`time=2026-12-04T10:01:02.300Z level=INFO msg="[CONTROL] ready search instances" instances=[s-1]`+"\n"+
			`time=2026-12-04T10:08:00Z level=INFO msg="[CONTROL] batch finished" batch=fault-1 instances="map[s-1:pc-1415 s-2:pc-1424]"`+"\n"+
			`time=2026-12-04T10:08:01Z level=INFO msg="[CONTROL] task retried" kind=index book_id=7 attempts=2 owner=pc-1415`+"\n"+
			`time=2026-12-04T10:08:02Z level=ERROR msg="control stopped" error="no primary"`+"\n"))

	if err != nil {
		t.Fatal(err)
	}
	if len(log.ReadyChanges) != 2 || !reflect.DeepEqual(log.ReadyChanges[1].Instances, []string{"s-1"}) {
		t.Fatalf("ready changes = %+v", log.ReadyChanges)
	}
	if !log.Submitted.Equal(at("2026-12-04T10:00:00.2Z")) || log.InstanceNodes()["s-2"] != "pc-1424" {
		t.Fatalf("submitted %v, nodes %v", log.Submitted, log.InstanceNodes())
	}
	if len(log.Retried) != 1 || log.Retried[0]["owner"] != "pc-1415" || len(log.Errors) != 1 {
		t.Fatalf("retried %v, errors %v", log.Retried, log.Errors)
	}
}

func TestParseK6RawKeepsSearchesOutsideSetupAndClientCounts(t *testing.T) {
	raw := "metric_name,timestamp,metric_value,check,error,error_code,expected_response,group,method,name,scenario,status,extra_tags,metadata\n" +
		"http_req_duration,1796425110820,13.4,,,,true,::setup,GET,smoke test,,200,,\n" +
		"http_req_duration,1796425111000,80.5,,,,true,,GET,GET /search,default,200,,\n" +
		"http_req_duration,1796425111500,60000,,request timeout,1050,false,,GET,GET /search,default,0,,\n" +
		"vus,1796425111841,25.000000,,,,,,,,,,,\n"

	samples, err := ParseK6Raw(strings.NewReader(raw))

	if err != nil {
		t.Fatal(err)
	}
	if len(samples.Requests) != 2 || !samples.Requests[0].Succeeded() || !samples.Requests[1].TimedOut() {
		t.Fatalf("requests = %+v", samples.Requests)
	}
	if samples.Requests[0].Duration != 80500*time.Microsecond || !samples.Requests[0].At.Equal(time.UnixMilli(1796425111000)) {
		t.Fatalf("first request = %+v", samples.Requests[0])
	}
	if len(samples.Clients) != 1 || samples.Clients[0].Clients != 25 {
		t.Fatalf("clients = %+v", samples.Clients)
	}
}

func TestParseGatewayReadsSecondAndMillisecondStamps(t *testing.T) {
	gateway, err := ParseGateway(strings.NewReader("nginx: started\n" +
		"2026-12-02T12:55:41Z [GATEWAY] routing membership search_replicas=[]\n" +
		"2026-12-04T22:54:00.984Z [GATEWAY] routing membership search_replicas=[10.0.0.1:7000 10.0.0.2:7000]\n"))

	changes := gateway.Membership
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 || len(changes[0].Backends) != 0 || len(changes[1].Backends) != 2 {
		t.Fatalf("changes = %+v", changes)
	}
	if !changes[1].At.Equal(at("2026-12-04T22:54:00.984Z")) {
		t.Fatalf("second change at %v", changes[1].At)
	}
}

func TestParseClocksReadsOffsetsAndRejectsBadLines(t *testing.T) {
	offsets, err := ParseClocks(strings.NewReader("# offsets against pc-1427\npc-1424 12.5\npc-1415 -3\n"))
	if err != nil || offsets["pc-1424"] != 12500*time.Microsecond || offsets["pc-1415"] != -3*time.Millisecond {
		t.Fatalf("offsets = %v, %v", offsets, err)
	}
	if _, err := ParseClocks(strings.NewReader("pc-1424\n")); err == nil {
		t.Fatal("a line without its offset was accepted")
	}
}
