# fiisa-fetch

[English](#english) | [日本語](#日本語)

---

## English

`fiisa-fetch` is a fiisa subcommand that fetches files from URLs.

### Installation

#### Homebrew (macOS / Linux)

```
brew tap dannyexmakina/tap
brew install fiisa-fetch
```

#### Binary (Linux, etc.)

```
curl -LO https://github.com/dannyexmakina/fiisa-fetch/releases/download/v0.1.0/fiisa-fetch_0.1.0_linux_amd64.tar.gz
tar xzf fiisa-fetch_0.1.0_linux_amd64.tar.gz
install -m 0755 fiisa-fetch ~/.local/bin/
```

For `arm64` or other platforms, see the Releases page.

#### Binary (Windows / PowerShell)

```
Invoke-WebRequest -Uri "https://github.com/dannyexmakina/fiisa-fetch/releases/download/v0.1.0/fiisa-fetch_0.1.0_windows_amd64.zip" -OutFile fiisa-fetch.zip
Expand-Archive fiisa-fetch.zip -DestinationPath $env:USERPROFILE\bin
```

#### Go

```
go install github.com/dannyexmakina/fiisa-fetch@latest
```

### Usage

```
fiisa-fetch run [<step>...]
```

- With fiisa-dev, `fiisa fetch run [<step>...]` is also available

- Executes only the steps with `subcommand: fetch` in the definition file, in the order of description
  - When `<step>` is specified, executes only the specified steps
  - `prerun` is executed
- `--config <path>`, `-c <path>`
  - Specifies the definition file. When omitted, the search is the same as `fiisa run`
- `--dir <path>`, `-d <path>`
  - Specifies the directory in which `.fiisa/` is placed
- The cache is shared with `fiisa run`
- Can also be executed together with other steps by `fiisa run`

### Definition File

#### File Containing an Array of Requests

```yaml
version: 1

steps:
  - name: step1
    subcommand: fetch
    input: urls.yml
    output: ./output
    timeout: 60s
    onerror: skip
```

`urls.yml`

```yaml
- url: https://www.example.com/file1.txt
- url: https://www.example.com/file2.txt
  method: post
  params:
    param1: value1
```

#### Array of Requests

```yaml
version: 1

steps:
  - name: step2
    subcommand: fetch
    input:
      - url: https://www.example.com/file1.txt
        basic:
          username: user1
          password: pass1
      - url: https://www.example.com/file2.txt
        method: post
        params:
          param1: value1
        response: header
      - url: https://www.example.com/file3.txt
        headers:
          Authorization: Bearer token123
      - url: https://www.example.com/file4.txt
        cookies:
          sessionid: abc123
      - url: https://www.example.com/file5.txt
        cert:
          certfile: /path/to/cert.pem
          keyfile: /path/to/key.pem
    output: ./output
```

#### Step Fields

| Field | Required | Description |
|---|---|---|
| `input` | Required | An array of requests, or the path of a YAML file containing an array of requests |
| `output` | Required | Destination directory. Created if it does not exist |
| `timeout` | Optional | Time limit per URL (such as `60s` or `5m`). No limit when omitted |
| `onerror` | Optional | Behavior on fetch failure. `stop` (default) or `skip` |
| `response` | Optional | Content to save. `header` (HTTP headers) or `body` (HTTP body, default) |

- `onerror`
  - `stop`
    - Exits without fetching the remaining URLs
  - `skip`
    - Fetches the remaining URLs
- `response`
  - Applies to all requests. A value specified in a request takes precedence
- Relative paths are based on the working directory of the step

#### Request Fields

| Field | Required | Description |
|---|---|---|
| `url` | Required | An `http` or `https` URL |
| `method` | Optional | `get` (default) or `post` |
| `params` | Optional | Sent as a query string for `get`, and as a form-encoded body for `post` |
| `headers` | Optional | Request headers |
| `cookies` | Optional | Cookies |
| `basic` | Optional | `username` and `password` for Basic authentication |
| `cert` | Optional | `certfile` and `keyfile` of the client certificate (PEM) |
| `response` | Optional | Same as `response` of the step. Defaults to the value of the step |

### Output

- Saves one URL to one file
- The file name is `url` with `http://` or `https://` removed and the following characters replaced by `-`
  - `/`, `<`, `>`, `:`, `"`, `\`, `|`, `?`, `*`
  - Trailing `.` and spaces
  - `www.example.com-file1.txt` for `https://www.example.com/file1.txt`
  - If longer than 255 bytes, the concatenation of up to the first 238 bytes, `-`, and the first 16 digits of the SHA-256 of `url`
- With `response: header`, the first line is the status line
- With `response: body`, the behavior depends on the `Content-Encoding` of the response
  - None
    - Saves the content as received
  - `gzip`
    - Saves the decompressed content
  - Others
    - Fails
- If file names to save are duplicated, fails without starting to fetch
- Overwrites existing files
- stdout
  - Paths of the saved files. One file per line
- stderr
  - Failed URLs and causes

### Exit Codes

#### `fiisa-fetch run`

| Code | Description |
|---|---|
| 0 | Success |
| 1 | Step failure, except for steps with `onerror: skip` |
| 150 | No step with `subcommand: fetch` |
| 151 | The specified `<step>` is not a step with `subcommand: fetch` |

- Other exit codes are the same as `fiisa run`

#### Step

| Code | Description |
|---|---|
| 0 | All URLs were fetched successfully |
| 1 | Invalid definition, or failure to fetch one or more URLs |
| 2 | Invalid arguments |

---

## 日本語

`fiisa-fetch` は、URL のファイルを取得する fiisa のサブコマンド。

### インストール

#### Homebrew (macOS / Linux)

```
brew tap dannyexmakina/tap
brew install fiisa-fetch
```

#### バイナリ (Linux など)

```
curl -LO https://github.com/dannyexmakina/fiisa-fetch/releases/download/v0.1.0/fiisa-fetch_0.1.0_linux_amd64.tar.gz
tar xzf fiisa-fetch_0.1.0_linux_amd64.tar.gz
install -m 0755 fiisa-fetch ~/.local/bin/
```

`arm64` やその他のプラットフォームは Releases ページを参照。

#### バイナリ (Windows / PowerShell)

```
Invoke-WebRequest -Uri "https://github.com/dannyexmakina/fiisa-fetch/releases/download/v0.1.0/fiisa-fetch_0.1.0_windows_amd64.zip" -OutFile fiisa-fetch.zip
Expand-Archive fiisa-fetch.zip -DestinationPath $env:USERPROFILE\bin
```

#### Go

```
go install github.com/dannyexmakina/fiisa-fetch@latest
```

### Usage

```
fiisa-fetch run [<step>...]
```

- fiisa-dev を使用する場合は `fiisa fetch run [<step>...]` でも実行可能

- 定義ファイルの `subcommand: fetch` のステップのみを記述順に実行する
  - `<step>` 指定時は、指定したステップのみを実行する
  - `prerun` は実行する
- `--config <path>`・`-c <path>`
  - 定義ファイルの指定。省略時の探索は `fiisa run` と同一
- `--dir <path>`・`-d <path>`
  - `.fiisa/` を置くディレクトリの指定
- キャッシュは `fiisa run` と共通
- `fiisa run` でも、他のステップとともに実行可能

### 定義ファイル

#### リクエストの配列のファイル

```yaml
version: 1

steps:
  - name: step1
    subcommand: fetch
    input: urls.yml
    output: ./output
    timeout: 60s
    onerror: skip
```

`urls.yml`

```yaml
- url: https://www.example.com/file1.txt
- url: https://www.example.com/file2.txt
  method: post
  params:
    param1: value1
```

#### リクエストの配列

```yaml
version: 1

steps:
  - name: step2
    subcommand: fetch
    input:
      - url: https://www.example.com/file1.txt
        basic:
          username: user1
          password: pass1
      - url: https://www.example.com/file2.txt
        method: post
        params:
          param1: value1
        response: header
      - url: https://www.example.com/file3.txt
        headers:
          Authorization: Bearer token123
      - url: https://www.example.com/file4.txt
        cookies:
          sessionid: abc123
      - url: https://www.example.com/file5.txt
        cert:
          certfile: /path/to/cert.pem
          keyfile: /path/to/key.pem
    output: ./output
```

#### ステップの項目

| 項目 | 必須 | 内容 |
|---|---|---|
| `input` | 必須 | リクエストの配列、またはリクエストの配列を記述した YAML ファイルのパス |
| `output` | 必須 | 保存先ディレクトリ。存在しない場合は作成する |
| `timeout` | 任意 | 1 URL あたりの制限時間（`60s`・`5m` など）。省略時は制限なし |
| `onerror` | 任意 | 取得に失敗した場合の動作。`stop`（既定）・`skip` |
| `response` | 任意 | 保存対象。`header`（HTTP ヘッダー）・`body`（HTTP ボディ、既定） |

- `onerror`
  - `stop`
    - 残りの URL を取得せずに終了する
  - `skip`
    - 残りの URL を取得する
- `response`
  - 全てのリクエストに適用する。リクエストに指定がある場合は、リクエストの指定を優先する
- 相対パスはステップの作業ディレクトリ基準

#### リクエストの項目

| 項目 | 必須 | 内容 |
|---|---|---|
| `url` | 必須 | `http`・`https` の URL |
| `method` | 任意 | `get`（既定）・`post` |
| `params` | 任意 | `get` はクエリ文字列、`post` はフォーム形式の本文として送信する |
| `headers` | 任意 | リクエストヘッダー |
| `cookies` | 任意 | Cookie |
| `basic` | 任意 | Basic 認証の `username`・`password` |
| `cert` | 任意 | クライアント証明書の `certfile`・`keyfile`（PEM） |
| `response` | 任意 | ステップの `response` と同一。既定はステップの値 |

### 出力

- 1 URL を 1 ファイルに保存する
- ファイル名は、`url` から `http://`・`https://` を除去し、次の文字を `-` に置換した文字列
  - `/`・`<`・`>`・`:`・`"`・`\`・`|`・`?`・`*`
  - 末尾の `.`・空白
  - `https://www.example.com/file1.txt` の場合は `www.example.com-file1.txt`
  - 255 バイトを超える場合は、先頭の 238 バイト以内・`-`・`url` の SHA-256 の先頭 16 桁を連結した文字列
- `response: header` の場合、1 行目はステータス行
- `response: body` の場合、レスポンスの `Content-Encoding` により次の動作とする
  - なし
    - 受信した内容のまま保存する
  - `gzip`
    - 展開して保存する
  - その他
    - 失敗とする
- 保存するファイル名が重複する場合は、取得を開始せずに失敗する
- 既存のファイルは上書きする
- stdout
  - 保存したファイルのパス。1 行に 1 ファイル
- stderr
  - 失敗した URL と原因

### 終了コード

#### `fiisa-fetch run`

| コード | 内容 |
|---|---|
| 0 | 成功 |
| 1 | ステップの失敗。`onerror: skip` のステップを除く |
| 150 | `subcommand: fetch` のステップがない |
| 151 | 指定した `<step>` が `subcommand: fetch` のステップではない |

- 他の終了コードは `fiisa run` と同一

#### ステップ

| コード | 内容 |
|---|---|
| 0 | 全ての URL の取得に成功 |
| 1 | 定義の不正、または 1 個以上の URL の取得に失敗 |
| 2 | 引数の不正 |
