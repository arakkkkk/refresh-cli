package main

import (
    "fmt"
    "os"

    "refresh-cli/internal/cli"
)

func main() {
    code := cli.Run(os.Stdout, os.Stderr, os.Args[1:])
    if code != 0 {
        // エラー時はstderrにメッセージが出ている前提
        os.Exit(code)
    }
    // 明示的に改行を確保
    fmt.Fprintln(os.Stdout)
}

