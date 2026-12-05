// work-notes は作業 1 件 = フォルダ 1 つの記録を扱う。使い方の正本は SKILL.md。
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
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
	// 期限と作業するリポジトリ。日付は yyyy-MM-dd（ローカルの日付）
	Due     string `json:"due,omitempty"`
	Start   string `json:"start,omitempty"`
	Project string `json:"project,omitempty"`
	// 付箋アプリなどが足した項目。CLI は読まずにそのまま書き戻す
	raw map[string]json.RawMessage
}

type plainTask Task

func (t *Task) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, (*plainTask)(t)); err != nil {
		return err
	}
	if err := json.Unmarshal(b, &t.raw); err != nil {
		return err
	}
	// 既知の項目は raw に残さない。omitempty の項目を空にしたとき古い値が書き戻されないように
	pt := reflect.TypeFor[plainTask]()
	for i := range pt.NumField() {
		name, _, _ := strings.Cut(pt.Field(i).Tag.Get("json"), ",")
		delete(t.raw, name)
	}
	return nil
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

const usage = "usage: work-notes --skill | new <slug> <title> | path <slug> | next <slug> <text> | record <slug> <what> <text> | status <slug> <planned|active|done|dropped> | due <slug> <date|false> [--start <date>] | project <slug> <dir|false> | body <slug> <text> | todo <slug> <text> | check <slug> <n> | link <slug> <target> | ls"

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
		"body": 2, "todo": 2, "check": 2, "link": 2, "project": 2, "ls": 0}
	n, ok := want[cmd]
	if cmd == "due" {
		ok = len(args) == 2 || len(args) == 4 && args[2] == "--start"
		n = len(args)
	}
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
			case "planned", "active", "done", "dropped":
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
	case "due":
		if args[1] == "false" {
			return update(notes, args[0], func(t *Task) error { t.Due, t.Start = "", ""; return nil })
		}
		due, err := parseDate(args[1], now)
		if err != nil {
			return err
		}
		start := now.Format(dateLayout)
		if len(args) == 4 {
			if start, err = parseDate(args[3], now); err != nil {
				return err
			}
		}
		// 着手予定日は期限より後にしない（fusen と同じ）
		return update(notes, args[0], func(t *Task) error { t.Due, t.Start = due, min(start, due); return nil })
	case "project":
		if args[1] == "false" {
			return update(notes, args[0], func(t *Task) error { t.Project = ""; return nil })
		}
		dir, err := projectPath(args[1])
		if err != nil {
			return err
		}
		return update(notes, args[0], func(t *Task) error { t.Project = dir; return nil })
	default: // ls
		paths, _ := filepath.Glob(filepath.Join(notes, "*", "task.json"))
		sort.Strings(paths)
		for _, p := range paths {
			if t, err := load(filepath.Dir(p)); err == nil && (t.Status == "active" || t.Status == "planned") {
				fmt.Printf("%s\t%s\t%s\t%s\t%s\n", filepath.Base(filepath.Dir(p)), t.Status, dueLabel(t, now), t.Title, t.Next)
			}
		}
		return nil
	}
}

const dateLayout = "2006-01-02"

// 日付の入力を yyyy-MM-dd にする。fusen の Deadline.parse と同じものを受け付ける:
// 2026-12-20 / 2026/12/20 / 12/20 / 12-20 / +7（7 日後）/ today / 今日 / tomorrow / 明日。
// 年を省いて半年以上前になるなら来年とみなす。
func parseDate(input string, now time.Time) (string, error) {
	s := strings.ToLower(strings.TrimSpace(input))
	base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	switch s {
	case "today", "今日":
		return base.Format(dateLayout), nil
	case "tomorrow", "明日":
		return base.AddDate(0, 0, 1).Format(dateLayout), nil
	}
	if rest, ok := strings.CutPrefix(s, "+"); ok {
		if n, err := strconv.Atoi(rest); err == nil {
			return base.AddDate(0, 0, n).Format(dateLayout), nil
		}
	}
	bad := fmt.Errorf("bad date: %s (2026-12-20, 12/20, +7, today)", input)
	var n []int
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '/' || r == '.' }) {
		v, err := strconv.Atoi(f)
		if err != nil {
			return "", bad
		}
		n = append(n, v)
	}
	noYear := len(n) == 2
	if noYear {
		n = append([]int{base.Year()}, n...)
	} else if len(n) != 3 {
		return "", bad
	}
	d := time.Date(n[0], time.Month(n[1]), n[2], 0, 0, 0, 0, time.Local)
	if n[1] < 1 || n[1] > 12 || d.Day() != n[2] {
		return "", bad
	}
	if noYear && d.Before(base.AddDate(0, -6, 0)) {
		d = d.AddDate(1, 0, 0)
	}
	return d.Format(dateLayout), nil
}

// ls の期限の欄。期限が無ければ "-"
func dueLabel(t Task, now time.Time) string {
	due, err := time.ParseInLocation(dateLayout, t.Due, time.Local)
	if err != nil {
		return "-"
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	switch left := int(math.Round(due.Sub(today).Hours() / 24)); {
	case left < 0:
		return fmt.Sprintf("%s(%d日超過)", t.Due, -left)
	case left == 0:
		return t.Due + "(今日まで)"
	default:
		return fmt.Sprintf("%s(あと%d日)", t.Due, left)
	}
}

// プロジェクトのフォルダを絶対パスにして、ホーム以下なら ~ で短くする（fusen と同じ形）
func projectPath(dir string) (string, error) {
	home, _ := os.UserHomeDir()
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		dir = filepath.Join(home, dir[1:])
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if home != "" && (abs == home || strings.HasPrefix(abs, home+string(filepath.Separator))) {
		return "~" + abs[len(home):], nil
	}
	return abs, nil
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
