package version

import "fmt"

var (
    // これらは -ldflags で差し替える
    Version = "dev"
    Commit  = ""
    Date    = ""
)

// String は人間可読なバージョン表示を返す
func String() string {
    base := Version
    if Commit != "" {
        base += fmt.Sprintf(" (%s)", Commit)
    }
    if Date != "" {
        base += fmt.Sprintf(" %s", Date)
    }
    return base
}

