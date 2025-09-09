package cli

import (
    "errors"
    "flag"
    "fmt"
    "io"
    "os"
    "path/filepath"

    "refresh-cli/internal/version"
)

const usage = `refresh — minimal CLI template

Usage:
  refresh [command] [flags]

Commands:
  help                このヘルプを表示
  version             バージョン情報を表示
  init                設定ファイルのサンプルを作成
  run                 処理を実行（鋳型: 未実装）
  breath              瞑想の呼吸アニメーションを再生

Examples:
  refresh --help
  refresh version
  refresh init -f refresh.yaml
  refresh run -config refresh.yaml
  refresh breath --seconds 60
`

// Run はCLIを実行し、終了コードを返す
func Run(stdout io.Writer, stderr io.Writer, args []string) int {
    if len(args) == 0 {
        fmt.Fprint(stdout, usage)
        return 0
    }

    cmd := args[0]
    switch cmd {
    case "help", "-h", "--help":
        fmt.Fprint(stdout, usage)
        return 0
    case "version", "-v", "--version":
        fmt.Fprint(stdout, version.String())
        return 0
    case "init":
        return runInit(stdout, stderr, args[1:])
    case "run":
        return runRun(stdout, stderr, args[1:])
    case "breath":
        return runBreath(stdout, stderr, args[1:])
    default:
        fmt.Fprintf(stderr, "unknown command: %s\n\n", cmd)
        fmt.Fprint(stdout, usage)
        return 2
    }
}

func runInit(stdout io.Writer, stderr io.Writer, args []string) int {
    fs := flag.NewFlagSet("init", flag.ContinueOnError)
    fs.SetOutput(stderr)
    var file string
    var force bool
    fs.StringVar(&file, "f", "refresh.yaml", "作成するファイルパス")
    fs.BoolVar(&force, "force", false, "既存ファイルを上書き")
    if err := fs.Parse(args); err != nil {
        return 2
    }

    if err := writeSampleConfig(file, force); err != nil {
        if errors.Is(err, os.ErrExist) {
            fmt.Fprintf(stderr, "file exists: %s (use -force to overwrite)\n", file)
            return 1
        }
        fmt.Fprintf(stderr, "init error: %v\n", err)
        return 1
    }
    fmt.Fprintf(stdout, "created %s", file)
    return 0
}

func runRun(stdout io.Writer, stderr io.Writer, args []string) int {
    fs := flag.NewFlagSet("run", flag.ContinueOnError)
    fs.SetOutput(stderr)
    var cfg string
    fs.StringVar(&cfg, "config", "refresh.yaml", "設定ファイルパス")
    if err := fs.Parse(args); err != nil {
        return 2
    }

    // 鋳型: ここに本処理を実装
    if _, err := os.Stat(cfg); err != nil {
        fmt.Fprintf(stderr, "config not found: %s\n", cfg)
        return 1
    }
    fmt.Fprintf(stdout, "running with config: %s", cfg)
    return 0
}

func writeSampleConfig(path string, force bool) error {
    if !force {
        if _, err := os.Stat(path); err == nil {
            return os.ErrExist
        }
    }
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
        return err
    }
    content := []byte(`# refresh.yaml — sample
watch:
  dirs: ["."]
  include: ["**/*.go"]
  exclude: ["**/*_test.go", "vendor/**"]

tasks:
  - name: build
    cmd: ["go", "build", "./..."]
  - name: test
    cmd: ["go", "test", "./..."]
`)
    return os.WriteFile(path, content, 0o644)
}
