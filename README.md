# work-notes

エージェントの作業を、人間が置き去りにされない形で残すための手順書と CLI。作業 1 件 = `~/work-notes` のフォルダ 1 つ。

```sh
go build -o bin/work-notes . && ln -s "$PWD/bin/work-notes" ~/.local/bin/work-notes
work-notes --skill   # 手順書（SKILL.md、バイナリに埋め込み）を表示する
```

```sh
work-notes new fix-login "ログインの不具合を直す"   # フォルダ・task.json・context.md を作る
work-notes record fix-login simplify "指摘 2 件を反映"
work-notes next fix-login "PR 本文と図"
work-notes ls
```

## デフォルト構成

```
~/work-notes/
└── 2026-11-28-fix-login/
    ├── task.json      { title, status, next, records }  ← CLI が書き、付箋アプリが読む
    ├── context.md     背景・決定事項・出典
    └── ...            成果物（PR 本文、図、レビュー用 HTML など）
```

`~/work-notes` 以外を使うときは `WORK_NOTES_DIR` を設定する。
