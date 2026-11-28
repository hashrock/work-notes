package main

import (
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
