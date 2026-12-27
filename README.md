# fiisa-subcommand

[English](#english) | [日本語](#日本語)

---

## English

`fiisa-subcommand` is a command-line tool that generates scaffolds for fiisa subcommands.

### Installation

#### Homebrew (macOS / Linux)

```
brew tap dannyexmakina/tap
brew install fiisa-subcommand
```

#### Binary (Linux, etc.)

```
curl -LO https://github.com/dannyexmakina/fiisa-subcommand/releases/download/v0.1.0/fiisa-subcommand_0.1.0_linux_amd64.tar.gz
tar xzf fiisa-subcommand_0.1.0_linux_amd64.tar.gz
install -m 0755 fiisa-subcommand ~/.local/bin/
```

For `arm64` or other platforms, see the Releases page.

#### Binary (Windows / PowerShell)

```
Invoke-WebRequest -Uri "https://github.com/dannyexmakina/fiisa-subcommand/releases/download/v0.1.0/fiisa-subcommand_0.1.0_windows_amd64.zip" -OutFile fiisa-subcommand.zip
Expand-Archive fiisa-subcommand.zip -DestinationPath $env:USERPROFILE\bin
```

#### Go

```
go install github.com/dannyexmakina/fiisa-subcommand/cmd/fiisa-subcommand@latest
```

### Usage

```
fiisa-subcommand new go <name>
fiisa-subcommand new pip <name>
fiisa-subcommand new npx <name>
fiisa-subcommand new cargo <name>
fiisa-subcommand new <language> --directory <directory> <name>
```

- `fiisa-subcommand new go <name>`
  - Generates `fiisa-<name>/`, a Go subcommand, in the destination directory
- `fiisa-subcommand new pip <name>`
  - Generates `fiisa-<name>/`, a Python subcommand installed with pip, in the destination directory
- `fiisa-subcommand new npx <name>`
  - Generates `fiisa-<name>/`, a Node.js subcommand executed with npx, in the destination directory
- `fiisa-subcommand new cargo <name>`
  - Generates `fiisa-<name>/`, a Rust subcommand installed with cargo, in the destination directory
- `<name>` is `^[a-z0-9][a-z0-9_-]*$`
- `--directory <directory>`, `-d <directory>`
  - Destination directory. Defaults to the current directory
  - Exit code 142 if the directory does not exist

### Generated Files

#### Go

```
fiisa-<name>/
  go.mod
  main.go
  main_test.go
```

- `go.mod`
  - The module name is `fiisa-<name>`
- `main.go`
  - Parses `--current`, `--prev`, and `--cachedir`, and calls `run`
  - When `--prev` is specified, reads `stdout`, `stderr`, and `code` of the previous step
    - Exit code 1 on read failure
  - Uses the return value of `run` as the exit code
  - Arguments of `run`
    1. Absolute path of the directory of the step
    2. Content of `stdout` of the previous step
    3. Content of `stderr` of the previous step
    4. Content of `code` of the previous step
    - 2 to 4 are empty if there is no previous step
- `main_test.go`
  - Test for `run`. Run with `go test`

#### pip

```
fiisa-<name>/
  pyproject.toml
  fiisa_<name>.py
  test_fiisa_<name>.py
```

- `<name>` in `fiisa_<name>.py` and `test_fiisa_<name>.py` is the name with `-` replaced by `_`
- `pyproject.toml`
  - The package name is `fiisa-<name>`
  - Declares `fiisa-<name>` in `[project.scripts]`. The value is `fiisa_<name>:main`
- `fiisa_<name>.py`
  - `main` parses `--current`, `--prev`, and `--cachedir`, and calls `run`
  - When `--prev` is specified, reads `stdout`, `stderr`, and `code` of the previous step
    - Exit code 1 on read failure
  - Uses the return value of `run` as the exit code
  - Arguments of `run`
    1. Absolute path of the directory of the step
    2. Content of `stdout` of the previous step
    3. Content of `stderr` of the previous step
    4. Content of `code` of the previous step
    - 2 to 4 are empty if there is no previous step
- `test_fiisa_<name>.py`
  - Test for `run`. Run with `python -m unittest`

#### npx

```
fiisa-<name>/
  package.json
  index.js
  index.test.js
```

- `package.json`
  - The package name is `fiisa-<name>`
  - Declares `fiisa-<name>` in `bin`. The value is `index.js`
- `index.js`
  - Calls `main` only when executed directly
  - Exports `run`
  - `main` parses `--current`, `--prev`, and `--cachedir`, and calls `run`
  - When `--prev` is specified, reads `stdout`, `stderr`, and `code` of the previous step
    - Exit code 1 on read failure
  - Uses the return value of `run` as the exit code
  - Arguments of `run`
    1. Absolute path of the directory of the step
    2. Content of `stdout` of the previous step
    3. Content of `stderr` of the previous step
    4. Content of `code` of the previous step
    - 2 to 4 are empty if there is no previous step
- `index.test.js`
  - Test for `run`. Run with `node --test`

#### cargo

```
fiisa-<name>/
  Cargo.toml
  src/
    main.rs
```

- `Cargo.toml`
  - The package name is `fiisa-<name>`
- `src/main.rs`
  - `main` parses `--current`, `--prev`, and `--cachedir`, and calls `run`
  - When `--prev` is specified, reads `stdout`, `stderr`, and `code` of the previous step
    - Exit code 1 on read failure
  - Uses the return value of `run` as the exit code
  - Arguments of `run`
    1. Absolute path of the directory of the step
    2. Content of `stdout` of the previous step
    3. Content of `stderr` of the previous step
    4. Content of `code` of the previous step
    - 2 to 4 are empty if there is no previous step
  - Includes `tests::test_run`, a test for `run`. Run with `cargo test`

### Usage in the Definition File

```yaml
steps:
  - name: parse
    subcommand: example
```

- Specify `<name>` in `steps[].subcommand`
- Elements in a step can be extended independently

### Subcommand Specification

#### Directory of the Step

- `version`
  - The parent version value
- `step`
  - The definition of the step

#### Subcommand Exit Codes

- 0
  - The step succeeds
- Other than 0
  - The step fails

#### Termination

- Interruption
  - Sends `SIGTERM` or `CTRL_BREAK_EVENT` to the process group
  - Forced termination after 10 seconds
- After the subcommand exits
  - Forcibly terminates processes remaining in the process group or Job Object
  - The step fails if stdout and stderr do not close within 1 second

### Exit Codes

| Code | Description |
|---|---|
| 0 | Success |
| 2 | Unknown flag |
| 13 | Unknown subcommand |
| 43 | Invalid number of positional arguments |
| 120 | Unexpected error |
| 140 | Invalid `<name>` |
| 141 | `fiisa-<name>` already exists |
| 142 | Creation or write failure |

---

## 日本語

`fiisa-subcommand` は、fiisa のサブコマンドの scaffold を生成するコマンドラインツール。

### インストール

#### Homebrew (macOS / Linux)

```
brew tap dannyexmakina/tap
brew install fiisa-subcommand
```

#### バイナリ (Linux など)

```
curl -LO https://github.com/dannyexmakina/fiisa-subcommand/releases/download/v0.1.0/fiisa-subcommand_0.1.0_linux_amd64.tar.gz
tar xzf fiisa-subcommand_0.1.0_linux_amd64.tar.gz
install -m 0755 fiisa-subcommand ~/.local/bin/
```

`arm64` やその他のプラットフォームは Releases ページを参照。

#### バイナリ (Windows / PowerShell)

```
Invoke-WebRequest -Uri "https://github.com/dannyexmakina/fiisa-subcommand/releases/download/v0.1.0/fiisa-subcommand_0.1.0_windows_amd64.zip" -OutFile fiisa-subcommand.zip
Expand-Archive fiisa-subcommand.zip -DestinationPath $env:USERPROFILE\bin
```

#### Go

```
go install github.com/dannyexmakina/fiisa-subcommand/cmd/fiisa-subcommand@latest
```

### Usage

```
fiisa-subcommand new go <名前>
fiisa-subcommand new pip <名前>
fiisa-subcommand new npx <名前>
fiisa-subcommand new cargo <名前>
fiisa-subcommand new <言語> --directory <ディレクトリ> <名前>
```

- `fiisa-subcommand new go <名前>`
  - 生成先ディレクトリに Go のサブコマンドの `fiisa-<名前>/` を生成する
- `fiisa-subcommand new pip <名前>`
  - 生成先ディレクトリに pip でインストールする Python のサブコマンドの `fiisa-<名前>/` を生成する
- `fiisa-subcommand new npx <名前>`
  - 生成先ディレクトリに npx で実行する Node.js のサブコマンドの `fiisa-<名前>/` を生成する
- `fiisa-subcommand new cargo <名前>`
  - 生成先ディレクトリに cargo でインストールする Rust のサブコマンドの `fiisa-<名前>/` を生成する
- `<名前>` は `^[a-z0-9][a-z0-9_-]*$`
- `--directory <ディレクトリ>`・`-d <ディレクトリ>`
  - 生成先ディレクトリ。省略時はカレントディレクトリ
  - 存在しないディレクトリは終了コード 142

### 生成するファイル

#### Go

```
fiisa-<名前>/
  go.mod
  main.go
  main_test.go
```

- `go.mod`
  - モジュール名は `fiisa-<名前>`
- `main.go`
  - `--current`・`--prev`・`--cachedir` を解析し、`run` を呼び出す
  - `--prev` 指定時、前ステップの `stdout`・`stderr`・`code` を読み込む
    - 読込の失敗は終了コード 1
  - `run` の戻り値を終了コードとする
  - `run` の引数
    1. 該当ステップのディレクトリの絶対パス
    2. 前ステップの `stdout` の内容
    3. 前ステップの `stderr` の内容
    4. 前ステップの `code` の内容
    - 前ステップがない場合、2〜4 は空
- `main_test.go`
  - `run` のテスト。`go test` で実行する

#### pip

```
fiisa-<名前>/
  pyproject.toml
  fiisa_<名前>.py
  test_fiisa_<名前>.py
```

- `fiisa_<名前>.py`・`test_fiisa_<名前>.py` の `<名前>` は、`-` を `_` に置換した名前
- `pyproject.toml`
  - パッケージ名は `fiisa-<名前>`
  - `[project.scripts]` に `fiisa-<名前>` を宣言する。値は `fiisa_<名前>:main`
- `fiisa_<名前>.py`
  - `main` は `--current`・`--prev`・`--cachedir` を解析し、`run` を呼び出す
  - `--prev` 指定時、前ステップの `stdout`・`stderr`・`code` を読み込む
    - 読込の失敗は終了コード 1
  - `run` の戻り値を終了コードとする
  - `run` の引数
    1. 該当ステップのディレクトリの絶対パス
    2. 前ステップの `stdout` の内容
    3. 前ステップの `stderr` の内容
    4. 前ステップの `code` の内容
    - 前ステップがない場合、2〜4 は空
- `test_fiisa_<名前>.py`
  - `run` のテスト。`python -m unittest` で実行する

#### npx

```
fiisa-<名前>/
  package.json
  index.js
  index.test.js
```

- `package.json`
  - パッケージ名は `fiisa-<名前>`
  - `bin` に `fiisa-<名前>` を宣言する。値は `index.js`
- `index.js`
  - 直接実行の場合のみ `main` を呼び出す
  - `run` をエクスポートする
  - `main` は `--current`・`--prev`・`--cachedir` を解析し、`run` を呼び出す
  - `--prev` 指定時、前ステップの `stdout`・`stderr`・`code` を読み込む
    - 読込の失敗は終了コード 1
  - `run` の戻り値を終了コードとする
  - `run` の引数
    1. 該当ステップのディレクトリの絶対パス
    2. 前ステップの `stdout` の内容
    3. 前ステップの `stderr` の内容
    4. 前ステップの `code` の内容
    - 前ステップがない場合、2〜4 は空
- `index.test.js`
  - `run` のテスト。`node --test` で実行する

#### cargo

```
fiisa-<名前>/
  Cargo.toml
  src/
    main.rs
```

- `Cargo.toml`
  - パッケージ名は `fiisa-<名前>`
- `src/main.rs`
  - `main` は `--current`・`--prev`・`--cachedir` を解析し、`run` を呼び出す
  - `--prev` 指定時、前ステップの `stdout`・`stderr`・`code` を読み込む
    - 読込の失敗は終了コード 1
  - `run` の戻り値を終了コードとする
  - `run` の引数
    1. 該当ステップのディレクトリの絶対パス
    2. 前ステップの `stdout` の内容
    3. 前ステップの `stderr` の内容
    4. 前ステップの `code` の内容
    - 前ステップがない場合、2〜4 は空
  - `run` のテスト `tests::test_run` を含む。`cargo test` で実行する

### 定義ファイルでの指定

```yaml
steps:
  - name: parse
    subcommand: example
```

- `steps[].subcommand` に `<名前>` を指定する
- ステップ内の要素は独自に拡張可能

### サブコマンドの仕様

#### 該当ステップのディレクトリ

- `version`
  - 親のバージョン値
- `step`
  - 該当ステップの定義

#### サブコマンドの終了コード

- 0
  - ステップの成功
- 0 以外
  - ステップの失敗

#### 終了

- 中断
  - プロセスグループに `SIGTERM` または `CTRL_BREAK_EVENT` を送る
  - 10 秒後に強制終了
- サブコマンドの終了後
  - プロセスグループまたは Job Object に残ったプロセスを強制終了
  - stdout・stderr が 1 秒以内に閉じない場合、ステップは失敗

### 終了コード

| コード | 内容 |
|---|---|
| 0 | 成功 |
| 2 | 不明なフラグ |
| 13 | 不明なサブコマンド |
| 43 | 位置引数の数の不正 |
| 120 | 予期しないエラー |
| 140 | `<名前>` の不正 |
| 141 | `fiisa-<名前>` が存在する |
| 142 | 作成・書き込みの失敗 |
