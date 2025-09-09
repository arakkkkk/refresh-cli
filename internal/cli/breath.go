package cli

import (
    "flag"
    "fmt"
    "io"
    "math"
    "strconv"
    "time"
)

var breathFrames9x9 = []string{
    "         \n         \n         \n         \n    O    \n         \n         \n         \n         ",
    "         \n         \n    O    \n   O O   \n  O   O  \n   O O   \n    O    \n         \n         ",
    "         \n    O    \n  O   O  \n O     O \n O     O \n O     O \n  O   O  \n    O    \n         ",
    "   O O   \n  O   O  \n O     O \nO       O\nO       O\nO       O\n O     O \n  O   O  \n   O O   ",
    "  OOOOO  \n O     O \nO       O\nO       O\nO       O\nO       O\nO       O\n O     O \n  OOOOO  ",
    "   O O   \n  O   O  \n O     O \nO       O\nO       O\nO       O\n O     O \n  O   O  \n   O O   ",
    "         \n    O    \n  O   O  \n O     O \n O     O \n O     O \n  O   O  \n    O    \n         ",
    "         \n         \n    O    \n   O O   \n  O   O  \n   O O   \n    O    \n         \n         ",
    "         \n         \n         \n         \n    O    \n         \n         \n         \n         ",
}

// clearScreen は画面をクリアしてカーソルをホームへ移動します。
func clearScreen(w io.Writer) {
    // CSI 2J: 全消去, CSI H: カーソルをホームへ
    fmt.Fprint(w, "\x1b[2J\x1b[H")
}

// showCursor はカーソルの表示/非表示を切り替えます。
func showCursor(w io.Writer, show bool) {
    if show {
        fmt.Fprint(w, "\x1b[?25h")
    } else {
        fmt.Fprint(w, "\x1b[?25l")
    }
}

// playFrames は指定時間でフレーム群を cycles 回再生します。
func playFrames(w io.Writer, frames []string, total time.Duration, cycles int) {
    if cycles <= 0 {
        cycles = 1
    }
    n := len(frames)
    if n == 0 || total <= 0 {
        return
    }
    per := total / time.Duration(n*cycles)

    showCursor(w, false)
    defer showCursor(w, true)

    for c := 0; c < cycles; c++ {
        for _, f := range frames {
            clearScreen(w)
            fmt.Fprint(w, f)
            time.Sleep(per)
        }
    }
}

// playFramesPhased は拡大(up)・縮小(down)で別々の時間配分で再生します。
func playFramesPhased(w io.Writer, up []string, down []string, upDur time.Duration, downDur time.Duration, cycles int) {
    if cycles <= 0 {
        cycles = 1
    }
    if len(up) == 0 && len(down) == 0 {
        return
    }

    var upPer, downPer time.Duration
    if len(up) > 0 && upDur > 0 {
        upPer = upDur / time.Duration(len(up))
    }
    if len(down) > 0 && downDur > 0 {
        downPer = downDur / time.Duration(len(down))
    }

    showCursor(w, false)
    defer showCursor(w, true)

    for c := 0; c < cycles; c++ {
        for _, f := range up {
            clearScreen(w)
            fmt.Fprint(w, f)
            if upPer > 0 {
                time.Sleep(upPer)
            }
        }
        for _, f := range down {
            clearScreen(w)
            fmt.Fprint(w, f)
            if downPer > 0 {
                time.Sleep(downPer)
            }
        }
    }
}

// generateBreathFrames はサイズとステップ数から円環アスキーアートを生成します。
// size は奇数（例: 11, 13, 15…）を推奨。stepsHalf は拡大側の分解能です。
func generateBreathFrames(size int, stepsHalf int, band float64) []string {
    if size < 7 {
        size = 7
    }
    if size%2 == 0 {
        size++ // 偶数なら次の奇数へ
    }
    if stepsHalf < 2 {
        stepsHalf = 2
    }

    cx := float64(size-1) / 2.0
    cy := float64(size-1) / 2.0
    minR := 1.0
    maxR := (float64(size-1) / 2.0) - 1.0 // 外枠から1マス余白

    // 上昇（含む）+ 下降（端を除く）で1サイクル
    radii := make([]float64, 0, stepsHalf*2)
    for i := 0; i <= stepsHalf; i++ {
        t := float64(i) / float64(stepsHalf)
        r := minR + (maxR-minR)*t
        radii = append(radii, r)
    }
    for i := stepsHalf - 1; i >= 1; i-- { // ピークと最小の重複を避ける
        t := float64(i) / float64(stepsHalf)
        r := minR + (maxR-minR)*t
        radii = append(radii, r)
    }

    frames := make([]string, 0, len(radii))
    for _, r := range radii {
        var b []byte
        for y := 0; y < size; y++ {
            for x := 0; x < size; x++ {
                dx := float64(x) - cx
                dy := float64(y) - cy
                d := math.Hypot(dx, dy)
                if math.Abs(d-r) <= band {
                    b = append(b, 'O')
                } else {
                    b = append(b, ' ')
                }
            }
            if y < size-1 {
                b = append(b, '\n')
            }
        }
        frames = append(frames, string(b))
    }
    return frames
}

// generateBreathFramesRect は高さと幅を独立に指定し、左余白も付けられる楕円リングフレームを生成します。
// stepsHalf は拡大側の分解能、bandNorm は楕円の等式 sqrt((x/rx)^2+(y/ry)^2) の1からの許容差。
func generateBreathFramesRect(height, width, stepsHalf int, bandNorm float64, leftPad int, fill bool) []string {
    if height < 7 {
        height = 7
    }
    if width < 7 {
        width = 7
    }
    if height%2 == 0 {
        height++
    }
    if width%2 == 0 {
        width++
    }
    if stepsHalf < 2 {
        stepsHalf = 2
    }

    cx := float64(width-1) / 2.0
    cy := float64(height-1) / 2.0
    minR := 1.0
    rxMax := (float64(width-1) / 2.0) - 1.0
    ryMax := (float64(height-1) / 2.0) - 1.0
    if rxMax < 1.0 {
        rxMax = 1.0
    }
    if ryMax < 1.0 {
        ryMax = 1.0
    }

    // 上昇+下降で1サイクル
    type radii struct{ rx, ry float64 }
    seq := make([]radii, 0, stepsHalf*2)
    for i := 0; i <= stepsHalf; i++ {
        t := float64(i) / float64(stepsHalf)
        rx := minR + (rxMax-minR)*t
        ry := minR + (ryMax-minR)*t
        seq = append(seq, radii{rx: rx, ry: ry})
    }
    for i := stepsHalf - 1; i >= 1; i-- {
        t := float64(i) / float64(stepsHalf)
        rx := minR + (rxMax-minR)*t
        ry := minR + (ryMax-minR)*t
        seq = append(seq, radii{rx: rx, ry: ry})
    }

    frames := make([]string, 0, len(seq))
    for _, r := range seq {
        var b []byte
        for y := 0; y < height; y++ {
            // 左余白
            for i := 0; i < leftPad; i++ {
                b = append(b, ' ')
            }
            for x := 0; x < width; x++ {
                dx := (float64(x) - cx) / r.rx
                dy := (float64(y) - cy) / r.ry
                val := math.Sqrt(dx*dx + dy*dy)
                if fill {
                    if val <= 1.0+bandNorm*0.2 {
                        b = append(b, 'O')
                    } else {
                        b = append(b, ' ')
                    }
                } else if math.Abs(val-1.0) <= bandNorm {
                    b = append(b, 'O')
                } else {
                    b = append(b, ' ')
                }
            }
            if y < height-1 {
                b = append(b, '\n')
            }
        }
        frames = append(frames, string(b))
    }
    return frames
}

// generateBreathFramesRectPhased は上り/下りを個別に返します。
func generateBreathFramesRectPhased(height, width, stepsHalf int, bandNorm float64, leftPad int, fill bool) (up []string, down []string) {
    if height < 7 {
        height = 7
    }
    if width < 7 {
        width = 7
    }
    if height%2 == 0 {
        height++
    }
    if width%2 == 0 {
        width++
    }
    if stepsHalf < 2 {
        stepsHalf = 2
    }

    cx := float64(width-1) / 2.0
    cy := float64(height-1) / 2.0
    minR := 1.0
    rxMax := (float64(width-1) / 2.0) - 1.0
    ryMax := (float64(height-1) / 2.0) - 1.0

    // 上り
    for i := 0; i <= stepsHalf; i++ {
        t := float64(i) / float64(stepsHalf)
        rx := minR + (rxMax-minR)*t
        ry := minR + (ryMax-minR)*t
        up = append(up, renderEllipse(height, width, leftPad, rx, ry, cx, cy, bandNorm, fill))
    }
    // 下り（端を除く）
    for i := stepsHalf - 1; i >= 1; i-- {
        t := float64(i) / float64(stepsHalf)
        rx := minR + (rxMax-minR)*t
        ry := minR + (ryMax-minR)*t
        down = append(down, renderEllipse(height, width, leftPad, rx, ry, cx, cy, bandNorm, fill))
    }
    return up, down
}

func renderEllipse(height, width, leftPad int, rx, ry, cx, cy, bandNorm float64, fill bool) string {
    var b []byte
    for y := 0; y < height; y++ {
        for i := 0; i < leftPad; i++ {
            b = append(b, ' ')
        }
        for x := 0; x < width; x++ {
            dx := (float64(x) - cx) / rx
            dy := (float64(y) - cy) / ry
            val := math.Sqrt(dx*dx + dy*dy)
            if fill {
                if val <= 1.0+bandNorm*0.2 {
                    b = append(b, 'O')
                } else {
                    b = append(b, ' ')
                }
            } else if math.Abs(val-1.0) <= bandNorm {
                b = append(b, 'O')
            } else {
                b = append(b, ' ')
            }
        }
        if y < height-1 {
            b = append(b, '\n')
        }
    }
    return string(b)
}

// runBreath は `refresh breath [seconds]` / `refresh breath --seconds 60` を実装します。
func runBreath(stdout io.Writer, stderr io.Writer, args []string) int {
    fs := flag.NewFlagSet("breath", flag.ContinueOnError)
    fs.SetOutput(stderr)

    var seconds int
    var cycles int
    fs.IntVar(&seconds, "seconds", 180, "アニメーション総秒数（未指定時は3分）")
    fs.IntVar(&cycles, "cycles", 1, "拡大→縮小のサイクル数")

    if err := fs.Parse(args); err != nil {
        return 2
    }

    // 位置引数で秒を指定可能: `refresh breath 60`
    if fs.NArg() > 0 {
        if s, err := strconv.Atoi(fs.Arg(0)); err == nil {
            seconds = s
        }
    }

    if seconds <= 0 {
        fmt.Fprintln(stderr, "seconds は正の整数で指定してください")
        return 2
    }

    // デフォルト形状（横長アウトライン＋左余白）を固定:
    // 高さ13・幅は高さの約7倍に近い奇数（= 13*7-2 = 89）
    // 左余白12・分解能12・塗りつぶし無し（リング）
    height := 13
    width := height*7 - 2
    leftPad := 12
    steps := 12

    up, down := generateBreathFramesRectPhased(height, width, steps, 0.12, leftPad, false)

    // フェーズ時間: 拡大4秒・縮小8秒
    inhale := 4 * time.Second
    exhale := 8 * time.Second
    perCycle := inhale + exhale

    // 秒数からサイクルを自動算出（cyclesが1のままなら）
    if cycles <= 1 {
        if seconds >= int(perCycle/time.Second) {
            cycles = seconds / int(perCycle/time.Second)
        } else {
            // 総秒数が1サイクル未満なら比率を保ってスケール
            scale := time.Duration(seconds) * time.Second / perCycle
            inhale = time.Duration(float64(inhale) * float64(scale))
            exhale = time.Duration(float64(exhale) * float64(scale))
            cycles = 1
        }
    }

    playFramesPhased(stdout, up, down, inhale, exhale, cycles)
    return 0
}
