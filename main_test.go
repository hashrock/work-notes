package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTaskLifecycle(t *testing.T) {
	notes := t.TempDir()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	must := func(args ...string) {
		t.Helper()
		if err := run(notes, args, now); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}

	must("new", "fix-login", "ログインを直す")
	must("next", "fix-login", "PR 本文")
	must("record", "fix-login", "simplify", "指摘 2 件を反映")
	must("body", "fix-login", "セッション切れでログイン画面に戻らない")
	must("todo", "fix-login", "再現テスト")
	must("todo", "fix-login", "修正")
	must("check", "fix-login", "1")
	must("link", "fix-login", "owner/repo#12")
	must("link", "fix-login", "owner/repo#12") // 重複は足さない
	must("status", "fix-login", "done")

	dir, _ := find(notes, "fix-login")
	got, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "ログインを直す" || got.Next != "PR 本文" || got.Status != "done" ||
		len(got.Records) != 1 || got.Records[0].What != "simplify" ||
		got.Body == "" || len(got.Todos) != 2 || !got.Todos[0].Done || got.Todos[1].Done ||
		len(got.Links) != 1 {
		t.Fatalf("unexpected task: %+v", got)
	}

	// CLI が知らない項目は更新しても残る
	got.raw["column"] = []byte(`"doing"`)
	if err := save(dir, got); err != nil {
		t.Fatal(err)
	}
	must("next", "fix-login", "マージ待ち")
	if got, _ := load(dir); string(got.raw["column"]) != `"doing"` || got.Next != "マージ待ち" {
		t.Fatalf("unknown field lost: %+v", got)
	}

	for _, args := range [][]string{
		{"new", "fix-login", "重複"},
		{"status", "fix-login", "waiting"},
		{"next", "missing", "x"},
		{"check", "fix-login", "3"},
		{"check", "fix-login", "x"},
	} {
		if run(notes, args, now) == nil {
			t.Errorf("%v: want error", args)
		}
	}
}

func TestDueProjectPlanned(t *testing.T) {
	notes := t.TempDir()
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.Local)
	must := func(args ...string) Task {
		t.Helper()
		if err := run(notes, args, now); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		dir, _ := find(notes, "app")
		got, _ := load(dir)
		return got
	}

	must("new", "app", "アプリ")
	if got := must("status", "app", "planned"); got.Status != "planned" {
		t.Fatalf("status: %+v", got)
	}
	if got := must("due", "app", "12/20"); got.Due != "2026-12-20" || got.Start != "2026-12-05" {
		t.Fatalf("due without --start: %+v", got)
	}
	if got := must("due", "app", "+7", "--start", "tomorrow"); got.Due != "2026-12-12" || got.Start != "2026-12-06" {
		t.Fatalf("due with --start: %+v", got)
	}
	// 着手予定日は期限より後にならない
	if got := must("due", "app", "today", "--start", "2027-01-10"); got.Due != "2026-12-05" || got.Start != "2026-12-05" {
		t.Fatalf("start after due: %+v", got)
	}
	if got := must("due", "app", "false"); got.Due != "" || got.Start != "" {
		t.Fatalf("due false: %+v", got)
	}

	home, _ := os.UserHomeDir()
	if got := must("project", "app", filepath.Join(home, "code", "app")); got.Project != "~/code/app" {
		t.Fatalf("project: %+v", got)
	}
	if got := must("project", "app", "/tmp/../srv/app"); got.Project != "/srv/app" {
		t.Fatalf("project outside home: %+v", got)
	}
	if got := must("project", "app", "false"); got.Project != "" {
		t.Fatalf("project false: %+v", got)
	}

	for _, args := range [][]string{
		{"due", "app", "2/30"},
		{"due", "app", "someday"},
		{"due", "app", "12/20", "--start"},
		{"due", "app", "12/20", "--from", "today"},
		{"due", "app", "12/20", "--start", "x"},
	} {
		if run(notes, args, now) == nil {
			t.Errorf("%v: want error", args)
		}
	}
}

func TestParseDate(t *testing.T) {
	now := time.Date(2026, 12, 5, 23, 0, 0, 0, time.Local)
	for in, want := range map[string]string{
		"2026-12-20": "2026-12-20",
		"2027/1/3":   "2027-01-03",
		"12/20":      "2026-12-20",
		"1/10":       "2027-01-10", // 半年以上前になるので来年
		"7-1":        "2026-07-01", // 半年以内なら今年
		"+0":         "2026-12-05",
		"+30":        "2027-01-04",
		"Today":      "2026-12-05",
		"明日":         "2026-12-06",
	} {
		if got, err := parseDate(in, now); err != nil || got != want {
			t.Errorf("%s: got %q %v, want %s", in, got, err, want)
		}
	}
	for _, in := range []string{"13/1", "2/29", "1", "", "a/b"} {
		if got, err := parseDate(in, now); err == nil {
			t.Errorf("%s: got %q, want error", in, got)
		}
	}
}

func TestDueLabel(t *testing.T) {
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.Local)
	for due, want := range map[string]string{
		"":           "-",
		"2026-12-05": "2026-12-05(今日まで)",
		"2026-12-08": "2026-12-08(あと3日)",
		"2026-12-01": "2026-12-01(4日超過)",
	} {
		if got := dueLabel(Task{Due: due}, now); got != want {
			t.Errorf("%q: got %q, want %q", due, got, want)
		}
	}
}
