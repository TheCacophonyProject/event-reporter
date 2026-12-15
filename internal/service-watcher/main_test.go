package servicewatcher

import (
	"reflect"
	"testing"
)

func TestParseLogsWithNoEntries(t *testing.T) {
	// What journalctl prints for a unit that has nothing in the journal (yet). It used to be
	// an "unexpected end of JSON input" error, which ended the service watcher.
	for _, out := range []string{"", "\n", "\n\n"} {
		logs, failed, err := parseLogs([]byte(out))
		if err != nil {
			t.Errorf("parseLogs(%q) returned an error: %v", out, err)
		}
		if len(logs) != 0 || failed {
			t.Errorf("parseLogs(%q) = %v, %v; want no logs and not failed", out, logs, failed)
		}
	}
}

func TestParseLogs(t *testing.T) {
	out := `{"_SYSTEMD_UNIT":"init.scope","MESSAGE":"Started thing.service - Thing."}
{"_SYSTEMD_UNIT":"thing.service","MESSAGE":"going wrong"}

{"_SYSTEMD_UNIT":"init.scope","MESSAGE":"thing.service: Failed with result 'exit-code'."}
`
	logs, failed, err := parseLogs([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Started thing.service - Thing.",
		"going wrong",
		"thing.service: Failed with result 'exit-code'.",
	}
	if !reflect.DeepEqual(logs, want) {
		t.Errorf("logs = %q, want %q", logs, want)
	}
	if !failed {
		t.Error("not failed, but the unit's last run failed")
	}
}

func TestParseLogsOnlyKeepsTheLastRun(t *testing.T) {
	out := `{"_SYSTEMD_UNIT":"thing.service","MESSAGE":"old"}
{"_SYSTEMD_UNIT":"init.scope","MESSAGE":"thing.service: Failed with result 'exit-code'."}
{"_SYSTEMD_UNIT":"init.scope","MESSAGE":"Started thing.service - Thing."}
{"_SYSTEMD_UNIT":"thing.service","MESSAGE":"new"}
`
	logs, failed, err := parseLogs([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Started thing.service - Thing.", "new"}
	if !reflect.DeepEqual(logs, want) {
		t.Errorf("logs = %q, want %q", logs, want)
	}
	if failed {
		t.Error("failed, but it was started again since")
	}
}

func TestParseLogsRejectsGarbage(t *testing.T) {
	if _, _, err := parseLogs([]byte("not json\n")); err == nil {
		t.Error("no error for a line that isn't JSON")
	}
}
