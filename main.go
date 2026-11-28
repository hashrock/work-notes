// work-notes は作業 1 件 = フォルダ 1 つの記録を扱う。使い方の正本は SKILL.md。
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

//go:embed SKILL.md
var skill string

type Task struct {
	Title   string   `json:"title"`
	Status  string   `json:"status"`
	Next    string   `json:"next"`
	Records []Record `json:"records"`
	// カードとして出す中身。どれも省略できる
	Body  string   `json:"body,omitempty"`
	Todos []Todo   `json:"todos,omitempty"`
	Links []string `json:"links,omitempty"`
	// 付箋アプリなどが足した項目。CLI は読まずにそのまま書き戻す
	raw map[string]json.RawMessage
}

type plainTask Task

func (t *Task) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, (*plainTask)(t)); err != nil {
		return err
	}
	return json.Unmarshal(b, &t.raw)
}

func (t Task) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(plainTask(t))
	if err != nil || len(t.raw) == 0 {
		return b, err
	}
	known := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &known); err != nil {
		return nil, err
	}
	merged := map[string]json.RawMessage{}
	for k, v := range t.raw {
		merged[k] = v
	}
	for k, v := range known {
		merged[k] = v
	}
	return json.Marshal(merged)
}

// やることの 1 行。カードのチェックリストになる
type Todo struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type Record struct {
	At   string `json:"at"`
	What string `json:"what"`
	Text string `json:"text"`
}

const usage = "usage: work-notes --skill | new <slug> <title> | path <slug> | next <slug> <text> | record <slug> <what> <text> | status <slug> <active|done|dropped> | body <slug> <text> | todo <slug> <text> | check <slug> <n> | link <slug> <target> | ls"

func main() {
	if err := run(notesDir(), os.Args[1:], time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "work-notes:", err)
		os.Exit(1)
	}
}

func notesDir() string {
	if d := os.Getenv("WORK_NOTES_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "work-notes")
}

func run(notes string, args []string, now time.Time) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, args := args[0], args[1:]
	want := map[string]int{"--skill": 0, "new": 2, "path": 1, "next": 2, "record": 3, "status": 2,
		"body": 2, "todo": 2, "check": 2, "link": 2, "ls": 0}
	n, ok := want[cmd]
	if !ok || len(args) != n {
		return errors.New(usage)
	}

	switch cmd {
	case "--skill":
		fmt.Print(skill)
		return nil
	case "new":
		dir := filepath.Join(notes, now.Format("2006-01-02")+"-"+args[0])
		if _, err := os.Stat(dir); err == nil {
			return fmt.Errorf("exists: %s", dir)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := save(dir, Task{Title: args[1], Status: "active", Records: []Record{}}); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "context.md"), []byte("# "+args[1]+"\n"), 0o644); err != nil {
			return err
		}
		fmt.Println(dir)
		return nil
	case "path":
		dir, err := find(notes, args[0])
		if err == nil {
			fmt.Println(dir)
		}
		return err
	case "next":
		return update(notes, args[0], func(t *Task) error { t.Next = args[1]; return nil })
	case "record":
		return update(notes, args[0], func(t *Task) error {
			t.Records = append(t.Records, Record{At: now.Format(time.RFC3339), What: args[1], Text: args[2]})
			return nil
		})
	case "status":
		return update(notes, args[0], func(t *Task) error {
			switch args[1] {
			case "active", "done", "dropped":
				t.Status = args[1]
				return nil
			}
			return fmt.Errorf("bad status: %s", args[1])
		})
	case "body":
		return update(notes, args[0], func(t *Task) error { t.Body = args[1]; return nil })
	case "todo":
		return update(notes, args[0], func(t *Task) error {
			t.Todos = append(t.Todos, Todo{Text: args[1]})
			return nil
		})
	case "check":
		return update(notes, args[0], func(t *Task) error {
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 || n > len(t.Todos) {
				return fmt.Errorf("bad todo number: %s (1..%d)", args[1], len(t.Todos))
			}
			t.Todos[n-1].Done = true
			return nil
		})
	case "link":
		return update(notes, args[0], func(t *Task) error {
			for _, l := range t.Links {
				if l == args[1] {
					return nil
				}
			}
			t.Links = append(t.Links, args[1])
			return nil
		})
	default: // ls
		paths, _ := filepath.Glob(filepath.Join(notes, "*", "task.json"))
		sort.Strings(paths)
		for _, p := range paths {
			if t, err := load(filepath.Dir(p)); err == nil && t.Status == "active" {
				fmt.Printf("%s\t%s\t%s\n", filepath.Base(filepath.Dir(p)), t.Title, t.Next)
			}
		}
		return nil
	}
}

// 同じ slug が複数あれば最新の日付のフォルダを返す。
func find(notes, slug string) (string, error) {
	dirs, _ := filepath.Glob(filepath.Join(notes, "*-"+slug))
	if len(dirs) == 0 {
		return "", fmt.Errorf("no task: %s", slug)
	}
	sort.Strings(dirs)
	return dirs[len(dirs)-1], nil
}

func update(notes, slug string, edit func(*Task) error) error {
	dir, err := find(notes, slug)
	if err != nil {
		return err
	}
	t, err := load(dir)
	if err != nil {
		return err
	}
	if err := edit(&t); err != nil {
		return err
	}
	return save(dir, t)
}

func load(dir string) (Task, error) {
	var t Task
	b, err := os.ReadFile(filepath.Join(dir, "task.json"))
	if err != nil {
		return t, err
	}
	return t, json.Unmarshal(b, &t)
}

// 付箋アプリが読みかけを掴まないよう、一時ファイルから rename する。
func save(dir string, t Task) error {
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "task.json.tmp")
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "task.json"))
}
